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
	state := testState(t, gridLine(8), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX"}, OwnerID: "P1",
	}}
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
	setTerritoryOwner(state, "LDX", "P1")
	// A village more than supply_range steps away stays a grid of its own.
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LHX"})
	setTerritoryOwner(state, "LHX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	// The bare fief territories LBX and LCX link the castle to the village but are no node.
	requireGrids(t, grids,
		[]models.TerritoryID{"LAX", "LDX"},
		[]models.TerritoryID{"LHX"},
	)
	if want := []models.TerritoryID{"LAX", "LBX", "LCX", "LDX"}; !slices.Equal(grids[0].cells, want) {
		t.Fatalf("cells = %v, want %v", grids[0].cells, want)
	}
}

func TestGridBareFiefTerritoryIsNoNodeAndAMillAloneNeitherButBothLink(t *testing.T) {
	state := testState(t, gridLine(4), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "LBX"})
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LDX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleCounty, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX", "LDX"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	requireGrids(t, grids, []models.TerritoryID{"LAX", "LDX"})
	if want := []models.TerritoryID{"LAX", "LBX", "LCX", "LDX"}; !slices.Equal(grids[0].cells, want) {
		t.Fatalf("cells = %v, want %v", grids[0].cells, want)
	}
}

func TestGridChainPassesThroughUncontrolledTerritory(t *testing.T) {
	state := testState(t, gridLine(5), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryOwner(state, "LDX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	requireGrids(t, grids, []models.TerritoryID{"LAX", "LDX"})
	if links := grids[0].links; len(links) != 1 || !slices.Equal(links[0].path, []models.TerritoryID{"LAX", "LBX", "LCX", "LDX"}) {
		t.Fatalf("links = %v, want one through LBX and LCX, which are neither controlled nor occupied", links)
	}
}

func TestGridLinkNeverExceedsSupplyRange(t *testing.T) {
	state := testState(t, gridLine(6), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LEX"})
	// A fief of bare territories does not carry a link further than supply_range (3).
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleMarquisate, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX", "LDX", "LEX"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	requireGrids(t, ctx.playerGrids("P1", ctx.controllerNow), []models.TerritoryID{"LAX"}, []models.TerritoryID{"LEX"})
}

func TestGridArmyIsNeverANode(t *testing.T) {
	state := testState(t, gridLine(3), []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LBX", Size: 3}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	// LBX is held by a P1 army: it is ground the grid crosses, not a node.
	requireGrids(t, ctx.playerGrids("P1", ctx.controllerNow), []models.TerritoryID{"LAX"})
	if node, cut := ctx.gridNodeState("LBX", "P1", ctx.controllerNow); node || cut {
		t.Fatalf("gridNodeState(LBX) = %v, %v, want a plain cell", node, cut)
	}
}

func TestGridChainBrokenByTerritoryOfAnotherPlayer(t *testing.T) {
	state := testState(t, gridLine(5), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryOwner(state, "LDX", "P1")
	// An army of P2 occupies LCX: the chain stops there.
	state.Armies = append(state.Armies, models.Army{ID: "A1", OwnerID: "P2", TerritoryID: "LCX", Size: 1})
	armyID := models.ArmyID("A1")
	territoryState := state.TerritoryStates["LCX"]
	territoryState.Army = &armyID
	state.TerritoryStates["LCX"] = territoryState
	state.NextArmyID = nextArmyID(state.Armies)
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	requireGrids(t, ctx.playerGrids("P1", ctx.controllerNow), []models.TerritoryID{"LAX"}, []models.TerritoryID{"LDX"})
}

func TestGridNeutralArmyCutsTheChain(t *testing.T) {
	state := testState(t, gridLine(5), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryOwner(state, "LDX", "P1")
	state.Armies = append(state.Armies, models.Army{ID: "A1", OwnerID: models.NeutralPlayerID, TerritoryID: "LCX", Size: 1})
	armyID := models.ArmyID("A1")
	territoryState := state.TerritoryStates["LCX"]
	territoryState.Army = &armyID
	state.TerritoryStates["LCX"] = territoryState
	state.NextArmyID = nextArmyID(state.Armies)
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	requireGrids(t, ctx.playerGrids("P1", ctx.controllerNow), []models.TerritoryID{"LAX"}, []models.TerritoryID{"LDX"})
	if cuts := ctx.gridCuts("P1"); len(cuts) != 1 || cuts[0].cell != "LCX" {
		t.Fatalf("gridCuts = %v, want LCX", cuts)
	}
}

func TestGridEnemyArmySplitsGrid(t *testing.T) {
	state := testState(t, gridLine(5), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX", "LDX", "LEX"}, OwnerID: "P1",
	}}
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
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
		[]models.TerritoryID{"LAX"},
		[]models.TerritoryID{"LDX"},
	)
	if got := ctx.gridCuts("P1"); len(got) != 1 || got[0].cell != "LCX" || !slices.Equal(got[0].neighbors, []models.TerritoryID{"LBX", "LDX"}) {
		t.Fatalf("gridCuts = %v, want LCX with the neighbours LBX and LDX on the chain", got)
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
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LDX"})
	setTerritoryOwner(state, "LDX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, balance)
	grids := ctx.playerGrids("P1", ctx.controllerNow)
	// Three steps apart over uncontrolled territory, beyond supply_range 2: two grids.
	requireGrids(t, grids, []models.TerritoryID{"LAX"}, []models.TerritoryID{"LDX"})
	depotOnly := ctx.gridCoverage(grids[1], "P1")
	if _, reached := depotOnly["LFX"]; !reached || depotOnly["LFX"] != 2 {
		t.Fatalf("depot coverage = %v, want LFX at distance 2", depotOnly)
	}
	if _, reached := depotOnly["LGX"]; reached {
		t.Fatalf("depot coverage %v reaches past supply_range", depotOnly)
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
	if got := ctx.routeRanked("SRC", "TGT", "P1", true, ctx.nodeRanks("P1")); !slices.Equal(got, []models.TerritoryID{"SRC", "AAA", "TGT"}) {
		t.Fatalf("route = %v, want via AAA (trigram)", got)
	}

	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "CCC"})
	setTerritoryOwner(state, "CCC", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	setTerritoryOwner(state, "BBB", "P1")
	validateTestState(t, state)
	ctx = newResolutionContext(state, testBalance())
	if got := ctx.routeRanked("SRC", "TGT", "P1", true, ctx.nodeRanks("P1")); !slices.Equal(got, []models.TerritoryID{"SRC", "CCC", "TGT"}) {
		t.Fatalf("route = %v, want via the village CCC", got)
	}
}

func TestSupplyRouteAvoidsEnemyArmies(t *testing.T) {
	state := testState(t, gridLine(4), []models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "LBX", Size: 2}})
	validateTestState(t, state)
	ctx := newResolutionContext(state, testBalance())
	if got := ctx.routeRanked("LAX", "LDX", "P1", true, ctx.nodeRanks("P1")); got != nil {
		t.Fatalf("route = %v, want none through an enemy army", got)
	}
	if got := ctx.routeRanked("LDX", "LCX", "P1", true, ctx.nodeRanks("P1")); !slices.Equal(got, []models.TerritoryID{"LDX", "LCX"}) {
		t.Fatalf("route = %v, want LDX LCX", got)
	}
}

func TestGridCoverageCrossesTerritoryControlledByAnotherPlayer(t *testing.T) {
	// The first village of a fief is taken, the next objective lies across
	// territory controlled by P2: the flux is not cut by control.
	state := testState(t, gridLine(6), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LBX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LBX",
		Territories: []models.TerritoryID{"LBX", "LCX", "LDX"}, OwnerID: "P2",
	}}
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	coverage := ctx.gridCoverage(ctx.playerGrids("P1", ctx.controllerNow)[0], "P1")
	for _, reached := range []models.TerritoryID{"LBX", "LCX", "LDX"} {
		if _, ok := coverage[reached]; !ok {
			t.Errorf("coverage %v does not cross the territory of P2 to %s", coverage, reached)
		}
	}
	if _, ok := coverage["LEX"]; ok {
		t.Errorf("coverage %v goes past supply_range", coverage)
	}
}

func TestGridCoverageStopsAtAnArmyOfAnotherOwnerOnly(t *testing.T) {
	state := testState(t, gridLine(6), []models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "LDX", Size: 1}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	coverage := ctx.gridCoverage(ctx.playerGrids("P1", ctx.controllerNow)[0], "P1")
	for _, reached := range []models.TerritoryID{"LBX", "LCX"} {
		if _, ok := coverage[reached]; !ok {
			t.Errorf("coverage %v does not cross the neutral territory to %s", coverage, reached)
		}
	}
	if _, ok := coverage["LDX"]; ok {
		t.Errorf("coverage %v reaches the cell of an army of P2", coverage)
	}
}

func TestGridOccupiedEnemyVillageIsANodeOfTheOccupant(t *testing.T) {
	// P1 holds LAX and occupies LBX, a village of a P2 fief: it is a node of P1,
	// joined to the grid of LAX, and P2 keeps it as a node cut off every grid.
	state := testState(t, gridLine(6), []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LBX", Size: 1}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LBX"})
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LCX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LCX",
		Territories: []models.TerritoryID{"LCX", "LBX", "LDX"}, OwnerID: "P2",
	}}
	validateTestState(t, state)

	ctx := newResolutionContext(state, testBalance())
	requireGrids(t, ctx.playerGrids("P1", ctx.controllerNow), []models.TerritoryID{"LAX", "LBX"})
	if node, cut := ctx.gridNodeState("LBX", "P2", ctx.controllerNow); node || !cut {
		t.Errorf("gridNodeState(LBX, P2) = %v, %v, want a node cut off its controller's grids", node, cut)
	}
	for _, grid := range ctx.playerGrids("P2", ctx.controllerNow) {
		if slices.Contains(grid.nodes, "LBX") {
			t.Errorf("P2 grid %v holds the occupied village", grid.nodes)
		}
	}
}

func TestGridLinkCrossesTerritoryControlledByAnotherPlayer(t *testing.T) {
	// LBX and LCX are a fief of P2 with no army on them: they do not cut the link
	// between the two villages of P1, only an army would.
	build := func(armies []models.Army) (*resolutionContext, []supplyGrid) {
		state := testState(t, gridLine(5), armies)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
		setTerritoryOwner(state, "LAX", "P1")
		setTerritoryOwner(state, "LDX", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LBX"})
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LBX",
			Territories: []models.TerritoryID{"LBX", "LCX", "LEX"}, OwnerID: "P2",
		}}
		validateTestState(t, state)
		ctx := newResolutionContext(state, testBalance())
		return ctx, ctx.playerGrids("P1", ctx.controllerNow)
	}

	_, grids := build(nil)
	requireGrids(t, grids, []models.TerritoryID{"LAX", "LDX"})
	if want := []models.TerritoryID{"LAX", "LBX", "LCX", "LDX"}; len(grids[0].links) != 1 || !slices.Equal(grids[0].links[0].path, want) {
		t.Fatalf("links = %v, want one through the P2 territories %v", grids[0].links, want)
	}
	// The chain crosses P2 ground, and the cells of the grid keep only P1's own.
	if want := []models.TerritoryID{"LAX", "LDX"}; !slices.Equal(grids[0].cells, want) {
		t.Errorf("cells = %v, want %v: the P2 territories are not cells of P1", grids[0].cells, want)
	}

	_, cut := build([]models.Army{{ID: "A9", OwnerID: "P2", TerritoryID: "LCX", Size: 1}})
	requireGrids(t, cut, []models.TerritoryID{"LAX"}, []models.TerritoryID{"LDX"})
}
