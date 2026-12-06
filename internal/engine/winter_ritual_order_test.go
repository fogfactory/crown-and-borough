package engine

import (
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// ritualTestState has two regions (ROS, BOI), a Witch SOR owned by P1 and
// standing in BOI, and a draw pile that schedules the three calamities of next
// year set aside, and bonus cards in the draw pile.
func ritualTestState(t *testing.T) *models.GameState {
	t.Helper()
	state := winterDeckState()
	state.Regions = append(state.Regions, models.Region{ID: "BOI", Seed: "BOI", Territories: []models.TerritoryID{"BOI"}})
	addNoble(state, "N1", "SOR", "P1", "BOI")
	state.Nobles[0].Sex = models.SexFemale
	state.Nobles[0].Dignities = []models.Dignity{models.DignityWitch}
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindPlague},
		{ID: "B1", Kind: models.CardKindFairWeather},
		{ID: "C2", Kind: models.CardKindBadWeather},
		{ID: "B2", Kind: models.CardKindFairWeather},
		{ID: "C3", Kind: models.CardKindFamine},
		{ID: "B3", Kind: models.CardKindFairWeather},
		{ID: "B4", Kind: models.CardKindFairWeather},
	}
	state.SpecialDeck.SetAside = []models.SpecialCardID{"C1", "C2", "C3"}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"B1", "B2", "B3", "B4"}
	return state
}

func ritual(id models.OrderID, dignity models.Dignity, code models.NobleCode, calamity models.CardKind) models.WinterOrder {
	return models.WinterOrder{ID: id, Type: models.WinterOrderTypeRitual, Dignity: dignity, NobleCode: code, Calamity: calamity}
}

func witchRitual(id models.OrderID, calamity models.CardKind) models.WinterOrder {
	return ritual(id, models.DignityWitch, "SOR", calamity)
}

// addLady adds a lady carrying one dignity.
func addLady(state *models.GameState, id models.NobleID, code string, owner models.PlayerID, location models.TerritoryID, dignity models.Dignity) {
	addNoble(state, id, code, owner, location)
	noble := &state.Nobles[len(state.Nobles)-1]
	noble.Sex = models.SexFemale
	noble.Dignities = []models.Dignity{dignity}
}

func resolveRitual(t *testing.T, state *models.GameState, sheet ...models.WinterOrder) Resolution {
	t.Helper()
	return resolveRitualSheets(t, state, map[models.PlayerID][]models.WinterOrder{"P1": sheet})
}

func resolveRitualSheets(t *testing.T, state *models.GameState, sheets map[models.PlayerID][]models.WinterOrder) Resolution {
	t.Helper()
	resolution, err := ResolveWinterWithDeckOrders(state, winterDeckBalance(), sheets, nil)
	if err != nil {
		t.Fatalf("ResolveWinterWithDeckOrders = %v", err)
	}
	return resolution
}

// ritualOutcomes lists the reasons of the outcome events of a player, in order.
func ritualOutcomes(t *testing.T, resolution Resolution, owner models.PlayerID) []string {
	t.Helper()
	var reasons []string
	for _, event := range eventsOfType(resolution.Events, EventTypeRitual) {
		if event.OwnerID == owner && (event.WinterOrder == nil || event.WinterOrder.Type != models.WinterOrderTypeRitual) {
			t.Errorf("ritual event %+v carries no ritual order for the report subtitle", event)
		}
		if event.OwnerID == owner && event.Reason != "declared" {
			reasons = append(reasons, event.Reason)
		}
	}
	return reasons
}

// calamityOfKind returns the calamity of the kind scheduled for next year.
func calamityOfKind(t *testing.T, resolution Resolution, kind models.CardKind) models.Calamity {
	t.Helper()
	for _, calamity := range resolution.State.Auguries[2].Calamities {
		if calamity.Kind == kind {
			return calamity
		}
	}
	t.Fatalf("no %s among %+v", kind, resolution.State.Auguries[2].Calamities)
	return models.Calamity{}
}

func TestRitualCallsACalamityOntoTheWitchRegion(t *testing.T) {
	resolution := resolveRitual(t, ritualTestState(t), witchRitual("O1", models.CardKindBadWeather))
	var bent []models.Calamity
	for _, calamity := range resolution.State.Auguries[2].Calamities {
		if calamity.Ritual {
			bent = append(bent, calamity)
		}
	}
	if len(bent) != 1 || bent[0].Kind != models.CardKindBadWeather || bent[0].RegionSeed != "BOI" {
		t.Fatalf("bent calamities = %+v, want the bad weather on BOI", bent)
	}
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 1 || outcomes[0] != "succeeded" {
		t.Errorf("outcomes = %v, want a success for P1", outcomes)
	}
	declared := eventsOfType(resolution.Events, EventTypeRitual)
	if len(declared) != 2 || declared[0].OrderID != "O1" || declared[1].OrderID != "O1" {
		t.Errorf("ritual events = %+v, want the declaration and the outcome, both carrying their order id", declared)
	}
	if len(declared) == 2 && declared[1].TerritoryID != "BOI" {
		t.Errorf("outcome territory = %q, want the Witch's region BOI for the report", declared[1].TerritoryID)
	}
}

func TestRitualFailsWhenTheCalledCalamityIsNotDrawn(t *testing.T) {
	state := ritualTestState(t)
	state.SpecialDeck.Cards[0].Kind = models.CardKindBadWeather // no plague left in the pile
	resolution := resolveRitual(t, state, witchRitual("O1", models.CardKindPlague))
	for _, calamity := range resolution.State.Auguries[2].Calamities {
		if calamity.Ritual {
			t.Errorf("calamity %+v bent although the called kind was not drawn", calamity)
		}
	}
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 1 || outcomes[0] != "failed" {
		t.Errorf("outcomes = %v, want a failure", outcomes)
	}
}

func TestWitchInTheDungeonStillActsFromHerRegion(t *testing.T) {
	state := ritualTestState(t)
	setNobleStatus(state, "N1", models.NobleStatusDungeon)
	resolution := resolveRitual(t, state, witchRitual("O1", models.CardKindFamine))
	if calamity := calamityOfKind(t, resolution, models.CardKindFamine); !calamity.Ritual || calamity.RegionSeed != "BOI" {
		t.Errorf("famine = %+v, want it diverted onto BOI by the imprisoned Witch", calamity)
	}
}

// plagueRegion is the region the random draw gives the plague of the test
// state when no ritual bends it.
func plagueRegion(t *testing.T) models.TerritoryID {
	t.Helper()
	return calamityOfKind(t, resolveRitual(t, ritualTestState(t)), models.CardKindPlague).RegionSeed
}

func TestEnchantressKeepsTheCalamityOutOfHerRegion(t *testing.T) {
	drawn := plagueRegion(t)
	other := models.TerritoryID("BOI")
	if drawn == "BOI" {
		other = "ROS"
	}
	state := ritualTestState(t)
	state.Nobles[0].LocationID = drawn
	state.Nobles[0].Dignities = []models.Dignity{models.DignityEnchantress}
	resolution := resolveRitual(t, state, ritual("O1", models.DignityEnchantress, "SOR", models.CardKindPlague))
	calamity := calamityOfKind(t, resolution, models.CardKindPlague)
	if calamity.RegionSeed != other || calamity.Ritual {
		t.Errorf("plague = %+v, want it redrawn onto %s without being announced as bent", calamity, other)
	}
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 1 || outcomes[0] != "succeeded" {
		t.Errorf("outcomes = %v, want a success", outcomes)
	}
	// An Enchantress standing elsewhere changes nothing but still succeeds.
	state = ritualTestState(t)
	state.Nobles[0].Dignities = []models.Dignity{models.DignityEnchantress}
	state.Nobles[0].LocationID = other
	resolution = resolveRitual(t, state, ritual("O1", models.DignityEnchantress, "SOR", models.CardKindPlague))
	if calamity := calamityOfKind(t, resolution, models.CardKindPlague); calamity.RegionSeed != drawn {
		t.Errorf("plague region = %s, want the drawn %s", calamity.RegionSeed, drawn)
	}
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 1 || outcomes[0] != "succeeded" {
		t.Errorf("outcomes = %v, want a success", outcomes)
	}
}

func TestEnchantressFailsWhenTheKindIsNotDrawn(t *testing.T) {
	state := ritualTestState(t)
	state.Nobles[0].Dignities = []models.Dignity{models.DignityEnchantress}
	state.SpecialDeck.Cards[0].Kind = models.CardKindBadWeather // no plague left in the pile
	resolution := resolveRitual(t, state, ritual("O1", models.DignityEnchantress, "SOR", models.CardKindPlague))
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 1 || outcomes[0] != "failed" {
		t.Errorf("outcomes = %v, want a failure", outcomes)
	}
}

func TestWitchWinsOverEnchantressInTheSameRegionAndKind(t *testing.T) {
	state := ritualTestState(t)
	addLady(state, "N2", "ENC", "P2", "BOI", models.DignityEnchantress)
	resolution := resolveRitualSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {witchRitual("O1", models.CardKindPlague)},
		"P2": {ritual("O1", models.DignityEnchantress, "ENC", models.CardKindPlague)},
	})
	if calamity := calamityOfKind(t, resolution, models.CardKindPlague); !calamity.Ritual || calamity.RegionSeed != "BOI" {
		t.Errorf("plague = %+v, want the Witch to win onto BOI", calamity)
	}
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 2 || outcomes[0] != "succeeded" || outcomes[1] != "benevolent_forces" {
		t.Errorf("Witch events = %v, want a success then benevolent_forces", outcomes)
	}
	if outcomes := ritualOutcomes(t, resolution, "P2"); len(outcomes) != 2 || outcomes[0] != "failed" || outcomes[1] != "malevolent_forces" {
		t.Errorf("Enchantress events = %v, want a failure then malevolent_forces", outcomes)
	}
}

func TestEnchantressElsewhereDoesNotClashWithTheWitch(t *testing.T) {
	state := ritualTestState(t)
	addLady(state, "N2", "ENC", "P2", "ROS", models.DignityEnchantress)
	resolution := resolveRitualSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {witchRitual("O1", models.CardKindPlague)},
		"P2": {ritual("O1", models.DignityEnchantress, "ENC", models.CardKindPlague)},
	})
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 1 || outcomes[0] != "succeeded" {
		t.Errorf("Witch events = %v", outcomes)
	}
	if outcomes := ritualOutcomes(t, resolution, "P2"); len(outcomes) != 1 || outcomes[0] != "succeeded" {
		t.Errorf("Enchantress events = %v", outcomes)
	}
}

func TestRitualRejections(t *testing.T) {
	notWitch := ritualTestState(t)
	notWitch.Nobles[0].Dignities = []models.Dignity{models.DignityAstrologer}
	enchantressDungeon := ritualTestState(t)
	enchantressDungeon.Nobles[0].Dignities = []models.Dignity{models.DignityAstrologer}
	setNobleStatus(enchantressDungeon, "N1", models.NobleStatusDungeon)
	for name, test := range map[string]struct {
		state  *models.GameState
		sheet  []models.WinterOrder
		reason string
	}{
		"no witch":        {notWitch, []models.WinterOrder{witchRitual("O1", models.CardKindFamine)}, "noble_not_witch"},
		"no enchantress":  {ritualTestState(t), []models.WinterOrder{ritual("O1", models.DignityEnchantress, "SOR", models.CardKindFamine)}, "noble_not_enchantress"},
		"no astrologer":   {ritualTestState(t), []models.WinterOrder{ritual("O1", models.DignityAstrologer, "SOR", models.CardKindPlague)}, "noble_not_astrologer"},
		"astrologer jail": {enchantressDungeon, []models.WinterOrder{ritual("O1", models.DignityAstrologer, "SOR", models.CardKindPlague)}, "noble_not_astrologer"},
		"bonus card":      {ritualTestState(t), []models.WinterOrder{witchRitual("O1", models.CardKindFairWeather)}, "ritual_invalid_target"},
		"unknown noble":   {ritualTestState(t), []models.WinterOrder{ritual("O1", models.DignityWitch, "ZZZ", models.CardKindFamine)}, "unknown_noble"},
		"astrologer kind": {astrologerState(t), []models.WinterOrder{ritual("O1", models.DignityAstrologer, "SOR", models.CardKindFairWeather)}, "ritual_invalid_target"},
	} {
		t.Run(name, func(t *testing.T) {
			resolution := resolveRitual(t, test.state, test.sheet...)
			reasons := electionRejections(resolution.Events)
			last := test.sheet[len(test.sheet)-1].ID
			if reasons[last] != test.reason {
				t.Errorf("rejections = %v, want %s for %s", reasons, test.reason, last)
			}
		})
	}
}

func astrologerState(t *testing.T) *models.GameState {
	t.Helper()
	state := ritualTestState(t)
	state.Nobles[0].Dignities = []models.Dignity{models.DignityAstrologer}
	return state
}

func TestOwnerOnlyCommandsRituals(t *testing.T) {
	resolution := resolveRitualSheets(t, ritualTestState(t), map[models.PlayerID][]models.WinterOrder{"P2": {witchRitual("O1", models.CardKindFamine)}})
	if reasons := electionRejections(resolution.Events); reasons["O1"] != "noble_not_witch" {
		t.Errorf("rejections = %v, want the foreign order refused", reasons)
	}
}

func TestAstrologerRitualStrikesTheKindAndTheNextCalamityTakesItsPlace(t *testing.T) {
	state := astrologerState(t)
	resolution := resolveRitual(t, state, ritual("O1", models.DignityAstrologer, "SOR", models.CardKindBadWeather))
	if discard := resolution.State.SpecialDeck.Discard; len(discard) == 0 || discard[0] != "C2" {
		t.Errorf("discard = %v, want the bad weather C2 struck first", discard)
	}
	for _, calamity := range resolution.State.Auguries[2].Calamities {
		if calamity.CardID == "C2" {
			t.Errorf("struck calamity %+v still scheduled", calamity)
		}
	}
	if outcomes := ritualOutcomes(t, resolution, "P1"); len(outcomes) != 1 || outcomes[0] != "succeeded" {
		t.Errorf("outcomes = %v, want a success", outcomes)
	}
}

func TestAstrologerRitualNeedsTheKindInHerForecast(t *testing.T) {
	state := astrologerState(t)
	state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "C4", Kind: models.CardKindFamine}, models.SpecialCard{ID: "C5", Kind: models.CardKindFamine},
		models.SpecialCard{ID: "C6", Kind: models.CardKindFamine}, models.SpecialCard{ID: "C7", Kind: models.CardKindFamine}, models.SpecialCard{ID: "C8", Kind: models.CardKindBadWeather})
	state.SpecialDeck.SetAside = []models.SpecialCardID{"C1", "C3"}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"C4", "C5", "C6", "C7", "C8", "C2", "B1", "B2", "B3", "B4"}
	// The forecast is C1, C3 (set aside), then C4, C5 (draw pile): the bad
	// weathers lie beyond it.
	resolution := resolveRitual(t, state, ritual("O1", models.DignityAstrologer, "SOR", models.CardKindBadWeather))
	if reasons := electionRejections(resolution.Events); reasons["O1"] != "calamity_not_forecast" {
		t.Errorf("rejections = %v, want calamity_not_forecast", reasons)
	}
}

func TestParseRitualOrders(t *testing.T) {
	state := ritualTestState(t)
	addNoble(state, "N2", "MAB", "P1", "BOI")
	addNoble(state, "N3", "ENC", "P1", "BOI")
	parsed, parseErrors := orders.ParseWinterOrders("d s sor mt\nd e mab pe\nd a enc fa", state)
	if len(parseErrors) != 0 || len(parsed) != 3 {
		t.Fatalf("parsed = %+v, errors = %+v", parsed, parseErrors)
	}
	want := []models.WinterOrder{
		{ID: "O1", Type: models.WinterOrderTypeRitual, Dignity: models.DignityWitch, NobleCode: "SOR", Calamity: models.CardKindBadWeather},
		{ID: "O2", Type: models.WinterOrderTypeRitual, Dignity: models.DignityEnchantress, NobleCode: "MAB", Calamity: models.CardKindPlague},
		{ID: "O3", Type: models.WinterOrderTypeRitual, Dignity: models.DignityAstrologer, NobleCode: "ENC", Calamity: models.CardKindFamine},
	}
	if !reflect.DeepEqual(parsed, want) {
		t.Errorf("parsed = %+v, want %+v", parsed, want)
	}
	for _, line := range []string{"D S SOR", "D S SOR BT", "D S SOR 4", "D E SOR MT 2", "D X SOR MT", "D S ZZZ MT", "S R SOR MT", "S R SOR 3", "V C SOR 1"} {
		if _, errs := orders.ParseWinterOrders(line, state); len(errs) == 0 {
			t.Errorf("ParseWinterOrders(%q) accepted a malformed ritual", line)
		}
	}
}

func TestParseRejectsTwoRitualsOnTheSameNoble(t *testing.T) {
	state := ritualTestState(t)
	addNoble(state, "N2", "MAB", "P1", "BOI")
	text := "D A SOR PE\nD S MAB PE\nD S SOR PE\n"
	check := func(name string, parseErrors []orders.ParseError) {
		t.Helper()
		if len(parseErrors) != 1 || parseErrors[0].Line != 3 || parseErrors[0].Code != orders.ParseCodeRitualDuplicateNoble {
			t.Errorf("%s: errors = %+v, want ritual_duplicate_noble on line 3", name, parseErrors)
		}
	}
	parsed, parseErrors := orders.ParseWinterOrders(text, state)
	check("ParseWinterOrders", parseErrors)
	if parsed != nil {
		t.Errorf("ParseWinterOrders kept %+v of a rejected sheet", parsed)
	}
	winter, deck, parseErrors := orders.ParseWinterOrdersWithDeckOrders(text, state)
	check("ParseWinterOrdersWithDeckOrders", parseErrors)
	if winter != nil || deck != nil {
		t.Errorf("ParseWinterOrdersWithDeckOrders kept orders of a rejected sheet")
	}
	var lineErrors []orders.ParseError
	for _, line := range orders.ParseWinterSheetLines(text, state) {
		if line.Error != nil {
			lineErrors = append(lineErrors, *line.Error)
		}
	}
	check("ParseWinterSheetLines", lineErrors)
}

func TestWinterAidsListTheRituals(t *testing.T) {
	state := ritualTestState(t)
	state.Nobles[0].Dignities = []models.Dignity{models.DignityAstrologer, models.DignityWitch}
	aids := ForecastWinterAids(state, winterDeckBalance(), "P1")
	if len(aids.Rituals) != 2 || aids.Rituals[0].Dignity != models.DignityAstrologer || aids.Rituals[1].Dignity != models.DignityWitch || aids.Rituals[1].Noble != "SOR" || aids.Rituals[1].Region != "BOI" {
		t.Errorf("rituals = %+v, want the astrologer and witch rituals in BOI", aids.Rituals)
	}
	if other := ForecastWinterAids(state, winterDeckBalance(), "P2"); len(other.Rituals) != 0 {
		t.Errorf("another player sees rituals: %+v", other.Rituals)
	}
}

// A set-aside calamity struck by the Astrologue is replaced by the next
// calamity of the draw pile, which is then scheduled like the others.
func TestAstrologerStrikeOfASetAsideCalamityPullsTheNextOneFromThePile(t *testing.T) {
	state := astrologerState(t)
	state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "C4", Kind: models.CardKindBadWeather})
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"B1", "C4", "B2", "B3", "B4"}
	resolution := resolveRitual(t, state, ritual("O1", models.DignityAstrologer, "SOR", models.CardKindBadWeather))
	deck := resolution.State.SpecialDeck
	if len(deck.Discard) != 1 || deck.Discard[0] != "C2" {
		t.Errorf("discard = %v, want the struck C2", deck.Discard)
	}
	scheduled := map[models.SpecialCardID]bool{}
	for _, calamity := range resolution.State.Auguries[2].Calamities {
		scheduled[calamity.CardID] = true
	}
	if scheduled["C2"] || !scheduled["C4"] || len(scheduled) != 3 {
		t.Errorf("scheduled = %v, want C1, C3 and the replacement C4", scheduled)
	}
	for _, id := range deck.DrawPile {
		if id == "C4" {
			t.Error("the replacement calamity is still in the draw pile")
		}
	}
}

// A calamity struck among those of the draw pile is simply discarded.
func TestAstrologerStrikeOfAPileCalamityDiscardsIt(t *testing.T) {
	state := astrologerState(t)
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindPlague}, {ID: "C3", Kind: models.CardKindFamine},
		{ID: "C4", Kind: models.CardKindFamine}, {ID: "C5", Kind: models.CardKindBadWeather},
		{ID: "B1", Kind: models.CardKindFairWeather}, {ID: "B2", Kind: models.CardKindFairWeather},
	}
	state.SpecialDeck.SetAside = []models.SpecialCardID{"C1", "C3"}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"B1", "C5", "C4", "B2"}
	resolution := resolveRitual(t, state, ritual("O1", models.DignityAstrologer, "SOR", models.CardKindBadWeather))
	deck := resolution.State.SpecialDeck
	if len(deck.Discard) != 1 || deck.Discard[0] != "C5" || len(resolution.State.Auguries[2].Calamities) != 2 {
		t.Errorf("discard = %v, augury = %+v, want C5 discarded and only C1, C3 scheduled", deck.Discard, resolution.State.Auguries[2])
	}
}
