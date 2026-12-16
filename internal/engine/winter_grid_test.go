package engine

import (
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
