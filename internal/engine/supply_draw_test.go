package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// allocateOwnerSupply runs the ration allocation of ownerID on state without
// the rest of the turn (no control release, no income, no production), with no
// terrain rations so that an army's whole demand falls on the stocks.
func allocateOwnerSupply(t *testing.T, state *models.GameState, ownerID models.PlayerID) (*resolutionContext, []supplyAssignment, []famineCandidate, []famineCandidate) {
	t.Helper()
	balance := testBalance()
	balance.RationTerrain[models.TerrainPlain] = 0
	ctx := newResolutionContext(cloneGameState(state), balance)
	received := resolveRations(ctx)
	plan := newSupplyPlan(ctx, ownerID)
	assignments, direct := assignSupply(ctx, plan, received)
	famine := allocateSupply(ctx, plan, assignments)
	return ctx, assignments, direct, famine
}

func drawnSources(draws []supplyDraw) []models.TerritoryID {
	sources := make([]models.TerritoryID, 0, len(draws))
	for _, draw := range draws {
		sources = append(sources, draw.source)
	}
	return sources
}

func TestSupplyArmyOutOfGridRangeDoesNotEatItsStock(t *testing.T) {
	state := testState(t, gridLine(9), []models.Army{
		{ID: "NEAR", OwnerID: "P1", TerritoryID: "LDX", Size: 2},
		{ID: "FAR", OwnerID: "P1", TerritoryID: "LHX", Size: 2},
	})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryResources(state, "LAX", 5)
	validateTestState(t, state)

	ctx, assignments, direct, famine := allocateOwnerSupply(t, state, "P1")
	// The anchor army the fixture puts on the village is fed too, first.
	if len(assignments) != 2 || assignments[1].army.ID != "NEAR" {
		t.Fatalf("assignments = %#v, want the anchor and NEAR: LDX is 3 steps from the village", assignments)
	}
	if len(direct) != 1 || direct[0].army.ID != "FAR" || direct[0].missing != 2 {
		t.Fatalf("direct famine = %#v, want FAR out of range with its whole demand missing", direct)
	}
	if len(famine) != 0 {
		t.Fatalf("famine = %#v, want NEAR fed", famine)
	}
	if stock := ctx.state.TerritoryStates["LAX"].Resources; stock != 2 {
		t.Errorf("LAX stock = %d, want 2: the anchor ate 1 and NEAR 2, FAR nothing", stock)
	}
}

func TestSupplyDrawsNearestStockFirst(t *testing.T) {
	state := testState(t, gridLine(6), []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LBX", Size: 4}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LEX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryOwner(state, "LEX", "P1")
	setTerritoryResources(state, "LAX", 8)
	setTerritoryResources(state, "LEX", 8)
	validateTestState(t, state)

	ctx, _, _, famine := allocateOwnerSupply(t, state, "P1")
	if len(famine) != 0 {
		t.Fatalf("famine = %#v, want A1 fed by the two villages (16 R for a demand of 8)", famine)
	}
	draws := ctx.supplyConsumption["A1"].draws
	if want := []models.TerritoryID{"LAX", "LEX"}; !slices.Equal(drawnSources(draws), want) {
		t.Fatalf("draw sources = %v, want %v: LAX is 1 step away, LEX 3", drawnSources(draws), want)
	}
	// The anchor armies on the villages ate 1 R each from their own cell first.
	if draws[0].amount != 7 || draws[1].amount != 1 {
		t.Errorf("draw amounts = %d and %d, want 7 then 1", draws[0].amount, draws[1].amount)
	}
	if route := ctx.supplyRoute(draws[0].source, "LBX", "P1"); !slices.Equal(route, []models.TerritoryID{"LAX", "LBX"}) {
		t.Errorf("first draw route = %v, want [LAX LBX]", route)
	}
	if ctx.state.TerritoryStates["LAX"].Resources != 0 || ctx.state.TerritoryStates["LEX"].Resources != 6 {
		t.Errorf("stocks = %d and %d, want LAX drained and 6 left on LEX",
			ctx.state.TerritoryStates["LAX"].Resources, ctx.state.TerritoryStates["LEX"].Resources)
	}
}

func TestSupplyCutGridFeedsOnlyThePartInRange(t *testing.T) {
	state := testState(t, gridLine(5), []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "LEX", Size: 3},
		{ID: "E1", OwnerID: "P2", TerritoryID: "LCX", Size: 1},
	})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX", "LDX", "LEX"}, OwnerID: "P1",
	}}
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
	setTerritoryResources(state, "LAX", 6)
	setTerritoryResources(state, "LDX", 1)
	validateTestState(t, state)

	ctx, _, _, famine := allocateOwnerSupply(t, state, "P1")
	if len(famine) != 1 || famine[0].army.ID != "A1" || famine[0].received != 1 {
		t.Fatalf("famine = %#v, want A1 starving on the 1 R of its side of the cut", famine)
	}
	if want := []models.TerritoryID{"LDX"}; !slices.Equal(drawnSources(ctx.supplyConsumption["A1"].draws), want) {
		t.Errorf("draw sources = %v, want %v", drawnSources(ctx.supplyConsumption["A1"].draws), want)
	}
	if stock := ctx.state.TerritoryStates["LAX"].Resources; stock != 6 {
		t.Errorf("LAX stock = %d, want 6: the castle is cut off from A1", stock)
	}
}

func TestSupplyOccupantEatsOccupiedVillageStock(t *testing.T) {
	state := testState(t, gridLine(6), []models.Army{
		{ID: "B1", OwnerID: "P2", TerritoryID: "LBX", Size: 1},
		{ID: "B2", OwnerID: "P2", TerritoryID: "LCX", Size: 2},
		{ID: "A1", OwnerID: "P1", TerritoryID: "LAX", Size: 1},
	})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LBX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX"}, OwnerID: "P1",
	}}
	setTerritoryResources(state, "LBX", 3)
	validateTestState(t, state)

	ctx, _, _, famine := allocateOwnerSupply(t, state, "P2")
	if len(famine) != 0 {
		t.Fatalf("famine = %#v, want both occupants fed by the village stock", famine)
	}
	if want := []models.TerritoryID{"LBX"}; !slices.Equal(drawnSources(ctx.supplyConsumption["B1"].draws), want) {
		t.Errorf("B1 draw sources = %v, want %v: its own cell", drawnSources(ctx.supplyConsumption["B1"].draws), want)
	}
	if want := []models.TerritoryID{"LBX"}; !slices.Equal(drawnSources(ctx.supplyConsumption["B2"].draws), want) {
		t.Errorf("B2 draw sources = %v, want %v: LCX is next to the occupied village (the flux of the occupant does not cross P1 territory further)", drawnSources(ctx.supplyConsumption["B2"].draws), want)
	}
	if stock := ctx.state.TerritoryStates["LBX"].Resources; stock != 0 {
		t.Errorf("LBX stock = %d, want 0: the occupants ate it", stock)
	}

	// The controller has no access to it while the occupation lasts.
	controllerCtx, _, _, _ := allocateOwnerSupply(t, state, "P1")
	if stock := controllerCtx.state.TerritoryStates["LBX"].Resources; stock != 3 {
		t.Errorf("LBX stock after P1's allocation = %d, want 3: P1 cannot eat an occupied stock", stock)
	}
}
