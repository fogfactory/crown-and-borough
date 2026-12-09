package api

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/models/modelstest"
)

func TestProjectStateMatchesStateContract(t *testing.T) {
	state := projectTestState()
	view := projectState(state, assetgen.Balance{})

	if view.Turn != state.Turn || view.Season != state.Season {
		t.Errorf("view metadata = %d/%s, want %d/%s", view.Turn, view.Season, state.Turn, state.Season)
	}
	if got := view.Players[0].CapitalTerritory; got == nil || *got != "ROS" {
		t.Errorf("P1 capital territory = %v, want ROS", got)
	}
	if got := view.Players[1].CapitalTerritory; got != nil {
		t.Errorf("P2 capital territory = %v, want nil", got)
	}
	if len(view.Territories) != len(state.Territories) {
		t.Fatalf("view territories = %d, want %d", len(view.Territories), len(state.Territories))
	}
	for index, territory := range state.Territories {
		if view.Territories[index].ID != territory.ID {
			t.Errorf("territory %d = %s, want %s", index, view.Territories[index].ID, territory.ID)
		}
	}
	if got := view.Territories[0]; got.Owner == nil || *got.Owner != "P1" || got.Resources != 3 {
		t.Errorf("AAA view = %+v, want P1 with 3 resources", got)
	}
	if got := view.Territories[0].Army; got == nil || got.Owner != "P1" || got.Size != 1 || got.Chain == nil {
		t.Errorf("AAA army = %#v, want owner P1, size 1, and a chain", got)
	} else {
		want := &ChainView{
			Noble:        "HUG",
			CurrentIndex: 1,
			Orders: []OrderView{
				{Type: models.OrderTypeAttack, Position: "ROS", Targets: []models.TerritoryID{"BOI"}, Liaison: models.LiaisonModeSingle},
				{Type: models.OrderTypeManeuver, Position: "BOI", Targets: []models.TerritoryID{"BOI"}, Counts: []int{1}, NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BOI": {"HUG"}}, Legs: []ManeuverLegView{{Target: "BOI", Troops: 1, Nobles: []models.NobleCode{"HUG"}, CarriesChain: true}}, Liaison: models.LiaisonModeLoop},
			},
		}
		if !reflect.DeepEqual(got.Chain, want) {
			t.Errorf("AAA chain = %#v, want %#v", got.Chain, want)
		}
	}
	if got := view.Territories[1].Army; got == nil || got.Chain != nil {
		t.Errorf("BBB army = %#v, want an army with chain nil", got)
	}
	if view.Territories[2].Army != nil {
		t.Errorf("CCC army = %#v, want nil", view.Territories[2].Army)
	}
	if got := view.Territories[0].Infrastructures; !reflect.DeepEqual(got, []InfraView{{Type: models.InfraTypeCastle, Level: 1}}) {
		t.Errorf("AAA infrastructure = %#v, want nested castle", got)
	}
	if len(view.Nobles) != 1 || !reflect.DeepEqual(view.Nobles[0], NobleView{ID: "N1", Code: "HUG", Name: "Sieur Hugues de Rosemont", FirstName: "Hugues", Owner: "P1", Location: "ROS", Status: models.NobleStatusFree, Sex: models.SexMale}) {
		t.Errorf("nobles = %#v, want N1", view.Nobles)
	}

	data, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal StateView: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("unmarshal StateView document: %v", err)
	}
	assertStateJSONTypes(t, document)
	var decoded StateView
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal StateView: %v", err)
	}
	if !reflect.DeepEqual(decoded, view) {
		t.Errorf("StateView JSON round trip = %#v, want %#v", decoded, view)
	}
}

// TestProjectStateFiefs verifies that a fief is addressed by its capital's
// trigram and its titleholder by their code, with no internal fief id exposed
// (titres.md, #194).
func TestProjectStateFiefs(t *testing.T) {
	state := projectTestState()
	holder := models.NobleID("N1")
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "ROS",
		Territories: []models.TerritoryID{"ROS", "BRU", "FOU"}, OwnerID: "P1", HolderNobleID: &holder,
	}}
	view := projectState(state, assetgen.Balance{})
	if len(view.Fiefs) != 1 {
		t.Fatalf("fiefs = %#v, want 1", view.Fiefs)
	}
	fief := view.Fiefs[0]
	if fief.Capital != "ROS" || fief.Title != models.FiefTitleBarony || fief.Owner != "P1" {
		t.Errorf("fief = %#v", fief)
	}
	if fief.Holder == nil || *fief.Holder != "HUG" {
		t.Errorf("fief holder = %v, want HUG", fief.Holder)
	}
	if got, want := fief.Territories, []models.TerritoryID{"ROS", "BRU", "FOU"}; !reflect.DeepEqual(got, want) {
		t.Errorf("fief territories = %#v, want %#v", got, want)
	}
	data, err := json.Marshal(view.Fiefs)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), `"id"`) || strings.Contains(string(data), "F1") {
		t.Errorf("fief JSON %s leaks the internal fief id", data)
	}
}

// TestProjectStateFiefVacant verifies that a vacant fief (no titleholder)
// omits the holder field instead of returning a null or empty code.
func TestProjectStateFiefVacant(t *testing.T) {
	state := projectTestState()
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "ROS",
		Territories: []models.TerritoryID{"ROS", "BRU", "FOU"}, OwnerID: "P1",
	}}
	view := projectState(state, assetgen.Balance{})
	if len(view.Fiefs) != 1 || view.Fiefs[0].Holder != nil {
		t.Fatalf("fiefs = %#v, want a vacant fief with no holder", view.Fiefs)
	}
	data, err := json.Marshal(view.Fiefs[0])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), "holder") {
		t.Errorf("vacant fief JSON %s should omit holder", data)
	}
}

func TestProjectStateNesting(t *testing.T) {
	state := projectTestState()
	view := projectState(state, assetgen.Balance{})

	viewByID := make(map[models.TerritoryID]TerritoryView, len(view.Territories))
	for _, territory := range view.Territories {
		viewByID[territory.ID] = territory
	}
	for _, army := range state.Armies {
		projected := viewByID[army.TerritoryID].Army
		if projected == nil || projected.Owner != army.OwnerID || projected.Size != army.Size {
			t.Errorf("army %s is not nested in %s as owner %s size %d", army.ID, army.TerritoryID, army.OwnerID, army.Size)
		}
	}
	for _, infrastructure := range state.Infrastructures {
		found := false
		for _, projected := range viewByID[infrastructure.TerritoryID].Infrastructures {
			if projected.Type == infrastructure.Type && projected.Level == infrastructure.Level {
				found = true
			}
		}
		if !found {
			t.Errorf("infrastructure %s is not nested in %s", infrastructure.ID, infrastructure.TerritoryID)
		}
	}
}

func TestProjectStateProjectsMillProductionAndDestination(t *testing.T) {
	p1 := models.PlayerID("P1")
	state := &models.GameState{
		ID:     "state-view-mill",
		Seed:   "state-view-mill",
		Turn:   5,
		Season: models.SeasonSpring,
		Players: []models.Player{
			{ID: p1, Name: "Hugues", Color: "#a84632", CapitalCastleID: ptrInfraID("I1")},
		},
		Territories: []models.Territory{
			{ID: "CAS", Name: "Castellan", Terrain: models.TerrainPlain, Borders: modelstest.PlainBorders("MIL")},
			{ID: "MIL", Name: "Moulinet", Terrain: models.TerrainPlain, Borders: modelstest.PlainBorders("CAS")},
		},
		NextChainID: 1,
		NextArmyID:  2,
		Infrastructures: []models.Infrastructure{
			{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CAS"},
			{ID: "I2", Type: models.InfraTypeMill, Level: 2, TerritoryID: "MIL"},
		},
		// P1's army holds MIL: outside every fief and capital, a mill only
		// produces while occupied (#215).
		Armies: []models.Army{{ID: "A1", OwnerID: p1, TerritoryID: "MIL", Size: 1}},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{
			"CAS": {Infrastructures: ptrInfraID("I1")},
			"MIL": {Infrastructures: ptrInfraID("I2"), Army: ptrArmyID("A1")},
		},
	}
	if err := state.Validate(); err != nil {
		t.Fatalf("invalid fixture: %v", err)
	}

	view := projectState(state, assetgen.Balance{MillProduction: 1, SupplyRange: 3})

	viewByID := make(map[models.TerritoryID]TerritoryView, len(view.Territories))
	for _, territory := range view.Territories {
		viewByID[territory.ID] = territory
	}
	mill := viewByID["MIL"]
	if mill.MillProduction != 2 {
		t.Errorf("mill production = %d, want 2 (its level, no weather effect)", mill.MillProduction)
	}
	if mill.MillDestination == nil || *mill.MillDestination != "CAS" {
		t.Errorf("mill destination = %v, want CAS", mill.MillDestination)
	}
	if castle := viewByID["CAS"]; castle.MillProduction != 0 || castle.MillDestination != nil {
		t.Errorf("castle mill projection = %+v, want zero value (only the mill's own territory carries it)", castle)
	}
	if view.SupplyGrid == nil {
		t.Fatal("supplyGrid = nil, want the layers of an action turn")
	}
	if want := []engine.MillDestinationLayer{{Mill: "MIL", Destination: "CAS"}}; !reflect.DeepEqual(view.SupplyGrid.Mills, want) {
		t.Errorf("supplyGrid mills = %#v, want %#v", view.SupplyGrid.Mills, want)
	}
	if len(view.SupplyGrid.Grids) != 1 || view.SupplyGrid.Grids[0].Owner != p1 || !reflect.DeepEqual(view.SupplyGrid.Grids[0].Nodes, []models.TerritoryID{"CAS"}) {
		t.Errorf("supplyGrid grids = %#v, want P1's grid on its castle", view.SupplyGrid.Grids)
	}
	body, err := json.Marshal(view.SupplyGrid)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"grids"`, `"cuts"`, `"mills"`, `"lines"`, `"links"`, `"nodes"`} {
		if !strings.Contains(string(body), key) {
			t.Errorf("supplyGrid JSON %s lacks %s", body, key)
		}
	}
}

func TestProjectStateSupplyGridInWinterHasNoMillNorLine(t *testing.T) {
	state := &models.GameState{ID: "grid-winter", Seed: "grid-winter", Turn: 4, Season: models.SeasonWinter}
	view := projectState(state, assetgen.Balance{SupplyRange: 3})
	if view.SupplyGrid == nil {
		t.Fatal("winter supplyGrid = nil, want the grids of the winter")
	}
	if len(view.SupplyGrid.Mills) != 0 || len(view.SupplyGrid.Lines) != 0 {
		t.Errorf("winter supplyGrid = %#v, want no mill destination and no supply line", view.SupplyGrid)
	}
}

func TestProjectOrderExposesTransferPath(t *testing.T) {
	order := models.Order{Type: models.OrderTypeTransfer, PositionID: "AAA", Amount: 2}
	path := []models.TerritoryID{"AAA", "BBB", "CCC"}
	view := projectOrder(order, nil, path)
	if !reflect.DeepEqual(view.Path, path) {
		t.Errorf("path = %v, want %v", view.Path, path)
	}
	body, _ := json.Marshal(view)
	if !strings.Contains(string(body), `"path":["AAA","BBB","CCC"]`) {
		t.Errorf("order JSON = %s, want the path", body)
	}
	if body, _ := json.Marshal(projectOrder(order, nil, nil)); strings.Contains(string(body), "path") {
		t.Errorf("order JSON = %s, want no path without a route", body)
	}
}

func TestProjectStateOmitsUnavailableCapital(t *testing.T) {
	state := projectTestState()
	missingCapitalID := models.InfraID("missing")
	state.Players[0].CapitalCastleID = &missingCapitalID

	view := projectState(state, assetgen.Balance{})
	if got := view.Players[0].CapitalTerritory; got != nil {
		t.Errorf("unavailable capital territory = %v, want nil", got)
	}

	data, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal StateView: %v", err)
	}
	var document struct {
		Players []map[string]any `json:"players"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("unmarshal StateView document: %v", err)
	}
	if _, exists := document.Players[0]["capitalTerritory"]; exists {
		t.Error("unavailable capital must be omitted from the JSON view")
	}
}

func projectTestState() *models.GameState {
	p1 := models.PlayerID("P1")
	p2 := models.PlayerID("P2")
	capitalID := models.InfraID("I1")
	state := &models.GameState{
		ID:     "state-view",
		Seed:   "state-view",
		Turn:   5,
		Season: models.SeasonSpring,
		Players: []models.Player{
			{ID: p1, Name: "Hugues", Color: "#a84632", CapitalCastleID: &capitalID},
			{ID: p2, Name: "Aliénor", Color: "#2d5f9e"},
		},
		Territories: []models.Territory{
			{ID: "ROS", Name: "Rosemont", Terrain: models.TerrainPlain, Borders: modelstest.PlainBorders("BOI", "FOU")},
			{ID: "BOI", Name: "Boisclair", Terrain: models.TerrainForest, Borders: modelstest.PlainBorders("ROS", "BRU")},
			{ID: "BRU", Name: "Bruyères", Terrain: models.TerrainHill, Borders: modelstest.PlainBorders("BOI", "FOU")},
			{ID: "FOU", Name: "Fougères", Terrain: models.TerrainSwamp, Borders: modelstest.PlainBorders("BRU", "ROS")},
		},
		Nobles: []models.Noble{
			{ID: "N1", Sex: models.SexMale, Code: "HUG", Name: "Hugues de Rosemont", OwnerID: p1, LocationID: "ROS", Status: models.NobleStatusFree},
		},
		Armies: []models.Army{
			{ID: "A1", OwnerID: p1, TerritoryID: "ROS", Size: 1, ChainID: ptrChainID("C1")},
			{ID: "A2", OwnerID: p2, TerritoryID: "BOI", Size: 2},
		},
		Chains: []models.Chain{{
			ID: "C1", NobleID: "N1", ArmyID: "A1", CurrentIndex: 1,
			Orders: []models.Order{
				{ID: "O1", Type: models.OrderTypeAttack, ArmyID: "A1", PositionID: "ROS", TargetIDs: []models.TerritoryID{"BOI"}, Liaison: models.LiaisonModeSingle},
				{ID: "O2", Type: models.OrderTypeManeuver, ArmyID: "A1", PositionID: "BOI", TargetIDs: []models.TerritoryID{"BOI"}, Counts: []int{1}, NobleAssignments: map[models.TerritoryID][]models.NobleCode{"BOI": {"HUG"}}, Liaison: models.LiaisonModeLoop},
			},
		}},
		NextChainID: 2,
		NextArmyID:  3,
		Infrastructures: []models.Infrastructure{
			{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "ROS"},
			{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "FOU"},
		},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{
			"ROS": {Resources: 3, Army: ptrArmyID("A1"), Infrastructures: ptrInfraID("I1")},
			"BOI": {Resources: 0, Army: ptrArmyID("A2")},
			"BRU": {Resources: 0},
			"FOU": {Resources: 0, Infrastructures: ptrInfraID("I2")},
		},
	}
	if err := state.Validate(); err != nil {
		panic(err)
	}
	return state
}

func ptrArmyID(id string) *models.ArmyID {
	armyID := models.ArmyID(id)
	return &armyID
}

func ptrInfraID(id string) *models.InfraID {
	infrastructureID := models.InfraID(id)
	return &infrastructureID
}

func ptrChainID(id string) *models.ChainID {
	chainID := models.ChainID(id)
	return &chainID
}

func assertStateJSONTypes(t *testing.T, document map[string]any) {
	t.Helper()
	if _, ok := document["turn"].(float64); !ok {
		t.Errorf("turn JSON type = %T, want number", document["turn"])
	}
	if _, ok := document["season"].(string); !ok {
		t.Errorf("season JSON type = %T, want string", document["season"])
	}
	territories, ok := document["territories"].([]any)
	if !ok || len(territories) == 0 {
		t.Fatalf("territories JSON = %#v, want non-empty array", document["territories"])
	}
	territory, ok := territories[0].(map[string]any)
	if !ok {
		t.Fatalf("first territory JSON = %#v, want object", territories[0])
	}
	if id, ok := territory["id"].(string); !ok || !territoryTrigram.MatchString(id) {
		t.Errorf("first territory id JSON = %#v, want a canonical trigram", territory["id"])
	}
	if _, hasCode := territory["code"]; hasCode {
		t.Error("territory JSON must not expose a duplicate code field")
	}
	for index, rawTerritory := range territories {
		candidate, ok := rawTerritory.(map[string]any)
		if !ok {
			t.Errorf("territory %d JSON = %#v, want object", index, rawTerritory)
			continue
		}
		if id, ok := candidate["id"].(string); !ok || !territoryTrigram.MatchString(id) {
			t.Errorf("territory %d id JSON = %#v, want a canonical trigram", index, candidate["id"])
		}
		if _, hasCode := candidate["code"]; hasCode {
			t.Errorf("territory %d JSON exposes a duplicate code field", index)
		}
	}
	army, ok := territory["army"].(map[string]any)
	if !ok {
		t.Errorf("army JSON type = %T, want object", territory["army"])
	} else {
		if _, hasID := army["id"]; hasID {
			t.Error("army JSON must not expose its internal id")
		}
		if _, ok := army["owner"].(string); !ok {
			t.Errorf("army owner JSON type = %T, want string", army["owner"])
		}
		if _, ok := army["size"].(float64); !ok {
			t.Errorf("army size JSON type = %T, want number", army["size"])
		}
		chain, ok := army["chain"].(map[string]any)
		if !ok {
			t.Errorf("army chain JSON type = %T, want object", army["chain"])
		} else {
			if _, hasID := chain["id"]; hasID {
				t.Error("chain JSON must not expose its internal id")
			}
			if _, hasArmy := chain["army"]; hasArmy {
				t.Error("chain JSON must not expose its internal army id")
			}
			if _, ok := chain["noble"].(string); !ok {
				t.Errorf("chain noble JSON type = %T, want string", chain["noble"])
			}
			if _, ok := chain["currentIndex"].(float64); !ok {
				t.Errorf("chain currentIndex JSON type = %T, want number", chain["currentIndex"])
			}
			orders, ok := chain["orders"].([]any)
			if !ok || len(orders) == 0 {
				t.Errorf("chain orders JSON = %#v, want non-empty array", chain["orders"])
			} else if first, ok := orders[0].(map[string]any); !ok {
				t.Errorf("first chain order JSON = %#v, want object", orders[0])
			} else if _, hasID := first["id"]; hasID {
				t.Error("chain order JSON must not expose its internal id")
			}
		}
	}
	if _, ok := territory["infrastructures"].([]any); !ok {
		t.Errorf("infrastructures JSON type = %T, want array", territory["infrastructures"])
	}
	for _, rawTerritory := range territories {
		candidate, ok := rawTerritory.(map[string]any)
		if !ok {
			continue
		}
		if candidate["id"] == "BRU" && candidate["army"] != nil {
			t.Errorf("BRU army JSON = %#v, want null", candidate["army"])
		}
		if candidate["id"] == "BOI" {
			army, ok := candidate["army"].(map[string]any)
			if !ok {
				t.Errorf("BOI army JSON = %#v, want object", candidate["army"])
			} else if army["chain"] != nil {
				t.Errorf("BOI chain JSON = %#v, want null", army["chain"])
			}
		}
	}
	nobles, ok := document["nobles"].([]any)
	if !ok || len(nobles) != 1 {
		t.Errorf("nobles JSON = %#v, want one-item array", document["nobles"])
	} else if noble, ok := nobles[0].(map[string]any); !ok {
		t.Errorf("first noble JSON = %#v, want object", nobles[0])
	} else {
		if _, ok := noble["code"].(string); !ok {
			t.Errorf("noble code JSON type = %T, want string", noble["code"])
		}
		if _, ok := noble["status"].(string); !ok {
			t.Errorf("noble status JSON type = %T, want string", noble["status"])
		}
	}
}

// An active marriage shows on both spouses as their spouse's code, with the
// sex the client needs to word "Époux de" / "Épouse de"; a widowed noble no
// longer shows one.
func TestProjectStateNobleSpouse(t *testing.T) {
	state := projectTestState()
	state.Nobles = []models.Noble{
		{ID: "N1", Code: "JEA", Name: "Jean", Sex: models.SexMale, OwnerID: "P1", LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N2", Code: "ANN", Name: "Anne", Sex: models.SexFemale, OwnerID: "P2", LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N3", Code: "EVE", Name: "Eve", Sex: models.SexFemale, OwnerID: "P2", LocationID: "ROS", Status: models.NobleStatusFree},
	}
	state.RemovedNobles = nil
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N2", Turn: 1}}
	view := projectState(state, assetgen.Balance{})
	byCode := map[models.NobleCode]NobleView{}
	for _, noble := range view.Nobles {
		byCode[noble.Code] = noble
	}
	if got := byCode["JEA"].Spouse; got == nil || *got != "ANN" || byCode["JEA"].Sex != models.SexMale {
		t.Errorf("JEA = %#v, want husband of ANN", byCode["JEA"])
	}
	if got := byCode["ANN"].Spouse; got == nil || *got != "JEA" || byCode["ANN"].Sex != models.SexFemale {
		t.Errorf("ANN = %#v, want wife of JEA", byCode["ANN"])
	}
	if byCode["EVE"].Spouse != nil {
		t.Errorf("EVE = %#v, want no spouse", byCode["EVE"])
	}
	state.Nobles = state.Nobles[1:]
	state.RemovedNobles = []models.RemovedNoble{{ID: "N1", Code: "JEA", Name: "Jean", Sex: models.SexMale, OwnerID: "P1", Cause: models.DeathCauseNatural, Turn: 1}}
	view = projectState(state, assetgen.Balance{})
	for _, noble := range view.Nobles {
		if noble.Spouse != nil {
			t.Errorf("%s = %#v, want no spouse once widowed", noble.Code, noble)
		}
	}
}

// The projection exposes each player's line of succession and, for every
// marriage, its category, weight and the houses it is the active head of.
func TestProjectStateLineageAndMarriageCategory(t *testing.T) {
	state := projectTestState()
	state.Nobles = []models.Noble{
		{ID: "N2", Code: "ANN", Name: "Anne", Sex: models.SexFemale, OwnerID: "P2", LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N1", Code: "JEA", Name: "Jean", Sex: models.SexMale, OwnerID: "P1", LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N3", Code: "EVE", Name: "Eve", Sex: models.SexFemale, OwnerID: "P2", LocationID: "ROS", Status: models.NobleStatusFree},
	}
	state.RemovedNobles = nil
	state.Fiefs = nil
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N2", Turn: 1}}
	balance := assetgen.Balance{Alliance: assetgen.AllianceBalance{SuccessionRanks: []int{3, 2, 1}}}
	view := projectState(state, balance)

	for _, player := range view.Players {
		if player.ID == "P2" && (len(player.Succession) != 2 || player.Succession[0] != "ANN" || player.Succession[1] != "EVE") {
			t.Errorf("P2 succession = %v, want [ANN EVE]", player.Succession)
		}
	}
	if len(view.Marriages) != 1 {
		t.Fatalf("marriages = %d, want 1", len(view.Marriages))
	}
	marriage := view.Marriages[0]
	if !marriage.Active || marriage.Category != engine.AllianceHead || marriage.Weight != 3 || len(marriage.ActiveHeadFor) != 2 {
		t.Errorf("marriage = %#v, want an active head marriage of weight 3, active head for both houses", marriage)
	}
}

// A head marriage names the marriage that would replace it as active head,
// and claims are exposed with their rank among the claims on the same target.
func TestProjectStateHeadSuccessorAndClaims(t *testing.T) {
	state := projectTestState()
	state.Nobles = []models.Noble{
		{ID: "N1", Code: "JEA", Name: "Jean", Sex: models.SexMale, OwnerID: "P1", LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N2", Code: "ANN", Name: "Anne", Sex: models.SexFemale, OwnerID: "P2", LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N3", Code: "EVE", Name: "Eve", Sex: models.SexFemale, OwnerID: "P2", LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N4", Code: "LUC", Name: "Luc", Sex: models.SexMale, OwnerID: "P1", LocationID: "ROS", Status: models.NobleStatusFree},
	}
	state.RemovedNobles = nil
	state.Fiefs = nil
	state.Turn = 5
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N2", Turn: 1}, {NobleA: "N4", NobleB: "N3", Turn: 2}}
	state.Claims = []models.Claim{{Heir: "N4", Target: "N2", Spouse: "N1", Turn: 3}}
	balance := assetgen.Balance{Alliance: assetgen.AllianceBalance{SuccessionRanks: []int{3, 2}}}
	view := projectState(state, balance)

	first := view.Marriages[0]
	if len(first.HeadSuccessors) != 2 {
		t.Fatalf("head successors = %#v, want one per house", first.HeadSuccessors)
	}
	for _, successor := range first.HeadSuccessors {
		if successor.Marriage == nil || successor.Marriage.NobleA != "LUC" || successor.Marriage.NobleB != "EVE" {
			t.Errorf("successor for %s = %#v, want LUC x EVE", successor.Player, successor.Marriage)
		}
	}
	if len(view.Claims) != 1 || view.Claims[0].Heir != "LUC" || view.Claims[0].Target != "ANN" || view.Claims[0].Rank != 1 {
		t.Errorf("claims = %#v, want LUC on ANN, rank 1", view.Claims)
	}
}

// The next title of a fief follows the line of succession checked for each
// sex on its own, the clergy holding no one back (succession.md § Lignée).
func TestProjectStateWinterAidsNextTitleFollowsRelaxedLine(t *testing.T) {
	cases := []struct {
		name   string
		sex    models.Sex
		bishop bool
		want   models.FiefTitle
	}{
		{name: "woman behind an untitled man", sex: models.SexFemale, want: models.FiefTitleCounty},
		{name: "man behind an untitled bishop", sex: models.SexMale, bishop: true, want: models.FiefTitleCounty},
		{name: "man behind an untitled man", sex: models.SexMale, want: ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := projectTestState()
			state.Season = models.SeasonWinter
			state.Nobles = append(state.Nobles, models.Noble{ID: "N2", Sex: tc.sex, Code: "JEA", Name: "Jea", OwnerID: "P1", LocationID: "ROS", Status: models.NobleStatusFree})
			state.Fiefs = []models.Fief{{
				ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "ROS",
				Territories: []models.TerritoryID{"ROS", "FOU", "BRU"}, OwnerID: "P1",
				HolderNobleID: ptr(models.NobleID("N2")),
			}}
			if tc.bishop {
				state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}}
			}
			view := projectStateForPlayer(state, "P1", assetgen.Balance{})
			if view.WinterAids == nil || len(view.WinterAids.OwnFiefs) != 1 {
				t.Fatalf("winter aids = %+v, want one own fief", view.WinterAids)
			}
			if got := view.WinterAids.OwnFiefs[0].NextTitle; got != tc.want {
				t.Errorf("next title = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestProjectStateExposesVillageLevelZero checks that a level-0 village keeps
// its level in state.json: the front reads it to mark the village as a ruin.
func TestProjectStateExposesVillageLevelZero(t *testing.T) {
	state := projectTestState()
	state.Infrastructures[1].Level = 0
	view := projectState(state, assetgen.Balance{})
	for _, territory := range view.Territories {
		if territory.ID != "FOU" {
			continue
		}
		want := []InfraView{{Type: models.InfraTypeVillage, Level: 0, Ruined: true}}
		if !reflect.DeepEqual(territory.Infrastructures, want) {
			t.Fatalf("FOU infrastructures = %#v, want %#v", territory.Infrastructures, want)
		}
		document, err := json.Marshal(territory.Infrastructures[0])
		if err != nil {
			t.Fatalf("Marshal: %v", err)
		}
		if !strings.Contains(string(document), `"level":0`) {
			t.Fatalf("infrastructure JSON = %s, want an explicit level 0", document)
		}
		return
	}
	t.Fatal("FOU territory missing from the projected state")
}

func TestProjectStateExposesTheCandidacyTurnAndTheCandidacies(t *testing.T) {
	state := projectTestState()
	if view := projectState(state, assetgen.Balance{}); (view.Phase == models.TurnPhaseCandidacy) || len(view.Candidacies) != 0 {
		t.Fatalf("ordinary turn: candidacyTurn %v, candidacies %v", (view.Phase == models.TurnPhaseCandidacy), view.Candidacies)
	}
	// Turn 4 is the candidacy turn of year 1, turn 5 the winter after it.
	state.Turn, state.Season, state.CandidacyTurns = 4, models.SeasonWinter, 1
	state.ElectionCall = &models.ElectionCall{Turn: 4}
	view := projectState(state, assetgen.Balance{})
	if !(view.Phase == models.TurnPhaseCandidacy) || view.Year != 1 || view.Season != models.SeasonWinter || view.Turn != 4 {
		t.Fatalf("candidacy turn: candidacyTurn %v, year %d, season %s, turn %d", (view.Phase == models.TurnPhaseCandidacy), view.Year, view.Season, view.Turn)
	}
	state.Turn = 5
	state.Candidacies = []models.Candidacy{{Kind: models.ElectionKing, NobleID: "N1", PlayerID: "P1"}}
	view = projectState(state, assetgen.Balance{})
	want := []CandidacyView{{Kind: models.ElectionKing, Noble: "HUG", NobleName: "Sieur Hugues de Rosemont", Owner: "P1"}}
	if (view.Phase == models.TurnPhaseCandidacy) || view.Year != 1 || !reflect.DeepEqual(view.Candidacies, want) {
		t.Fatalf("winter after the call: candidacyTurn %v, year %d, candidacies %+v, want %+v", (view.Phase == models.TurnPhaseCandidacy), view.Year, view.Candidacies, want)
	}
	document, err := json.Marshal(view)
	if err != nil || !strings.Contains(string(document), `"candidacies":[{"kind":"king","noble":"HUG","nobleName":"Sieur Hugues de Rosemont","owner":"P1"}]`) {
		t.Fatalf("JSON = %s, %v", document, err)
	}
}

func TestProjectStateExposesTheRouteOfAStoredTransfer(t *testing.T) {
	state := projectTestState()
	state.Chains[0].Orders = append(state.Chains[0].Orders, models.Order{
		ID: "O3", Type: models.OrderTypeTransfer, ArmyID: "A1", PositionID: "ROS",
		TargetIDs: []models.TerritoryID{"BRU"}, Amount: 1, Liaison: models.LiaisonModeSingle,
	})
	view := projectState(state, assetgen.Balance{SupplyRange: 3})
	for _, territory := range view.Territories {
		if territory.Army == nil || territory.Army.Chain == nil || territory.ID != "ROS" {
			continue
		}
		orders := territory.Army.Chain.Orders
		if len(orders) != 3 || orders[0].Path != nil || len(orders[2].Path) < 2 || orders[2].Path[0] != "ROS" || orders[2].Path[len(orders[2].Path)-1] != "BRU" {
			t.Fatalf("chain orders = %+v, want a route ROS to BRU on the transfer only", orders)
		}
		return
	}
	t.Fatal("no chain on ROS")
}
