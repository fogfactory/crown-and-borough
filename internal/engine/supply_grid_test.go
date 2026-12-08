package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// gridLine builds a chain of plain territories LAX, LBX, ..., each linked to the
// next one.
func gridLine(n int) []models.Territory {
	ids := make([]models.TerritoryID, n)
	for i := range ids {
		ids[i] = models.TerritoryID("L" + string(rune('A'+i)) + "X")
	}
	territories := make([]models.Territory, n)
	for i, id := range ids {
		var neighbors []models.TerritoryID
		if i > 0 {
			neighbors = append(neighbors, ids[i-1])
		}
		if i < n-1 {
			neighbors = append(neighbors, ids[i+1])
		}
		territories[i] = territory(string(id), string(id), neighbors...)
	}
	return territories
}

func gridNodeIDs(grids []supplyGrid) [][]models.TerritoryID {
	out := make([][]models.TerritoryID, 0, len(grids))
	for _, grid := range grids {
		out = append(out, grid.nodes)
	}
	return out
}

func requireGrids(t *testing.T, grids []supplyGrid, want ...[]models.TerritoryID) {
	t.Helper()
	got := gridNodeIDs(grids)
	if len(got) != len(want) {
		t.Fatalf("grids = %v, want %v", got, want)
	}
	for i := range want {
		if !slices.Equal(got[i], want[i]) {
			t.Fatalf("grids = %v, want %v", got, want)
		}
	}
}

func TestGridIsolatedVillageIsSingleNodeGrid(t *testing.T) {
	state := testState(t, gridLine(5), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LCX"})
	setTerritoryOwner(state, "LCX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	requireGrids(t, grids, []models.TerritoryID{"LCX"})
	if grids[0].ownerID != "P1" {
		t.Fatalf("ownerID = %q, want P1", grids[0].ownerID)
	}
	if got := ctx.playerGrids("P2", ctx.controllerNow); len(got) != 0 {
		t.Fatalf("P2 grids = %v, want none", got)
	}
}

func TestGridFiefAndAdjacentVillageMerge(t *testing.T) {
	state := testState(t, gridLine(6), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX"}, OwnerID: "P1",
	}}
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
	setTerritoryOwner(state, "LDX", "P1")
	// A distant village stays a grid of its own.
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LFX"})
	setTerritoryOwner(state, "LFX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	requireGrids(t, ctx.playerGrids("P1", ctx.controllerNow),
		[]models.TerritoryID{"LAX", "LBX", "LCX", "LDX"},
		[]models.TerritoryID{"LFX"},
	)
}

func TestGridEnemyArmySplitsGrid(t *testing.T) {
	state := testState(t, gridLine(5), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX", "LDX", "LEX"}, OwnerID: "P1",
	}}
	state.Armies = append(state.Armies, models.Army{ID: "A1", OwnerID: "P2", TerritoryID: "LCX", Size: 2})
	armyID := models.ArmyID("A1")
	territoryState := state.TerritoryStates["LCX"]
	territoryState.Army = &armyID
	state.TerritoryStates["LCX"] = territoryState
	state.NextArmyID = nextArmyID(state.Armies)
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	requireGrids(t, grids,
		[]models.TerritoryID{"LAX", "LBX"},
		[]models.TerritoryID{"LDX", "LEX"},
	)
	for _, grid := range grids {
		if !slices.Equal(grid.cutBy, []models.TerritoryID{"LCX"}) {
			t.Fatalf("cutBy = %v, want [LCX]", grid.cutBy)
		}
	}
	if got := ctx.gridCuts("P1"); !slices.Equal(got, []models.TerritoryID{"LCX"}) {
		t.Fatalf("gridCuts = %v, want [LCX]", got)
	}
	if got := ctx.gridCuts("P2"); len(got) != 0 {
		t.Fatalf("P2 gridCuts = %v, want none", got)
	}
	// Coverage never crosses the enemy: LDX is out of the western grid's reach.
	coverage := ctx.gridCoverage(grids[0], "P1")
	if _, reached := coverage["LCX"]; reached {
		t.Fatalf("coverage %v enters the enemy cell", coverage)
	}
	if _, reached := coverage["LDX"]; reached {
		t.Fatalf("coverage %v crosses the enemy cell", coverage)
	}
}

func TestGridDepotExtendsCoverageBySupplyRange(t *testing.T) {
	balance := testBalance()
	balance.SupplyRange = 2
	state := testState(t, gridLine(8), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LCX"})
	setTerritoryOwner(state, "LCX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, balance)
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	requireGrids(t, grids, []models.TerritoryID{"LAX"}, []models.TerritoryID{"LCX"})
	// LBX is not a node: the village and the depot are two grids.
	coverage := ctx.gridCoverage(supplyGrid{ownerID: "P1", nodes: []models.TerritoryID{"LAX", "LBX", "LCX"}}, "P1")
	if _, reached := coverage["LEX"]; !reached {
		t.Fatalf("coverage %v: depot at LCX must reach LEX (supply_range 2)", coverage)
	}
	if _, reached := coverage["LFX"]; reached {
		t.Fatalf("coverage %v: reaches past supply_range of the depot", coverage)
	}
	depotOnly := ctx.gridCoverage(grids[1], "P1")
	if depotOnly["LEX"] != 2 || len(depotOnly) != 5 {
		t.Fatalf("depot coverage = %v, want LAX..LEX with LEX at distance 2", depotOnly)
	}
}

func TestGridDepotOccupiedByPlayerIsNode(t *testing.T) {
	state := testState(t, gridLine(4), []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LCX", Size: 2}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LCX"})
	// An enemy-controlled depot nobody holds is no node.
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LAX"})
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	requireGrids(t, ctx.playerGrids("P1", ctx.controllerNow), []models.TerritoryID{"LCX"})
}

func TestGridCoverageStopsAtEnemyArmies(t *testing.T) {
	state := testState(t, gridLine(7), []models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "LCX", Size: 2}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	requireGrids(t, grids, []models.TerritoryID{"LAX"})
	coverage := ctx.gridCoverage(grids[0], "P1")
	want := map[models.TerritoryID]int{"LAX": 0, "LBX": 1}
	if len(coverage) != len(want) || coverage["LBX"] != 1 {
		t.Fatalf("coverage = %v, want %v", coverage, want)
	}
}

func TestSupplyRoutePrefersVillageThenTrigram(t *testing.T) {
	// A ring: S - {A, B, C} - T, three equally short paths.
	state := testState(t, []models.Territory{
		territory("SRC", "SRC", "AAA", "BBB", "CCC"),
		territory("AAA", "AAA", "SRC", "TGT"),
		territory("BBB", "BBB", "SRC", "TGT"),
		territory("CCC", "CCC", "SRC", "TGT"),
		territory("TGT", "TGT", "AAA", "BBB", "CCC"),
	}, nil)
	validateTestState(t, state)
	ctx := newResolutionContext(state, testBalance())
	if got := ctx.supplyRoute("SRC", "TGT", "P1"); !slices.Equal(got, []models.TerritoryID{"SRC", "AAA", "TGT"}) {
		t.Fatalf("route = %v, want via AAA (trigram)", got)
	}

	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "CCC"})
	setTerritoryOwner(state, "CCC", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	setTerritoryOwner(state, "BBB", "P1")
	validateTestState(t, state)
	ctx = newResolutionContext(state, testBalance())
	if got := ctx.supplyRoute("SRC", "TGT", "P1"); !slices.Equal(got, []models.TerritoryID{"SRC", "CCC", "TGT"}) {
		t.Fatalf("route = %v, want via the village CCC", got)
	}
}

func TestSupplyRouteAvoidsEnemyArmies(t *testing.T) {
	state := testState(t, gridLine(4), []models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "LBX", Size: 2}})
	validateTestState(t, state)
	ctx := newResolutionContext(state, testBalance())
	if got := ctx.supplyRoute("LAX", "LDX", "P1"); got != nil {
		t.Fatalf("route = %v, want none through an enemy army", got)
	}
	if got := ctx.supplyRoute("LDX", "LCX", "P1"); !slices.Equal(got, []models.TerritoryID{"LDX", "LCX"}) {
		t.Fatalf("route = %v, want LDX LCX", got)
	}
}
