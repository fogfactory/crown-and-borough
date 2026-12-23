package engine

import (
	"reflect"
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// winterGridState is a line of eight territories with the P1 capital castle on
// LAX and a village of P1 on each of the given territories holding 5 R.
func winterGridState(t *testing.T, villages ...models.TerritoryID) *models.GameState {
	t.Helper()
	state := winterTestState(t, gridLine(8), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I0", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	setCapital(state, "P1", "I0")
	for index, id := range villages {
		addInfrastructure(state, models.Infrastructure{ID: models.InfraID("V" + string(rune('1'+index))), Type: models.InfraTypeVillage, Level: 1, TerritoryID: id})
		setTerritoryOwner(state, id, "P1")
		setTerritoryResources(state, id, 5)
	}
	validateTestState(t, state)
	return state
}

func TestWinterRepatriatesOnlyWithinTheGridOfTheCapital(t *testing.T) {
	// LCX is two steps from the capital, LHX seven: another grid, out of reach.
	state := winterGridState(t, "LCX", "LHX")

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	stocks := resolution.State.TerritoryStates
	// LCX keeps 1 R and sends 4 to the capital; LHX keeps its 5 R, conserved as ceil(5/2).
	if got := stocks["LCX"].Resources; got != 1 {
		t.Errorf("linked village stock = %d, want 1", got)
	}
	if got := stocks["LHX"].Resources; got != 3 {
		t.Errorf("village of another grid stock = %d, want ceil(5/2) = 3: nothing is repatriated from it", got)
	}
	if got := stocks["LAX"].Resources; got != 2 {
		t.Errorf("capital stock = %d, want the 4 R of LCX conserved as 2", got)
	}
}

func TestWinterRepatriatesNothingFromANodeAnEnemyArmyCutsOff(t *testing.T) {
	// LDX is three steps from the capital, through LBX and LCX; a P2 army on LCX cuts the chain.
	state := winterGridState(t, "LDX")
	state.Armies = append(state.Armies, models.Army{ID: "A9", OwnerID: "P2", TerritoryID: "LCX", Size: 1})
	armyID := models.ArmyID("A9")
	territoryState := state.TerritoryStates["LCX"]
	territoryState.Army = &armyID
	state.TerritoryStates["LCX"] = territoryState
	state.NextArmyID = nextArmyID(state.Armies)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if got := resolution.State.TerritoryStates["LDX"].Resources; got != 3 {
		t.Errorf("cut village stock = %d, want ceil(5/2) = 3", got)
	}
	if got := resolution.State.TerritoryStates["LAX"].Resources; got != 0 {
		t.Errorf("capital stock = %d, want nothing repatriated", got)
	}
}

func TestWinterHandoutReachesNodesFartherThanAdjacent(t *testing.T) {
	// Empty villages two and three steps from the capital: the handout follows the links of the grid.
	state := winterGridState(t, "LCX", "LDX")
	setTerritoryResources(state, "LCX", 0)
	setTerritoryResources(state, "LDX", 0)
	setTerritoryResources(state, "LAX", 6)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	for _, id := range []models.TerritoryID{"LCX", "LDX"} {
		if got := resolution.State.TerritoryStates[id].Resources; got != 1 {
			t.Errorf("%s stock = %d, want the 1 R of the handout", id, got)
		}
	}
}

func fortify(id, territory string) map[models.PlayerID][]models.WinterOrder {
	return map[models.PlayerID][]models.WinterOrder{"P1": {
		{ID: models.OrderID(id), Type: models.WinterOrderTypeBuild, InfraType: models.InfraTypeCastle, TerritoryID: models.TerritoryID(territory)},
	}}
}

func TestWinterInvestmentIsPaidByTheGridOfItsTargetOnly(t *testing.T) {
	// LCX is in the capital's grid, LHX (seven steps away) is not. The isolated
	// village holds plenty, yet it pays nothing; the nearest stock of the grid does.
	state := winterGridState(t, "LCX", "LHX")
	setTerritoryResources(state, "LHX", 30)
	setTerritoryResources(state, "LAX", 6)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), fortify("O1", "LCX"))
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	for _, event := range resolution.Events {
		if event.OrderID != "O1" {
			continue
		}
		if event.Type != EventTypeFortify {
			t.Fatalf("event = %s %s, want the village fortified", event.Type, event.Reason)
		}
		for _, debit := range event.Debits {
			if debit.Territory == "LHX" {
				t.Errorf("debits = %v, want no stock of the isolated village", event.Debits)
			}
		}
	}
	if got := resolution.State.TerritoryStates["LHX"].Resources; got != 15 {
		t.Errorf("isolated village stock = %d, want ceil(30/2) = 15: nothing spent, nothing repatriated", got)
	}
}

func TestWinterInvestmentInAnotherGridIsPaidByThatGrid(t *testing.T) {
	// LHX is a grid of its own, seven steps from the capital: an order aimed at
	// it is paid by its own stock, never by the capital's grid.
	state := winterGridState(t, "LCX", "LHX")
	setTerritoryResources(state, "LHX", 30)
	setTerritoryResources(state, "LAX", 40)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), fortify("O1", "LHX"))
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	for _, event := range resolution.Events {
		if event.OrderID != "O1" {
			continue
		}
		if event.Type != EventTypeFortify {
			t.Fatalf("event = %s %s, want the isolated village fortified", event.Type, event.Reason)
		}
		if len(event.Debits) != 1 || event.Debits[0].Territory != "LHX" {
			t.Errorf("debits = %v, want the stock of LHX alone", event.Debits)
		}
		return
	}
	t.Fatal("no event for the order")
}

func TestWinterInvestmentInNoGridIsRefused(t *testing.T) {
	// LGX is held by an army, a bare territory six steps from every node: no grid holds or reaches it.
	state := winterGridState(t, "LCX")
	setTerritoryOwner(state, "LGX", "P1")
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), fortify("O1", "LGX"))
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	for _, event := range resolution.Events {
		if event.OrderID == "O1" {
			if event.Type != EventTypeRejected || event.Reason != "target_outside_grids" {
				t.Errorf("event = %s %s, want a target_outside_grids rejection", event.Type, event.Reason)
			}
			return
		}
	}
	t.Fatal("no event for the order")
}

func TestWinterTraceFollowsEachStockThroughTheEndOfWinter(t *testing.T) {
	state := winterGridState(t, "LCX")
	setTerritoryResources(state, "LAX", 3)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	trace := map[models.TerritoryID]WinterStockTrace{}
	for _, step := range resolution.WinterTrace {
		trace[step.Territory] = step
	}
	// LCX keeps 1 R and sends 4 to the capital, which conserves its 7 R as ceil(7/2) = 4.
	if got, want := trace["LCX"], (WinterStockTrace{Territory: "LCX", AfterSheet: 5, AfterRepatriation: 1, BeforeConservation: 1, After: 1}); got != want {
		t.Errorf("LCX trace = %+v, want %+v", got, want)
	}
	if got, want := trace["LAX"], (WinterStockTrace{Territory: "LAX", AfterSheet: 3, AfterRepatriation: 7, BeforeConservation: 7, After: 4}); got != want {
		t.Errorf("LAX trace = %+v, want %+v", got, want)
	}
}

func TestWinterNodeOccupiedAgainstItsControllerIsNeitherRepatriatedNorHandedOut(t *testing.T) {
	for _, stock := range []int{0, 5} {
		state := winterTestState(t, gridLine(6), []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LBX", Size: 1}})
		addInfrastructure(state, models.Infrastructure{ID: "I0", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
		setCapital(state, "P1", "I0")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LBX"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LCX"})
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LCX",
			Territories: []models.TerritoryID{"LCX", "LBX", "LDX"}, OwnerID: "P2",
		}}
		setTerritoryResources(state, "LAX", 8)
		setTerritoryResources(state, "LBX", stock)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		// Nothing left, nothing received: the stock only goes through the conservation.
		if got, want := resolution.State.TerritoryStates["LBX"].Resources, (stock+1)/2; got != want {
			t.Errorf("occupied village stock = %d, want %d (stock %d: no repatriation, no handout)", got, want, stock)
		}
		if got := resolution.State.TerritoryStates["LAX"].Resources; got != 4 {
			t.Errorf("capital stock = %d, want 4 (stock %d of the village: nothing repatriated or handed out)", got, stock)
		}
	}
}

func TestWinterCostPreviewSplitsTheTotalByGrid(t *testing.T) {
	// 16 R on an isolated village and 12 R on the grid of the capital: the total
	// is 28 R, but a castle bought on the capital's grid only draws on its 12 R.
	state := winterGridState(t, "LCX", "LHX")
	setTerritoryResources(state, "LCX", 0)
	setTerritoryResources(state, "LHX", 16)
	setTerritoryResources(state, "LAX", 12)
	validateTestState(t, state)

	preview := OrdersPreview{}
	if err := previewWinter(&preview, state, testBalance(), "P1", "C C LCX"); err != nil {
		t.Fatalf("previewWinter: %v", err)
	}
	cost := preview.WinterCost
	spent := testBalance().Costs.Castle
	if cost.Spent != spent || cost.Available != 28 {
		t.Errorf("cost = spent %d available %d, want %d and 28, the total of both grids", cost.Spent, cost.Available, spent)
	}
	if len(cost.Grids) != 2 || cost.Grids[0].Available != 12 || cost.Grids[0].Spent != spent || cost.Grids[1].Available != 16 || cost.Grids[1].Spent != 0 {
		t.Fatalf("grids = %#v, want the capital's grid (12 R, %d spent) and the isolated village's (16 R, nothing spent)", cost.Grids, spent)
	}

	if line := preview.Winter[0]; line.Grid == nil || *line.Grid != 0 {
		t.Errorf("castle line grid = %v, want the capital's grid 0", line.Grid)
	}
	for _, stock := range cost.Stocks {
		want := 0
		if stock.Territory == "LHX" {
			want = 1
		}
		if stock.Grid == nil || *stock.Grid != want {
			t.Errorf("stock %s grid = %v, want %d", stock.Territory, stock.Grid, want)
		}
	}
	if !cost.Grids[0].Capital || cost.Grids[1].Capital {
		t.Errorf("grids = %#v, want only the first (the capital's) flagged as the capital grid", cost.Grids)
	}

	// Without a line the total is the same: every grid counts.
	empty := OrdersPreview{}
	if err := previewWinter(&empty, state, testBalance(), "P1", ""); err != nil {
		t.Fatalf("previewWinter: %v", err)
	}
	if empty.WinterCost.Available != 28 || len(empty.WinterCost.Grids) != 2 {
		t.Errorf("empty sheet cost = %#v, want 28 R available and both grids listed", empty.WinterCost)
	}
}

func TestWinterSupplyDepotOfTheGridPaysInvestments(t *testing.T) {
	// A depot two steps from the capital holds the only stock: it is a node of
	// the capital's grid, so it pays, down to its last resource.
	state := winterGridState(t, "LCX")
	setTerritoryResources(state, "LAX", 0)
	setTerritoryResources(state, "LCX", 0)
	addInfrastructure(state, models.Infrastructure{ID: "I9", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LBX"})
	setTerritoryOwner(state, "LBX", "P1")
	setTerritoryResources(state, "LBX", 12)
	validateTestState(t, state)

	cost := testBalance().Costs.Troop
	resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{"P1": {
		{ID: "O1", Type: models.WinterOrderTypeBuild, InfraType: models.InfraTypeCastle, TerritoryID: "LCX"},
	}})
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	paid := false
	for _, event := range resolution.Events {
		if event.OrderID == "O1" && event.Type == EventTypeFortify {
			paid = len(event.Debits) == 1 && event.Debits[0].Territory == "LBX" && event.ResourceSpent > 0
		}
	}
	if !paid {
		t.Errorf("events = %#v, want the castle paid by the depot LBX alone (troop cost %d)", resolution.Events, cost)
	}

	preview := OrdersPreview{}
	if err := previewWinter(&preview, state, testBalance(), "P1", "C C LCX"); err != nil {
		t.Fatalf("previewWinter: %v", err)
	}
	if preview.WinterCost.Available != 12 {
		t.Errorf("available = %d, want the depot's 12 R", preview.WinterCost.Available)
	}
}

func TestWinterSupplyDepotKeepsItsLastResource(t *testing.T) {
	// The depot is nearer to the target than the capital, yet keeps 1 R while
	// another stock can pay the rest.
	state := winterGridState(t, "LCX")
	castle := testBalance().Costs.Castle
	setTerritoryResources(state, "LCX", 0)
	setTerritoryResources(state, "LAX", castle)
	addInfrastructure(state, models.Infrastructure{ID: "I9", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LBX"})
	setTerritoryOwner(state, "LBX", "P1")
	setTerritoryResources(state, "LBX", 3)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{"P1": {
		{ID: "O1", Type: models.WinterOrderTypeBuild, InfraType: models.InfraTypeCastle, TerritoryID: "LCX"},
	}})
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	for _, event := range resolution.Events {
		if event.OrderID != "O1" || event.Type != EventTypeFortify {
			continue
		}
		want := []StockDebit{{Territory: "LBX", Amount: 2, Grid: "LAX"}, {Territory: "LAX", Amount: castle - 2, Grid: "LAX"}}
		if !reflect.DeepEqual(event.Debits, want) {
			t.Errorf("debits = %v, want %v: the depot keeps its last resource", event.Debits, want)
		}
		return
	}
	t.Fatalf("events = %#v, want the castle fortified", resolution.Events)
}

func TestWinterSupplyDepotRepatriatesToTheCapital(t *testing.T) {
	// A depot of the capital's grid sends all but its reserve to the capital.
	state := winterGridState(t, "LCX")
	setTerritoryResources(state, "LCX", 0)
	setTerritoryResources(state, "LAX", 0)
	addInfrastructure(state, models.Infrastructure{ID: "I9", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LBX"})
	setTerritoryOwner(state, "LBX", "P1")
	setTerritoryResources(state, "LBX", 9)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	reserve := testBalance().VillageStockCap
	stocks := resolution.State.TerritoryStates
	// The capital keeps ceil((9-reserve)/2) of what it received, the depot ceil(reserve/2).
	if got, want := stocks["LAX"].Resources, (9-reserve+1)/2; got < want {
		t.Errorf("capital stock = %d, want at least %d from the depot", got, want)
	}
	if got, want := stocks["LBX"].Resources, (reserve+1)/2; got != want {
		t.Errorf("depot stock = %d, want its reserve %d conserved as %d", got, reserve, want)
	}
}

func TestWinterOrderWithoutGridDrawsOnTheCapitalGridDepotsOnly(t *testing.T) {
	// LBX is a depot of the capital's grid; LGX a depot of the isolated village's.
	state := winterGridState(t, "LCX", "LHX")
	for _, depot := range []models.TerritoryID{"LBX", "LGX"} {
		addInfrastructure(state, models.Infrastructure{ID: models.InfraID("D" + string(depot)), Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: depot})
		setTerritoryOwner(state, depot, "P1")
		setTerritoryResources(state, depot, 4)
	}
	validateTestState(t, state)

	ctx := newResolutionContext(cloneGameState(state), testBalance())
	sources := ctx.winterPaymentSources("P1", "LCX", false)
	if !slices.Contains(sources, "LBX") || slices.Contains(sources, "LGX") {
		t.Errorf("sources = %v, want the capital grid's depot LBX and not LGX", sources)
	}
	onGrid := ctx.winterPaymentSources("P1", "LHX", true)
	if !slices.Contains(onGrid, "LGX") || slices.Contains(onGrid, "LBX") {
		t.Errorf("sources on the grid of LHX = %v, want its depot LGX and not LBX", onGrid)
	}
}

func TestPreviewGridCarryFallsBackOnTheDebitedStockWhenTheGridNameIsUnknown(t *testing.T) {
	// An earlier line of the sheet can change the grids so that a debit names a
	// grid the start of the winter does not know: the debited stock still tells.
	state := winterGridState(t, "LCX")
	ctx := newResolutionContext(cloneGameState(state), testBalance())
	grids := ctx.winterGridEntryOf("P1").grids
	gridOfRoot := gridIndexByRoot(ctx.winterGridEntryOf("P1"))
	entry := &WinterLinePreview{
		Line: 1, Applied: true, Cost: 3,
		Order:  &models.WinterOrder{Type: models.WinterOrderTypeBuild},
		Debits: []StockDebit{{Territory: "LAX", Amount: 3, Grid: "ZZZ"}},
	}
	carried := make([]WinterGridCost, len(grids))
	previewGridCarry(ctx, "P1", entry, gridOfRoot, carried)
	if carried[0].Spent != 3 || len(carried[0].Lines) != 1 {
		t.Errorf("carried = %#v, want the 3 R of LAX counted on the capital's grid", carried)
	}
	if grid := previewLineGrid(ctx, "P1", entry, gridOfRoot); grid == nil || *grid != 0 {
		t.Errorf("line grid = %v, want 0", grid)
	}
}

func TestGridIsNamedByItsBestRankedNode(t *testing.T) {
	state := winterGridState(t, "LCX")
	addInfrastructure(state, models.Infrastructure{ID: "R1", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "LBX"})
	addInfrastructure(state, models.Infrastructure{ID: "R2", Type: models.InfraTypeVillage, Level: 1, Fortified: true, TerritoryID: "LDX"})
	addInfrastructure(state, models.Infrastructure{ID: "R3", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LEX"})
	addInfrastructure(state, models.Infrastructure{ID: "R4", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LFX"})
	addInfrastructure(state, models.Infrastructure{ID: "R5", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LGX"})
	for _, id := range []models.TerritoryID{"LBX", "LDX", "LEX", "LFX", "LGX", "LHX"} {
		setTerritoryOwner(state, id, "P1")
	}
	state.Fiefs = []models.Fief{{ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LFX", Territories: []models.TerritoryID{"LFX", "LGX", "LHX"}, OwnerID: "P1"}}
	validateTestState(t, state)
	ctx := newResolutionContext(cloneGameState(state), testBalance())

	for _, test := range []struct {
		nodes []models.TerritoryID
		want  models.TerritoryID
		why   string
	}{
		{[]models.TerritoryID{"LAX", "LBX", "LCX", "LDX", "LEX", "LFX"}, "LAX", "the capital of the player"},
		{[]models.TerritoryID{"LBX", "LCX", "LDX", "LEX", "LFX"}, "LFX", "the capital of a fief before a castle"},
		{[]models.TerritoryID{"LBX", "LCX", "LDX", "LEX"}, "LEX", "a castle before a fortified village"},
		{[]models.TerritoryID{"LBX", "LCX", "LDX"}, "LDX", "a fortified village before a village"},
		{[]models.TerritoryID{"LBX", "LCX"}, "LCX", "a village before a depot"},
		{[]models.TerritoryID{"LBX"}, "LBX", "a depot alone"},
	} {
		if got := ctx.gridRoot("P1", supplyGrid{nodes: test.nodes}); got != test.want {
			t.Errorf("root of %v = %s, want %s: %s", test.nodes, got, test.want, test.why)
		}
	}

	// Equal ranks: the smallest territory id, whatever the listing order.
	if got := ctx.gridRoot("P1", supplyGrid{nodes: []models.TerritoryID{"LGX", "LEX"}}); got != "LEX" {
		t.Errorf("root of two castles = %s, want the smaller id LEX", got)
	}
}
