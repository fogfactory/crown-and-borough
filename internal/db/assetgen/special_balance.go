package assetgen

import (
	"fmt"
	"math"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

var calamityKinds = []models.CardKind{models.CardKindPlague, models.CardKindBadWeather, models.CardKindFamine}
var bonusKinds = []models.CardKind{models.CardKindFairWeather, models.CardKindAbundantHarvest, models.CardKindRevolt, models.CardKindSeigneurialTax, models.CardKindTunnel, models.CardKindAssassination, models.CardKindJustice, models.CardKindAmbush, models.CardKindSlaughter, models.CardKindReinforcement}

// CalamityCardKinds returns the calamity kinds of the special deck in
// canonical order. It is the single list shared by the balance weights, the
// rules rendering and the deck builder.
func CalamityCardKinds() []models.CardKind { return append([]models.CardKind(nil), calamityKinds...) }

// BonusCardKinds returns the bonus kinds of the special deck in canonical
// order. It is the single list shared by the balance weights, the rules
// rendering and the deck builder.
func BonusCardKinds() []models.CardKind { return append([]models.CardKind(nil), bonusKinds...) }

func (raw rawBalance) specialOrders(path string) (SpecialOrdersBalance, error) {
	if raw.SpecialOrders == nil {
		return SpecialOrdersBalance{}, missingBalanceValue(path, "special_orders")
	}
	if raw.SpecialOrders.Effects == nil {
		return SpecialOrdersBalance{}, missingBalanceValue(path, "special_orders.effects")
	}
	handLimit, err := requiredNonNegativeInt(path, "special_orders.hand_limit", raw.SpecialOrders.HandLimit)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	drawLimit, err := requiredNonNegativeInt(path, "special_orders.draw_orders_limit", raw.SpecialOrders.DrawOrdersLimit)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	embassyPerYear, err := requiredPositiveInt(path, "special_orders.embassy_tokens_per_year", raw.SpecialOrders.EmbassyTokensPerYear)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	embassyCap, err := requiredPositiveInt(path, "special_orders.embassy_token_cap", raw.SpecialOrders.EmbassyTokenCap)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	if embassyCap < embassyPerYear {
		return SpecialOrdersBalance{}, fmt.Errorf("assetgen: %s: special_orders.embassy_token_cap must be >= embassy_tokens_per_year", path)
	}
	perSlot := raw.SpecialOrders.CalamityCardsPerSlot
	if perSlot == nil {
		return SpecialOrdersBalance{}, missingBalanceValue(path, "special_orders.calamity_cards_per_slot")
	}
	if *perSlot <= 0 {
		return SpecialOrdersBalance{}, fmt.Errorf("assetgen: %s: special_orders.calamity_cards_per_slot must be > 0", path)
	}
	oddsPercent, err := requiredPositiveInt(path, "special_orders.calamity_odds_percent", raw.SpecialOrders.CalamityOddsPercent)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	if oddsPercent >= 100 {
		return SpecialOrdersBalance{}, fmt.Errorf("assetgen: %s: special_orders.calamity_odds_percent must be < 100", path)
	}
	reserve, err := requiredNonNegativeInt(path, "special_orders.bonus_cards_reserve", raw.SpecialOrders.BonusCardsReserve)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	slotRegionRatio, err := requiredPositiveInt(path, "special_orders.calamity_slot_region_ratio", raw.SpecialOrders.CalamitySlotRegionRatio)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	calamityWeights, err := specialWeights(path, raw.SpecialOrders.CalamityWeights, "special_orders.calamity_weights", calamityKinds)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	bonusWeights, err := specialWeights(path, raw.SpecialOrders.BonusWeights, "special_orders.bonus_weights", bonusKinds)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	effects := raw.SpecialOrders.Effects
	plagueDivisor, err := requiredPositiveInt(path, "special_orders.effects.plague_army_divisor", effects.PlagueArmyDivisor)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	mortality, err := requiredNonNegativeInt(path, "special_orders.effects.plague_noble_mortality_percentage", effects.PlagueNobleMortalityPercentage)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	if mortality > 100 {
		return SpecialOrdersBalance{}, fmt.Errorf("assetgen: %s: plague mortality must be <= 100", path)
	}
	revoltMin, err := requiredPositiveInt(path, "special_orders.effects.revolt_army_min_size", effects.RevoltArmyMinSize)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	reinforcement, err := requiredPositiveInt(path, "special_orders.effects.reinforcement_troops", effects.ReinforcementTroops)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	revoltMax, err := requiredPositiveInt(path, "special_orders.effects.revolt_army_max_size", effects.RevoltArmyMaxSize)
	if err != nil {
		return SpecialOrdersBalance{}, err
	}
	if revoltMin > revoltMax {
		return SpecialOrdersBalance{}, fmt.Errorf("assetgen: %s: revolt army minimum exceeds maximum", path)
	}
	spread := 0
	if raw.SpecialOrders.RumorsSpread != nil {
		if *raw.SpecialOrders.RumorsSpread < 0 {
			return SpecialOrdersBalance{}, fmt.Errorf("assetgen: %s: special_orders.rumors_spread must be >= 0", path)
		}
		spread = *raw.SpecialOrders.RumorsSpread
	}
	config := SpecialOrdersBalance{
		HandLimit: handLimit, DrawOrdersLimit: drawLimit, RumorsSpread: spread,
		EmbassyTokensPerYear: embassyPerYear, EmbassyTokenCap: embassyCap,
		CalamityCardsPerSlot: *perSlot, CalamityOddsPercent: oddsPercent, BonusCardsReserve: reserve,
		CalamitySlotRegionRatio: slotRegionRatio,
		CalamityWeights:         calamityWeights, BonusWeights: bonusWeights,
		Effects: SpecialOrderEffects{PlagueArmyDivisor: plagueDivisor, PlagueNobleMortalityPercentage: mortality, RevoltArmyMinSize: revoltMin, RevoltArmyMaxSize: revoltMax, ReinforcementTroops: reinforcement},
	}
	for players := models.MinimumGamePlayers; players <= models.MaximumGamePlayers; players++ {
		if _, ok := config.bonusCardsFor(players); !ok {
			return SpecialOrdersBalance{}, fmt.Errorf("assetgen: %s: no bonus card count gives %d%% odds of meeting a calamity and %d spare bonus cards with %d players and a hand of %d", path, oddsPercent, reserve, players, handLimit)
		}
	}
	return config, nil
}

// BonusCardCount is the number of bonus (event) cards of the special deck of a
// game with the given number of players: the largest count such that, when
// every hand is full of bonus cards, a player who draws 2 cards meets at least
// one calamity CalamityOddsPercent % of the time. It is 0 when no count fits
// (the loader rejects such a balance).
func (s SpecialOrdersBalance) BonusCardCount(players int) int {
	count, _ := s.bonusCardsFor(players)
	return count
}

func (s SpecialOrdersBalance) bonusCardsFor(players int) (int, bool) {
	if s.CalamityOddsPercent <= 0 || s.CalamityOddsPercent >= 100 {
		// Without usable odds every count fits and the search would not end.
		return 0, false
	}
	calamities := s.CalamityCardCount(players)
	held := s.HandLimit * players
	best, found := 0, false
	// Bonus cards left in the pile once every hand is full: no calamity in two
	// draws has the odds pile*(pile-1) / (total*(total-1)), which must stay at
	// or under (100-odds)/100. The pile holds at least BonusCardsReserve cards.
	for pile := s.BonusCardsReserve; ; pile++ {
		total := pile + calamities
		if pile*(pile-1)*100 > (100-s.CalamityOddsPercent)*total*(total-1) {
			return best, found
		}
		best, found = held+pile, true
	}
}

// CalamityCardCount is the number of calamity cards of the special deck of a
// game with the given number of players: CalamityCardsPerSlot per calamity
// slot of a season, rounded to the nearest.
func (s SpecialOrdersBalance) CalamityCardCount(players int) int {
	return int(math.Round(s.CalamityCardsPerSlot * float64(s.CalamitySlotsFor(players))))
}

// DeckSize is the size of the special deck of a game with the given number of
// players.
func (s SpecialOrdersBalance) DeckSize(players int) int {
	return s.BonusCardCount(players) + s.CalamityCardCount(players)
}

// CalamitySlotsFor is the number of calamities that can be scheduled in each
// season of a year in a game with the given number of players: the map has
// players + 1 regions, and at most one region out of CalamitySlotRegionRatio,
// rounded up, is struck in a season.
func (s SpecialOrdersBalance) CalamitySlotsFor(players int) int {
	if s.CalamitySlotRegionRatio <= 0 {
		return 0
	}
	regions := players + 1
	return (regions + s.CalamitySlotRegionRatio - 1) / s.CalamitySlotRegionRatio
}

// CalamityCapacityFor is the number of calamities a year can hold in a game
// with the given number of players: CalamitySlotsFor in each of the three
// action seasons.
func (s SpecialOrdersBalance) CalamityCapacityFor(players int) int {
	return 3 * s.CalamitySlotsFor(players)
}

func specialWeights(path string, values map[string]*int, name string, kinds []models.CardKind) (map[models.CardKind]int, error) {
	if values == nil {
		return nil, missingBalanceValue(path, name)
	}
	result := make(map[models.CardKind]int, len(kinds))
	total := 0
	for _, kind := range kinds {
		value, exists := values[string(kind)]
		if !exists || value == nil {
			return nil, missingBalanceValue(path, name+"."+string(kind))
		}
		if *value < 0 {
			return nil, fmt.Errorf("assetgen: %s: value %q must be >= 0", path, name+"."+string(kind))
		}
		result[kind] = *value
		total += *value
	}
	for kind := range values {
		valid := false
		for _, known := range kinds {
			if kind == string(known) {
				valid = true
				break
			}
		}
		if !valid {
			return nil, fmt.Errorf("assetgen: %s: invalid kind %q in %s", path, kind, name)
		}
	}
	if total == 0 {
		return nil, fmt.Errorf("assetgen: %s: weights in %s must not all be zero", path, name)
	}
	return result, nil
}

func weightedCounts(total int, weights map[models.CardKind]int, canonical []models.CardKind) map[models.CardKind]int {
	result := make(map[models.CardKind]int, len(canonical))
	weightTotal := 0
	for _, kind := range canonical {
		weightTotal += weights[kind]
	}
	if total == 0 || weightTotal == 0 {
		return result
	}
	type remainder struct {
		kind      models.CardKind
		remainder int
	}
	remainders := make([]remainder, 0, len(canonical))
	allocated := 0
	for _, kind := range canonical {
		product := total * weights[kind]
		result[kind] = product / weightTotal
		allocated += result[kind]
		remainders = append(remainders, remainder{kind: kind, remainder: product % weightTotal})
	}
	sort.SliceStable(remainders, func(i, j int) bool { return remainders[i].remainder > remainders[j].remainder })
	for index := 0; index < total-allocated; index++ {
		result[remainders[index].kind]++
	}
	guaranteeEveryWeightedKind(result, weights, canonical, total)
	return result
}

// guaranteeEveryWeightedKind gives one card to each kind of positive weight
// the rounding left without any (a small deck must still hold a plague), taking
// it from the kind that has the most cards, the first in canonical order on a
// tie. Nothing changes when the total is smaller than the number of such kinds.
func guaranteeEveryWeightedKind(counts map[models.CardKind]int, weights map[models.CardKind]int, canonical []models.CardKind, total int) {
	weighted := 0
	for _, kind := range canonical {
		if weights[kind] > 0 {
			weighted++
		}
	}
	if total < weighted {
		return
	}
	for _, kind := range canonical {
		if weights[kind] <= 0 || counts[kind] > 0 {
			continue
		}
		donor := canonical[0]
		for _, candidate := range canonical {
			if counts[candidate] > counts[donor] {
				donor = candidate
			}
		}
		counts[donor]--
		counts[kind]++
	}
}
