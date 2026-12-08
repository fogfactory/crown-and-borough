package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// TestForecastFamineRiskFlagsIsolatedArmy covers the issue's first hotseat
// scenario: an army with no supply source at all within reach is flagged at
// risk, with its estimated ration shortfall as the deficit.
func TestForecastFamineRiskFlagsIsolatedArmy(t *testing.T) {
	state := testState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	validateTestState(t, state)

	forecasts := ForecastFamineRisk(state, testBalance())
	forecast := forecasts["P1"]
	// armyCost(2, 2) = 2, mountain terrain rations = 1: with no reachable
	// source at all, A1 draws nothing from the network (net consumption 0)
	// and starves outright for the full remaining demand of 1.
	if forecast.NetConsumption != 0 || len(forecast.ArmiesAtRisk) != 1 {
		t.Fatalf("forecast = %#v, want A1 flagged at risk", forecast)
	}
	risk := forecast.ArmiesAtRisk[0]
	if risk.ArmyID != "A1" || risk.TerritoryID != "AAA" || risk.Size != 2 || risk.Deficit != 1 {
		t.Errorf("risk = %#v, want A1 at AAA with a deficit of 1", risk)
	}
}

// TestForecastFamineRiskNoRiskWithSufficientLocalProduction covers the
// issue's second hotseat scenario: an army whose own territory produces
// enough rations is never flagged, and contributes nothing to the projected
// consumption since none of its demand is drawn from stock or the network.
func TestForecastFamineRiskNoRiskWithSufficientLocalProduction(t *testing.T) {
	state := testState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainPlain)},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	validateTestState(t, state)

	forecasts := ForecastFamineRisk(state, testBalance())
	forecast := forecasts["P1"]
	// armyCost(1, 2) = 1, plain terrain rations = 3, well above demand: 0 is
	// drawn from stock or the network.
	if forecast.NetConsumption != 0 || len(forecast.ArmiesAtRisk) != 0 || len(forecast.Consumers) != 0 {
		t.Fatalf("forecast = %#v, want no army at risk and no consumer", forecast)
	}
}

// TestForecastFamineRiskCountsReachableUncontestedSource checks that an
// army short on local production is not flagged when it is the only one
// drawing on a controlled source that covers its remaining deficit.
func TestForecastFamineRiskCountsReachableUncontestedSource(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3}},
	)
	setTerritoryOwner(state, "BBB", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	setTerritoryResources(state, "BBB", 5)
	validateTestState(t, state)

	balance := testBalance()
	// Zeroed so territory/village income does not perturb BBB's stock: this
	// test is about reachable-source coverage, not income.
	balance.SeigneurialRent = 0
	balance.OccupationIncome = 0
	balance.VillageBonus = 0
	balance.FiefCapitalBonus = 0
	balance.VillageProduction = 0

	forecasts := ForecastFamineRisk(state, balance)
	forecast := forecasts["P1"]
	// armyCost(3, 2) = 4, mountain terrain rations = 1: the remaining 3 is
	// what will be drawn from BBB's banked stock (5), reachable within
	// supply range, so it is not a deficit.
	if forecast.NetConsumption != 3 || len(forecast.ArmiesAtRisk) != 0 {
		t.Fatalf("forecast = %#v, want A1 covered by BBB's reachable stock", forecast)
	}
	want := ArmyConsumption{ArmyID: "A1", TerritoryID: "AAA", Size: 3, Rations: 3}
	if len(forecast.Consumers) != 1 || forecast.Consumers[0] != want {
		t.Errorf("consumers = %#v, want [%#v]", forecast.Consumers, want)
	}
}

// TestForecastFamineRiskCountsProductionOfThisTurn checks that the forecast
// credits the village's production of the turn to its stock before the
// allocation, as the resolution does: BBB holds nothing yet, and the army is
// fed only by what the village produces at the end of the turn.
func TestForecastFamineRiskCountsProductionOfThisTurn(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3}},
	)
	setTerritoryOwner(state, "BBB", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	setTerritoryResources(state, "BBB", 0)
	validateTestState(t, state)

	balance := testBalance()
	balance.SeigneurialRent = 0
	balance.OccupationIncome = 0
	balance.VillageBonus = 0
	balance.FiefCapitalBonus = 0
	balance.VillageProduction = 0
	if forecast := ForecastFamineRisk(state, balance)["P1"]; len(forecast.ArmiesAtRisk) != 1 {
		t.Fatalf("without production forecast = %#v, want A1 at risk", forecast)
	}

	balance.VillageProduction = 5
	forecast := ForecastFamineRisk(state, balance)["P1"]
	if len(forecast.ArmiesAtRisk) != 0 || forecast.NetConsumption != 3 {
		t.Fatalf("forecast = %#v, want A1 fed by the village's production of the turn", forecast)
	}
}

// TestForecastFamineRiskFlagsSharedSourceContention checks that when two
// armies each reach the same source, and each looks fine considered alone,
// but the source cannot feed both, at least one of them is correctly
// flagged: the forecast must not silently under-report the risk by crediting
// the same stock to every claimant.
func TestForecastFamineRiskFlagsSharedSourceContention(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "CCC"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainMountain, "AAA", "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3},
			{ID: "A2", OwnerID: "P1", TerritoryID: "BBB", Size: 3},
		},
	)
	setTerritoryOwner(state, "CCC", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "CCC"})
	setTerritoryResources(state, "CCC", 3)
	validateTestState(t, state)

	balance := testBalance()
	balance.SeigneurialRent = 0
	balance.OccupationIncome = 0
	balance.VillageBonus = 0
	balance.FiefCapitalBonus = 0
	balance.VillageProduction = 0

	forecasts := ForecastFamineRisk(state, balance)
	forecast := forecasts["P1"]
	// armyCost(3, 2) = 4, mountain terrain rations = 1: each army needs 3
	// from the network. Considered alone, either looks covered by CCC's
	// stock of 3 - but together they need 6, CCC's stock only covers 3, and
	// the tie-break (equal distance and size, descending trigram) picks BBB
	// to starve first.
	if forecast.NetConsumption != 3 || len(forecast.ArmiesAtRisk) != 1 {
		t.Fatalf("forecast = %#v, want exactly one army flagged", forecast)
	}
	risk := forecast.ArmiesAtRisk[0]
	if risk.ArmyID != "A2" || risk.TerritoryID != "BBB" || risk.Deficit != 3 {
		t.Errorf("risk = %#v, want A2 at BBB with a deficit of 3", risk)
	}
}

// TestForecastFamineRiskReflectsScheduledCalamities checks that the forecast
// uses the ration production a bad harvest calamity already scheduled for the
// current season and region suppresses.
func TestForecastFamineRiskReflectsScheduledCalamities(t *testing.T) {
	state := effectTestState()
	army := models.Army{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}
	state.Armies = append(state.Armies, army)
	territoryState := state.TerritoryStates["AAA"]
	armyID := army.ID
	territoryState.Army = &armyID
	state.TerritoryStates["AAA"] = territoryState
	state.NextArmyID = nextArmyID(state.Armies)
	setCurrentCalamity(state, models.CardKindFamine, "AAA")

	forecasts := ForecastFamineRisk(state, testBalance())
	forecast := forecasts["P1"]
	// AAA is plain terrain (rations = 3), well above the size-1 army's
	// demand (1) in a normal season: the bad harvest suppresses it, so the
	// army's ration is drawn from stock or the network (or starves).
	if forecast.NetConsumption == 0 && len(forecast.ArmiesAtRisk) == 0 {
		t.Fatalf("forecast = %#v, want the suppressed ration production to show up", forecast)
	}
	if got := state.TerritoryStates["AAA"].Resources; got != 0 {
		t.Errorf("input state was mutated: AAA stock = %d, want 0", got)
	}
}

// TestForecastFamineRiskNilInWinter checks that the forecast is never
// computed in winter, since ravitaillement itself never happens then.
func TestForecastFamineRiskNilInWinter(t *testing.T) {
	state := winterTestState(t, []models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	validateTestState(t, state)

	if forecasts := ForecastFamineRisk(state, testBalance()); forecasts != nil {
		t.Fatalf("forecasts = %#v, want nil in winter", forecasts)
	}
}
