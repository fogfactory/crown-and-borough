package engine

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/mapgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestCreateGameInitialSetupAndDeterminism(t *testing.T) {
	assets := loadGameTestAssets(t)
	balance := testBalance()
	players := []PlayerInit{{Name: "One"}, {Name: "Two"}}

	first, err := CreateGame("setup-test", players, balance, assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	second, err := CreateGame("setup-test", players, balance, assets)
	if err != nil {
		t.Fatalf("second CreateGame: %v", err)
	}
	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal first game: %v", err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal second game: %v", err)
	}
	if !reflect.DeepEqual(firstJSON, secondJSON) {
		t.Fatal("same seed and inputs produced different game states")
	}

	mapData, err := GenerateMap("setup-test", len(players), assets)
	if err != nil {
		t.Fatalf("GenerateMap: %v", err)
	}
	if len(mapData.Regions) != len(players)+1 || len(first.Regions) != len(players)+1 {
		t.Fatalf("regions = map %d/state %d, want %d", len(mapData.Regions), len(first.Regions), len(players)+1)
	}
	if !reflect.DeepEqual(mapData.Regions, first.Regions) {
		t.Fatal("game regions differ from generated map regions")
	}
	villages := make(map[models.TerritoryID]bool)
	for _, territory := range mapData.Territories {
		villages[models.TerritoryID(territory.ID)] = territory.Village
	}
	starts := make(map[models.TerritoryID]bool)
	for _, player := range first.Players {
		if player.CapitalCastleID == nil {
			t.Fatalf("player %s has no capital", player.ID)
		}
		castle := infrastructureByID(first, *player.CapitalCastleID)
		if castle.Type != models.InfraTypeCastle {
			t.Fatalf("player %s capital is %s, want castle", player.ID, castle.Type)
		}
		if villages[castle.TerritoryID] {
			t.Fatalf("player %s capital %s was placed on a generated village", player.ID, castle.TerritoryID)
		}
		if starts[castle.TerritoryID] {
			t.Fatalf("starting territory %s was assigned twice", castle.TerritoryID)
		}
		starts[castle.TerritoryID] = true
		state := first.TerritoryStates[castle.TerritoryID]
		if got := controllerOf(first, castle.TerritoryID); got == nil || *got != player.ID {
			t.Fatalf("starting territory %s is not controlled by %s", castle.TerritoryID, player.ID)
		}
		if state.Resources != balance.StartingResources {
			t.Errorf("starting resources at %s = %d, want %d", castle.TerritoryID, state.Resources, balance.StartingResources)
		}
		if state.Army == nil {
			t.Fatalf("starting territory %s has no army", castle.TerritoryID)
		}
		army := armyByID(t, first, *state.Army)
		if army.OwnerID != player.ID || army.Size != balance.StartingTroops {
			t.Errorf("starting army = %#v, want owner %s size %d", army, player.ID, balance.StartingTroops)
		}
	}
	if len(first.Nobles) != len(players)*balance.StartingNobles {
		t.Fatalf("starting nobles = %d, want %d", len(first.Nobles), len(players)*balance.StartingNobles)
	}
	seenNobleCodes := make(map[string]bool)
	for _, noble := range first.Nobles {
		if seenNobleCodes[noble.Code] {
			t.Fatalf("duplicate starting noble code %s", noble.Code)
		}
		seenNobleCodes[noble.Code] = true
		if noble.Name == "" || noble.Status != models.NobleStatusFree {
			t.Errorf("invalid starting noble %#v", noble)
		}
	}
	if err := first.Validate(); err != nil {
		t.Fatalf("created state is invalid: %v", err)
	}
}

// TestCreateGameStartingOutposts checks the #203 starting setup on the real
// balance.yaml: each player receives its capital garrison plus
// StartingOutposts 1-troop armies, pre-placed on distinct non-mountain
// territories adjacent to (and controlled from) the capital, so turn-one
// expansion has somewhere to go without risking a mountain famine.
func TestCreateGameStartingOutposts(t *testing.T) {
	assets := loadGameTestAssets(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	if balance.StartingOutposts < 1 {
		t.Fatalf("balance.yaml starting_outposts = %d, want at least 1", balance.StartingOutposts)
	}

	for _, playerCount := range []int{2, 3, 4} {
		players := make([]PlayerInit, playerCount)
		game, err := CreateGame("setup-outposts", players, balance, assets)
		if err != nil {
			t.Fatalf("CreateGame(%d): %v", playerCount, err)
		}
		terrainByID := make(map[models.TerritoryID]models.Terrain, len(game.Territories))
		adjacencyByID := make(map[models.TerritoryID][]models.TerritoryID, len(game.Territories))
		for _, territory := range game.Territories {
			terrainByID[territory.ID] = territory.Terrain
			adjacencyByID[territory.ID] = territory.Neighbors(models.ReachSupport)
		}

		for _, player := range game.Players {
			if player.CapitalCastleID == nil {
				t.Fatalf("player %s has no capital", player.ID)
			}
			castle := infrastructureByID(game, *player.CapitalCastleID)
			capitalID := castle.TerritoryID

			armies := make([]models.Army, 0)
			for _, army := range game.Armies {
				if army.OwnerID == player.ID {
					armies = append(armies, army)
				}
			}
			if want := 1 + balance.StartingOutposts; len(armies) != want {
				t.Fatalf("player %s has %d armies, want %d (1 capital garrison + %d outposts)", player.ID, len(armies), want, balance.StartingOutposts)
			}

			outposts := 0
			seen := make(map[models.TerritoryID]bool, balance.StartingOutposts)
			outpostTerritories := make([]models.TerritoryID, 0, balance.StartingOutposts)
			for _, army := range armies {
				if army.TerritoryID == capitalID {
					continue
				}
				outposts++
				if army.Size != 1 {
					t.Errorf("player %s outpost at %s has size %d, want 1", player.ID, army.TerritoryID, army.Size)
				}
				if seen[army.TerritoryID] {
					t.Errorf("player %s has two outpost armies on %s", player.ID, army.TerritoryID)
				}
				seen[army.TerritoryID] = true
				outpostTerritories = append(outpostTerritories, army.TerritoryID)
				if !containsTerritoryID(adjacencyByID[capitalID], army.TerritoryID) {
					t.Errorf("player %s outpost %s is not adjacent to capital %s", player.ID, army.TerritoryID, capitalID)
				}
				if terrainByID[army.TerritoryID] == models.TerrainMountain {
					t.Errorf("player %s outpost %s is a mountain", player.ID, army.TerritoryID)
				}
				state := game.TerritoryStates[army.TerritoryID]
				if got := controllerOf(game, army.TerritoryID); got == nil || *got != player.ID {
					t.Errorf("player %s outpost %s is not controlled by its owner", player.ID, army.TerritoryID)
				}
				if state.Army == nil || *state.Army != army.ID {
					t.Errorf("player %s outpost %s territory does not index army %s", player.ID, army.TerritoryID, army.ID)
				}
			}
			if outposts != balance.StartingOutposts {
				t.Fatalf("player %s has %d outposts, want %d", player.ID, outposts, balance.StartingOutposts)
			}

			// Verify that nobles are distributed across starting armies, not all
			// stacked at the capital. With StartingNobles > 0, the first noble
			// should be at the capital, and additional nobles distributed round-robin
			// across outposts (if any).
			playerNobles := make([]models.Noble, 0)
			for _, noble := range game.Nobles {
				if noble.OwnerID == player.ID {
					playerNobles = append(playerNobles, noble)
				}
			}
			if len(playerNobles) != balance.StartingNobles {
				t.Errorf("player %s has %d nobles, want %d", player.ID, len(playerNobles), balance.StartingNobles)
			}
			for i, noble := range playerNobles {
				expectedLocationIdx := i % (1 + balance.StartingOutposts)
				var expectedLocation models.TerritoryID
				if expectedLocationIdx == 0 {
					expectedLocation = capitalID
				} else {
					expectedLocation = outpostTerritories[expectedLocationIdx-1]
				}
				if noble.LocationID != expectedLocation {
					t.Errorf("player %s noble %d is at %s, want %s (round-robin index %d)", player.ID, i, noble.LocationID, expectedLocation, expectedLocationIdx)
				}
			}
		}
		if err := game.Validate(); err != nil {
			t.Fatalf("players=%d: created state is invalid: %v", playerCount, err)
		}
	}
}

func containsTerritoryID(values []models.TerritoryID, wanted models.TerritoryID) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

// TestResolveTurnNoFamineOnStartingSetup checks the #203 acceptance
// criterion: with the real balance.yaml starting setup and no orders, turn
// one produces no famine for any army. The capital garrison is fed by its
// starting stock, territory income, and local terrain rations; every
// outpost army is fed by its own territory's terrain ration alone.
func TestResolveTurnNoFamineOnStartingSetup(t *testing.T) {
	assets := loadGameTestAssets(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	game, err := CreateGame("setup-no-famine", []PlayerInit{{Name: "One"}, {Name: "Two"}}, balance, assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	report, err := ResolveTurn(game, balance, OrdersInput{})
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	for _, consumption := range report.Consumption {
		if consumption.Famine {
			t.Errorf("army %s (owner %s, territory %s) famined turn one: demand %d, received %d",
				consumption.Army, consumption.Owner, consumption.Territory, consumption.Demand, consumption.TotalReceived)
		}
		if consumption.Missing > 0 {
			t.Errorf("army %s (owner %s, territory %s) has unmet demand %d turn one", consumption.Army, consumption.Owner, consumption.Territory, consumption.Missing)
		}
	}
}

// TestResolveTurnBuildsMillOnStartingOutpost checks the #203 acceptance
// criterion: a starting outpost, though it carries no infrastructure of its
// own, sits adjacent to the capital settlement, so a winter "C M" order can
// build a mill there from year one.
func TestResolveTurnBuildsMillOnStartingOutpost(t *testing.T) {
	assets := loadGameTestAssets(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	game, err := CreateGame("setup-mill-outpost", []PlayerInit{{Name: "One"}, {Name: "Two"}}, balance, assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	player := game.Players[0]
	var outpostID models.TerritoryID
	for _, army := range game.Armies {
		if army.OwnerID == player.ID && (player.CapitalCastleID == nil || army.TerritoryID != infrastructureByID(game, *player.CapitalCastleID).TerritoryID) {
			outpostID = army.TerritoryID
			break
		}
	}
	if outpostID == "" {
		t.Fatal("player has no starting outpost")
	}

	current := game
	for current.Season != models.SeasonWinter {
		next, resolveErr := ResolveTurn(current, balance, OrdersInput{})
		if resolveErr != nil {
			t.Fatalf("advance to winter: %v", resolveErr)
		}
		current = next.State
	}
	report, err := ResolveTurn(current, balance, OrdersInput{
		Winter: []WinterSubmission{{Player: player.ID, Lines: "C M " + string(outpostID)}},
	})
	if err != nil {
		t.Fatalf("winter ResolveTurn: %v", err)
	}
	built := false
	for _, investment := range report.Winter.Investments {
		if investment.Kind == EventTypeBuild && investment.Territory == outpostID && investment.Type == models.InfraTypeMill {
			built = true
		}
	}
	if !built {
		t.Fatalf("winter investments = %#v, want a mill build on outpost %s", report.Winter.Investments, outpostID)
	}
}

func TestCreateGameCountsCastlesVillagesAndStartingTerritories(t *testing.T) {
	assets := loadGameTestAssets(t)
	balance := testBalance()

	for playerCount := models.MinimumGamePlayers; playerCount <= models.MaximumGamePlayers; playerCount++ {
		players := make([]PlayerInit, playerCount)
		game, err := CreateGame("setup-counts", players, balance, assets)
		if err != nil {
			t.Fatalf("CreateGame(%d): %v", playerCount, err)
		}
		mapData, err := GenerateMap("setup-counts", playerCount, assets)
		if err != nil {
			t.Fatalf("GenerateMap(%d): %v", playerCount, err)
		}

		villageFlags := make(map[models.TerritoryID]bool, len(mapData.Territories))
		for _, territory := range mapData.Territories {
			villageFlags[models.TerritoryID(territory.ID)] = territory.Village
		}
		adjacencies := make(map[models.TerritoryID][]models.TerritoryID, len(game.Territories))
		for _, territory := range game.Territories {
			adjacencies[territory.ID] = territory.Neighbors(models.ReachSupport)
		}

		infrastructures := make(map[models.InfraID]models.Infrastructure, len(game.Infrastructures))
		for _, infrastructure := range game.Infrastructures {
			infrastructures[infrastructure.ID] = infrastructure
		}

		castleCount := 0
		villageCount := 0
		startingTerritories := make(map[models.TerritoryID]bool, playerCount)
		startingIDs := make([]models.TerritoryID, 0, playerCount)
		for _, infrastructure := range game.Infrastructures {
			switch infrastructure.Type {
			case models.InfraTypeCastle:
				castleCount++
				startingIDs = append(startingIDs, infrastructure.TerritoryID)
				if villageFlags[infrastructure.TerritoryID] {
					t.Errorf("players=%d: castle %s is on village territory %s", playerCount, infrastructure.ID, infrastructure.TerritoryID)
				}
				if startingTerritories[infrastructure.TerritoryID] {
					t.Errorf("players=%d: starting territory %s was assigned twice", playerCount, infrastructure.TerritoryID)
				}
				startingTerritories[infrastructure.TerritoryID] = true
			case models.InfraTypeVillage:
				villageCount++
				if !villageFlags[infrastructure.TerritoryID] {
					t.Errorf("players=%d: village infrastructure %s is not on a generated village", playerCount, infrastructure.ID)
				}
				if controller := controllerOf(game, infrastructure.TerritoryID); controller != nil {
					t.Errorf("players=%d: village territory %s is controlled by %s", playerCount, infrastructure.TerritoryID, *controller)
				}
			}
		}

		if castleCount != playerCount {
			t.Errorf("players=%d: castles = %d, want %d", playerCount, castleCount, playerCount)
		}
		if len(startingTerritories) != playerCount {
			t.Errorf("players=%d: starting territories = %d, want %d", playerCount, len(startingTerritories), playerCount)
		}
		for firstIndex, firstID := range startingIDs {
			for _, secondID := range startingIDs[firstIndex+1:] {
				distance := testGraphDistance(adjacencies, firstID, secondID)
				if distance < MinimumStartingDistance {
					t.Errorf("players=%d: starting territories %s and %s have distance %d, want at least %d", playerCount, firstID, secondID, distance, MinimumStartingDistance)
				}
			}
		}
		if villageCount != 2*playerCount+1 {
			t.Errorf("players=%d: neutral villages = %d, want %d", playerCount, villageCount, 2*playerCount+1)
		}
		for territoryID, territoryState := range game.TerritoryStates {
			if territoryState.Infrastructures == nil {
				continue
			}
			infrastructureID := *territoryState.Infrastructures
			if infrastructure, ok := infrastructures[infrastructureID]; !ok || infrastructure.TerritoryID != territoryID {
				t.Errorf("players=%d: infrastructure %s is not indexed by territory %s", playerCount, infrastructureID, territoryID)
			}
		}
	}
}

func TestGameMapConfigIsSquareAndScalesWithPlayers(t *testing.T) {
	for _, playerCount := range []int{2, 4, models.MaximumGamePlayers} {
		config := GameMapConfig(playerCount)
		wantWidth := mapgen.ReferenceMapSide * playerCount / 4
		wantHeight := wantWidth
		if config.Width != wantWidth || config.Height != wantHeight {
			t.Errorf("players=%d: viewport = %dx%d, want %dx%d", playerCount, config.Width, config.Height, wantWidth, wantHeight)
		}
	}
}

// TestGenerateMapRecoversFromUnluckySeeds pins UUID v4 seeds, as generated by
// the store for games created without a seed, whose first draw violates a
// structural constraint: an unbalanceable region partition and an unmeetable
// degree cap. Generation must still succeed, deterministically.
func TestGenerateMapRecoversFromUnluckySeeds(t *testing.T) {
	assets := loadGameTestAssets(t)
	for _, seed := range []string{
		"3cef09ff-14be-4392-a801-f6eaee414091", // cannot balance regions within 4 territories
		"585aebd6-48c8-48ae-b378-39fcd48ca6d1", // cannot enforce max degree for territory site-3
	} {
		t.Run(seed, func(t *testing.T) {
			const players = 2
			first, err := GenerateMap(seed, players, assets)
			if err != nil {
				t.Fatalf("GenerateMap(%q) = %v", seed, err)
			}
			second, err := GenerateMap(seed, players, assets)
			if err != nil || !reflect.DeepEqual(first, second) {
				t.Fatalf("GenerateMap(%q) is not deterministic (err=%v)", seed, err)
			}
			if err := mapgen.ValidateRegions(first.Territories, first.Regions); err != nil {
				t.Fatalf("ValidateRegions = %v", err)
			}
			minimum, maximum := len(first.Regions[0].Territories), len(first.Regions[0].Territories)
			for _, region := range first.Regions[1:] {
				minimum = min(minimum, len(region.Territories))
				maximum = max(maximum, len(region.Territories))
			}
			if limit := 2 * players; maximum-minimum > limit {
				t.Fatalf("region sizes range from %d to %d, exceeding bound %d", minimum, maximum, limit)
			}
		})
	}
}

func TestResolveTurnAdvancesEverySeasonAndIsPure(t *testing.T) {
	assets := loadGameTestAssets(t)
	game, err := CreateGame("cycle-test", []PlayerInit{{Name: "One"}, {Name: "Two"}}, testBalance(), assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	originalJSON, err := json.Marshal(game)
	if err != nil {
		t.Fatalf("marshal original: %v", err)
	}
	seasons := []models.Season{models.SeasonSpring, models.SeasonSummer, models.SeasonAutumn, models.SeasonWinter}
	current := game
	for index, wantSeason := range seasons {
		if current.Season != wantSeason {
			t.Fatalf("before turn %d season = %s, want %s", current.Turn, current.Season, wantSeason)
		}
		report, resolveErr := ResolveTurn(current, testBalance(), OrdersInput{})
		if resolveErr != nil {
			t.Fatalf("ResolveTurn %s: %v", wantSeason, resolveErr)
		}
		if report.Header.Season != wantSeason || report.Header.Turn != index+1 {
			t.Errorf("report header = %#v, want turn %d season %s", report.Header, index+1, wantSeason)
		}
		current = report.State
	}
	if current.Turn != 5 || current.Season != models.SeasonSpring {
		t.Fatalf("after one year = turn %d season %s, want turn 5 spring", current.Turn, current.Season)
	}
	unchangedJSON, err := json.Marshal(game)
	if err != nil {
		t.Fatalf("marshal unchanged game: %v", err)
	}
	if !reflect.DeepEqual(originalJSON, unchangedJSON) {
		t.Fatal("ResolveTurn mutated its input game")
	}
}

func TestResolveTurnFinishesAfterConfiguredYears(t *testing.T) {
	assets := loadGameTestAssets(t)
	game, err := CreateGameWithYears("duration-test", []PlayerInit{{Name: "One"}, {Name: "Two"}}, 1, testBalance(), assets)
	if err != nil {
		t.Fatalf("CreateGameWithYears: %v", err)
	}
	for turn := 0; turn < 4; turn++ {
		report, resolveErr := ResolveTurn(game, testBalance(), OrdersInput{})
		if resolveErr != nil {
			t.Fatalf("ResolveTurn %d: %v", turn+1, resolveErr)
		}
		game = report.State
	}
	if game.Turn != 5 || game.YearCount != 1 {
		t.Fatalf("final state = turn %d, years %d; want turn 5, year count 1", game.Turn, game.YearCount)
	}
	if !GameFinished(game, testBalance()) {
		t.Fatal("game should be finished after the fourth turn")
	}
	if _, err := ResolveTurn(game, testBalance(), OrdersInput{}); !errors.Is(err, ErrGameFinished) {
		t.Fatalf("resolution after game end = %v, want ErrGameFinished", err)
	}
}

func TestResolveTurnRejectsBadInputWithoutMutation(t *testing.T) {
	assets := loadGameTestAssets(t)
	game, err := CreateGame("input-test", []PlayerInit{{Name: "One"}, {Name: "Two"}}, testBalance(), assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	before, _ := json.Marshal(game)
	noble := game.Nobles[0]
	_, err = ResolveTurn(game, testBalance(), OrdersInput{
		Chains: []ChainSubmission{{Player: noble.OwnerID, Noble: models.NobleCode(noble.Code), Text: "BAD\nAAA M AAA+"}},
	})
	var inputErrors *InputErrors
	if !errors.As(err, &inputErrors) {
		t.Fatalf("ResolveTurn error = %v, want InputErrors", err)
	}
	if len(inputErrors.Errors) == 0 || inputErrors.Errors[0].Line != 1 {
		t.Fatalf("input errors = %#v, want a line 1 parse error", inputErrors.Errors)
	}
	after, _ := json.Marshal(game)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("invalid input mutated the game")
	}

	_, err = ResolveTurn(game, testBalance(), OrdersInput{Winter: []WinterSubmission{{Player: "P1", Lines: "R T AAA"}}})
	if !errors.As(err, &inputErrors) {
		t.Fatalf("out-of-season error = %v, want InputErrors", err)
	}
}

func TestResolveTurnReportsLostReception(t *testing.T) {
	assets := loadGameTestAssets(t)
	game, err := CreateGame("reception-test", []PlayerInit{{Name: "One"}, {Name: "Two"}}, testBalance(), assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	noble := game.Nobles[0]
	freeTerritory := ""
	for _, territory := range game.Territories {
		if game.TerritoryStates[territory.ID].Army == nil {
			freeTerritory = string(territory.ID)
			break
		}
	}
	if freeTerritory == "" {
		t.Fatal("created map has no unoccupied territory")
	}
	report, err := ResolveTurn(game, testBalance(), OrdersInput{
		Chains: []ChainSubmission{{
			Player: noble.OwnerID,
			Noble:  models.NobleCode(noble.Code),
			Text:   noble.Code + "\n" + freeTerritory + " M " + freeTerritory + "+",
		}},
	})
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if len(report.Receptions) != 1 || report.Receptions[0].Received {
		t.Fatalf("receptions = %#v, want one lost chain", report.Receptions)
	}
}

func TestResolveTurnRejectsNonAdjacentChain(t *testing.T) {
	assets := loadGameTestAssets(t)
	game, err := CreateGame("reject-non-adjacency", []PlayerInit{{Name: "One"}, {Name: "Two"}}, testBalance(), assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	before, _ := json.Marshal(game)
	noble := game.Nobles[0]
	start := territoryByID(game.Territories, noble.LocationID)
	nextID := models.TerritoryID("")
	for _, adjacentID := range start.Neighbors(models.ReachAttack) {
		if game.TerritoryStates[adjacentID].Army == nil {
			nextID = adjacentID
			break
		}
	}
	if nextID == "" {
		t.Fatal("starting territory has no unoccupied adjacent territory")
	}
	next := territoryByID(game.Territories, nextID)
	farID := models.TerritoryID("")
	for _, territory := range game.Territories {
		if territory.ID == next.ID {
			continue
		}
		adjacentToNext := false
		for _, adjacentID := range next.Neighbors(models.ReachAttack) {
			if adjacentID == territory.ID {
				adjacentToNext = true
				break
			}
		}
		if !adjacentToNext {
			farID = territory.ID
			break
		}
	}
	if farID == "" {
		t.Fatal("map has no territory beyond the second territory's neighbors")
	}
	far := territoryByID(game.Territories, farID)

	_, err = ResolveTurn(game, testBalance(), OrdersInput{
		Chains: []ChainSubmission{{
			Player: noble.OwnerID,
			Noble:  models.NobleCode(noble.Code),
			Text:   noble.Code + "\n" + string(start.ID) + " A " + string(next.ID) + "\n" + string(next.ID) + " M " + string(next.ID) + "+" + "\n" + string(next.ID) + " A " + string(far.ID),
		}},
	})
	if err == nil {
		t.Fatal("ResolveTurn() = nil, want an input error")
	}
	var inputErrors *InputErrors
	if !errors.As(err, &inputErrors) {
		t.Fatalf("ResolveTurn() error = %v, want InputErrors", err)
	}
	if len(inputErrors.Errors) != 1 || inputErrors.Errors[0].Code != orders.ValidationCodeNotAdjacent {
		t.Fatalf("input errors = %#v, want one not_adjacent error", inputErrors.Errors)
	}
	if !strings.Contains(inputErrors.Errors[0].Message, "not across a plain border") {
		t.Fatalf("input error message = %q, want explicit adjacency text", inputErrors.Errors[0].Message)
	}
	if after, _ := json.Marshal(game); !reflect.DeepEqual(before, after) {
		t.Fatal("rejected input mutated the game")
	}
}

func TestFullYearDeterminism(t *testing.T) {
	assets := loadGameTestAssets(t)
	balance := testBalance()
	players := []PlayerInit{{Name: "One"}, {Name: "Two"}}
	run := func() (*models.GameState, []TurnReport) {
		game, err := CreateGame("year-determinism", players, balance, assets)
		if err != nil {
			t.Fatalf("CreateGame: %v", err)
		}
		start := territoryByID(game.Territories, game.Nobles[0].LocationID)
		reports := make([]TurnReport, 0, 4)
		for game.Season != models.SeasonWinter {
			var report TurnReport
			report, err = ResolveTurn(game, balance, OrdersInput{})
			if err != nil {
				t.Fatalf("action turn: %v", err)
			}
			reports = append(reports, report)
			game = report.State
		}
		report, err := ResolveTurn(game, balance, OrdersInput{
			Winter: []WinterSubmission{{Player: "P1", Lines: "R T " + string(start.ID)}},
		})
		if err != nil {
			t.Fatalf("winter turn: %v", err)
		}
		reports = append(reports, report)
		return report.State, reports
	}
	firstState, firstReports := run()
	secondState, secondReports := run()
	firstStateJSON, err := json.Marshal(firstState)
	if err != nil {
		t.Fatalf("marshal first final state: %v", err)
	}
	secondStateJSON, err := json.Marshal(secondState)
	if err != nil {
		t.Fatalf("marshal second final state: %v", err)
	}
	if !reflect.DeepEqual(firstStateJSON, secondStateJSON) {
		t.Fatal("same full-year orders produced different final states")
	}
	firstReportsJSON, err := json.Marshal(firstReports)
	if err != nil {
		t.Fatalf("marshal first reports: %v", err)
	}
	secondReportsJSON, err := json.Marshal(secondReports)
	if err != nil {
		t.Fatalf("marshal second reports: %v", err)
	}
	if !reflect.DeepEqual(firstReportsJSON, secondReportsJSON) {
		t.Fatal("same full-year orders produced different reports")
	}
}

func infrastructureByID(state *models.GameState, id models.InfraID) models.Infrastructure {
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.ID == id {
			return infrastructure
		}
	}
	return models.Infrastructure{}
}

func testGraphDistance(adjacencies map[models.TerritoryID][]models.TerritoryID, start, target models.TerritoryID) int {
	distances := map[models.TerritoryID]int{start: 0}
	queue := []models.TerritoryID{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == target {
			return distances[current]
		}
		for _, adjacent := range adjacencies[current] {
			if _, visited := distances[adjacent]; visited {
				continue
			}
			distances[adjacent] = distances[current] + 1
			queue = append(queue, adjacent)
		}
	}
	return -1
}

func loadGameTestAssets(t *testing.T) assetgen.Assets {
	t.Helper()
	assets, err := assetgen.Load("../../assets")
	if err != nil {
		t.Fatalf("load assets: %v", err)
	}
	return assets
}

// TestGenerateMapPublishesReferenceMeanTerritoryArea pins the density the
// front scales its annotations from: the reference map's mean territory area.
func TestGenerateMapPublishesReferenceMeanTerritoryArea(t *testing.T) {
	assets := loadGameTestAssets(t)
	mapData, err := GenerateMap("reference-area", 4, assets)
	if err != nil {
		t.Fatalf("GenerateMap: %v", err)
	}
	want := float64(mapgen.ReferenceMapSide*mapgen.ReferenceMapSide) / 52
	if mapData.ReferenceMeanTerritoryArea != want {
		t.Errorf("ReferenceMeanTerritoryArea = %v, want %v", mapData.ReferenceMeanTerritoryArea, want)
	}
}
