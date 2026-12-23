package engine

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func previewTestGame(t *testing.T, seed string) *models.GameState {
	t.Helper()
	game, err := CreateGame(seed, []PlayerInit{{Name: "One"}, {Name: "Two"}}, testBalance(), loadGameTestAssets(t))
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	return game
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(data)
}

func TestPreviewOrdersKeepsValidChainLinesNextToErrors(t *testing.T) {
	game := previewTestGame(t, "preview-chain")
	before := mustJSON(t, game)
	noble := gameNobleForPlayer(t, game, "P1")
	army := gameArmyForPlayer(t, game, "P1")
	text := noble.Code + "\n" + string(army.TerritoryID) + " M " + string(army.TerritoryID) + "+" + "\nNOT AN ORDER"

	preview, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Chains: []ChainSubmission{{Player: "P1", Noble: models.NobleCode(noble.Code), Text: text}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	if len(preview.Chains) != 1 || len(preview.Chains[0].Orders) != 1 || preview.Chains[0].Orders[0].Type != models.OrderTypeManeuver {
		t.Fatalf("chains = %#v, want the maneuver line", preview.Chains)
	}
	if len(preview.Errors) != 1 || preview.Errors[0].Line != 3 {
		t.Fatalf("errors = %#v, want one error on line 3", preview.Errors)
	}
	if preview.Errors[0].Source != InputSourceChain {
		t.Errorf("chain parse error source = %q, want %q", preview.Errors[0].Source, InputSourceChain)
	}
	if preview.WinterCost != nil || len(preview.Winter) != 0 {
		t.Fatalf("action preview has winter data: %#v", preview)
	}
	if after := mustJSON(t, game); after != before {
		t.Fatal("PreviewOrders mutated the game state")
	}
}

func TestPreviewOrdersReportsChainsTheEngineWouldNotReceive(t *testing.T) {
	game := previewTestGame(t, "preview-reception")
	noble := gameNobleForPlayer(t, game, "P1")
	enemy := gameArmyForPlayer(t, game, "P2")
	text := noble.Code + "\n" + string(enemy.TerritoryID) + " M " + string(enemy.TerritoryID) + "+"

	preview, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Chains: []ChainSubmission{{Player: "P1", Noble: models.NobleCode(noble.Code), Text: text}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	if len(preview.Errors) != 1 || preview.Errors[0].Code != "not_received" || preview.Errors[0].MessageKey == "" {
		t.Fatalf("errors = %#v, want one not_received error with a message key", preview.Errors)
	}
	if preview.Errors[0].Source != InputSourceChain {
		t.Errorf("not_received source = %q, want %q", preview.Errors[0].Source, InputSourceChain)
	}
}

func TestPreviewOrdersSimulatesEachWinterLine(t *testing.T) {
	game := previewTestGame(t, "preview-winter")
	game.Turn = 4
	game.Season = models.SeasonForTurn(game.Turn)
	if game.Season != models.SeasonWinter {
		t.Fatalf("turn 4 season = %s, want winter", game.Season)
	}
	before := mustJSON(t, game)
	capital := gameArmyForPlayer(t, game, "P1").TerritoryID
	sheet := "R T " + string(capital) + "\nNOT A LINE\n\nC C " + string(capital)

	preview, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Winter: []WinterSubmission{{Player: "P1", Lines: sheet}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	if len(preview.Winter) != 3 {
		t.Fatalf("winter lines = %#v, want three non-empty lines", preview.Winter)
	}
	troop, malformed, castle := preview.Winter[0], preview.Winter[1], preview.Winter[2]
	if troop.Line != 1 || troop.Order == nil || !troop.Applied || troop.Cost != testBalance().Costs.Troop || troop.Territory != capital {
		t.Errorf("troop line = %#v, want an applied recruit paid %d on %s", troop, testBalance().Costs.Troop, capital)
	}
	if malformed.Line != 2 || malformed.ParseError == nil || malformed.Order != nil {
		t.Errorf("malformed line = %#v, want a parse error on line 2", malformed)
	}
	if castle.Line != 4 || castle.Order == nil || castle.Applied || castle.Reason != "structure_present" {
		t.Errorf("castle line = %#v, want a structure_present rejection on line 4", castle)
	}
	if len(preview.Warnings) != 1 || preview.Warnings[0].Code != "structure_present" || preview.Warnings[0].Line != 4 ||
		preview.Warnings[0].Source != InputSourceWinter || preview.Warnings[0].Level != WarningLevelError {
		t.Errorf("warnings = %#v, want the structure_present rejection of line 4 as an error", preview.Warnings)
	}
	// Conserved is half (rounded up) of what the sheet leaves in the stock.
	left := testBalance().StartingResources - testBalance().Costs.Troop
	want := &WinterCostPreview{Spent: testBalance().Costs.Troop, Available: testBalance().StartingResources, Conserved: (left + 1) / 2,
		Divisor: testBalance().WinterStockDivisor,
		Stocks:  []WinterStockPreview{{Territory: capital, Before: testBalance().StartingResources, AfterSheet: left, BeforeConservation: left, After: (left + 1) / 2}}}
	if wantDebits := []StockDebit{{Territory: capital, Amount: testBalance().Costs.Troop, Grid: capital}}; !reflect.DeepEqual(troop.Debits, wantDebits) {
		t.Errorf("troop debits = %#v, want %#v", troop.Debits, wantDebits)
	}
	if !reflect.DeepEqual(preview.WinterCost, want) {
		t.Errorf("winter cost = %#v, want %#v", preview.WinterCost, want)
	}
	if after := mustJSON(t, game); after != before {
		t.Fatal("PreviewOrders mutated the game state")
	}
}

func TestPreviewOrdersReportsFiefGroupTerritories(t *testing.T) {
	game := foundFiefTestState(t)
	// GameFinished needs a second player still in the game: give P2 the
	// territory outside the fief group so the winter preview can resolve.
	placeArmyAt(game, "A2", "P2", "GGG", 1)
	game.NextArmyID = 3
	validateTestState(t, game)

	preview, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Winter: []WinterSubmission{{Player: "P1", Lines: "T F HUG AAA BBB CCC"}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	if len(preview.Winter) != 1 {
		t.Fatalf("winter lines = %#v, want one line", preview.Winter)
	}
	line := preview.Winter[0]
	if line.Order == nil || !line.Applied || line.Territory != "AAA" {
		t.Fatalf("fief line = %#v, want an applied found_fief order on AAA", line)
	}
	if got, want := line.Territories, []models.TerritoryID{"AAA", "BBB", "CCC"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fief line territories = %#v, want %#v", got, want)
	}
}

// TestPreviewOrdersReportsFiefRejectionOnOffendingTerritory verifies that a
// found_fief line rejected because of one non-capital member (here CCC, not
// controlled by P1) is attributed to that territory rather than defaulting
// to the capital, so the map marker lands on the actual offending territory.
func TestPreviewOrdersReportsFiefRejectionOnOffendingTerritory(t *testing.T) {
	game := foundFiefTestState(t)
	placeArmyAt(game, "A2", "P2", "CCC", 1)
	game.NextArmyID = 3
	validateTestState(t, game)

	preview, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Winter: []WinterSubmission{{Player: "P1", Lines: "T F HUG AAA BBB CCC"}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	if len(preview.Winter) != 1 {
		t.Fatalf("winter lines = %#v, want one line", preview.Winter)
	}
	line := preview.Winter[0]
	if line.Applied || line.Reason != "territory_not_controlled" || line.Territory != "CCC" {
		t.Fatalf("fief line = %#v, want a territory_not_controlled rejection on CCC", line)
	}
}

func TestWinterPaymentReservesCountsAnIsolatedMillTargetedForUpgrade(t *testing.T) {
	state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "AAA"})
	setTerritoryResources(state, "AAA", 5)

	withoutOrder := sumStocks(winterPaymentReserves(state, testBalance(), "P1", nil))
	if withoutOrder != 0 {
		t.Errorf("reserves without a build order = %d, want 0 (a mill's stock is not spendable at large)", withoutOrder)
	}

	targeted := sumStocks(winterPaymentReserves(state, testBalance(), "P1", []models.WinterOrder{
		{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeMill},
	}))
	if targeted != 5 {
		t.Errorf("reserves with the mill targeted for upgrade = %d, want 5 (its own stock)", targeted)
	}
}

func TestPreviewOrdersTagsParseErrorsWithTheirDraft(t *testing.T) {
	game := previewTestGame(t, "preview-sources")
	game.Turn = 4
	game.Season = models.SeasonForTurn(game.Turn)

	winter, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Winter: []WinterSubmission{{Player: "P1", Lines: "NOT A LINE"}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders winter: %v", err)
	}
	if len(winter.Errors) == 0 {
		t.Fatal("winter preview has no error")
	}
	for _, inputError := range winter.Errors {
		if inputError.Source != InputSourceWinter {
			t.Errorf("winter error %#v, want source %q", inputError, InputSourceWinter)
		}
	}
	if len(winter.Winter) != 1 || winter.Winter[0].ParseError == nil || winter.Winter[0].ParseError.Source != InputSourceWinter {
		t.Errorf("winter lines = %#v, want a parse error tagged %q", winter.Winter, InputSourceWinter)
	}

	game = previewTestGame(t, "preview-sources-special")
	special, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Special: []DeckSubmission{{Player: "P1", Text: "NOT A LINE"}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders special: %v", err)
	}
	if len(special.Errors) == 0 {
		t.Fatal("special preview has no error")
	}
	for _, inputError := range special.Errors {
		if inputError.Source != InputSourceSpecial || inputError.Line != 1 {
			t.Errorf("special error %#v, want source %q on line 1", inputError, InputSourceSpecial)
		}
	}
}

func TestPreviewOrdersWinterCostSubtractsGivenResources(t *testing.T) {
	game := previewTestGame(t, "preview-winter-given")
	game.Turn = 4
	game.Season = models.SeasonForTurn(game.Turn)
	source := gameArmyForPlayer(t, game, "P1").TerritoryID
	target := gameArmyForPlayer(t, game, "P2").TerritoryID
	sheet := "G " + string(source) + " " + string(target) + " 3"

	preview, err := PreviewOrders(game, testBalance(), "P1", OrdersInput{
		Winter: []WinterSubmission{{Player: "P1", Lines: sheet}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	available := testBalance().StartingResources - 3
	want := &WinterCostPreview{Given: 3, Available: available, Conserved: (available + 1) / 2,
		Stocks: preview.WinterCost.Stocks, Divisor: testBalance().WinterStockDivisor}
	if len(want.Stocks) != 1 || want.Stocks[0].Before != testBalance().StartingResources || want.Stocks[0].After != (available+1)/2 {
		t.Errorf("stocks = %#v, want the one stock, before and after the winter", want.Stocks)
	}
	if !reflect.DeepEqual(preview.WinterCost, want) {
		t.Errorf("winter cost = %#v (lines %#v, warnings %#v), want %#v", preview.WinterCost, preview.Winter, preview.Warnings, want)
	}
}

// An Astrologue ritual strikes a forecast calamity at once and emits no
// payment: the preview must read its line as applied, not as a payment that
// fell short.
func TestPreviewOrdersAppliesAnAstrologerRitualLine(t *testing.T) {
	game := previewTestGame(t, "preview-astrologer")
	game.Turn = 4
	game.Season = models.SeasonForTurn(game.Turn)
	lady := &game.Nobles[0]
	lady.Dignities = []models.Dignity{models.DignityAstrologer}
	game.SpecialDeck = &models.SpecialDeck{
		Cards:    []models.SpecialCard{{ID: "C1", Kind: models.CardKindFamine}},
		DrawPile: []models.SpecialCardID{"C1"},
		Discard:  []models.SpecialCardID{},
		Hands:    map[models.PlayerID][]models.SpecialCardID{},
	}
	owner := lady.OwnerID
	preview, err := PreviewOrders(game, testBalance(), owner, OrdersInput{
		Winter: []WinterSubmission{{Player: owner, Lines: "D A " + lady.Code + " FA"}},
	})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	if len(preview.Winter) != 1 || !preview.Winter[0].Applied || len(preview.Warnings) != 0 {
		t.Errorf("astrologer line = %#v (warnings %#v), want an applied line", preview.Winter, preview.Warnings)
	}
}

// A discard of the same special sheet frees the place a noble draw needs: the
// preview must agree with the resolution.
func TestPreviewSpecialCardsCountsTheDiscardsOfTheSheet(t *testing.T) {
	state := outsideWinterTwoPlayerState(t)
	pileNobleCard(state, "ELE", "Eleonore", models.SexFemale)
	// The special hand fills the places the noble hand leaves free.
	state.SpecialDeck = &models.SpecialDeck{DrawPile: []models.SpecialCardID{}, Discard: []models.SpecialCardID{}, Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {}}}
	for index := 0; index < testBalance().SpecialOrders.HandLimit-len(state.NobleDeck.Hands["P1"]); index++ {
		id := models.SpecialCardID(fmt.Sprintf("C%d", index+1))
		state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: id, Kind: models.CardKindFairWeather})
		state.SpecialDeck.Hands["P1"] = append(state.SpecialDeck.Hands["P1"], id)
	}
	validateTestState(t, state)
	preview := func(text string) []WinterLinePreview {
		t.Helper()
		result, err := PreviewOrders(state, testBalance(), "P1", OrdersInput{Special: []DeckSubmission{{Player: "P1", Text: text}}})
		if err != nil {
			t.Fatalf("PreviewOrders = %v", err)
		}
		return result.Special
	}
	if entries := preview("T N"); len(entries) != 1 || entries[0].Applied {
		t.Fatalf("T N with a full hand = %+v, want it rejected", entries)
	}
	if entries := preview("D C BT\nT N"); len(entries) != 1 || !entries[0].Applied {
		t.Errorf("T N after a discard = %+v, want it applied", entries)
	}
}

func TestPreviewOrdersExplainsTheTroopCap(t *testing.T) {
	game := previewTestGame(t, "preview-troop-cap")
	game.Turn = 4
	game.Season = models.SeasonForTurn(game.Turn)
	balance := testBalance()
	preview, err := PreviewOrders(game, balance, "P1", OrdersInput{Winter: []WinterSubmission{{Player: "P1"}}})
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	if preview.TroopCap == nil {
		t.Fatal("no troop cap preview in winter")
	}
	if preview.TroopCap.Breakdown.Total != preview.TroopCap.Cap {
		t.Errorf("breakdown total = %d, want the cap %d", preview.TroopCap.Breakdown.Total, preview.TroopCap.Cap)
	}
	if got := len(preview.TroopCap.Armies); got > 0 && preview.TroopCap.Vanish == 0 {
		t.Errorf("%d marked armies for no vanishing troop", got)
	}
}
