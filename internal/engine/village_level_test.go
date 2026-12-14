package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// villageIncomeState builds a player owning AAA (castle capital) and BBB
// (village of the given level), both anchored under one fief.
func villageIncomeState(t *testing.T, level int) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{territory("AAA", "AAA", "BBB"), territory("BBB", "BBB", "AAA", "CCC"), territory("CCC", "CCC", "BBB")},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: level, TerritoryID: "BBB"})
	setCapital(state, "P1", "I1")
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA",
		Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}, OwnerID: "P1",
	}}
	validateTestState(t, state)
	return state
}

// TestVillageBonusIsFlat checks that a village of level 1 or more adds the
// village bonus once to its territory's rent, whatever its level, and a level 0
// village adds nothing.
func TestVillageBonusIsFlat(t *testing.T) {
	balance := testBalance()
	balance.VillageBonus = 2
	for level, want := range map[int]int{0: 4, 1: 6, 2: 6, 3: 6} {
		// Three territories at seigneurial_rent 1, the fief capital bonus (1)
		// and, from level 1, the village bonus (2).
		state := villageIncomeState(t, level)
		resolution, err := Resolve(state, balance)
		if err != nil {
			t.Fatalf("level %d: Resolve: %v", level, err)
		}
		event := incomeEventFor(t, resolution.Events, "P1", "AAA")
		wantVillages := min(level, 1)
		if event.Production != want || event.VillageCount != wantVillages {
			t.Errorf("level %d: income event = %#v, want %d R and %d village", level, event, want, wantVillages)
		}
		forecast := ForecastTerritoryIncome(villageIncomeState(t, level), balance)
		wantBBB := 1 + 2*wantVillages
		if got := forecast["BBB"].Amount; got != wantBBB {
			t.Errorf("level %d: BBB forecast = %d, want %d", level, got, wantBBB)
		}
	}
}

func TestLevelZeroVillageProducesNothing(t *testing.T) {
	t.Run("controlled village yields only territory income", func(t *testing.T) {
		resolution, err := Resolve(villageIncomeState(t, 0), testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if got := incomeEventFor(t, resolution.Events, "P1", "AAA").Production; got != 4 {
			t.Errorf("income = %d, want 4 (rent and capital bonus only)", got)
		}
	})

	t.Run("neutral village stores nothing, a leveled one stores per level", func(t *testing.T) {
		for level, want := range map[int]int{0: 0, 1: 1, 3: 3} {
			state := testState(t,
				[]models.Territory{
					supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
					supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
				},
				[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 1}},
			)
			addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: level, TerritoryID: "AAA"})
			validateTestState(t, state)
			resolution, err := Resolve(state, testBalance())
			if err != nil {
				t.Fatalf("level %d: Resolve: %v", level, err)
			}
			if got := resolution.State.TerritoryStates["AAA"].Resources; got != want {
				t.Errorf("level %d: neutral village stock = %d, want %d", level, got, want)
			}
		}
	})
}

func TestLevelZeroVillageKeepsItsStockAndWinterConservation(t *testing.T) {
	state := winterTestState(t,
		[]models.Territory{territory("AAA", "AAA", "BBB"), territory("BBB", "BBB", "AAA")},
		nil,
	)
	setTerritoryOwner(state, "BBB", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 0, TerritoryID: "BBB"})
	setCapital(state, "P1", "I1")
	setTerritoryResources(state, "BBB", 10)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	// A level-0 village is no node: it repatriates nothing and keeps its stock, halved.
	if got := resolution.State.TerritoryStates["BBB"].Resources; got != 5 {
		t.Errorf("level-0 village stock = %d, want ceil(10/2) = 5", got)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
		t.Errorf("capital stock = %d, want nothing repatriated from the level-0 village", got)
	}
}
