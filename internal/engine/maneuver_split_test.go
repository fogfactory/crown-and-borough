package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestResolveManeuverRepeatedDestinationStacksTroops(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB", "BBB"}, Counts: []int{1, 1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{
			"BBB": {"ONE", "TWO"},
		},
	})
	keepTestArmiesSupplied(state)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "BBB" || army.Size != 2 || army.ChainID != nil {
		t.Errorf("stacked army = %+v, want A1 size 2 at BBB without a chain", army)
	}
	if hasArmy(resolution.State, "A2") {
		t.Error("repeated destination should stack into one army")
	}
	for _, nobleID := range []models.NobleID{"N1", "N2"} {
		if noble := nobleByID(t, resolution.State, nobleID); noble.LocationID != "BBB" {
			t.Errorf("%s location = %q, want BBB", nobleID, noble.LocationID)
		}
	}
}

func TestResolveManeuverOccupiedDestinationKeepsTheTroopHome(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB", "CCC"}, Counts: []int{1, 1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"CCC": {"ONE"}},
	})
	keepTestArmiesSupplied(state)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "AAA" || army.Size != 1 || army.ChainID != nil {
		t.Errorf("residual = %+v, want one unit left at AAA without a chain", army)
	}
	if army := armyByID(t, resolution.State, "A3"); army.TerritoryID != "CCC" || army.Size != 1 {
		t.Errorf("branch = %+v, want one unit at CCC", army)
	}
	if noble := nobleByID(t, resolution.State, "N1"); noble.LocationID != "CCC" {
		t.Errorf("N1 location = %q, want CCC", noble.LocationID)
	}
	if outcome, found := findOutcome(resolution.Events, "O1"); !found || outcome.Reason != "maneuver_partial" {
		t.Errorf("M outcome = %#v, want maneuver_partial", outcome)
	}
}

func TestResolveManeuverShortListLeavesTroopsAndSendsNoblesWithTheLastGroup(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
	})
	keepTestArmiesSupplied(state)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "AAA" || army.Size != 2 || army.ChainID != nil {
		t.Errorf("residual = %+v, want A1 size 2 at AAA without a chain", army)
	}
	if army := armyByID(t, resolution.State, "A2"); army.TerritoryID != "BBB" || army.Size != 1 || army.ChainID != nil {
		t.Errorf("arrival = %+v, want A2 size 1 at BBB without a chain", army)
	}
	if noble := nobleByID(t, resolution.State, "N1"); noble.LocationID != "BBB" {
		t.Errorf("unassigned noble location = %q, want BBB, the last group", noble.LocationID)
	}
	if outcome, found := findOutcome(resolution.Events, "O1"); !found || outcome.Outcome != OutcomeSuccess {
		t.Errorf("M outcome = %#v, want success", outcome)
	}
}

func TestResolveManeuverBeyondTheTroopsFailsTheLastDestination(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB", "CCC"}, Counts: []int{1, 1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BBB": {"ONE"}},
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "BBB" || army.Size != 1 || army.ChainID != nil {
		t.Errorf("arrival = %+v, want A1 at BBB without a chain", army)
	}
	if hasArmy(resolution.State, "A2") || resolution.State.TerritoryStates["CCC"].Army != nil {
		t.Error("extra destination should not create an army")
	}
	if outcome, found := findOutcome(resolution.Events, "O1"); !found || outcome.Outcome != OutcomeFailure || outcome.Reason != "maneuver_failed" {
		t.Errorf("M outcome = %#v, want the last destination, which got no troop, to fail the order", outcome)
	}
}

func TestResolveManeuverSendsUnassignedNobleToLastDestination(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addChainOrders(t, state, "A1", "N1",
		models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}},
		models.Order{Type: models.OrderTypeManeuver, PositionID: "BBB", TargetIDs: []models.TerritoryID{"CCC"}, Counts: []int{1}},
	)
	validateTestState(t, state)

	first, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("first Resolve: %v", err)
	}
	if army := armyByID(t, first.State, "A1"); army.TerritoryID != "BBB" || army.ChainID == nil {
		t.Fatalf("after previous order = %+v, want A1 at BBB carrying its chain", army)
	}

	second, err := Resolve(first.State, testBalance())
	if err != nil {
		t.Fatalf("second Resolve: %v", err)
	}
	if army := armyByID(t, second.State, "A1"); army.TerritoryID != "CCC" || army.ChainID != nil {
		t.Errorf("after M = %+v, want A1 at CCC, its chain consumed", army)
	}
	if noble := nobleByID(t, second.State, "N1"); noble.LocationID != "CCC" {
		t.Errorf("unassigned noble location = %q, want CCC", noble.LocationID)
	}
	if outcome, found := findOutcome(second.Events, "O2"); !found || outcome.Outcome != OutcomeSuccess || outcome.Reason != "maneuver_complete" {
		t.Errorf("M outcome = %#v, want a complete maneuver", outcome)
	}
}

func TestResolveManeuverResidualFusesFriendlyArrival(t *testing.T) {
	t.Run("split group", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB", "CCC"),
				territory("BBB", "BBB", "AAA"),
				territory("CCC", "CCC", "AAA"),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
				{ID: "A2", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			},
		)
		addNoble(state, "N1", "ONE", "P1", "AAA")
		addNoble(state, "N2", "TWO", "P1", "CCC")
		addChain(t, state, "A1", "N1", models.Order{
			Type:       models.OrderTypeManeuver,
			PositionID: "AAA",
			TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
		})
		addChain(t, state, "A2", "N2", models.Order{
			Type:       models.OrderTypeManeuver,
			PositionID: "CCC",
			TargetIDs:  []models.TerritoryID{"AAA"}, Counts: []int{1},
			NobleAssignments: map[models.TerritoryID][]models.NobleCode{"AAA": {"TWO"}},
		})
		keepTestArmiesSupplied(state)
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if armies := armiesAt(resolution.State, "BBB"); len(armies) != 1 || armies[0].Size != 1 {
			t.Errorf("BBB armies = %+v, want one army of 1", armies)
		}
		if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "AAA" || army.Size != 2 {
			t.Errorf("residual = %+v, want A1 size 2 at AAA after the friendly group fused", army)
		}
		if hasArmy(resolution.State, "A2") {
			t.Error("the friendly group should fuse into the residual at AAA")
		}
	})

	t.Run("whole army", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB", "CCC"),
				territory("BBB", "BBB", "AAA"),
				territory("CCC", "CCC", "AAA"),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
				{ID: "A2", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			},
		)
		addNoble(state, "N1", "ONE", "P1", "AAA")
		addNoble(state, "N2", "TWO", "P1", "CCC")
		addChain(t, state, "A1", "N1", models.Order{
			Type:       models.OrderTypeManeuver,
			PositionID: "AAA",
			TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
		})
		addChain(t, state, "A2", "N2", models.Order{
			Type:       models.OrderTypeManeuver,
			PositionID: "CCC",
			TargetIDs:  []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest},
		})
		keepTestArmiesSupplied(state)
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "AAA" || army.Size != 2 {
			t.Errorf("host = %+v, want A1 size 2 at AAA after the whole-army arrival fused", army)
		}
		if hasArmy(resolution.State, "A2") {
			t.Error("the whole-army arrival should fuse into the residual at AAA")
		}
		if outcome, found := findOutcome(resolution.Events, "O1"); !found || outcome.Reason != "maneuver_complete" {
			t.Errorf("M outcome = %#v, want maneuver_complete", outcome)
		}
	})
}

func TestResolveManeuverOriginTargetKeepsOriginGroup(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"AAA", "BBB"}, Counts: []int{1, 1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{
			"AAA": {"ONE"},
			"BBB": {"TWO"},
		},
	})
	keepTestArmiesSupplied(state)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "AAA" || army.Size != 1 || army.ChainID != nil {
		t.Errorf("source group = %+v, want A1 size 1 at AAA without a chain", army)
	}
	if army := armyByID(t, resolution.State, "A2"); army.TerritoryID != "BBB" || army.Size != 1 {
		t.Errorf("outgoing group = %+v, want A2 size 1 at BBB", army)
	}
	if noble := nobleByID(t, resolution.State, "N1"); noble.LocationID != "AAA" {
		t.Errorf("N1 location = %q, want AAA", noble.LocationID)
	}
	if noble := nobleByID(t, resolution.State, "N2"); noble.LocationID != "BBB" {
		t.Errorf("N2 location = %q, want BBB", noble.LocationID)
	}
}

func TestResolveConflictingManeuversDoNotEnterVacatedDestination(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "CCC"),
			territory("BBB", "BBB", "CCC"),
			territory("CCC", "CCC", "AAA", "BBB", "DDD"),
			territory("DDD", "DDD", "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
			{ID: "A3", OwnerID: "P3", TerritoryID: "CCC", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P3", "CCC")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"CCC"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"CCC": {"ONE"}},
	})
	addChain(t, state, "A2", "N2", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "BBB",
		TargetIDs:  []models.TerritoryID{"CCC"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"CCC": {"TWO"}},
	})
	addChain(t, state, "A3", "N3", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "CCC",
		TargetIDs:  []models.TerritoryID{"DDD"}, Counts: []int{models.ManeuverRest},
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "AAA" {
		t.Errorf("first claimant = %+v, want A1 at AAA", army)
	}
	if army := armyByID(t, resolution.State, "A2"); army.TerritoryID != "BBB" {
		t.Errorf("second claimant = %+v, want A2 at BBB", army)
	}
	if army := armyByID(t, resolution.State, "A3"); army.TerritoryID != "DDD" {
		t.Errorf("vacating army = %+v, want A3 at DDD", army)
	}
	if resolution.State.TerritoryStates["CCC"].Army != nil {
		t.Error("conflicting maneuvers should leave the vacated CCC empty")
	}
}

func TestResolveFriendlyManeuverArrivalsFuseIntoVacatedDestination(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "CCC"),
			territory("BBB", "BBB", "CCC"),
			territory("CCC", "CCC", "AAA", "BBB", "DDD"),
			territory("DDD", "DDD", "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "BBB", Size: 1},
			{ID: "A3", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "BBB")
	addNoble(state, "N3", "THR", "P1", "CCC")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"CCC"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"CCC": {"ONE"}},
	})
	addChain(t, state, "A2", "N2", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "BBB",
		TargetIDs:  []models.TerritoryID{"CCC"}, Counts: []int{models.ManeuverRest},
	})
	addChain(t, state, "A3", "N3", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "CCC",
		TargetIDs:  []models.TerritoryID{"DDD"}, Counts: []int{models.ManeuverRest},
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if armies := armiesAt(resolution.State, "CCC"); len(armies) != 1 || armies[0].Size != 2 || armies[0].ChainID != nil {
		t.Errorf("CCC armies = %+v, want one army of 2 without a chain", armies)
	}
	if army := armyByID(t, resolution.State, "A3"); army.TerritoryID != "DDD" || army.ChainID != nil {
		t.Errorf("outgoing army = %+v, want A3 at DDD without a chain", army)
	}
}

func TestResolveLateVacatedDestinationReceivesUnassignedNoble(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC", "EEE"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA", "DDD"),
			territory("DDD", "DDD", "CCC"),
			territory("EEE", "EEE", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
			{ID: "A2", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			{ID: "A3", OwnerID: "P1", TerritoryID: "EEE", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "CCC")
	addNoble(state, "N3", "THR", "P1", "EEE")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB", "CCC"}, Counts: []int{1, 1},
	})
	addChain(t, state, "A2", "N2", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "CCC",
		TargetIDs:  []models.TerritoryID{"DDD"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"DDD": {"TWO"}},
	})
	addChain(t, state, "A3", "N3", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "EEE",
		TargetIDs:  []models.TerritoryID{"AAA"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"AAA": {"THR"}},
	})
	keepTestArmiesSupplied(state)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "BBB" || army.Size != 1 || army.ChainID != nil {
		t.Errorf("first branch = %+v, want A1 size 1 at BBB", army)
	}
	if army := armyByID(t, resolution.State, "A2"); army.TerritoryID != "DDD" {
		t.Errorf("vacating army = %+v, want A2 at DDD", army)
	}
	if armies := armiesAt(resolution.State, "CCC"); len(armies) != 1 || armies[0].Size != 1 {
		t.Errorf("last destination armies = %+v, want one army of 1 at CCC, vacated by A2", armies)
	}
	if army := armyByID(t, resolution.State, "A3"); army.TerritoryID != "AAA" || army.Size != 1 {
		t.Errorf("origin arrival = %+v, want A3 at the emptied AAA", army)
	}
	if noble := nobleByID(t, resolution.State, "N1"); noble.LocationID != "CCC" {
		t.Errorf("unassigned noble location = %q, want CCC, the last destination", noble.LocationID)
	}
	if outcome, found := findOutcome(resolution.Events, "O1"); !found || outcome.Reason != "maneuver_complete" {
		t.Errorf("A1 M outcome = %#v, want maneuver_complete", outcome)
	}
}

func TestResolveDislodgedManeuverDoesNotBlockVacatedArrival(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "CCC", "EEE", "GGG"),
			territory("BBB", "BBB", "EEE"),
			territory("CCC", "CCC", "AAA"),
			territory("EEE", "EEE", "AAA", "BBB", "FFF"),
			territory("FFF", "FFF", "EEE"),
			territory("GGG", "GGG", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "BBB", Size: 1},
			{ID: "A3", OwnerID: "P2", TerritoryID: "EEE", Size: 1},
			{ID: "A4", OwnerID: "P2", TerritoryID: "CCC", Size: 2},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "BBB")
	addNoble(state, "N3", "THR", "P2", "EEE")
	addNoble(state, "N4", "FOU", "P2", "CCC")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"EEE"}, Counts: []int{1},
	})
	addChain(t, state, "A2", "N2", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "BBB",
		TargetIDs:  []models.TerritoryID{"EEE"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"EEE": {"TWO"}},
	})
	addChain(t, state, "A3", "N3", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "EEE",
		TargetIDs:  []models.TerritoryID{"FFF"}, Counts: []int{models.ManeuverRest},
	})
	addChain(t, state, "A4", "N4", models.Order{
		Type:       models.OrderTypeAttack,
		PositionID: "CCC",
		TargetIDs:  []models.TerritoryID{"AAA"},
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A2"); army.TerritoryID != "EEE" || army.ChainID != nil {
		t.Errorf("vacated arrival = %+v, want A2 at EEE without a chain", army)
	}
	if army := armyByID(t, resolution.State, "A3"); army.TerritoryID != "FFF" {
		t.Errorf("vacating army = %+v, want A3 at FFF", army)
	}
	if army := armyByID(t, resolution.State, "A4"); army.TerritoryID != "AAA" {
		t.Errorf("attacker = %+v, want A4 at AAA", army)
	}
}

func removeArmy(state *models.GameState, armyID models.ArmyID) {
	armies := make([]models.Army, 0, len(state.Armies)-1)
	for _, army := range state.Armies {
		if army.ID == armyID {
			territoryState := state.TerritoryStates[army.TerritoryID]
			territoryState.Army = nil
			state.TerritoryStates[army.TerritoryID] = territoryState
			continue
		}
		armies = append(armies, army)
	}
	state.Armies = armies
}
