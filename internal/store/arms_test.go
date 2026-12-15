package store

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func housesOf(count int) []models.PlayerID {
	houses := make([]models.PlayerID, count)
	for index := range houses {
		houses[index] = models.PlayerID(fmt.Sprintf("P%d", index+1))
	}
	return houses
}

func mustResolveArms(t *testing.T, id GameID, houses []models.PlayerID, prefs map[models.PlayerID]ArmsPreferences) map[models.PlayerID]models.Arms {
	t.Helper()
	arms, err := ResolveArms(id, houses, prefs)
	if err != nil {
		t.Fatalf("resolve arms: %v", err)
	}
	return arms
}

func TestValidateArmsPreferences(t *testing.T) {
	valid := []ArmsPreferences{
		{},
		{Tinctures: []models.Tincture{"gules", "pers", "rose"}},
		{Tinctures: models.Tinctures()},
		{Tinctures: models.Tinctures()[:5], TincturesLast: models.Tinctures()[5:]},
		{Charges: append([]models.Charge{"none"}, models.Charges()[:8]...), ChargesLast: models.Charges()[8:]},
		{Charges: []models.Charge{"none", "bend", "pall"}, Meuble: "lion"},
		{Meuble: "none"},
		{ChargeColor: "pers", MeubleColor: "or"},
		{ChargeColor: "argent"},
	}
	for _, preferences := range valid {
		normalized, err := ValidateArmsPreferences(preferences)
		if err != nil {
			t.Errorf("%+v rejected: %v", preferences, err)
		}
		if normalized.Tinctures == nil || normalized.Charges == nil || normalized.TincturesLast == nil || normalized.ChargesLast == nil {
			t.Errorf("normalized lists must not be nil: %+v", normalized)
		}
	}
	invalid := []ArmsPreferences{
		{Tinctures: []models.Tincture{"gules"}, TincturesLast: []models.Tincture{"gules"}},
		{Charges: []models.Charge{"none"}, ChargesLast: []models.Charge{"none"}},
		{TincturesLast: []models.Tincture{"none"}},
		{ChargesLast: []models.Charge{"griffin"}},
		{Tinctures: []models.Tincture{"gules", "gules"}},
		{Tinctures: []models.Tincture{"or"}},
		{Tinctures: []models.Tincture{"none"}},
		{Charges: []models.Charge{"bend", "bend"}},
		{Charges: []models.Charge{"griffin"}},
		{Charges: []models.Charge{"none", "none"}},
		{Meuble: "bend"},
		{Meuble: "mullet"},
		{ChargeColor: "green"},
		{ChargeColor: "none"},
		{MeubleColor: "green"},
		{MeubleColor: "none"},
	}
	for _, preferences := range invalid {
		if _, err := ValidateArmsPreferences(preferences); !errors.Is(err, ErrInvalidArmsPreferences) {
			t.Errorf("%+v accepted (%v)", preferences, err)
		}
	}
}

func TestResolveArmsGivesEveryHouseDistinctArms(t *testing.T) {
	for count := 2; count <= models.MaximumGamePlayers; count++ {
		arms := mustResolveArms(t, "game", housesOf(count), nil)
		fields, charges := map[models.Tincture]bool{}, map[models.Charge]bool{}
		for house, houseArms := range arms {
			if !houseArms.Field.IsValid() || !houseArms.Charge.IsValid() || (houseArms.Meuble != "" && !houseArms.Meuble.IsValid()) {
				t.Fatalf("%d houses: %s = %+v", count, house, houseArms)
			}
			if fields[houseArms.Field] || charges[houseArms.Charge] {
				t.Fatalf("%d houses: %s repeats a field or a charge: %+v", count, house, houseArms)
			}
			fields[houseArms.Field], charges[houseArms.Charge] = true, true
		}
		if len(arms) != count {
			t.Fatalf("%d houses got %d arms", count, len(arms))
		}
	}
}

func TestResolveArmsRankedWishesBeatIndifference(t *testing.T) {
	houses := housesOf(4)
	prefs := map[models.PlayerID]ArmsPreferences{
		"P1": {Tinctures: []models.Tincture{"pers"}, Charges: []models.Charge{"none"}, Meuble: "lion"},
		"P2": {Tinctures: []models.Tincture{"rose", "pers"}, Charges: []models.Charge{"pall"}, Meuble: "none"},
		"P3": {Meuble: "eagle"},
	}
	for id := 0; id < 60; id++ {
		game := GameID(fmt.Sprintf("g%d", id))
		arms := mustResolveArms(t, game, houses, prefs)
		// Nobody else ranks pall or rose, and P2 ranks pers second behind rose:
		// an indifferent house (P3, P4) never takes them from the house that
		// ranked them, and P1, alone to rank pers first, has it.
		if arms["P1"].Field != "pers" || arms["P1"].Charge != "" {
			t.Fatalf("%s: P1 = %+v", game, arms["P1"])
		}
		if arms["P2"].Field != "rose" || arms["P2"].Charge != "pall" {
			t.Fatalf("%s: P2 = %+v", game, arms["P2"])
		}
		for _, other := range []models.PlayerID{"P3", "P4"} {
			if arms[other].Charge == "" {
				t.Fatalf("%s: %s got no charge without naming none", game, other)
			}
		}
		if arms["P1"].Meuble != "lion" || arms["P2"].Meuble != "" || arms["P3"].Meuble != "eagle" {
			t.Fatalf("%s: meubles = %v", game, arms)
		}
	}
	// Same arms for the same house whatever the order of the houses.
	reference := mustResolveArms(t, "game-a", houses, prefs)
	rng := rand.New(rand.NewSource(1))
	for round := 0; round < 20; round++ {
		shuffled := slices.Clone(houses)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		if got := mustResolveArms(t, "game-a", shuffled, prefs); !mapsEqual(got, reference) {
			t.Fatalf("order %v changed the arms: %v vs %v", shuffled, got, reference)
		}
	}
}

// randomZones draws a three-zone ordering over a catalog.
func randomZones[T ~string](rng *rand.Rand, catalog []T) (ranked, last []T) {
	values := slices.Clone(catalog)
	rng.Shuffle(len(values), func(i, j int) { values[i], values[j] = values[j], values[i] })
	rankedCount, lastCount := rng.Intn(len(values)+1), rng.Intn(4)
	if rankedCount+lastCount > len(values) {
		lastCount = len(values) - rankedCount
	}
	return values[:rankedCount], values[rankedCount : rankedCount+lastCount]
}

// checkStable checks a resolved axis is a stable matching: no house and value
// would both rather be together than with what they have.
func checkStable[T ~string](t *testing.T, game GameID, axis string, houses []models.PlayerID, lists map[models.PlayerID][]armsPreference[T], got map[models.PlayerID]T) {
	t.Helper()
	holder := map[T]models.PlayerID{}
	for house, value := range got {
		if other, taken := holder[value]; taken {
			t.Fatalf("%s %s: %s and %s share %s", game, axis, house, other, value)
		}
		holder[value] = house
	}
	if len(got) != len(houses) {
		t.Fatalf("%s %s: %d houses served out of %d", game, axis, len(got), len(houses))
	}
	position := func(house models.PlayerID, value T) int {
		for index, entry := range lists[house] {
			if entry.value == value {
				return index
			}
		}
		t.Fatalf("%s not in the list of %s", value, house)
		return -1
	}
	// valueLikes: does value v prefer house a to house b?
	valueLikes := func(value T, a, b models.PlayerID) bool {
		entryA, entryB := lists[a][position(a, value)], lists[b][position(b, value)]
		if entryA.class != entryB.class {
			return entryA.class < entryB.class
		}
		if entryA.position != entryB.position {
			return entryA.position < entryB.position
		}
		return compareHash(armsHash(game, axis+"|match", a, string(value)), armsHash(game, axis+"|match", b, string(value))) < 0
	}
	for _, house := range houses {
		own := position(house, got[house])
		for index := 0; index < own; index++ {
			value := lists[house][index].value
			current, taken := holder[value]
			if !taken || valueLikes(value, house, current) {
				t.Fatalf("%s %s: %s and %s block the matching (it holds %s)", game, axis, house, value, got[house])
			}
		}
	}
}

func TestResolveArmsIsAStableMatching(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for round := 0; round < 300; round++ {
		count := 2 + rng.Intn(models.MaximumGamePlayers-1)
		houses := housesOf(count)
		prefs := map[models.PlayerID]ArmsPreferences{}
		for _, house := range houses {
			var wish ArmsPreferences
			if rng.Intn(4) > 0 {
				wish.Tinctures, wish.TincturesLast = randomZones(rng, models.Tinctures())
				wish.Charges, wish.ChargesLast = randomZones(rng, append(models.Charges(), models.ChargeNone))
			}
			prefs[house] = wish
		}
		game := GameID(fmt.Sprintf("stable-%d", round))
		arms := mustResolveArms(t, game, houses, prefs)

		tinctureLists := map[models.PlayerID][]armsPreference[models.Tincture]{}
		chargeLists := map[models.PlayerID][]armsPreference[models.Charge]{}
		gotTinctures := map[models.PlayerID]models.Tincture{}
		gotCharges := map[models.PlayerID]models.Charge{}
		for _, house := range houses {
			wish := prefs[house]
			tinctureLists[house] = priorityList(game, "tincture", house, wish.Tinctures, wish.TincturesLast, models.Tinctures(), nil)
			chargeLists[house] = priorityList(game, "charge", house, wish.Charges, wish.ChargesLast, models.Charges(), []models.Charge{models.ChargeNone})
			gotTinctures[house] = arms[house].Field
			gotCharges[house] = arms[house].Charge
			if gotCharges[house] == "" {
				gotCharges[house] = models.ChargeNone
			}
		}
		checkStable(t, game, "tincture", houses, tinctureLists, gotTinctures)
		checkStable(t, game, "charge", houses, chargeLists, gotCharges)

		// Independent of the order of the houses.
		shuffled := slices.Clone(houses)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		if again := mustResolveArms(t, game, shuffled, prefs); !mapsEqual(arms, again) {
			t.Fatalf("%s: the order of the houses changed the arms", game)
		}
		// A house that does not name none never gets it.
		for _, house := range houses {
			named := slices.Contains(prefs[house].Charges, models.ChargeNone) || slices.Contains(prefs[house].ChargesLast, models.ChargeNone)
			if arms[house].Charge == "" && !named {
				t.Fatalf("%s: %s got no charge without naming none", game, house)
			}
		}
	}
}

func TestResolveArmsRankedBeforeIndifferentBeforeLastResort(t *testing.T) {
	// One house alone takes its ranked value, never one of its last resort.
	arms := mustResolveArms(t, "zones", housesOf(2), map[models.PlayerID]ArmsPreferences{
		"P1": {Tinctures: []models.Tincture{"pers", "rose"}, TincturesLast: []models.Tincture{"gules"}},
	})
	if arms["P1"].Field != "pers" {
		t.Fatalf("ranked first = %+v", arms["P1"])
	}
	// Twelve houses, every tincture and charge taken: the last resort values
	// are given, and only when nothing else is free.
	houses := housesOf(models.MaximumGamePlayers)
	prefs := map[models.PlayerID]ArmsPreferences{}
	for _, house := range houses {
		prefs[house] = ArmsPreferences{
			Tinctures: []models.Tincture{"pers"}, TincturesLast: []models.Tincture{"gules", "azure"},
			Charges: []models.Charge{"bend"}, ChargesLast: []models.Charge{"fess", "pale"},
		}
	}
	for id := 0; id < 30; id++ {
		game := GameID(fmt.Sprintf("last-%d", id))
		arms := mustResolveArms(t, game, houses, prefs)
		avoidedFields, avoidedCharges := 0, 0
		fields, charges := map[models.Tincture]bool{}, map[models.Charge]bool{}
		for _, houseArms := range arms {
			fields[houseArms.Field], charges[houseArms.Charge] = true, true
			if houseArms.Field == "gules" || houseArms.Field == "azure" {
				avoidedFields++
			}
			if houseArms.Charge == "fess" || houseArms.Charge == "pale" {
				avoidedCharges++
			}
		}
		// Twelve houses use the twelve tinctures and charges: the avoided
		// ones are all handed out, to the houses the other values like better.
		if len(fields) != 12 || len(charges) != 12 || avoidedFields != 2 || avoidedCharges != 2 {
			t.Fatalf("%s: fields %d charges %d avoided %d/%d", game, len(fields), len(charges), avoidedFields, avoidedCharges)
		}
	}
	// With fewer houses than values, a last-resort value is never needed.
	small := mustResolveArms(t, "few", housesOf(5), prefs)
	for house, houseArms := range small {
		if houseArms.Field == "gules" || houseArms.Field == "azure" || houseArms.Charge == "fess" || houseArms.Charge == "pale" {
			t.Fatalf("%s took an avoided value with plenty free: %+v", house, houseArms)
		}
	}
}

func TestResolveArmsEmptyPreferencesAreAllIndifferent(t *testing.T) {
	houses := housesOf(6)
	bare := mustResolveArms(t, "empty", houses, nil)
	explicit := mustResolveArms(t, "empty", houses, map[models.PlayerID]ArmsPreferences{"P1": {}, "P2": ArmsPreferences{}.Normalized()})
	if !mapsEqual(bare, explicit) {
		t.Fatal("empty preferences differ from none")
	}
}

func TestResolveArmsLongRankedListsResolveTwelveHouses(t *testing.T) {
	houses := housesOf(models.MaximumGamePlayers)
	prefs := map[models.PlayerID]ArmsPreferences{}
	for _, house := range houses {
		// Everybody wants the same full ordering, charges included none.
		prefs[house] = ArmsPreferences{Tinctures: models.Tinctures(), Charges: append([]models.Charge{"none"}, models.Charges()...)}
	}
	arms := mustResolveArms(t, "full", houses, prefs)
	fields, charges := map[models.Tincture]bool{}, map[models.Charge]bool{}
	none := 0
	for _, houseArms := range arms {
		fields[houseArms.Field], charges[houseArms.Charge] = true, true
		if houseArms.Charge == "" {
			none++
		}
	}
	if len(fields) != 12 || none != 1 || len(charges) != 12 {
		t.Fatalf("fields %d, none %d, charges %d", len(fields), none, len(charges))
	}
}

func mapsEqual(a, b map[models.PlayerID]models.Arms) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if b[key] != value {
			return false
		}
	}
	return true
}

func TestResolveArmsConflictsAreDecidedByTheGameHash(t *testing.T) {
	houses := housesOf(3)
	prefs := map[models.PlayerID]ArmsPreferences{}
	for _, house := range houses {
		prefs[house] = ArmsPreferences{
			Tinctures: []models.Tincture{"gules", "azure"},
			Charges:   []models.Charge{"none", "bend"},
			Meuble:    "lion",
		}
	}
	winners := map[models.PlayerID]bool{}
	for id := 0; id < 40; id++ {
		arms := mustResolveArms(t, GameID(fmt.Sprintf("conflict-%d", id)), houses, prefs)
		var gules, none, bend, lion int
		for house, houseArms := range arms {
			if houseArms.Field == "gules" {
				gules++
				winners[house] = true
			}
			if houseArms.Charge == "" {
				none++
			}
			if houseArms.Charge == "bend" {
				bend++
			}
			if houseArms.Meuble == "lion" {
				lion++
			}
		}
		if gules != 1 || none > 1 || bend != 1 || lion != len(houses) {
			t.Fatalf("conflict-%d: gules %d, none %d, bend %d, lion %d: %v", id, gules, none, bend, lion, arms)
		}
	}
	if len(winners) < 2 {
		t.Fatal("the same house always wins the conflicts, whatever the game")
	}
}

func TestResolveArmsNoneIsNeverAFallback(t *testing.T) {
	houses := housesOf(models.MaximumGamePlayers)
	prefs := map[models.PlayerID]ArmsPreferences{"P3": {Charges: []models.Charge{"none"}}}
	arms := mustResolveArms(t, "full", houses, prefs)
	without := 0
	for house, houseArms := range arms {
		if houseArms.Charge == "" {
			without++
			if house != "P3" {
				t.Fatalf("%s got no charge without asking", house)
			}
		}
	}
	if without != 1 {
		t.Fatalf("%d houses without charge, want 1", without)
	}
}

func TestResolveArmsMeubleIsSharedAndDrawnWhenIndifferent(t *testing.T) {
	houses := housesOf(models.MaximumGamePlayers)
	prefs := map[models.PlayerID]ArmsPreferences{}
	for _, house := range houses[:4] {
		prefs[house] = ArmsPreferences{Meuble: "lion"}
	}
	prefs[houses[4]] = ArmsPreferences{Meuble: "none"}
	arms := mustResolveArms(t, "meubles", houses, prefs)
	for _, house := range houses[:4] {
		if arms[house].Meuble != "lion" {
			t.Fatalf("%s = %+v, want the lion it chose", house, arms[house])
		}
	}
	if arms[houses[4]].Meuble != "" {
		t.Fatalf("a chosen none must stay none: %+v", arms[houses[4]])
	}
	// Indifferent houses draw among the catalog, never none, deterministically.
	drawn := map[models.Meuble]bool{}
	for id := 0; id < 60; id++ {
		game := GameID(fmt.Sprintf("draw-%d", id))
		first := mustResolveArms(t, game, houses, nil)
		again := mustResolveArms(t, game, slices.Clone(houses)[:], nil)
		if !mapsEqual(first, again) {
			t.Fatal("the meuble draw is not deterministic")
		}
		for _, houseArms := range first {
			drawn[houseArms.Meuble] = true
		}
	}
	if drawn[""] || len(drawn) != len(models.Meubles()) {
		t.Fatalf("the draw covers %d values (none included: %v), want the %d meubles and never none", len(drawn), drawn[""], len(models.Meubles()))
	}
}

func TestResolveArmsRefusesTooManyHouses(t *testing.T) {
	if _, err := ResolveArms("g", housesOf(len(models.Tinctures())+1), nil); err == nil {
		t.Fatal("more houses than tinctures resolved")
	}
}

func TestPlanStartResolvesArmsPerMemberWhateverTheSlotOrder(t *testing.T) {
	assets := seedTestAssets(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatal(err)
	}
	slots := func(reverse bool) []PlayerSlot {
		list := []PlayerSlot{
			{ID: "P1", ActorID: "alice"},
			{ID: "P2", ActorID: "bob"},
			{ID: "P3", ActorID: "carol"},
		}
		if reverse {
			slices.Reverse(list)
		}
		return list
	}
	entries := map[string]LobbyEntry{
		"alice": {Arms: ArmsPreferences{Tinctures: []models.Tincture{"turquoise"}}},
		"bob":   {Arms: ArmsPreferences{Tinctures: []models.Tincture{"turquoise", "pers"}, Charges: []models.Charge{"none"}}},
	}
	plan := func(reverse bool) StartPlan {
		result, err := PlanStart(StartInput{GameID: "plan", FixedSeed: "fixed", YearCount: 3, Slots: slots(reverse), Entries: entries, Balance: balance, Assets: assets})
		if err != nil {
			t.Fatalf("plan: %v", err)
		}
		return result
	}
	forward, reverse := plan(false), plan(true)
	for _, player := range forward.State.Players {
		var other models.Player
		for _, candidate := range reverse.State.Players {
			if candidate.ID == player.ID {
				other = candidate
			}
		}
		if *player.Arms != *other.Arms || player.Color != other.Color {
			t.Errorf("%s: %+v vs %+v", player.ID, player.Arms, other.Arms)
		}
		if player.Color != engine.TinctureColor(player.Arms.Field) {
			t.Errorf("%s color %s does not match its field %s", player.ID, player.Color, player.Arms.Field)
		}
	}
}

func TestLobbyArmsPreferencesArePrivateAndResolvedAtStart(t *testing.T) {
	gameStore, created, code := newLobbyGame(t, CreateRequest{})
	ctx := context.Background()
	alice, bob := Actor{ID: "alice"}, Actor{ID: "bob"}
	if created.Lobby.Arms.Tinctures == nil || len(created.Lobby.Arms.Charges) != 0 {
		t.Fatalf("a lobby view carries arrays: %+v", created.Lobby.Arms)
	}
	if _, err := gameStore.SetArmsPreferences(ctx, alice, created.ID, ArmsPreferences{Tinctures: []models.Tincture{"gules", "gules"}}); !errors.Is(err, ErrInvalidArmsPreferences) {
		t.Fatalf("duplicate = %v", err)
	}
	if _, err := gameStore.SetArmsPreferences(ctx, Actor{ID: "mallory"}, created.ID, ArmsPreferences{}); !errors.Is(err, ErrNotMember) {
		t.Fatalf("stranger = %v", err)
	}
	snapshot, err := gameStore.SetArmsPreferences(ctx, alice, created.ID, ArmsPreferences{
		Tinctures: []models.Tincture{"pers"}, Charges: []models.Charge{"none"}, Meuble: "wolf",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := snapshot.Lobby.Arms; len(got.Tinctures) != 1 || got.Charges[0] != "none" || got.Meuble != "wolf" {
		t.Fatalf("own preferences = %+v", got)
	}
	if _, err := gameStore.Join(ctx, bob, created.ID, code, JoinOptions{ArmsPreferences: ArmsPreferences{Tinctures: []models.Tincture{"pers", "rose"}}}); err != nil {
		t.Fatal(err)
	}
	if _, err := gameStore.Join(ctx, Actor{ID: "dave"}, created.ID, code, JoinOptions{ArmsPreferences: ArmsPreferences{Charges: []models.Charge{"bend", "bend"}}}); !errors.Is(err, ErrInvalidArmsPreferences) {
		t.Fatalf("invalid join preferences = %v", err)
	}
	seen, err := gameStore.Get(ctx, bob, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(seen.Lobby.Arms.Charges) != 0 || seen.Lobby.Arms.Meuble != "" || len(seen.Lobby.Arms.Tinctures) != 2 {
		t.Fatalf("bob sees %+v", seen.Lobby.Arms)
	}
	last, err := gameStore.Join(ctx, Actor{ID: "carol"}, created.ID, code, JoinOptions{ArmsPreferences: ArmsPreferences{Tinctures: []models.Tincture{"sanguine"}}})
	if err != nil || !last.Started {
		t.Fatalf("last join = %v, %v", last.Started, err)
	}
	byActor := map[string]models.Arms{}
	for _, slot := range last.Snapshot.Players {
		for _, player := range last.Snapshot.State.Players {
			if player.ID == slot.ID {
				byActor[slot.ActorID] = *player.Arms
				if player.Color != engine.TinctureColor(player.Arms.Field) {
					t.Errorf("%s color %s does not match its field", player.ID, player.Color)
				}
			}
		}
	}
	if byActor["alice"].Charge != "" || byActor["alice"].Meuble != "wolf" || byActor["carol"].Field != "sanguine" {
		t.Fatalf("arms = %+v", byActor)
	}
	if byActor["bob"].Field == byActor["alice"].Field || (byActor["alice"].Field != "pers" && byActor["bob"].Field != "pers") {
		t.Fatalf("pers conflict not settled between alice and bob: %+v", byActor)
	}
	if _, err := gameStore.SetArmsPreferences(ctx, alice, created.ID, ArmsPreferences{}); !errors.Is(err, ErrGameStarted) {
		t.Fatalf("after start = %v", err)
	}
}

func TestResolveArmsChargeColorAndMeubleColorAreSharedAndFallBackOnTheField(t *testing.T) {
	houses := housesOf(6)
	prefs := map[models.PlayerID]ArmsPreferences{}
	for _, house := range houses {
		prefs[house] = ArmsPreferences{Charges: []models.Charge{"bend"}, ChargeColor: "pers", Meuble: "lion", MeubleColor: "pers"}
	}
	for _, house := range houses {
		wish := prefs[house]
		wish.Tinctures = []models.Tincture{"pers"}
		prefs[house] = wish
	}
	for id := 0; id < 30; id++ {
		game := GameID(fmt.Sprintf("color-%d", id))
		arms := mustResolveArms(t, game, houses, prefs)
		for _, house := range houses {
			houseArms := arms[house]
			if houseArms.ChargeColor == models.ChargeColor(houseArms.Field) || houseArms.Metal == "" {
				t.Fatalf("%s: charge color %q equals its field %q", house, houseArms.ChargeColor, houseArms.Field)
			}
			if houseArms.Meuble != "lion" {
				t.Fatalf("%s: shared meuble not given: %+v", house, houseArms)
			}
			// Every house wants pers for its charge and meuble; the one that ends
			// with pers as its field cannot use it and falls back.
			wantColor := models.ChargeColor("pers")
			if houseArms.Field == "pers" {
				wantColor = ""
			}
			if houseArms.MeubleColor != wantColor || (houseArms.Charge != "" && houseArms.ChargeColor != wantColor) {
				t.Fatalf("%s: %+v, want colors %q", house, houseArms, wantColor)
			}
		}
		if again := mustResolveArms(t, game, slices.Clone(houses), prefs); !mapsEqual(arms, again) {
			t.Fatal("not deterministic")
		}
	}
}

// A house whose list cannot reach a free value is absent from the match: the
// resolution reports it instead of handing an empty tincture to the engine.
func TestStableMatchLeavesAHouseOutWhenValuesRunOut(t *testing.T) {
	lists := map[models.PlayerID][]armsPreference[models.Tincture]{
		"P1": {{value: models.TinctureGules}},
		"P2": {{value: models.TinctureGules}},
	}
	matched := stableMatch(GameID("g"), "tincture", []models.PlayerID{"P1", "P2"}, lists)
	if len(matched) != 1 {
		t.Fatalf("matched %v, want exactly one house served", matched)
	}
}
