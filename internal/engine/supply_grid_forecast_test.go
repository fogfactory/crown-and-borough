package engine

import (
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestForecastSupplyGridShowsCutAndLines(t *testing.T) {
	state := testState(t, gridLine(5), []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "LEX", Size: 3},
		{ID: "E1", OwnerID: "P2", TerritoryID: "LCX", Size: 1},
	})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "LAX"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "LAX",
		Territories: []models.TerritoryID{"LAX", "LBX", "LCX", "LDX", "LEX"}, OwnerID: "P1",
	}}
	setTerritoryResources(state, "LAX", 6)
	setTerritoryResources(state, "LDX", 1)
	validateTestState(t, state)
	balance := testBalance()
	balance.RationTerrain[models.TerrainPlain] = 0

	_, forecast := ForecastSupplyWith(state, balance, nil, true)
	if forecast == nil {
		t.Fatal("forecast = nil, want the layers of an action turn")
	}
	wantGrids := []SupplyGridLayer{
		{Owner: "P1", Nodes: []models.TerritoryID{"LAX", "LBX"}, Links: []SupplyLink{{A: "LAX", B: "LBX"}}},
		{Owner: "P1", Nodes: []models.TerritoryID{"LDX", "LEX"}, Links: []SupplyLink{{A: "LDX", B: "LEX"}}},
	}
	if !reflect.DeepEqual(forecast.Grids, wantGrids) {
		t.Errorf("grids = %#v, want %#v", forecast.Grids, wantGrids)
	}
	if want := []SupplyCutLayer{{Owner: "P1", Node: "LCX", By: "P2"}}; !reflect.DeepEqual(forecast.Cuts, want) {
		t.Errorf("cuts = %#v, want %#v", forecast.Cuts, want)
	}
	var line *SupplyLineLayer
	for index := range forecast.Lines {
		if forecast.Lines[index].Army == "LEX" {
			line = &forecast.Lines[index]
		}
	}
	if line == nil {
		t.Fatalf("lines = %#v, want one for the army on LEX", forecast.Lines)
	}
	wantDraws := []SupplyDrawLayer{{Source: "LDX", Amount: 1, Path: []models.TerritoryID{"LDX", "LEX"}}}
	if !reflect.DeepEqual(line.Draws, wantDraws) {
		t.Errorf("draws = %#v, want %#v", line.Draws, wantDraws)
	}
	wantCuts := []SupplyCutLine{{Source: "LAX", At: "LCX", Path: []models.TerritoryID{"LAX", "LBX", "LCX"}}}
	if !reflect.DeepEqual(line.Cuts, wantCuts) {
		t.Errorf("cuts = %#v, want %#v: the castle stock is cut off by the army on LCX", line.Cuts, wantCuts)
	}
}

func TestForecastSupplyGridListsMillDestinations(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("MIL", "MIL", models.TerrainPlain, "VIL"),
			supplyTerritory("VIL", "VIL", models.TerrainPlain, "MIL"),
		},
		nil,
	)
	setTerritoryOwner(state, "MIL", "P1")
	setTerritoryOwner(state, "VIL", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 2, TerritoryID: "MIL"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "VIL"})
	validateTestState(t, state)

	_, forecast := ForecastSupplyWith(state, testBalance(), nil, true)
	if want := []MillDestinationLayer{{Mill: "MIL", Destination: "VIL"}}; forecast == nil || !reflect.DeepEqual(forecast.Mills, want) {
		t.Errorf("mills = %#v, want %#v", forecast, want)
	}
}

func TestForecastSupplyGridIsNilInWinter(t *testing.T) {
	state := testState(t, gridLine(2), nil)
	state.Turn = 4
	state.Season = models.SeasonForTurn(state.Turn)
	if _, got := ForecastSupplyWith(state, testBalance(), nil, true); got != nil {
		t.Errorf("winter forecast = %#v, want nil", got)
	}
}
