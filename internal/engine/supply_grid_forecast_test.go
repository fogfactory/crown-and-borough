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
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LDX"})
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
		{Owner: "P1", Nodes: []models.TerritoryID{"LAX"}, Cells: []models.TerritoryID{"LAX"}, Links: []SupplyLink{}},
		{Owner: "P1", Nodes: []models.TerritoryID{"LDX"}, Cells: []models.TerritoryID{"LDX"}, Links: []SupplyLink{}},
	}
	if !reflect.DeepEqual(forecast.Grids, wantGrids) {
		t.Errorf("grids = %#v, want %#v", forecast.Grids, wantGrids)
	}
	if want := []SupplyCutLayer{{Owner: "P1", Node: "LCX", By: "P2", Neighbors: []models.TerritoryID{"LBX", "LDX"}}}; !reflect.DeepEqual(forecast.Cuts, want) {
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
	if line.Need != 4 || line.Missing != 2 {
		t.Errorf("need = %d, missing = %d, want 4 and 2: two rations in reach for a demand of 4", line.Need, line.Missing)
	}
	wantDraws := []SupplyDrawLayer{{Source: "LDX", Amount: 2, Path: []models.TerritoryID{"LDX", "LEX"}}}
	if !reflect.DeepEqual(line.Draws, wantDraws) {
		t.Errorf("draws = %#v, want %#v", line.Draws, wantDraws)
	}
	wantCuts := []SupplyCutLine{{Source: "LAX", At: "LCX", By: "P2", Path: []models.TerritoryID{"LAX", "LBX", "LCX", "LDX", "LEX"}}}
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

func TestForecastSupplyGridInWinterHasTheGridsOnly(t *testing.T) {
	state := testState(t, gridLine(3), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	state.Turn = 4
	state.Season = models.SeasonForTurn(state.Turn)
	validateTestState(t, state)

	famine, forecast := ForecastSupplyWith(state, testBalance(), nil, true)
	if famine != nil || forecast == nil {
		t.Fatalf("winter forecast = %v, %#v, want no famine risk and the grids", famine, forecast)
	}
	if len(forecast.Grids) != 1 || len(forecast.Lines) != 0 || len(forecast.Mills) != 0 {
		t.Errorf("winter grids = %#v, want the grid of LAX and no mill or line", forecast)
	}
	if _, grid := ForecastSupplyWith(state, testBalance(), nil, false); grid != nil {
		t.Errorf("winter forecast without layers = %#v, want nil", grid)
	}
}

func TestForecastSupplyGridListsInactiveLinks(t *testing.T) {
	state := testState(t, gridLine(4), nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LBX"})
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LCX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryOwner(state, "LBX", "P2")
	validateTestState(t, state)

	_, forecast := ForecastSupplyWith(state, testBalance(), nil, true)
	want := []SupplyLink{{A: "LAX", B: "LBX"}, {A: "LBX", B: "LCX"}}
	if forecast == nil || !reflect.DeepEqual(forecast.Inactive, want) {
		t.Errorf("inactive = %#v, want %#v: two players' nodes and a node toward a neutral settlement", forecast, want)
	}
}

func TestForecastSupplyGridDrawsALineForAnArmyWithoutNeed(t *testing.T) {
	state := testState(t, gridLine(3), []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LCX", Size: 1}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryResources(state, "LAX", 5)
	validateTestState(t, state)
	balance := testBalance()
	balance.RationTerrain[models.TerrainPlain] = 3

	_, forecast := ForecastSupplyWith(state, balance, nil, true)
	if forecast == nil {
		t.Fatal("forecast = nil")
	}
	var line SupplyLineLayer
	for _, candidate := range forecast.Lines {
		if candidate.Army == "LCX" {
			line = candidate
		}
	}
	want := []SupplyDrawLayer{{Source: "LAX", Path: []models.TerritoryID{"LAX", "LBX", "LCX"}}}
	if line.Need != 0 || line.Missing != 0 || !reflect.DeepEqual(line.Draws, want) {
		t.Errorf("line = %#v, want no need and a zero draw %#v", line, want)
	}
}

func TestForecastSupplyGridDropsLinksTheShorterOnesCover(t *testing.T) {
	state := testState(t, gridLine(3), nil)
	for index, id := range []models.TerritoryID{"LAX", "LBX", "LCX"} {
		addInfrastructure(state, models.Infrastructure{ID: models.InfraID("V" + string(rune('1'+index))), Type: models.InfraTypeVillage, Level: 1, TerritoryID: id})
		setTerritoryOwner(state, id, "P1")
	}
	validateTestState(t, state)

	_, forecast := ForecastSupplyWith(state, testBalance(), nil, true)
	want := []SupplyLink{{A: "LAX", B: "LBX"}, {A: "LBX", B: "LCX"}}
	if forecast == nil || len(forecast.Grids) != 1 || !reflect.DeepEqual(forecast.Grids[0].Links, want) {
		t.Errorf("grids = %#v, want the two short links and no LAX-LCX link over them", forecast)
	}
}

func TestForecastSupplyLineCutAcrossNeutralTerritory(t *testing.T) {
	// The village LAX reaches the army on LDX over two neutral territories, but a
	// P2 army stands on one of them: the line is cut.
	state := testState(t, gridLine(5), []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "LDX", Size: 3},
		{ID: "E1", OwnerID: "P2", TerritoryID: "LCX", Size: 1},
	})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryResources(state, "LAX", 6)
	validateTestState(t, state)

	_, forecast := ForecastSupplyWith(state, testBalance(), nil, true)
	for _, line := range forecast.Lines {
		if line.Army == "LDX" {
			if len(line.Cuts) != 1 || line.Cuts[0].At != "LCX" || line.Cuts[0].By != "P2" {
				t.Errorf("cuts = %#v, want the stock of LAX cut at LCX by P2", line.Cuts)
			}
			return
		}
	}
	t.Errorf("lines = %#v, want one for the army on LDX", forecast.Lines)
}

func TestForecastSupplyGridDrawsBothEquallyShortChains(t *testing.T) {
	// Two nodes joined by two chains of two steps, through BBB and through DDD.
	state := testState(t, []models.Territory{
		territory("AAA", "AAA", "BBB", "DDD"),
		territory("BBB", "BBB", "AAA", "CCC"),
		territory("CCC", "CCC", "BBB", "DDD"),
		territory("DDD", "DDD", "AAA", "CCC"),
	}, nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "CCC"})
	setTerritoryOwner(state, "AAA", "P1")
	setTerritoryOwner(state, "CCC", "P1")
	validateTestState(t, state)

	_, forecast := ForecastSupplyWith(state, testBalance(), nil, true)
	want := []SupplyLink{{A: "AAA", B: "CCC", Via: []models.TerritoryID{"BBB"}}, {A: "AAA", B: "CCC", Via: []models.TerritoryID{"DDD"}}}
	if forecast == nil || len(forecast.Grids) != 1 || !reflect.DeepEqual(forecast.Grids[0].Links, want) {
		t.Errorf("grids = %#v, want both chains drawn", forecast)
	}
}

func TestForecastSupplyLineListsWhatEachSourceGives(t *testing.T) {
	// An army of 3 (demand 4) between two villages that each have 2 R left once their own armies have eaten: 2 R from each, listed per source.
	state := testState(t, gridLine(3), []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LBX", Size: 3}})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LAX"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "LCX"})
	setTerritoryOwner(state, "LAX", "P1")
	setTerritoryOwner(state, "LCX", "P1")
	setTerritoryResources(state, "LAX", 2)
	setTerritoryResources(state, "LCX", 2)
	validateTestState(t, state)
	balance := testBalance()
	balance.RationTerrain[models.TerrainPlain] = 0

	_, forecast := ForecastSupplyWith(state, balance, nil, true)
	for _, line := range forecast.Lines {
		if line.Army != "LBX" {
			continue
		}
		given := map[models.TerritoryID]int{}
		for _, draw := range line.Draws {
			given[draw.Source] += draw.Amount
		}
		if line.Need != 4 || line.Missing != 0 || given["LAX"] != 2 || given["LCX"] != 2 || len(line.Draws) != 2 {
			t.Errorf("line = %#v, want a demand of 4 met by 2 R from LAX and 2 R from LCX", line)
		}
		return
	}
	t.Errorf("lines = %#v, want one for the army on LBX", forecast.Lines)
}
