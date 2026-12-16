package store

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// ArmsPreferences are the arms a lobby member would like for their house. The
// tinctures and the charges are each an ordering of the whole catalog in three
// zones: a ranked list, from the most to the least wanted; the values named
// nowhere, which are indifferent (so empty preferences are indifference
// itself); and a last-resort list of values the house would rather avoid. The
// charge color, the meuble and the meuble color are single choices, empty
// meaning indifference.
// They are private to the member and resolved together, never first-come, when
// the lobby closes (ResolveArms). ChargeNone and MeubleNone are the explicit
// "no charge" and "no meuble".
type ArmsPreferences struct {
	Tinctures     []models.Tincture `json:"tinctures" firestore:"tinctures"`
	TincturesLast []models.Tincture `json:"tincturesLast" firestore:"tincturesLast"`
	// Charges may name ChargeNone, in either list.
	Charges     []models.Charge `json:"charges" firestore:"charges"`
	ChargesLast []models.Charge `json:"chargesLast" firestore:"chargesLast"`
	// ChargeColor is the one color wanted for the charge: "or", "argent", a
	// tincture id, or "" for indifference. It never decides a conflict: a color
	// equal to the field a house ends up with is ignored.
	ChargeColor models.ChargeColor `json:"chargeColor" firestore:"chargeColor"`
	// Meuble is the one figure wanted: a catalog meuble, MeubleNone, or ""
	// for indifference. Houses may share a meuble.
	Meuble models.Meuble `json:"meuble" firestore:"meuble"`
	// MeubleColor is the color wanted for the meuble, like ChargeColor.
	MeubleColor models.ChargeColor `json:"meubleColor" firestore:"meubleColor"`
}

// Empty reports whether the member is indifferent on every axis.
func (p ArmsPreferences) Empty() bool {
	return len(p.Tinctures) == 0 && len(p.TincturesLast) == 0 && len(p.Charges) == 0 && len(p.ChargesLast) == 0 &&
		p.Meuble == "" && p.ChargeColor == "" && p.MeubleColor == ""
}

// Normalized returns a copy whose lists are never nil, for a JSON array.
func (p ArmsPreferences) Normalized() ArmsPreferences {
	p.Tinctures = append([]models.Tincture{}, p.Tinctures...)
	p.TincturesLast = append([]models.Tincture{}, p.TincturesLast...)
	p.Charges = append([]models.Charge{}, p.Charges...)
	p.ChargesLast = append([]models.Charge{}, p.ChargesLast...)
	return p
}

// ValidateArmsPreferences accepts known values only, without duplicate within
// an axis (ranked and last-resort lists together); ChargeNone is accepted in
// the charge lists and MeubleNone as the meuble. It returns a copy.
func ValidateArmsPreferences(p ArmsPreferences) (ArmsPreferences, error) {
	if err := validatePreferenceLists(p.Tinctures, p.TincturesLast, models.Tincture.IsValid); err != nil {
		return ArmsPreferences{}, err
	}
	if err := validatePreferenceLists(p.Charges, p.ChargesLast, models.Charge.IsPreference); err != nil {
		return ArmsPreferences{}, err
	}
	if p.Meuble != "" && !p.Meuble.IsPreference() {
		return ArmsPreferences{}, ErrInvalidArmsPreferences
	}
	for _, color := range []models.ChargeColor{p.ChargeColor, p.MeubleColor} {
		if color != "" && !color.IsValid() {
			return ArmsPreferences{}, ErrInvalidArmsPreferences
		}
	}
	return p.Normalized(), nil
}

func validatePreferenceLists[T comparable](ranked, last []T, known func(T) bool) error {
	all := append(slices.Clone(ranked), last...)
	for index, value := range all {
		if !known(value) || slices.Contains(all[:index], value) {
			return ErrInvalidArmsPreferences
		}
	}
	return nil
}

// ResolveArms gives every house its arms from the members' preferences, once,
// when the lobby closes. The result depends on the game id, the set of houses
// and their preferences only, never on the order they are listed in or on who
// joined first.
//
// Tinctures and charges (ChargeNone being one value, unique like the others)
// are each matched on their own as a stable matching, by deferred acceptance
// with the houses proposing.
//   - A house's list covers the whole catalog: its ranked values in order, then
//     the values it named nowhere (indifferent) in an order fixed by a hash of
//     the game, the axis, the house and the value, then its last-resort values
//     in the same hash order, then, for the charges, ChargeNone when the house
//     did not name it (so that "no charge" is only given to a house that
//     accepts it).
//   - A value prefers the houses by class (the houses that ranked it, those
//     indifferent to it, those that put it in last resort, then the houses for
//     which it is the unnamed ChargeNone), among the houses that ranked it by
//     the position it has in their list (the lower first), and then by a hash of
//     the game, the axis, the value and the house.
//
// Each house proposes down its list, a value keeps the proposer it prefers and
// refuses the others. The matching is stable (no house and value would both
// rather be together than with what they got), the best for the houses among
// the stable ones, and does not depend on any order of the houses: a house
// never takes a value from a house that ranked it better. With at most as many
// houses as values, every house is served.
//
// The meuble is not contended: a house that chose one (MeubleNone included)
// gets exactly it, houses may share it, and an indifferent house draws one
// among the catalog (never none) by the first value of a hash of the game, the
// house and the value. A stored value the catalog no longer knows is skipped.
// The preferences of a house absent from prefs are empty.
//
// The charge color and the meuble color are single choices, never contended
// (houses may share them) and not tied to each other. One equal to the field
// the house resolves to cannot serve, since the field is only known here: the
// house then takes the derived metal (engine.PlayerArms).
//
// It fails when the catalogs are too small for the houses.
func ResolveArms(id GameID, houses []models.PlayerID, prefs map[models.PlayerID]ArmsPreferences) (map[models.PlayerID]models.Arms, error) {
	tinctureCatalog, chargeCatalog := models.Tinctures(), models.Charges()
	if len(houses) > len(tinctureCatalog) || len(houses) > len(chargeCatalog) {
		return nil, fmt.Errorf("store: %d houses exceed the tincture and charge catalogs", len(houses))
	}
	tinctureLists := make(map[models.PlayerID][]armsPreference[models.Tincture], len(houses))
	chargeLists := make(map[models.PlayerID][]armsPreference[models.Charge], len(houses))
	for _, house := range houses {
		wish := prefs[house]
		tinctureLists[house] = priorityList(id, "tincture", house, wish.Tinctures, wish.TincturesLast, tinctureCatalog, nil)
		chargeLists[house] = priorityList(id, "charge", house, wish.Charges, wish.ChargesLast, chargeCatalog, []models.Charge{models.ChargeNone})
	}
	tinctures := stableMatch(id, "tincture", houses, tinctureLists)
	charges := stableMatch(id, "charge", houses, chargeLists)
	for _, house := range houses {
		if tinctures[house] == "" || charges[house] == "" {
			return nil, fmt.Errorf("store: house %s was left without a tincture or a charge", house)
		}
	}
	arms := make(map[models.PlayerID]models.Arms, len(houses))
	for _, house := range houses {
		charge := charges[house]
		if charge == models.ChargeNone {
			charge = ""
		}
		meuble := prefs[house].Meuble
		if !meuble.IsPreference() {
			// Indifferent: a draw among the catalog; "none" is only an explicit choice.
			meuble = hashOrdered(id, "meuble", house, models.Meubles())[0]
		}
		if meuble == models.MeubleNone {
			meuble = ""
		}
		arms[house] = engine.PlayerArms(engine.ArmsChoice{
			Field: tinctures[house], Charge: charge, ChargeColor: prefs[house].ChargeColor,
			Meuble: meuble, MeubleColor: prefs[house].MeubleColor,
		})
	}
	return arms, nil
}

// armsHash is the sort key of a value for the resolution of a game's arms.
func armsHash(id GameID, kind string, house models.PlayerID, value string) [32]byte {
	return sha256.Sum256([]byte(string(id) + "|arms|" + kind + "|" + string(house) + "|" + value))
}

func compareHash(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) }

// armsPreference is a value in a house's list with the zone it comes from.
type armsPreference[T ~string] struct {
	value T
	// class is 0 for a ranked value, 1 for an indifferent one, 2 for a
	// last-resort one and 3 for the unnamed tail value; position is the rank
	// of a ranked value.
	class, position int
}

// priorityList is the values of a house for one axis, from the first to try to
// the last: its ranked values in order, then the catalog values it named
// nowhere in hash order, then its last-resort values in hash order, then the
// values of tail it did not name. Unknown and repeated values are skipped.
func priorityList[T ~string](id GameID, axis string, house models.PlayerID, ranked, last, catalog, tail []T) []armsPreference[T] {
	known := func(value T) bool { return slices.Contains(catalog, value) || slices.Contains(tail, value) }
	named := make(map[T]bool)
	var list []armsPreference[T]
	for _, value := range ranked {
		if known(value) && !named[value] {
			list = append(list, armsPreference[T]{value: value, class: 0, position: len(list)})
			named[value] = true
		}
	}
	var avoided []T
	for _, value := range last {
		if known(value) && !named[value] {
			named[value] = true
			avoided = append(avoided, value)
		}
	}
	var rest []T
	for _, value := range catalog {
		if !named[value] {
			rest = append(rest, value)
		}
	}
	for _, value := range hashOrdered(id, axis, house, rest) {
		list = append(list, armsPreference[T]{value: value, class: 1})
	}
	for _, value := range hashOrdered(id, axis, house, avoided) {
		list = append(list, armsPreference[T]{value: value, class: 2})
	}
	for _, value := range tail {
		if !named[value] {
			named[value] = true
			list = append(list, armsPreference[T]{value: value, class: 3})
		}
	}
	return list
}

// stableMatch matches the houses to the values of their lists, one value per
// house and one house per value, by deferred acceptance with the houses
// proposing (see ResolveArms). A house left without a value (more houses than
// values) is absent from the result.
func stableMatch[T ~string](id GameID, axis string, houses []models.PlayerID, lists map[models.PlayerID][]armsPreference[T]) map[models.PlayerID]T {
	type key struct {
		class, position int
		hash            [32]byte
	}
	// rank is how much a value likes a house: lower is better.
	rank := func(entry armsPreference[T], house models.PlayerID) key {
		return key{entry.class, entry.position, armsHash(id, axis+"|match", house, string(entry.value))}
	}
	less := func(a, b key) bool {
		return cmp.Or(cmp.Compare(a.class, b.class), cmp.Compare(a.position, b.position), compareHash(a.hash, b.hash)) < 0
	}
	type holding struct {
		house models.PlayerID
		key   key
	}
	held := make(map[T]holding)
	next := make(map[models.PlayerID]int, len(houses))
	free := slices.Clone(houses)
	for len(free) > 0 {
		house := free[len(free)-1]
		free = free[:len(free)-1]
		list := lists[house]
		for next[house] < len(list) {
			entry := list[next[house]]
			next[house]++
			offer := rank(entry, house)
			current, taken := held[entry.value]
			if !taken {
				held[entry.value] = holding{house, offer}
				break
			}
			if less(offer, current.key) {
				held[entry.value] = holding{house, offer}
				free = append(free, current.house)
				break
			}
		}
	}
	matched := make(map[models.PlayerID]T, len(houses))
	for value, holder := range held {
		matched[holder.house] = value
	}
	return matched
}

// hashOrdered sorts catalog values by their hash for a house.
func hashOrdered[T ~string](id GameID, kind string, house models.PlayerID, values []T) []T {
	type hashed struct {
		value T
		hash  [32]byte
	}
	keyed := make([]hashed, len(values))
	for index, value := range values {
		keyed[index] = hashed{value, armsHash(id, kind, house, string(value))}
	}
	slices.SortFunc(keyed, func(a, b hashed) int { return compareHash(a.hash, b.hash) })
	for index := range keyed {
		values[index] = keyed[index].value
	}
	return values
}
