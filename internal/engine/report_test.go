package engine

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestBuildTurnReportIncludesNeutralSupplyStock(t *testing.T) {
	state := testState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainPlain)},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	setTerritoryResources(state, "AAA", 3)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	report := BuildTurnReport(state, resolution.State, resolution.Events, nil)
	if len(report.Production) != 1 {
		t.Fatalf("production report = %#v, want one neutral village", report.Production)
	}
	production := report.Production[0]
	if production.Territory != "AAA" || production.Owner != "" || production.BaseProduction != 1 || production.Produced != 1 || production.StockAfter != 4 {
		t.Errorf("neutral production report = %#v, want production 1 and stock 4 without owner", production)
	}
}

func TestTurnReportContainsResolutionSectionsAndRoundTrips(t *testing.T) {
	assets := loadGameTestAssets(t)
	balance := testBalance()
	game, err := CreateGame("report-test", []PlayerInit{{Name: "One"}, {Name: "Two"}}, balance, assets)
	if err != nil {
		t.Fatalf("CreateGame: %v", err)
	}
	noble := game.Nobles[0]
	start := territoryByID(game.Territories, noble.LocationID)
	if len(start.Neighbors(models.ReachAttack)) == 0 {
		t.Fatalf("starting territory %s has no adjacency", start.ID)
	}
	var target models.Territory
	for _, adjacentID := range start.Neighbors(models.ReachAttack) {
		candidate := territoryByID(game.Territories, adjacentID)
		candidateState := game.TerritoryStates[candidate.ID]
		if controllerOf(game, candidate.ID) == nil && candidateState.Army == nil {
			target = candidate
			break
		}
	}
	if target.ID == "" {
		t.Fatalf("starting territory %s has no unoccupied adjacent territory", start.ID)
	}
	report, err := ResolveTurn(game, balance, OrdersInput{
		Chains: []ChainSubmission{{
			Player: noble.OwnerID,
			Noble:  models.NobleCode(noble.Code),
			Text:   noble.Code + "\n" + string(start.ID) + " A " + string(target.ID),
		}},
	})
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if report.Header != (models.CalendarPosition{Turn: 1, CalendarTurn: 1, Year: 1, Season: models.SeasonSpring, Phase: models.TurnPhaseRegular}) {
		t.Errorf("report header = %#v", report.Header)
	}
	if len(report.Players) != 2 {
		t.Errorf("player reports = %d, want 2", len(report.Players))
	}
	if len(report.Production) == 0 {
		t.Error("production section is empty")
	}
	if len(report.Orders) == 0 {
		t.Error("orders section is empty")
	}
	order := report.Orders[0]
	if order.Owner == "" || order.Noble == "" {
		t.Errorf("order metadata = %#v, want owner and emitting noble", order)
	}
	if len(order.Targets) == 0 || order.Targets[0] != target.ID {
		t.Errorf("order targets = %#v, want %s", order.Targets, target.ID)
	}
	if order.Liaison != models.LiaisonModeSingle {
		t.Errorf("order liaison = %q, want single", order.Liaison)
	}
	if len(report.Moves) == 0 {
		t.Error("moves section is empty")
	}

	serializable := report
	serializable.State = nil
	encoded, err := json.Marshal(serializable)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	var decoded TurnReport
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if !reflect.DeepEqual(decoded, serializable) {
		t.Errorf("report round trip differs\nencoded=%s\ndecoded=%#v\nwant=%#v", encoded, decoded, serializable)
	}

	current := report.State
	for current.Season != models.SeasonWinter {
		next, resolveErr := ResolveTurn(current, balance, OrdersInput{})
		if resolveErr != nil {
			t.Fatalf("advance to winter: %v", resolveErr)
		}
		current = next.State
	}
	startCode := string(territoryByID(current.Territories, current.Nobles[0].LocationID).ID)
	winterReport, err := ResolveTurn(current, balance, OrdersInput{
		Winter: []WinterSubmission{{Player: "P1", Lines: "R T " + startCode}},
	})
	if err != nil {
		t.Fatalf("winter ResolveTurn: %v", err)
	}
	if winterReport.Winter == nil {
		t.Fatal("winter report is nil")
	}
	if len(winterReport.Winter.Stocks) == 0 {
		t.Error("winter stock section is empty")
	}
	if len(winterReport.Winter.Investments) == 0 {
		t.Error("winter investment section is empty")
	}
}

func TestBuildTurnReportKeepsCompleteOrderSyntaxFromBeforeSnapshot(t *testing.T) {
	before := models.NewGameState()
	before.Players = []models.Player{{ID: "P1", Name: "One", Color: "red"}}
	before.Territories = []models.Territory{
		{ID: "ROS", Name: "Rosemont", Terrain: models.TerrainPlain},
		{ID: "BRU", Name: "Brumecote", Terrain: models.TerrainPlain},
		{ID: "CHA", Name: "Chanterive", Terrain: models.TerrainPlain},
	}
	owner := models.PlayerID("P1")
	armyID := models.ArmyID("A1")
	before.Armies = []models.Army{{ID: armyID, OwnerID: owner, TerritoryID: "ROS", Size: 2}}
	before.TerritoryStates = map[models.TerritoryID]models.TerritoryState{
		"ROS": {Army: &armyID},
		"BRU": {},
		"CHA": {},
	}
	before.Nobles = []models.Noble{
		{ID: "N1", Sex: models.SexMale, Code: "JEA", Name: "Jean", OwnerID: owner, LocationID: "ROS", Status: models.NobleStatusFree},
		{ID: "N2", Sex: models.SexMale, Code: "BOB", Name: "Robert", OwnerID: "P1", LocationID: "ROS", Status: models.NobleStatusHostage},
	}
	before.Chains = []models.Chain{{
		ID: "C1", ArmyID: armyID, NobleID: "N1", CurrentIndex: 0,
		Orders: []models.Order{
			{
				ID: "O1", ArmyID: armyID, Type: models.OrderTypeManeuver, PositionID: "ROS",
				TargetIDs: []models.TerritoryID{"BRU", "CHA"}, Counts: []int{1, 1},
				NobleAssignments: map[models.TerritoryID][]models.NobleCode{
					"BRU": {"JEA"},
					"CHA": {"BOB"},
				},
				Liaison: models.LiaisonModeLoop,
			},
		},
	}}

	report := BuildTurnReport(before, nil, []Event{
		{Type: EventTypeOrderOutcome, ArmyID: armyID, ChainID: "C1", OrderID: "O1", Outcome: OutcomeInvalid},
	}, nil)
	if len(report.Orders) != 1 {
		t.Fatalf("orders = %#v, want one order", report.Orders)
	}
	order := report.Orders[0]
	if order.Owner != owner || order.Noble != "JEA" || order.Source != "ROS" {
		t.Errorf("order identity = %#v, want owner/noble/source from before snapshot", order)
	}
	if !reflect.DeepEqual(order.Targets, []models.TerritoryID{"BRU", "CHA"}) {
		t.Errorf("order targets = %#v", order.Targets)
	}
	if !reflect.DeepEqual(order.NobleAssignments, map[models.TerritoryID][]models.NobleCode{
		"BRU": {"JEA"},
		"CHA": {"BOB"},
	}) {
		t.Errorf("noble assignments = %#v", order.NobleAssignments)
	}
	if order.Liaison != models.LiaisonModeLoop || order.Outcome != OutcomeInvalid {
		t.Errorf("order resolution metadata = %#v", order)
	}
	serializable := report
	encoded, err := json.Marshal(serializable)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	var decoded TurnReport
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if !reflect.DeepEqual(decoded, serializable) {
		t.Errorf("report round trip differs\nencoded=%s\ndecoded=%#v\nwant=%#v", encoded, decoded, serializable)
	}
}

func TestBuildTurnReportMarksWinterInvestmentOutcomes(t *testing.T) {
	before := models.NewGameState()
	before.Turn = 4
	before.Season = models.SeasonWinter
	before.Players = []models.Player{{ID: "P1", Name: "One", Color: "red"}}
	before.Territories = []models.Territory{{ID: "ROS", Name: "Rosemont", Terrain: models.TerrainPlain}}
	before.TerritoryStates = map[models.TerritoryID]models.TerritoryState{
		"ROS": {},
	}
	rejectedOrder := &models.WinterOrder{
		ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeMill,
	}
	report := BuildTurnReport(before, nil, []Event{
		{Type: EventTypeBuild, OwnerID: "P1", TerritoryID: "AAA", InfrastructureType: models.InfraTypeMill},
		{Type: EventTypeRejected, OwnerID: "P1", Reason: "insufficient_resources", WinterOrder: rejectedOrder},
	}, nil)
	if report.Winter == nil || len(report.Winter.Investments) != 2 {
		t.Fatalf("winter investments = %#v, want two entries", report.Winter)
	}
	if report.Winter.Investments[0].Outcome != OutcomeSuccess {
		t.Errorf("accepted winter outcome = %q, want success", report.Winter.Investments[0].Outcome)
	}
	if report.Winter.Investments[1].Outcome != OutcomeFailure {
		t.Errorf("rejected winter outcome = %q, want failure", report.Winter.Investments[1].Outcome)
	}
}

func TestBuildTurnReportListsWinterHandouts(t *testing.T) {
	before := models.NewGameState()
	before.Season = models.SeasonWinter
	report := BuildTurnReport(before, nil, []Event{
		{Type: EventTypeWinterHandout, OwnerID: "P1", SourceID: "AAA", DestinationID: "BBB", TerritoryID: "BBB", ResourceAmount: 1},
	}, nil)
	want := []WinterHandoutReport{{Owner: "P1", Source: "AAA", Destination: "BBB", Amount: 1}}
	if report.Winter == nil || !reflect.DeepEqual(report.Winter.Handouts, want) {
		t.Fatalf("handouts = %#v, want %#v", report.Winter, want)
	}
	if len(report.Winter.Investments) != 0 {
		t.Errorf("a handout is no investment: %#v", report.Winter.Investments)
	}
}

func TestBuildTurnReportTellsWhereATransferWasIntercepted(t *testing.T) {
	before := models.NewGameState()
	report := BuildTurnReport(before, nil, []Event{
		{Type: EventTypeTransfer, ChainID: "C1", OrderID: "O1", ArmyID: "A1", OwnerID: "P1", SourceID: "AAA", TargetID: "CCC",
			InterceptedAt: "BBB", ResourceAmount: 2, Outcome: OutcomeSuccess, Reason: "transferred_intercepted"},
		{Type: EventTypeOrderOutcome, ChainID: "C1", OrderID: "O1", ArmyID: "A1", OrderType: models.OrderTypeTransfer,
			SourceID: "AAA", TargetID: "CCC", Outcome: OutcomeSuccess, Reason: "transferred_intercepted"},
	}, nil)
	if len(report.Orders) != 1 || report.Orders[0].InterceptedAt != "BBB" {
		t.Fatalf("orders = %#v, want the interception cell BBB", report.Orders)
	}
}

func TestBuildTurnReportIncludesWinterNobleStatusInvestment(t *testing.T) {
	before := winterTestState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 1}},
	)
	setTerritoryOwner(before, "BBB", "P2")
	addNoble(before, "N1", "NOB", "P1", "BBB")
	before.Nobles[0].Status = models.NobleStatusHostage
	validateTestState(t, before)
	after := cloneGameState(before)
	after.Nobles[0].Status = models.NobleStatusDungeon
	order := models.WinterOrder{ID: "O1", Type: models.WinterOrderTypeDungeon, NobleCode: "NOB"}

	report := BuildTurnReport(before, after, []Event{{
		Type:           EventTypeCapture,
		Phase:          winterPhase,
		OwnerID:        "P2",
		ArmyID:         "A1",
		OrderID:        "O1",
		TerritoryID:    "BBB",
		NobleID:        "N1",
		NobleCode:      "NOB",
		NobleName:      "NOB",
		PreviousStatus: models.NobleStatusHostage,
		Status:         models.NobleStatusDungeon,
		CaptorPlayerID: "P2",
		WinterOrder:    &order,
	}}, nil)
	if report.Winter == nil || len(report.Winter.Investments) != 1 {
		t.Fatalf("winter investments = %#v, want one status investment", report.Winter)
	}
	investment := report.Winter.Investments[0]
	if investment.Player != "P2" || investment.Outcome != OutcomeSuccess || investment.Order == nil || investment.Order.Type != models.WinterOrderTypeDungeon {
		t.Errorf("status investment = %#v, want successful P2 dungeon order", investment)
	}
}

func TestBuildTurnReportIncludesFiefInvestments(t *testing.T) {
	before := models.NewGameState()
	before.Turn = 4
	before.Season = models.SeasonWinter
	before.Players = []models.Player{{ID: "P1", Name: "One", Color: "red"}}
	before.Territories = []models.Territory{{ID: "ROS", Name: "Rosemont", Terrain: models.TerrainPlain}}
	before.TerritoryStates = map[models.TerritoryID]models.TerritoryState{"ROS": {}}

	report := BuildTurnReport(before, nil, []Event{
		{
			Type: EventTypeFiefFounded, OwnerID: "P1", TerritoryID: "ROS",
			FiefID: "F1", FiefTitle: models.FiefTitleBarony, FiefTerritories: []models.TerritoryID{"ROS", "BOI", "BRU"},
			NobleID: "N1", NobleCode: "HUG", ResourceSpent: 6,
		},
		{
			Type: EventTypeFiefAssigned, OwnerID: "P1", TerritoryID: "ROS",
			FiefID: "F1", FiefTitle: models.FiefTitleBarony, FiefTerritories: []models.TerritoryID{"ROS", "BOI", "BRU"},
			NobleID: "N1", NobleCode: "HUG",
		},
	}, nil)
	if report.Winter == nil || len(report.Winter.Investments) != 2 {
		t.Fatalf("winter investments = %#v, want two entries", report.Winter)
	}
	founded := report.Winter.Investments[0]
	if founded.Kind != EventTypeFiefFounded || founded.Title != models.FiefTitleBarony || founded.Cost != 6 {
		t.Errorf("founded investment = %#v, want fief_founded barony costing 6", founded)
	}
	if got, want := founded.Territories, []models.TerritoryID{"ROS", "BOI", "BRU"}; !reflect.DeepEqual(got, want) {
		t.Errorf("founded territories = %#v, want %#v", got, want)
	}
	assigned := report.Winter.Investments[1]
	if assigned.Kind != EventTypeFiefAssigned || assigned.Cost != 0 {
		t.Errorf("assigned investment = %#v, want fief_assigned costing 0", assigned)
	}
}

func TestBuildTurnReportIncludesFiefLifecycleSection(t *testing.T) {
	before := models.NewGameState()
	before.Turn = 5
	before.Season = models.SeasonSpring
	before.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	before.Territories = []models.Territory{{ID: "ROS", Name: "Rosemont", Terrain: models.TerrainPlain}}
	before.TerritoryStates = map[models.TerritoryID]models.TerritoryState{"ROS": {}}

	report := BuildTurnReport(before, nil, []Event{
		{
			Type: EventTypeFiefConquered, TerritoryID: "ROS", FiefID: "F1", FiefTitle: models.FiefTitleBarony,
			FiefTerritories: []models.TerritoryID{"ROS", "BOI", "BRU"}, PreviousOwnerID: "P1", OwnerID: "P2",
		},
	}, nil)
	if len(report.Fiefs) != 1 {
		t.Fatalf("fiefs section = %#v, want one entry", report.Fiefs)
	}
	fief := report.Fiefs[0]
	if fief.Kind != EventTypeFiefConquered || fief.Owner != "P2" || fief.PreviousOwner != "P1" || fief.Capital != "ROS" {
		t.Errorf("fief report = %#v, want conquest from P1 to P2 at ROS", fief)
	}
}

func TestWinterInvestmentReportCosts(t *testing.T) {
	newSingleStockState := func(t *testing.T) *models.GameState {
		t.Helper()
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 2)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)
		return state
	}

	findInvestment := func(t *testing.T, report TurnReport) WinterInvestmentReport {
		t.Helper()
		if report.Winter == nil || len(report.Winter.Investments) != 1 {
			t.Fatalf("winter investments = %#v, want one investment", report.Winter)
		}
		return report.Winter.Investments[0]
	}

	t.Run("records a payment from one stock", func(t *testing.T) {
		state := newSingleStockState(t)
		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		investment := findInvestment(t, BuildTurnReport(state, resolution.State, resolution.Events, nil))
		if investment.Outcome != OutcomeSuccess || investment.Cost != 1 {
			t.Errorf("investment = %#v, want success with cost 1", investment)
		}
	})

	t.Run("aggregates payments from multiple stocks", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 4
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "BBB", "BBB"),
				territory("BBB", "AAA", "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		setTerritoryOwner(state, "BBB", "P1")
		setTerritoryResources(state, "AAA", 3)
		setTerritoryResources(state, "BBB", 3)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		investment := findInvestment(t, BuildTurnReport(state, resolution.State, resolution.Events, nil))
		if investment.Outcome != OutcomeSuccess || investment.Cost != 4 {
			t.Errorf("investment = %#v, want success with cost 4", investment)
		}
	})

	t.Run("does not report a cost for an insufficient order", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 5
		state := newSingleStockState(t)
		setTerritoryResources(state, "AAA", 0)
		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		investment := findInvestment(t, BuildTurnReport(state, resolution.State, resolution.Events, nil))
		if investment.Outcome != OutcomeFailure || investment.Cost != 0 {
			t.Errorf("investment = %#v, want failure with cost 0", investment)
		}
	})

	t.Run("records a free order with zero cost", func(t *testing.T) {
		state := newSingleStockState(t)
		balance := testBalance()
		balance.Costs.Troop = 0
		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		investment := findInvestment(t, BuildTurnReport(state, resolution.State, resolution.Events, nil))
		if investment.Outcome != OutcomeSuccess || investment.Cost != 0 {
			t.Errorf("investment = %#v, want success with cost 0", investment)
		}
	})
}

func TestBuildTurnReportDoesNotDuplicateAutomaticCapital(t *testing.T) {
	before := models.NewGameState()
	before.Turn = 4
	before.Season = models.SeasonWinter
	before.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	before.Territories = []models.Territory{{ID: "ROS", Name: "Rosemont", Terrain: models.TerrainPlain}}
	before.TerritoryStates = map[models.TerritoryID]models.TerritoryState{
		"ROS": {},
	}
	report := BuildTurnReport(before, nil, []Event{
		{
			Type:               EventTypeBuild,
			OwnerID:            "P1",
			OrderID:            "O1",
			TerritoryID:        "AAA",
			InfrastructureType: models.InfraTypeCastle,
			ResourceSpent:      10,
		},
		{
			Type:               EventTypeCapitalElected,
			OwnerID:            "P1",
			OrderID:            "O1",
			TerritoryID:        "AAA",
			InfrastructureType: models.InfraTypeCastle,
			Automatic:          true,
		},
		{
			Type:               EventTypeCapitalElected,
			OwnerID:            "P1",
			OrderID:            "O2",
			TerritoryID:        "AAA",
			InfrastructureType: models.InfraTypeCastle,
		},
		{
			Type:               EventTypeCapitalElected,
			OwnerID:            "P2",
			OrderID:            "O1",
			TerritoryID:        "AAA",
			InfrastructureType: models.InfraTypeCastle,
		},
	}, nil)
	if report.Winter == nil || len(report.Winter.Investments) != 3 {
		t.Fatalf("winter investments = %#v, want build and two explicit capital entries", report.Winter)
	}
	if report.Winter.Investments[0].Kind != EventTypeBuild || report.Winter.Investments[0].Cost != 10 {
		t.Errorf("build investment = %#v, want cost 10", report.Winter.Investments[0])
	}
	if report.Winter.Investments[1].Player != "P1" || report.Winter.Investments[1].Kind != EventTypeCapitalElected || report.Winter.Investments[1].Cost != 0 {
		t.Errorf("explicit capital investment = %#v, want P1 free capital entry", report.Winter.Investments[1])
	}
	if report.Winter.Investments[2].Player != "P2" || report.Winter.Investments[2].Kind != EventTypeCapitalElected || report.Winter.Investments[2].Cost != 0 {
		t.Errorf("explicit capital investment = %#v, want P2 free capital entry", report.Winter.Investments[2])
	}
}

func TestBuildTurnReportKeepsUsurpationsAndRenunciations(t *testing.T) {
	before := models.NewGameState()
	before.Turn = 5
	before.Season = models.SeasonSpring
	before.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	before.Territories = []models.Territory{{ID: "ROS", Name: "Rosemont", Terrain: models.TerrainPlain}}
	before.TerritoryStates = map[models.TerritoryID]models.TerritoryState{"ROS": {}}

	report := BuildTurnReport(before, nil, []Event{
		{
			Type: EventTypeFiefConquered, Reason: "usurpation", TerritoryID: "ROS", FiefTitle: models.FiefTitleBarony,
			PreviousOwnerID: "P1", OwnerID: "P2", NobleID: "N2", NobleName: "Baron Ann de Rosemont",
			ExiledNobleID: "N1", ExiledNobleName: "Sieur Hugon",
		},
		{Type: EventTypeFiefTitleSettled, Reason: "usurper_legitimised", TerritoryID: "ROS", FiefTitle: models.FiefTitleBarony, OwnerID: "P2", NobleID: "N2"},
		{Type: EventTypeTitleRenounced, Reason: "claim", OwnerID: "P1", NobleID: "N3", NobleName: "Sieur Kid", SpouseNobleName: "Dame Ann"},
		{Type: EventTypeFiefMemberOccupied, Reason: "capital", DestinationID: "ROS", TerritoryID: "ROS", FiefTitle: models.FiefTitleBarony, OwnerID: "P1", CaptorPlayerID: "P2"},
	}, nil)
	if len(report.Fiefs) != 4 {
		t.Fatalf("fiefs = %#v, want four entries", report.Fiefs)
	}
	usurpation := report.Fiefs[0]
	if usurpation.Reason != "usurpation" || usurpation.Noble != "N2" || usurpation.ExiledName != "Sieur Hugon" {
		t.Errorf("usurpation = %#v", usurpation)
	}
	if report.Fiefs[1].Kind != EventTypeFiefTitleSettled || report.Fiefs[1].Reason != "usurper_legitimised" {
		t.Errorf("settled = %#v", report.Fiefs[1])
	}
	if renounced := report.Fiefs[2]; renounced.Kind != EventTypeTitleRenounced || renounced.Reason != "claim" || renounced.TargetName != "Dame Ann" {
		t.Errorf("renounced = %#v", renounced)
	}
	if occupied := report.Fiefs[3]; occupied.Kind != EventTypeFiefMemberOccupied || occupied.Reason != "capital" || occupied.Occupant != "P2" {
		t.Errorf("occupied = %#v", occupied)
	}
}
