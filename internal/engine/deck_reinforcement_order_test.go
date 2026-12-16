package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func reinforcementFixture() (*resolutionContext, *models.GameState) {
	state := models.NewGameState()
	state.Territories = []models.Territory{{ID: "AAA", Name: "AAA", Terrain: models.TerrainPlain}, {ID: "BBB", Name: "BBB", Terrain: models.TerrainPlain}, {ID: "CCC", Name: "CCC", Terrain: models.TerrainPlain}}
	state.Armies = []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
		{ID: "A3", OwnerID: models.NeutralPlayerID, TerritoryID: "CCC", Size: 1},
	}
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindReinforcement}},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {"C1"}}, Discard: []models.SpecialCardID{},
	}
	balance := testBalance()
	balance.SpecialOrders.Effects.ReinforcementTroops = 1
	return newResolutionContext(state, balance), state
}

func playReinforcement(ctx *resolutionContext, target models.TerritoryID) {
	reinforcementOrder{playerID: "P1", order: models.DeckOrder{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindReinforcement, TargetTerritoryID: target}}.
		Apply(&ExecutionContext{resolution: ctx, playerID: "P1", season: models.SeasonSpring})
}

func TestReinforcementAddsATroopToAnyArmyIgnoringTheCap(t *testing.T) {
	// The troop cap is zero in the test balance: it must not matter.
	for index, target := range []models.TerritoryID{"AAA", "BBB", "CCC"} {
		ctx, state := reinforcementFixture()
		before := state.Armies[index].Size
		playReinforcement(ctx, target)
		if state.Armies[index].Size != before+1 || len(state.SpecialDeck.Hands["P1"]) != 0 || len(state.SpecialDeck.Discard) != 1 {
			t.Fatalf("%s: size = %d, hands = %#v", target, state.Armies[index].Size, state.SpecialDeck.Hands)
		}
	}
}

func TestReinforcementRejectsEmptyCell(t *testing.T) {
	ctx, state := reinforcementFixture()
	playReinforcement(ctx, "ZZZ")
	if len(state.SpecialDeck.Hands["P1"]) != 1 {
		t.Fatal("card consumed on an empty cell")
	}
}

// reinforcementAttackState is the ambush fixture with a Reinforcement card in
// the hand of the attacker P2 instead of an Ambush card.
func reinforcementAttackState(t *testing.T, attackerSize int) *models.GameState {
	t.Helper()
	state := ambushState(t, attackerSize, true)
	state.SpecialDeck.Cards[0].Kind = models.CardKindReinforcement
	validateTestState(t, state)
	return state
}

func reinforcementOrders(target models.TerritoryID) map[models.PlayerID][]models.DeckOrder {
	return map[models.PlayerID][]models.DeckOrder{"P2": {{
		ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindReinforcement, TargetTerritoryID: target,
	}}}
}

// A one-troop attack only ties and fails (see TestAmbushHasNoEffect...): the
// reinforcement played the same turn is applied before the orders resolve and
// turns it into a victory.
func TestReinforcementCountsInTheCombatsOfTheSameTurn(t *testing.T) {
	balance := testBalance()
	balance.SpecialOrders.Effects.ReinforcementTroops = 1

	without, err := ResolveWithDeckOrders(reinforcementAttackState(t, 1), balance, nil)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders without the card: %v", err)
	}
	if got := armyByID(t, without.State, "A1").TerritoryID; got != "BBB" {
		t.Fatalf("A1 is on %s without the card, want the attack to fail", got)
	}

	with, err := ResolveWithDeckOrders(reinforcementAttackState(t, 1), balance, reinforcementOrders("BBB"))
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders with the card: %v", err)
	}
	army := armyByID(t, with.State, "A1")
	if army.TerritoryID != "AAA" || army.Size != 2 {
		t.Fatalf("A1 = %#v, want a 2-troop army that won AAA", army)
	}
	events := eventsOfType(with.Events, EventTypeReinforcement)
	if len(events) != 1 || events[0].SizeBefore != 1 || events[0].SizeAfter != 2 || events[0].OwnerID != "P2" {
		t.Fatalf("reinforcement events = %#v", events)
	}
	if hand := with.State.SpecialDeck.Hands["P2"]; len(hand) != 0 {
		t.Fatalf("hand = %#v, want the card consumed", hand)
	}
}

func TestReinforcementOnAnEmptyCellFailsTheSubmissionWithoutConsumingTheCard(t *testing.T) {
	state := reinforcementAttackState(t, 1)
	if _, err := ResolveWithDeckOrders(state, testBalance(), reinforcementOrders("CCC")); err == nil {
		t.Fatal("a reinforcement on a cell without army was accepted")
	}
}
