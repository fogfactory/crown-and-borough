package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// giveReinforcementCard adds a Reinforcement card to the hand of P1.
func giveReinforcementCard(state *models.GameState) {
	state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "CR", Kind: models.CardKindReinforcement})
	state.SpecialDeck.Hands["P1"] = append(state.SpecialDeck.Hands["P1"], "CR")
}

func reinforcementPlay(id models.OrderID, target models.TerritoryID) models.DeckOrder {
	return models.DeckOrder{ID: id, Type: models.DeckOrderTypePlay, Kind: models.CardKindReinforcement, TargetTerritoryID: target}
}

// The sacrifice stake is bounded by the size of the army: the troop a
// reinforcement added the same turn raises that bound.
func TestReinforcementRaisesTheSacrificeStakeBound(t *testing.T) {
	balance := testBalance()
	balance.SpecialOrders.Effects.ReinforcementTroops = 1

	capped := func(state *models.GameState, orders map[models.PlayerID][]models.DeckOrder) bool {
		resolution, err := ResolveWithDeckOrders(state, balance, orders)
		if err != nil {
			t.Fatalf("ResolveWithDeckOrders: %v", err)
		}
		for _, event := range eventsOfType(resolution.Events, EventTypeSacrifice) {
			if event.ArmyID == "A1" && event.Reason == "capped" {
				return true
			}
		}
		return false
	}

	// A 3-troop army staking 4 is capped at 3.
	if !capped(slaughterLine(t, 3, 6, 4, 0), nil) {
		t.Fatal("a stake above the army size was not capped")
	}
	// With the reinforcement it has 4 troops: the stake stands.
	state := slaughterLine(t, 3, 6, 4, 0)
	giveReinforcementCard(state)
	orders := map[models.PlayerID][]models.DeckOrder{"P1": {reinforcementPlay("O1", "TXX")}}
	if capped(state, orders) {
		t.Fatal("the reinforced army's stake was capped as if the troop was missing")
	}
}

// A slaughter hits the adversary as reinforced the same turn.
func TestSlaughterSeesTheReinforcedAdversary(t *testing.T) {
	state := slaughterLine(t, 4, 3, 0, 1)
	giveReinforcementCard(state)
	orders := slaughterOrders("TXX", "TYY", 1)
	orders["P1"] = append(orders["P1"], reinforcementPlay("O2", "TYY"))
	balance := testBalance()
	balance.SpecialOrders.Effects.ReinforcementTroops = 1
	resolution, err := ResolveWithDeckOrders(state, balance, orders)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	event := slaughterEventOf(t, resolution.Events, "A2")
	if event.SizeBefore != 4 || event.Troops != 1 || event.SizeAfter != 3 {
		t.Fatalf("slaughter event = %#v, want the defender reinforced to 4 then cut to 3", event)
	}
}
