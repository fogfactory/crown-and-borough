package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// executionScenario builds a supplied board where every army has a free noble
// of its owner, named after the army (A1 -> N1, code NOB).
func executionScenario(t *testing.T, territories []models.Territory, armies []models.Army) *models.GameState {
	t.Helper()
	state := testState(t, territories, armies)
	keepTestArmiesSupplied(state)
	for _, army := range armies {
		code := "NO" + string(rune('A'+army.ID[len(army.ID)-1]-'0'))
		addNoble(state, nobleOf(army.ID), code, army.OwnerID, army.TerritoryID)
	}
	return state
}

func nobleOf(armyID models.ArmyID) models.NobleID {
	return models.NobleID("N" + string(armyID[1:]))
}

func armiesAt(state *models.GameState, territoryID models.TerritoryID) []models.Army {
	var armies []models.Army
	for _, army := range state.Armies {
		if army.TerritoryID == territoryID {
			armies = append(armies, army)
		}
	}
	return armies
}

func resolveScenario(t *testing.T, state *models.GameState) Resolution {
	t.Helper()
	validateTestState(t, state)
	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	return resolution
}

func TestResolveManeuverChainMovesWithItsOrders(t *testing.T) {
	state := executionScenario(t,
		[]models.Territory{territory("TAA", "TAA", "TBB"), territory("TBB", "TBB", "TAA")},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "TAA", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "TBB", Size: 1},
		},
	)
	// A1 leaves entirely and its chain goes on with A2, which has none.
	addChainOrders(t, state, "A1", nobleOf("A1"),
		models.Order{Type: models.OrderTypeManeuver, PositionID: "TAA", TargetIDs: []models.TerritoryID{"TBB"}, Counts: []int{1}, NobleAssignments: map[models.TerritoryID][]models.NobleCode{"TBB": {"*"}}},
		models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"TBB"}, Counts: []int{models.ManeuverRest}, PositionID: "TBB"},
	)

	resolution := resolveScenario(t, state)
	host := armyByID(t, resolution.State, "A2")
	chain := chainOf(resolution.State, "A2")
	if host.Size != 2 || host.ChainID == nil || chain == nil || chain.CurrentIndex != 1 {
		t.Fatalf("A2 = %+v, chain = %+v, want size 2 carrying A1's chain on its stay order", host, chain)
	}
	for _, order := range chain.Orders {
		if order.ArmyID != "A2" {
			t.Errorf("order %s references %s, want A2", order.ID, order.ArmyID)
		}
	}
}

func TestResolveCrossingManeuversKeepEveryTroop(t *testing.T) {
	state := executionScenario(t,
		[]models.Territory{territory("TAA", "TAA", "TBB"), territory("TBB", "TBB", "TAA")},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "TAA", Size: 2},
			{ID: "A2", OwnerID: "P1", TerritoryID: "TBB", Size: 2},
		},
	)
	// Each army sends one troop onto the other's residual; A1's troop stacks
	// onto A2 before A2's own maneuver is applied.
	addChain(t, state, "A1", nobleOf("A1"), models.Order{Type: models.OrderTypeManeuver, PositionID: "TAA", TargetIDs: []models.TerritoryID{"TBB"}, Counts: []int{1}})
	addChain(t, state, "A2", nobleOf("A2"), models.Order{Type: models.OrderTypeManeuver, PositionID: "TBB", TargetIDs: []models.TerritoryID{"TAA"}, Counts: []int{1}})

	resolution := resolveScenario(t, state)
	for _, territoryID := range []models.TerritoryID{"TAA", "TBB"} {
		armies := armiesAt(resolution.State, territoryID)
		if len(armies) != 1 || armies[0].Size != 2 {
			t.Errorf("%s armies = %+v, want one army of 2", territoryID, armies)
		}
	}
}

func TestResolveManeuverGroupFusesWithWholeArmyArrival(t *testing.T) {
	state := executionScenario(t,
		[]models.Territory{
			territory("TAA", "TAA", "TGG"),
			territory("TDD", "TDD", "TGG"),
			territory("TGG", "TGG", "TAA", "TDD"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "TAA", Size: 1},
			{ID: "A4", OwnerID: "P1", TerritoryID: "TDD", Size: 1},
			{ID: "A7", OwnerID: "P1", TerritoryID: "TGG", Size: 1},
		},
	)
	// A4 moves its whole army onto the staying A7; A1's troop fuses with A7 as well, not with A4,
	// which fuses away.
	addChainOrders(t, state, "A1", nobleOf("A1"),
		models.Order{Type: models.OrderTypeManeuver, PositionID: "TAA", TargetIDs: []models.TerritoryID{"TGG"}, Counts: []int{1}, NobleAssignments: map[models.TerritoryID][]models.NobleCode{"TGG": {"*"}}},
		models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"TGG"}, Counts: []int{models.ManeuverRest}, PositionID: "TGG"},
	)
	addChain(t, state, "A4", nobleOf("A4"), models.Order{Type: models.OrderTypeManeuver, PositionID: "TDD", TargetIDs: []models.TerritoryID{"TGG"}, Counts: []int{models.ManeuverRest}})
	addChain(t, state, "A7", nobleOf("A7"), models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"TGG"}, Counts: []int{models.ManeuverRest}, PositionID: "TGG"})

	resolution := resolveScenario(t, state)
	if armies := armiesAt(resolution.State, "TGG"); len(armies) != 1 || armies[0].ID != "A7" || armies[0].Size != 3 {
		t.Errorf("TGG armies = %+v, want A7 of 3", armies)
	}
}

func TestResolveWholeArmyPairDropsChainsAndSplitChainFollowsLastDestination(t *testing.T) {
	state := executionScenario(t,
		[]models.Territory{
			territory("TAA", "TAA", "TCC"),
			territory("TBB", "TBB", "TCC"),
			territory("TCC", "TCC", "TAA", "TBB", "TDD"),
			territory("TDD", "TDD", "TCC"),
		},
		[]models.Army{
			{ID: "A2", OwnerID: "P1", TerritoryID: "TBB", Size: 1},
			{ID: "A3", OwnerID: "P1", TerritoryID: "TCC", Size: 2},
			{ID: "A4", OwnerID: "P1", TerritoryID: "TDD", Size: 1},
		},
	)
	// The whole-army pair arrives where A3 keeps a troop: the merged army drops
	// their chains. A3's chain follows its last destination, TAA.
	addChain(t, state, "A2", nobleOf("A2"), models.Order{Type: models.OrderTypeManeuver, PositionID: "TBB", TargetIDs: []models.TerritoryID{"TCC"}, Counts: []int{models.ManeuverRest}})
	addChainOrders(t, state, "A3", nobleOf("A3"),
		models.Order{Type: models.OrderTypeManeuver, PositionID: "TCC", TargetIDs: []models.TerritoryID{"TCC", "TAA"}, Counts: []int{1, 1}},
		models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"TAA"}, Counts: []int{models.ManeuverRest}, PositionID: "TAA"},
	)
	addChain(t, state, "A4", nobleOf("A4"), models.Order{Type: models.OrderTypeManeuver, PositionID: "TDD", TargetIDs: []models.TerritoryID{"TCC"}, Counts: []int{models.ManeuverRest}})

	resolution := resolveScenario(t, state)
	armies := armiesAt(resolution.State, "TCC")
	if len(armies) != 1 || armies[0].Size != 3 || armies[0].ChainID != nil {
		t.Fatalf("TCC armies = %+v, want one chainless army of 3", armies)
	}
	armies = armiesAt(resolution.State, "TAA")
	if len(armies) != 1 || armies[0].ChainID == nil {
		t.Fatalf("TAA armies = %+v, want one army carrying A3's chain", armies)
	}
	if chain := chainOf(resolution.State, armies[0].ID); chain == nil || chain.Orders[chain.CurrentIndex].Type != models.OrderTypeManeuver {
		t.Errorf("chain = %+v, want A3's chain on its stay order", chain)
	}
}

func TestResolveManeuverArrivesOnArmyAttackedByAnAlly(t *testing.T) {
	state := executionScenario(t,
		[]models.Territory{
			territory("TAA", "TAA", "TBB", "TDD"),
			territory("TBB", "TBB", "TAA"),
			territory("TDD", "TDD", "TAA", "TEE"),
			territory("TEE", "TEE", "TDD"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P2", TerritoryID: "TAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "TBB", Size: 1},
			{ID: "A4", OwnerID: "P2", TerritoryID: "TDD", Size: 1},
			{ID: "A5", OwnerID: "P3", TerritoryID: "TEE", Size: 3},
		},
	)
	// A4 attacks its ally A1, which stays; A5 then dislodges A4, which
	// retreats onto A1, and A2's maneuver arrives there too.
	addChain(t, state, "A1", nobleOf("A1"), models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"TAA"}, Counts: []int{models.ManeuverRest}, PositionID: "TAA"})
	addChain(t, state, "A2", nobleOf("A2"), models.Order{Type: models.OrderTypeManeuver, PositionID: "TBB", TargetIDs: []models.TerritoryID{"TAA"}, Counts: []int{models.ManeuverRest}})
	addChain(t, state, "A4", nobleOf("A4"), models.Order{Type: models.OrderTypeAttack, PositionID: "TDD", TargetIDs: []models.TerritoryID{"TAA"}})
	addChain(t, state, "A5", nobleOf("A5"), models.Order{Type: models.OrderTypeAttack, PositionID: "TEE", TargetIDs: []models.TerritoryID{"TDD"}})

	resolution := resolveScenario(t, state)
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "TAA" || army.Size != 3 {
		t.Errorf("A1 = %+v, want the retreating A4 and the maneuvering A2 fused into it at TAA", army)
	}
	if event, found := outcomeForArmy(resolution.Events, "A2"); !found || event.Reason != "maneuver_complete" {
		t.Errorf("A2 outcome = %#v, found=%t, want maneuver_complete", event, found)
	}
}

func TestResolveManeuverChainContinuesFromLastDestination(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("TVV", "TVV", "TBB", "TCC"),
			territory("TBB", "TBB", "TVV"),
			territory("TCC", "TCC", "TVV", "TII"),
			territory("TII", "TII", "TCC"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "TVV", Size: 2}},
	)
	keepTestArmiesSupplied(state)
	addNoble(state, "N1", "ONE", "P1", "TVV")
	addChainOrders(t, state, "A1", "N1",
		models.Order{Type: models.OrderTypeManeuver, PositionID: "TVV", TargetIDs: []models.TerritoryID{"TBB", "TCC"}, Counts: []int{1, 1}, NobleAssignments: map[models.TerritoryID][]models.NobleCode{"TBB": {"*"}}},
		models.Order{Type: models.OrderTypeAttack, PositionID: "TCC", TargetIDs: []models.TerritoryID{"TII"}},
	)
	validateTestState(t, state)

	first, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if armies := armiesAt(first.State, "TCC"); len(armies) != 1 || armies[0].ChainID == nil {
		t.Fatalf("TCC armies = %+v, want the chain on the army of the last destination", armies)
	}
	if armies := armiesAt(first.State, "TBB"); len(armies) != 1 || armies[0].ChainID != nil {
		t.Fatalf("TBB armies = %+v, want a chainless army", armies)
	}
	second, err := Resolve(first.State, testBalance())
	if err != nil {
		t.Fatalf("second Resolve: %v", err)
	}
	if armies := armiesAt(second.State, "TII"); len(armies) != 1 {
		t.Errorf("TII armies = %+v, want the chain's attack to have run from TCC", armies)
	}
}
