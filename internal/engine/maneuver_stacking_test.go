package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestResolveFriendlyManeuversStackOnEmptyDestination(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "CCC")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BBB": {"ONE"}},
	})
	addChain(t, state, "A2", "N2", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "CCC",
		TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BBB": {"TWO"}},
	})
	keepTestArmiesSupplied(state)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if hasArmy(resolution.State, "A2") {
		t.Fatal("second friendly maneuver carrier should fuse into the first arrival")
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "BBB" || army.Size != 2 || army.ChainID != nil {
		t.Errorf("stacked arrival = %+v, want A1 size 2 at BBB without a chain", army)
	}
}

func TestResolveFriendlyManeuverGroupsFuseOnEmptyDestination(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "CCC")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BBB": {"ONE"}},
	})
	addChain(t, state, "A2", "N2", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "CCC",
		TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{models.ManeuverRest},
	})
	keepTestArmiesSupplied(state)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if armies := armiesAt(resolution.State, "BBB"); len(armies) != 1 || armies[0].Size != 2 || armies[0].ChainID != nil {
		t.Errorf("BBB armies = %+v, want one army of 2 without a chain", armies)
	}
	if hasArmy(resolution.State, "A2") {
		t.Fatal("the split group and the whole-army group should fuse into one army")
	}
}

func TestResolveFriendlyManeuversFuseWithStationaryFriendlyArmy(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P1", "BBB")
	addNoble(state, "N3", "THR", "P1", "CCC")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BBB": {"ONE"}},
	})
	addChain(t, state, "A3", "N3", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "CCC",
		TargetIDs:  []models.TerritoryID{"BBB"}, Counts: []int{1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BBB": {"THR"}},
	})
	keepTestArmiesSupplied(state)
	// Both maneuver groups fuse into A2, growing it to size 4 this same turn:
	// ravitaillement now resolves after that fusion, on its exponential cost
	// (#208), which keepTestArmiesSupplied's per-army preset (sized before
	// the fusion) does not cover on its own.
	setTerritoryResources(state, "BBB", 20)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A2"); army.TerritoryID != "BBB" || army.Size != 4 {
		t.Errorf("friendly host = %+v, want size 4 at BBB", army)
	}
	if hasArmy(resolution.State, "A1") || hasArmy(resolution.State, "A3") {
		t.Fatal("friendly maneuver groups should fuse into the stationary host")
	}
}
