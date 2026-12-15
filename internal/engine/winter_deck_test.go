package engine

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func winterDeckBalance() assetgen.Balance {
	balance := testBalance()
	balance.SpecialOrders.HandLimit = 4
	balance.SpecialOrders.DrawOrdersLimit = 2
	// 2 players, 3 regions: one slot per season.
	balance.SpecialOrders.CalamitySlotRegionRatio = 3
	return balance
}

func winterDeckState() *models.GameState {
	state := models.NewGameState()
	state.Turn = 4
	state.Season = models.SeasonWinter
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	state.Regions = []models.Region{{ID: "ROS", Seed: "ROS", Territories: []models.TerritoryID{"ROS"}}}
	state.Territories = []models.Territory{
		{ID: "ROS", Name: "ROS", Terrain: models.TerrainPlain},
		{ID: "BOI", Name: "BOI", Terrain: models.TerrainPlain},
	}
	// Both players stay in the game through the army that holds their
	// territory.
	state.Armies = []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "ROS", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BOI", Size: 1},
	}
	state.NextArmyID = 3
	state.TerritoryStates = map[models.TerritoryID]models.TerritoryState{
		"ROS": {Army: armyPointer("A1")},
		"BOI": {Army: armyPointer("A2")},
	}
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{
			{ID: "C1", Kind: models.CardKindPlague},
			{ID: "C2", Kind: models.CardKindFairWeather},
		},
		DrawPile: []models.SpecialCardID{"C1", "C2"},
		Discard:  []models.SpecialCardID{},
		Hands:    map[models.PlayerID][]models.SpecialCardID{"P1": {}},
	}
	return state
}

func TestCurrentHandRumorsRequireMultiplePlayersAndAggregateHands(t *testing.T) {
	state := winterDeckState()
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindFairWeather},
		{ID: "C2", Kind: models.CardKindAbundantHarvest},
	}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{}
	state.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{
		"P1": {"C1"},
		"P2": {"C2"},
	}
	events := currentHandRumorEvents(state, 4)
	if len(events) != 2 || events[0].OwnerID != "" || events[1].OwnerID != "" {
		t.Fatalf("current hand rumors = %#v, want two public events without owners", events)
	}
	state.SpecialDeck.Hands["P2"] = nil
	if events := currentHandRumorEvents(state, 4); len(events) != 0 {
		t.Fatalf("single-player hand rumors = %#v, want none", events)
	}
}

func TestWinterRumorsAggregateKindsAndScaleWithPlayers(t *testing.T) {
	tests := []struct {
		name        string
		count       int
		playerCount int
		wantLevel   int
	}{
		{name: "one card", count: 1, playerCount: 2, wantLevel: 1},
		{name: "two cards", count: 2, playerCount: 2, wantLevel: 2},
		{name: "three cards", count: 3, playerCount: 2, wantLevel: 3},
		{name: "two of four players", count: 2, playerCount: 4, wantLevel: 1},
		{name: "three of four players", count: 3, playerCount: 4, wantLevel: 2},
		{name: "six of four players", count: 6, playerCount: 4, wantLevel: 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			events := rumorEvents(
				map[models.CardKind]int{models.CardKindFairWeather: test.count},
				test.playerCount,
				2,
			)
			if len(events) != 1 {
				t.Fatalf("rumor events = %#v, want one event", events)
			}
			if events[0].RumorLevel != test.wantLevel {
				t.Fatalf("rumor level = %d, want %d", events[0].RumorLevel, test.wantLevel)
			}
			wantKey := rumorKey(models.CardKindFairWeather, test.wantLevel)
			if events[0].RumorKey != wantKey {
				t.Fatalf("rumor key = %q, want %q", events[0].RumorKey, wantKey)
			}
		})
	}

	events := rumorEvents(map[models.CardKind]int{
		models.CardKindFairWeather:     2,
		models.CardKindAbundantHarvest: 1,
	}, 2, 2)
	if len(events) != 2 || events[0].CardKind == events[1].CardKind {
		t.Fatalf("rumors by kind = %#v, want one event per kind", events)
	}
}

func TestBuildWinterReportRumors(t *testing.T) {
	before := winterDeckState()
	after := cloneGameState(before)
	report := BuildTurnReport(before, after, []Event{{Type: EventTypeRumor, Phase: winterPhase, CardKind: models.CardKindFairWeather, RumorKey: rumorKey(models.CardKindFairWeather, 1), RumorLevel: 1}}, nil)
	if report.Winter == nil || len(report.Winter.Rumors) != 1 || report.Winter.Rumors[0].Key != "rumor.fair_weather.level1" || report.Winter.Rumors[0].Level != 1 {
		t.Fatalf("winter rumors = %#v, want one public rumor", report.Winter)
	}
}

func TestBuildTurnReportIncludesCurrentHandRumorsOnAnySeason(t *testing.T) {
	before := winterDeckState()
	before.Turn = 1
	before.Season = models.SeasonSpring
	before.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindFairWeather},
		{ID: "C2", Kind: models.CardKindAbundantHarvest},
	}
	before.SpecialDeck.DrawPile = []models.SpecialCardID{}
	before.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{
		"P1": {"C1"},
		"P2": {"C2"},
	}
	after := cloneGameState(before)
	report := BuildTurnReportWithHandLimit(before, after, nil, nil, 4)
	if report.Header.Season != models.SeasonSpring || len(report.Rumors) != 2 {
		t.Fatalf("spring report rumors = %#v, want two current-hand rumors", report)
	}
}

// actionDeckState is winterDeckState on a spring turn: the hands are refilled
// in the action seasons.
func actionDeckState() *models.GameState {
	state := winterDeckState()
	state.Turn = 1
	state.Season = models.SeasonSpring
	return state
}

func TestNoCardIsDrawnInWinter(t *testing.T) {
	state := winterDeckState()
	before := cloneGameState(state)
	resolution, err := ResolveWinterWithDeckOrders(state, winterDeckBalance(), nil, nil)
	if err != nil {
		t.Fatalf("ResolveWinterWithDeckOrders = %v", err)
	}
	if got := resolution.State.SpecialDeck.Hands["P1"]; len(got) != 0 {
		t.Fatalf("hand = %#v, want nothing drawn in winter", got)
	}
	if !reflect.DeepEqual(resolution.State.SpecialDeck.DrawPile, before.SpecialDeck.DrawPile) {
		t.Fatalf("draw pile = %#v, want it untouched", resolution.State.SpecialDeck.DrawPile)
	}
	if !reflect.DeepEqual(state, before) {
		t.Fatal("the winter mutated the submitted game state")
	}
}

func TestActionTurnSetsAsideACalamityMetWhileDrawing(t *testing.T) {
	state := actionDeckState()
	resolution, err := ResolveWithDeckOrders(state, winterDeckBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders = %v", err)
	}
	deck := resolution.State.SpecialDeck
	if got := deck.Hands["P1"]; len(got) != 1 || got[0] != "C2" {
		t.Fatalf("hand = %#v, want [C2]", got)
	}
	if len(deck.SetAside) != 1 || deck.SetAside[0] != "C1" || len(deck.Discard) != 0 {
		t.Fatalf("set aside = %#v, discard = %#v, want the plague set aside", deck.SetAside, deck.Discard)
	}
	if len(resolution.State.Auguries) != 0 {
		t.Fatalf("auguries = %#v, want no season or region before the winter", resolution.State.Auguries)
	}
}

func TestActionTurnRefillsConfiguredCount(t *testing.T) {
	state := actionDeckState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}}
	state.Armies = state.Armies[:1]
	state.TerritoryStates["BOI"] = models.TerritoryState{}
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindFairWeather},
		{ID: "C2", Kind: models.CardKindAbundantHarvest},
		{ID: "C3", Kind: models.CardKindRevolt},
	}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"C1", "C2", "C3"}
	state.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{"P1": {}}
	resolution, err := ResolveWithDeckOrders(state, winterDeckBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders = %v", err)
	}
	if got := resolution.State.SpecialDeck.Hands["P1"]; len(got) != 2 || got[0] != "C1" || got[1] != "C2" {
		t.Fatalf("hand = %#v, want [C1 C2]", got)
	}
	if got := resolution.State.SpecialDeck.DrawPile; len(got) != 1 || got[0] != "C3" {
		t.Fatalf("draw pile = %#v, want [C3]", got)
	}
}

// Discarding three cards of a full hand draws two cards, the draw limit.
func TestActionTurnDiscardingThreeCardsDrawsTwo(t *testing.T) {
	state := actionDeckState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}}
	state.Armies = state.Armies[:1]
	state.TerritoryStates["BOI"] = models.TerritoryState{}
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindFairWeather}, {ID: "C2", Kind: models.CardKindFairWeather}, {ID: "C3", Kind: models.CardKindFairWeather},
		{ID: "C4", Kind: models.CardKindRevolt}, {ID: "C5", Kind: models.CardKindRevolt}, {ID: "C6", Kind: models.CardKindRevolt},
	}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"C4", "C5", "C6"}
	state.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{"P1": {"C1", "C2", "C3"}}
	balance := winterDeckBalance()
	balance.SpecialOrders.HandLimit = 3
	discard := models.DeckOrder{Type: models.DeckOrderTypeDiscard, Kind: models.CardKindFairWeather}
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{"P1": {discard, discard, discard}})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders = %v", err)
	}
	deck := resolution.State.SpecialDeck
	if got := deck.Hands["P1"]; len(got) != 2 || got[0] != "C4" || got[1] != "C5" {
		t.Fatalf("hand = %#v, want [C4 C5]", got)
	}
	if len(deck.Discard) != 3 || len(deck.DrawPile) != 1 {
		t.Fatalf("discard = %#v, draw pile = %#v, want the 3 discards and one card left", deck.Discard, deck.DrawPile)
	}
}

func TestActionTurnRejectsADiscardOfACardNotInHand(t *testing.T) {
	state := actionDeckState()
	_, err := ResolveWithDeckOrders(state, winterDeckBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {{Type: models.DeckOrderTypeDiscard, Kind: models.CardKindFairWeather}},
	})
	if err == nil {
		t.Fatal("ResolveWithDeckOrders accepted the discard of a card the player does not hold")
	}
}

func TestActionTurnFullHandMakesDrawNoOp(t *testing.T) {
	state := actionDeckState()
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindFairWeather},
		{ID: "C2", Kind: models.CardKindFairWeather},
	}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{}
	state.SpecialDeck.Hands["P1"] = []models.SpecialCardID{"C1"}
	state.SpecialDeck.Hands["P2"] = []models.SpecialCardID{"C2"}
	balance := winterDeckBalance()
	balance.SpecialOrders.HandLimit = 1
	resolution, err := ResolveWithDeckOrders(state, balance, nil)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders = %v", err)
	}
	if got := resolution.State.SpecialDeck.DrawPile; len(got) != 0 {
		t.Fatalf("draw pile = %#v, want empty", got)
	}
}

func TestActionTurnRemixesDiscardBeforeDrawing(t *testing.T) {
	state := actionDeckState()
	state.SpecialDeck.DrawPile = []models.SpecialCardID{}
	state.SpecialDeck.Discard = []models.SpecialCardID{"C1", "C2"}
	resolution, err := ResolveWithDeckOrders(state, winterDeckBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders = %v", err)
	}
	deck := resolution.State.SpecialDeck
	if len(deck.Discard) != 0 || len(deck.Hands["P1"]) != 1 || len(deck.SetAside) != 1 {
		t.Fatalf("deck after remix = %#v, want one card in hand, the plague set aside and an empty discard", deck)
	}
}

// The year holds three calamities per slot (one slot per season here): the
// next one met is discarded.
func TestActionTurnDiscardsACalamityWhenTheYearIsFull(t *testing.T) {
	state := actionDeckState()
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindPlague}, {ID: "C2", Kind: models.CardKindPlague},
		{ID: "C3", Kind: models.CardKindPlague}, {ID: "C4", Kind: models.CardKindPlague},
	}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"C4"}
	state.SpecialDeck.SetAside = []models.SpecialCardID{"C1", "C2", "C3"}
	state.SpecialDeck.Hands["P1"] = []models.SpecialCardID{}
	resolution, err := ResolveWithDeckOrders(state, winterDeckBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders = %v", err)
	}
	deck := resolution.State.SpecialDeck
	if len(deck.SetAside) != 3 || len(deck.Discard) != 1 || deck.Discard[0] != "C4" {
		t.Fatalf("set aside = %#v, discard = %#v, want C4 discarded", deck.SetAside, deck.Discard)
	}
}

// A calamity drawn in spring is set aside, then gets its season and region in
// the winter of the same year and strikes the next year.
func TestCalamityDrawnInSpringStrikesTheNextYear(t *testing.T) {
	state := actionDeckState()
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindPlague}, {ID: "C2", Kind: models.CardKindFairWeather},
	}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"C1", "C2"}
	spring, err := ResolveWithDeckOrders(state, winterDeckBalance(), nil)
	if err != nil {
		t.Fatalf("spring = %v", err)
	}
	winter := cloneGameState(spring.State)
	winter.Turn = 4
	winter.Season = models.SeasonWinter
	resolution, err := ResolveWinterWithDeckOrders(winter, winterDeckBalance(), nil, nil)
	if err != nil {
		t.Fatalf("winter = %v", err)
	}
	if len(resolution.State.SpecialDeck.SetAside) != 0 {
		t.Fatalf("set aside = %#v, want it emptied by the assignment", resolution.State.SpecialDeck.SetAside)
	}
	augury := resolution.State.Auguries[2]
	if len(augury.Calamities) != 1 || augury.Calamities[0].CardID != "C1" || augury.Calamities[0].RegionSeed != "ROS" || augury.Calamities[0].Year != 2 {
		t.Fatalf("augury = %#v, want the plague of C1 scheduled at ROS for year 2", augury)
	}
}

func winterSetAsideState(cards ...models.SpecialCard) *models.GameState {
	state := winterDeckState()
	state.SpecialDeck.Cards = cards
	state.SpecialDeck.DrawPile = []models.SpecialCardID{}
	for _, card := range cards {
		state.SpecialDeck.SetAside = append(state.SpecialDeck.SetAside, card.ID)
	}
	return state
}

func TestResolveWinterSchedulesThreeCalamitiesInDistinctSeasons(t *testing.T) {
	state := winterSetAsideState(
		models.SpecialCard{ID: "C1", Kind: models.CardKindPlague},
		models.SpecialCard{ID: "C2", Kind: models.CardKindBadWeather},
		models.SpecialCard{ID: "C3", Kind: models.CardKindFamine},
	)
	resolution, err := ResolveWinterWithDeckOrders(state, winterDeckBalance(), nil, nil)
	if err != nil {
		t.Fatalf("ResolveWinterWithDeckOrders = %v", err)
	}
	augury := resolution.State.Auguries[2]
	if len(augury.Calamities) != 3 {
		t.Fatalf("calamities = %#v, want three scheduled calamities", augury.Calamities)
	}
	seasons := map[models.Season]bool{}
	for _, calamity := range augury.Calamities {
		seasons[calamity.Season] = true
	}
	if len(seasons) != 3 {
		t.Fatalf("seasons = %v, want one calamity per season", seasons)
	}
}

func TestResolveWinterDrawsTheCalamitySeasonAtRandomAmongFreeSeasons(t *testing.T) {
	seen := map[models.Season]bool{}
	for seed := 0; seed < 40; seed++ {
		state := winterSetAsideState(models.SpecialCard{ID: "C1", Kind: models.CardKindPlague})
		state.Seed = fmt.Sprintf("season-%d", seed)
		resolution, err := ResolveWinterWithDeckOrders(state, winterDeckBalance(), nil, nil)
		if err != nil {
			t.Fatalf("ResolveWinterWithDeckOrders = %v", err)
		}
		for _, calamity := range resolution.State.Auguries[2].Calamities {
			seen[calamity.Season] = true
		}
	}
	if len(seen) != 3 {
		t.Errorf("a lone calamity fell in seasons %v, want all three over 40 seeds", seen)
	}
}

func TestResolveWinterDiscardsCalamityWhenSlotsAreFull(t *testing.T) {
	state := winterSetAsideState(models.SpecialCard{ID: "C1", Kind: models.CardKindPlague})
	state.Auguries[2] = models.YearAugury{Year: 2, Capacities: map[models.Season]int{models.SeasonSpring: 0, models.SeasonSummer: 0, models.SeasonAutumn: 0}, Calamities: []models.Calamity{}}
	resolution, err := ResolveWinterWithDeckOrders(state, winterDeckBalance(), nil, nil)
	if err != nil {
		t.Fatalf("ResolveWinterWithDeckOrders = %v", err)
	}
	if got := resolution.State.SpecialDeck.Discard; len(got) != 1 || got[0] != "C1" {
		t.Fatalf("discard = %#v, want [C1]", got)
	}
}

// The calamity slots of a season follow the region count (players + 1): at
// most one region out of calamity_slot_region_ratio, rounded up.
func TestResolveWinterSchedulesCalamitiesInScaledSlots(t *testing.T) {
	balance := winterDeckBalance()
	balance.SpecialOrders.CalamitySlotRegionRatio = 2
	state := winterSetAsideState(
		models.SpecialCard{ID: "C1", Kind: models.CardKindPlague}, models.SpecialCard{ID: "C2", Kind: models.CardKindPlague},
		models.SpecialCard{ID: "C3", Kind: models.CardKindPlague}, models.SpecialCard{ID: "C4", Kind: models.CardKindPlague},
	)
	state.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{"P1": {}, "P2": {}}
	resolution, err := ResolveWinterWithDeckOrders(state, balance, nil, nil)
	if err != nil {
		t.Fatalf("ResolveWinterWithDeckOrders = %v", err)
	}
	augury := resolution.State.Auguries[2]
	for _, season := range []models.Season{models.SeasonSpring, models.SeasonSummer, models.SeasonAutumn} {
		if augury.Capacities[season] != 2 {
			t.Errorf("capacity[%s] = %d, want 2 slots for 2 players", season, augury.Capacities[season])
		}
	}
	if len(augury.Calamities) != 4 {
		t.Fatalf("augury = %#v, want the 4 calamities scheduled (3 would fit one slot per season)", augury)
	}
	if len(resolution.State.SpecialDeck.Discard) != 0 {
		t.Fatalf("discard = %#v, want no calamity thrown away", resolution.State.SpecialDeck.Discard)
	}
}

// The special sheet of an action season carries the discards and the draw of a
// noble card; the winter sheet refuses them.
func TestResolveTurnTakesDiscardsFromTheSpecialSheetOnly(t *testing.T) {
	state := actionDeckState()
	state.SpecialDeck.Cards = []models.SpecialCard{
		{ID: "C1", Kind: models.CardKindFairWeather}, {ID: "C2", Kind: models.CardKindAbundantHarvest},
	}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"C2"}
	state.SpecialDeck.Hands["P1"] = []models.SpecialCardID{"C1"}
	balance := winterDeckBalance()
	balance.SpecialOrders.DrawOrdersLimit = 1
	report, err := ResolveTurn(state, balance, OrdersInput{Special: []DeckSubmission{{Player: "P1", Text: "D C BT"}}})
	if err != nil {
		t.Fatalf("ResolveTurn = %v", err)
	}
	if hand := report.State.SpecialDeck.Hands["P1"]; len(hand) != 1 || hand[0] != "C2" {
		t.Errorf("hand = %v, want the discarded card replaced by C2", hand)
	}
	if _, err := ResolveTurn(state, winterDeckBalance(), OrdersInput{Winter: []WinterSubmission{{Player: "P1", Lines: "D C BT"}}}); err == nil {
		t.Error("ResolveTurn accepted a discard on a winter sheet outside winter")
	}
}

func TestCalamityRumorLevelFollowsTheFillOfTheYear(t *testing.T) {
	for _, tc := range []struct{ setAside, capacity, want int }{
		{0, 6, 0}, {1, 6, 1}, {2, 8, 1}, {3, 6, 2}, {4, 6, 3}, {5, 6, 4}, {6, 6, 5}, {7, 6, 5}, {1, 0, 0},
	} {
		if got := calamityRumorLevel(tc.setAside, tc.capacity); got != tc.want {
			t.Errorf("calamityRumorLevel(%d, %d) = %d, want %d", tc.setAside, tc.capacity, got, tc.want)
		}
	}
}

// An action turn report carries one public sentence on the calamities set
// aside; the winter report carries none, the year being assigned by then.
func TestTurnReportTellsHowFullTheNextYearIs(t *testing.T) {
	balance := winterDeckBalance()
	before := actionDeckState()
	after := cloneGameState(before)
	after.SpecialDeck.SetAside = []models.SpecialCardID{"C1"}
	has := func(report TurnReport) *RumorReport {
		for index, rumor := range report.Rumors {
			if rumor.Key == "rumor.always.calamity.level2" {
				return &report.Rumors[index]
			}
		}
		return nil
	}
	if has(BuildTurnReportWithBalance(before, after, nil, nil, balance.SpecialOrders.HandLimit, balance)) == nil {
		t.Error("the spring report lacks the calamity rumor")
	}
	winter := winterDeckState()
	winterAfter := cloneGameState(winter)
	winterAfter.SpecialDeck.SetAside = []models.SpecialCardID{"C1"}
	if has(BuildTurnReportWithBalance(winter, winterAfter, nil, nil, balance.SpecialOrders.HandLimit, balance)) != nil {
		t.Error("the winter report carries a calamity rumor")
	}
}

func TestHandRumorsIncludeNobleAndDignityCards(t *testing.T) {
	state := winterDeckState()
	state.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{}
	state.NobleDeck = &models.NobleDeck{
		Cards: []models.NobleCard{
			{ID: "K1", Kind: models.NobleCardKindNoble, Code: "ELE"},
			{ID: "K2", Kind: models.NobleCardKindDignity, Code: "SPY", Dignity: models.DignitySpy},
			{ID: "K3", Kind: models.NobleCardKindDignity, Code: "BAS", Dignity: models.DignityBastard},
		},
		Hands: map[models.PlayerID][]models.NobleCardID{"P1": {"K1", "K2"}, "P2": {"K3"}},
	}
	keys := map[string]bool{}
	for _, event := range currentHandRumorEvents(state, 4) {
		keys[event.RumorKey] = true
	}
	for _, want := range []string{"rumor.noble_card.level1", "rumor.dignity_spy", "rumor.dignity_bastard.level1"} {
		if !keys[want] {
			t.Fatalf("rumor keys = %v, missing %s", keys, want)
		}
	}
}
