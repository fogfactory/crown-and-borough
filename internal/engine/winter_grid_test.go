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
