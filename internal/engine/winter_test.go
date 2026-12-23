package engine

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func winterTestState(t *testing.T, territories []models.Territory, armies []models.Army) *models.GameState {
	t.Helper()
	state := testState(t, territories, armies)
	state.Turn = 4
	state.Season = models.SeasonWinter
	return state
}

func setCapital(state *models.GameState, playerID models.PlayerID, infrastructureID models.InfraID) {
	for index := range state.Players {
		if state.Players[index].ID != playerID {
			continue
		}
		capitalID := infrastructureID
		state.Players[index].CapitalCastleID = &capitalID
		return
	}
}

func capitalID(t *testing.T, state *models.GameState, playerID models.PlayerID) models.InfraID {
	t.Helper()
	for _, player := range state.Players {
		if player.ID == playerID {
			if player.CapitalCastleID == nil {
				t.Fatalf("player %q has no capital", playerID)
			}
			return *player.CapitalCastleID
		}
	}
	t.Fatalf("player %q not found", playerID)
	return ""
}

func eventsOfType(events []Event, eventType EventType) []Event {
	filtered := make([]Event, 0)
	for _, event := range events {
		if event.Type == eventType {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func firstRejectedEvent(t *testing.T, events []Event) Event {
	t.Helper()
	for _, event := range events {
		if event.Type == EventTypeRejected {
			return event
		}
	}
	t.Fatalf("events = %#v, want rejected event", events)
	return Event{}
}

func infrastructureAtState(t *testing.T, state *models.GameState, territoryID models.TerritoryID) models.Infrastructure {
	t.Helper()
	territoryState := state.TerritoryStates[territoryID]
	if territoryState.Infrastructures == nil {
		t.Fatalf("territory %q infrastructures = %#v, want exactly one", territoryID, territoryState.Infrastructures)
	}
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.ID == *territoryState.Infrastructures {
			return infrastructure
		}
	}
	t.Fatalf("infrastructure %q not found", *territoryState.Infrastructures)
	return models.Infrastructure{}
}

func TestParseWinterOrders(t *testing.T) {
	state := winterTestState(t,
		[]models.Territory{
			territory("AAA", "AAA"), territory("BBB", "BBB"), territory("CCC", "CCC"),
			territory("DDD", "DDD"), territory("EEE", "EEE"), territory("FFF", "FFF"),
			territory("GGG", "GGG"), territory("HHH", "HHH"),
		},
		nil,
	)
	addNoble(state, "N1", "NOB", "P1", "AAA")
	validateTestState(t, state)

	t.Run("parses every form case insensitively", func(t *testing.T) {
		parsed, parseErrors := orders.ParseWinterOrders(`
            r n ade aaa
            R T BBB # troop
            c m ccc
            C C DDD
            c d ggg
            e c hhh
            h n nob aaa p
            o n nob
            p n nob
            G AAA BBB 3
        `, state)
		if len(parseErrors) != 0 {
			t.Fatalf("ParseWinterOrders errors = %#v", parseErrors)
		}
		if len(parsed) != 10 {
			t.Fatalf("len(parsed) = %d, want 10", len(parsed))
		}
		wantTypes := []models.WinterOrderType{
			models.WinterOrderTypeRecruitNoble,
			models.WinterOrderTypeRecruitTroop,
			models.WinterOrderTypeBuild,
			models.WinterOrderTypeBuild,
			models.WinterOrderTypeBuild,
			models.WinterOrderTypeElectCapital,
			models.WinterOrderTypeTransferNoble,
			models.WinterOrderTypeHostage,
			models.WinterOrderTypeDungeon,
			models.WinterOrderTypeTransfer,
		}
		for index, wantType := range wantTypes {
			if parsed[index].Type != wantType {
				t.Errorf("parsed[%d].Type = %q, want %q", index, parsed[index].Type, wantType)
			}
			if wantID := models.OrderID("O" + strconv.Itoa(index+1)); parsed[index].ID != wantID {
				t.Errorf("parsed[%d].ID = %q, want %q", index, parsed[index].ID, wantID)
			}
		}
		if parsed[0].CardCode != "ADE" || parsed[0].TerritoryID != "AAA" {
			t.Errorf("recruit noble order = %#v, want card ADE at AAA", parsed[0])
		}
		if parsed[2].InfraType != models.InfraTypeMill || parsed[4].InfraType != models.InfraTypeSupplyDepot {
			t.Errorf("build infrastructure types = %#v", parsed)
		}
		if parsed[6].NobleCode != "NOB" || parsed[7].NobleCode != "NOB" || parsed[8].NobleCode != "NOB" {
			t.Errorf("noble order codes = %#v, want NOB", parsed)
		}
		if parsed[9].SourceID != "AAA" || parsed[9].TargetID != "BBB" || parsed[9].Amount != 3 {
			t.Errorf("transfer order = %#v, want AAA to BBB for 3", parsed[9])
		}
	})

	t.Run("rejects the complete batch on malformed or unknown lines", func(t *testing.T) {
		parsed, parseErrors := orders.ParseWinterOrders("R T AAA\nC X BBB\nR N XXX\nH N BAD AAA", state)
		if parsed != nil {
			t.Errorf("parsed = %#v, want nil for invalid batch", parsed)
		}
		if len(parseErrors) != 3 {
			t.Fatalf("len(parseErrors) = %d, want 3: %#v", len(parseErrors), parseErrors)
		}
		for index, wantLine := range []int{2, 3, 4} {
			if parseErrors[index].Line != wantLine {
				t.Errorf("parseErrors[%d].Line = %d, want %d", index, parseErrors[index].Line, wantLine)
			}
		}
	})
}

func TestParseWinterOrdersFief(t *testing.T) {
	state := winterTestState(t,
		[]models.Territory{
			territory("AAA", "AAA"), territory("BBB", "BBB"), territory("CCC", "CCC"),
			territory("DDD", "DDD"),
		},
		nil,
	)
	addNoble(state, "N1", "NOB", "P1", "AAA")
	validateTestState(t, state)

	t.Run("T F parses the noble then the capital-first group", func(t *testing.T) {
		parsed, parseErrors := orders.ParseWinterOrders("t f nob aaa bbb ccc", state)
		if len(parseErrors) != 0 {
			t.Fatalf("ParseWinterOrders errors = %#v", parseErrors)
		}
		if len(parsed) != 1 {
			t.Fatalf("len(parsed) = %d, want 1", len(parsed))
		}
		order := parsed[0]
		if order.Type != models.WinterOrderTypeFoundFief {
			t.Fatalf("Type = %q, want found_fief", order.Type)
		}
		if order.NobleCode != "NOB" {
			t.Errorf("NobleCode = %q, want NOB", order.NobleCode)
		}
		if order.TerritoryID != "AAA" {
			t.Errorf("TerritoryID = %q, want AAA (capital)", order.TerritoryID)
		}
		if got, want := order.TerritoryIDs, []models.TerritoryID{"AAA", "BBB", "CCC"}; !reflect.DeepEqual(got, want) {
			t.Errorf("TerritoryIDs = %#v, want %#v", got, want)
		}
	})

	t.Run("T F accepts groups larger than the minimum", func(t *testing.T) {
		parsed, parseErrors := orders.ParseWinterOrders("T F NOB AAA BBB CCC DDD", state)
		if len(parseErrors) != 0 {
			t.Fatalf("ParseWinterOrders errors = %#v", parseErrors)
		}
		if got, want := parsed[0].TerritoryIDs, []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"}; !reflect.DeepEqual(got, want) {
			t.Errorf("TerritoryIDs = %#v, want %#v", got, want)
		}
	})

	t.Run("T A parses the free noble and the fief capital", func(t *testing.T) {
		parsed, parseErrors := orders.ParseWinterOrders("T A NOB AAA", state)
		if len(parseErrors) != 0 {
			t.Fatalf("ParseWinterOrders errors = %#v", parseErrors)
		}
		if len(parsed) != 1 {
			t.Fatalf("len(parsed) = %d, want 1", len(parsed))
		}
		order := parsed[0]
		if order.Type != models.WinterOrderTypeAssignFief || order.NobleCode != "NOB" || order.TerritoryID != "AAA" {
			t.Errorf("order = %#v, want assign_fief NOB AAA", order)
		}
	})

	t.Run("rejects malformed T lines", func(t *testing.T) {
		cases := []string{
			"T X AAA BBB CCC", // unknown subtype
			"T F NOB AAA BBB", // fewer than 3 territories
			"T A NOB",         // missing capital
			"T A NOB AAA BBB", // too many targets
			"T F ZZZ AAA BBB CCC",
			"T A NOB ZZZ",
		}
		for _, line := range cases {
			if _, parseErrors := orders.ParseWinterOrders(line, state); len(parseErrors) == 0 {
				t.Errorf("ParseWinterOrders(%q) = no error, want one", line)
			}
		}
	})
}

func TestResolveWinterPaymentOrder(t *testing.T) {
	t.Run("target settlement pays before another source", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 4
		state := winterTestState(t,
			[]models.Territory{
				territory("BBB", "BBB", "AAA"),
				territory("AAA", "AAA", "BBB"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		setCapital(state, "P1", "I2")
		setTerritoryResources(state, "BBB", 3)
		setTerritoryResources(state, "AAA", 3)
		addNoble(state, "N1", "ONE", "P1", "AAA")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "BBB"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		// Cost 4: the target pays 2 (its last R is spared), the castle pays
		// the remaining 2 (its last R is spared too).
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
			t.Errorf("target stock = %d, want 1 (3 minus 2, its last R spared)", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 1 {
			t.Errorf("castle stock = %d, want 1 after paying the remainder then conserving", got)
		}
		recruits := eventsOfType(resolution.Events, EventTypeRecruit)
		if len(recruits) != 1 || recruits[0].OrderID != "O1" || recruits[0].ResourceSpent != 4 {
			t.Errorf("recruit events = %#v, want order O1 and resource spend 4", recruits)
		}
	})

	t.Run("equidistant sources use territory ID", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 2
		state := winterTestState(t,
			[]models.Territory{
				territory("ZZZ", "ZZZ", "BBB", "AAA"),
				territory("BBB", "BBB", "ZZZ"),
				territory("AAA", "AAA", "ZZZ"),
			},
			nil,
		)
		setTerritoryOwner(state, "ZZZ", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "BBB", 3)
		setTerritoryResources(state, "AAA", 3)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "ZZZ"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		// AAA pays the whole cost (3 - 2 = 1, conserved as 1); BBB stays at 3
		// and conserves ceil(3/2) = 2.
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 1 {
			t.Errorf("AAA source stock = %d, want 1 after paying first", got)
		}
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 2 {
			t.Errorf("BBB source stock = %d, want 2 after conservation only", got)
		}
	})

	t.Run("a settlement keeps its last resource unless nothing else can pay", func(t *testing.T) {
		for _, test := range []struct {
			cost             int
			wantAAA, wantBBB int
		}{
			// AAA holds 1 and BBB 3. Cost 2: BBB pays 2 and AAA keeps its R.
			{cost: 2, wantAAA: 1, wantBBB: 1},
			// Cost 3: BBB pays 2, then AAA gives up its last R; BBB keeps its
			// last R (conserved as ceil(1/2) = 1).
			{cost: 3, wantAAA: 0, wantBBB: 1},
			// Cost 4: every last R is spent.
			{cost: 4, wantAAA: 0, wantBBB: 0},
		} {
			balance := testBalance()
			balance.Costs.Troop = test.cost
			state := winterTestState(t,
				[]models.Territory{
					territory("ZZZ", "ZZZ", "BBB", "AAA"),
					territory("BBB", "BBB", "ZZZ"),
					territory("AAA", "AAA", "ZZZ"),
				},
				nil,
			)
			setTerritoryOwner(state, "ZZZ", "P1")
			setTerritoryOwner(state, "BBB", "P1")
			setTerritoryOwner(state, "AAA", "P1")
			addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
			addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
			setTerritoryResources(state, "BBB", 3)
			setTerritoryResources(state, "AAA", 1)
			addNoble(state, "N1", "ONE", "P1", "BBB")
			validateTestState(t, state)

			resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
				"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "ZZZ"}},
			})
			if err != nil {
				t.Fatalf("cost %d: ResolveWinter: %v", test.cost, err)
			}
			if got := resolution.State.TerritoryStates["AAA"].Resources; got != test.wantAAA {
				t.Errorf("cost %d: AAA stock = %d, want %d", test.cost, got, test.wantAAA)
			}
			if got := resolution.State.TerritoryStates["BBB"].Resources; got != test.wantBBB {
				t.Errorf("cost %d: BBB stock = %d, want %d", test.cost, got, test.wantBBB)
			}
		}
	})

	t.Run("insufficient total stock rejects without partial payment", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 5
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		setTerritoryOwner(state, "BBB", "P1")
		setTerritoryResources(state, "AAA", 2)
		setTerritoryResources(state, "BBB", 2)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 1 {
			t.Errorf("target stock = %d, want 1 from conservation only", got)
		}
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
			t.Errorf("castle stock = %d, want 1 from conservation only", got)
		}
		if got := armyByID(t, resolution.State, "A1").Size; got != 1 {
			t.Errorf("army size = %d, want unchanged", got)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "insufficient_resources" {
			t.Errorf("rejection reason = %q, want insufficient_resources", event.Reason)
		} else if event.ResourceSpent != 0 {
			t.Errorf("rejected resource spend = %d, want 0", event.ResourceSpent)
		}
	})

	t.Run("submitted order priority determines which order receives the budget", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 3
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryOwner(state, "BBB", "P1")
		setTerritoryResources(state, "AAA", 4)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {
				{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"},
				{ID: "O2", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"},
			},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := armyByID(t, resolution.State, "A1").Size; got != 2 {
			t.Errorf("army size = %d, want 2 after only the first recruitment", got)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.OrderID != "O2" {
			t.Errorf("rejected order = %q, want O2", event.OrderID)
		}
	})
}

func TestResolveWinterNobleStatus(t *testing.T) {
	newState := func(t *testing.T, status models.NobleStatus) *models.GameState {
		t.Helper()
		state := winterTestState(t, []models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		}, []models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 1}})
		setTerritoryOwner(state, "BBB", "P2")
		addNoble(state, "N1", "NOB", "P1", "BBB")
		state.Nobles[0].Status = status
		validateTestState(t, state)
		return state
	}

	for _, test := range []struct {
		name   string
		status models.NobleStatus
		order  models.WinterOrderType
		want   models.NobleStatus
	}{
		{name: "prisoner to dungeon", status: models.NobleStatusHostage, order: models.WinterOrderTypeDungeon, want: models.NobleStatusDungeon},
		{name: "dungeon to hostage", status: models.NobleStatusDungeon, order: models.WinterOrderTypeHostage, want: models.NobleStatusHostage},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := newState(t, test.status)
			resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
				"P2": {{ID: "O1", Type: test.order, NobleCode: "NOB"}},
			})
			if err != nil {
				t.Fatalf("ResolveWinter: %v", err)
			}
			noble := nobleByID(t, resolution.State, "N1")
			if noble.Status != test.want {
				t.Errorf("status = %q, want %q", noble.Status, test.want)
			}
			captures := eventsOfType(resolution.Events, EventTypeCapture)
			if len(captures) != 1 || captures[0].PreviousStatus != test.status || captures[0].Status != test.want || captures[0].CaptorPlayerID != "P2" {
				t.Errorf("capture events = %#v, want status change by P2", captures)
			}
		})
	}

	t.Run("free noble is rejected", func(t *testing.T) {
		resolution, err := ResolveWinter(newState(t, models.NobleStatusFree), testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P2": {{ID: "O1", Type: models.WinterOrderTypeDungeon, NobleCode: "NOB"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "noble_not_prisoner" {
			t.Errorf("rejection reason = %q, want noble_not_prisoner", event.Reason)
		}
	})

	t.Run("foreign holder is rejected", func(t *testing.T) {
		state := newState(t, models.NobleStatusHostage)
		state.Armies[0].OwnerID = "P1"
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P2": {{ID: "O1", Type: models.WinterOrderTypeHostage, NobleCode: "NOB"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "noble_not_held" {
			t.Errorf("rejection reason = %q, want noble_not_held", event.Reason)
		}
	})
}

func TestResolveWinterRecruitNoble(t *testing.T) {
	t.Run("creates unique deterministic nobles at a controlled settlement with an army", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{territory("AAA", "AAA")},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)
		state.Seed = "winter-nobles"
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 8)
		giveNobleCard(state, "P1", "ADE", "Adelaide", models.SexFemale)
		giveNobleCard(state, "P1", "GUI", "Guy", models.SexMale)
		validateTestState(t, state)
		ordersByPlayer := map[models.PlayerID][]models.WinterOrder{
			"P1": {
				{ID: "O1", Type: models.WinterOrderTypeRecruitNoble, CardCode: "ADE", TerritoryID: "AAA"},
				{ID: "O2", Type: models.WinterOrderTypeRecruitNoble, CardCode: "GUI", TerritoryID: "AAA"},
			},
		}

		first, err := ResolveWinter(state, testBalance(), ordersByPlayer)
		if err != nil {
			t.Fatalf("ResolveWinter(first) = %v", err)
		}
		second, err := ResolveWinter(state, testBalance(), ordersByPlayer)
		if err != nil {
			t.Fatalf("ResolveWinter(second) = %v", err)
		}
		if !reflect.DeepEqual(first, second) {
			t.Error("same state, balance, and orders produced different winter resolutions")
		}
		if len(first.State.Nobles) != 2 {
			t.Fatalf("len(Nobles) = %d, want 2", len(first.State.Nobles))
		}
		if first.State.Nobles[0].Code == first.State.Nobles[1].Code {
			t.Errorf("noble codes = %q and %q, want unique", first.State.Nobles[0].Code, first.State.Nobles[1].Code)
		}
		for _, noble := range first.State.Nobles {
			if noble.LocationID != "AAA" || noble.OwnerID != "P1" || noble.Status != models.NobleStatusFree {
				t.Errorf("noble = %#v, want free P1 noble at AAA", noble)
			}
			if !strings.HasSuffix(noble.Name, " de AAA") || !strings.HasPrefix(noble.Name, map[string]string{"ADE": "Adelaide", "GUI": "Guy"}[noble.Code]) {
				t.Errorf("noble name = %q, want territory suffix", noble.Name)
			}
			wantSex := map[string]models.Sex{"ADE": models.SexFemale, "GUI": models.SexMale}[noble.Code]
			if noble.Sex != wantSex {
				t.Errorf("noble %s sex = %q, want %q (sex of its first name)", noble.Code, noble.Sex, wantSex)
			}
		}
		recruits := eventsOfType(first.Events, EventTypeRecruit)
		if len(recruits) != 2 || recruits[0].NobleCode == "" || recruits[0].NobleName == "" {
			t.Errorf("recruit events = %#v, want noble code and name", recruits)
		}
		for index, recruit := range recruits {
			wantOrderID := models.OrderID("O" + strconv.Itoa(index+1))
			if recruit.OrderID != wantOrderID || recruit.ResourceSpent != 0 {
				t.Errorf("recruit[%d] = %#v, want order %s and no resource spend", index, recruit, wantOrderID)
			}
		}
	})

	tests := []struct {
		name   string
		state  func(t *testing.T) *models.GameState
		reason string
	}{
		{
			name: "target not controlled",
			state: func(t *testing.T) *models.GameState {
				state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
				addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
				setTerritoryOwner(state, "AAA", "P2")
				return state
			},
			reason: "territory_not_controlled",
		},
		{
			name: "settlement has no army",
			state: func(t *testing.T) *models.GameState {
				state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
				addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
				holdAsFiefMember(state, "AAA", "P1")
				return state
			},
			reason: "noble_requires_owned_army",
		},
		{
			name: "army occupies a controlled wild territory",
			state: func(t *testing.T) *models.GameState {
				return winterTestState(t,
					[]models.Territory{territory("AAA", "AAA")},
					[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
				)
			},
			reason: "noble_requires_settlement",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := tt.state(t)
			validateTestState(t, state)
			resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
				"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitNoble, CardCode: "ADE", TerritoryID: "AAA"}},
			})
			if err != nil {
				t.Fatalf("ResolveWinter: %v", err)
			}
			if event := firstRejectedEvent(t, resolution.Events); event.Reason != tt.reason {
				t.Errorf("rejection reason = %q, want %q", event.Reason, tt.reason)
			}
			if len(resolution.State.Nobles) != len(state.Nobles) {
				t.Errorf("nobles = %#v, want no recruitment", resolution.State.Nobles)
			}
		})
	}
}

func TestResolveWinterTransferNoble(t *testing.T) {
	// P1 holds BBB with its army, P2 holds AAA; NOB is a P1 noble.
	newState := func(t *testing.T) *models.GameState {
		t.Helper()
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "BBB", "P2")
		state.Armies = []models.Army{
			{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		}
		state.NextArmyID = 3
		twoState := state.TerritoryStates["BBB"]
		twoState.Army = &state.Armies[0].ID
		state.TerritoryStates["BBB"] = twoState
		oneState := state.TerritoryStates["AAA"]
		oneState.Army = &state.Armies[1].ID
		state.TerritoryStates["AAA"] = oneState
		addNoble(state, "N1", "NOB", "P1", "AAA")
		return state
	}
	transfer := func(player models.PlayerID, destination models.TerritoryID) map[models.PlayerID][]models.WinterOrder {
		return map[models.PlayerID][]models.WinterOrder{
			player: {{ID: "O1", Type: models.WinterOrderTypeTransferNoble, NobleCode: "NOB", TerritoryID: destination}},
		}
	}

	t.Run("sends a free noble as a hostage to another player", func(t *testing.T) {
		state := newState(t)
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), transfer("P1", "BBB"))
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		noble := nobleByID(t, resolution.State, "N1")
		if noble.Status != models.NobleStatusHostage || noble.LocationID != "BBB" || noble.OwnerID != "P1" {
			t.Errorf("noble = %#v, want P1 hostage at BBB", noble)
		}
		transfers := eventsOfType(resolution.Events, EventTypeNobleTransfer)
		if len(transfers) != 1 || transfers[0].CaptorPlayerID != "P2" || transfers[0].PreviousStatus != models.NobleStatusFree {
			t.Errorf("transfer events = %#v, want one handing NOB to P2", transfers)
		}
	})

	t.Run("releases a hostage by sending it to its owner", func(t *testing.T) {
		state := newState(t)
		state.Nobles[0].LocationID = "BBB"
		state.Nobles[0].Status = models.NobleStatusHostage
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), transfer("P2", "AAA"))
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		noble := nobleByID(t, resolution.State, "N1")
		if noble.Status != models.NobleStatusFree || noble.LocationID != "AAA" {
			t.Errorf("released noble = %#v, want free at AAA", noble)
		}
	})

	t.Run("frees a prisoner at no cost", func(t *testing.T) {
		state := newState(t)
		state.Nobles[0].LocationID = "BBB"
		state.Nobles[0].Status = models.NobleStatusDungeon
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), transfer("P2", "AAA"))
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if noble := nobleByID(t, resolution.State, "N1"); noble.Status != models.NobleStatusFree {
			t.Errorf("noble = %#v, want free", noble)
		}
	})

	t.Run("keeps the status of a held noble passed on, unless one is given", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			initial   models.NobleStatus
			requested models.NobleStatus
			want      models.NobleStatus
		}{
			{"dungeon kept", models.NobleStatusDungeon, "", models.NobleStatusDungeon},
			{"hostage kept", models.NobleStatusHostage, "", models.NobleStatusHostage},
			{"hostage to dungeon", models.NobleStatusHostage, models.NobleStatusDungeon, models.NobleStatusDungeon},
			{"dungeon to hostage", models.NobleStatusDungeon, models.NobleStatusHostage, models.NobleStatusHostage},
		} {
			state := newState(t)
			state.Territories = append(state.Territories, territory("CCC", "CCC", "BBB"))
			state.Territories[1].Borders = append(state.Territories[1].Borders, models.Border{ID: "CCC", Kind: models.BorderNone})
			state.TerritoryStates["CCC"] = models.TerritoryState{Army: armyPointer("A3")}
			state.Armies = append(state.Armies, models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "CCC", Size: 1})
			state.NextArmyID = 4
			state.Nobles[0].LocationID = "BBB"
			state.Nobles[0].Status = tc.initial
			orders := transfer("P2", "CCC")
			orders["P2"][0].Status = tc.requested
			resolution, err := ResolveWinter(state, testBalance(), orders)
			if err != nil {
				t.Fatalf("%s: ResolveWinter: %v", tc.name, err)
			}
			if noble := nobleByID(t, resolution.State, "N1"); noble.Status != tc.want {
				t.Errorf("%s: status = %q, want %q", tc.name, noble.Status, tc.want)
			}
		}
	})

	t.Run("rejects a status when the recipient owns the noble", func(t *testing.T) {
		state := newState(t)
		state.Nobles[0].LocationID = "BBB"
		state.Nobles[0].Status = models.NobleStatusHostage
		orders := transfer("P2", "AAA")
		orders["P2"][0].Status = models.NobleStatusDungeon
		resolution, err := ResolveWinter(state, testBalance(), orders)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "transfer_status_to_owner" {
			t.Errorf("rejection = %#v", event)
		}
	})

	t.Run("passes a hostage on to a third player", func(t *testing.T) {
		state := newState(t)
		state.Territories = append(state.Territories, territory("CCC", "CCC", "BBB"))
		state.Territories[1].Borders = append(state.Territories[1].Borders, models.Border{ID: "CCC", Kind: models.BorderNone})
		state.TerritoryStates["CCC"] = models.TerritoryState{Army: armyPointer("A3")}
		state.NextArmyID = 4
		state.Armies = append(state.Armies, models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "CCC", Size: 1})
		state.Nobles[0].LocationID = "BBB"
		state.Nobles[0].Status = models.NobleStatusHostage
		resolution, err := ResolveWinter(state, testBalance(), transfer("P2", "CCC"))
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		noble := nobleByID(t, resolution.State, "N1")
		if noble.Status != models.NobleStatusHostage || noble.LocationID != "CCC" {
			t.Errorf("noble = %#v, want hostage at CCC", noble)
		}
	})

	tests := []struct {
		name        string
		mutate      func(*models.GameState)
		player      models.PlayerID
		destination models.TerritoryID
		reason      string
	}{
		{
			name:        "noble is not under the player's control",
			player:      "P2",
			destination: "AAA",
			reason:      "noble_not_controlled",
		},
		{
			name: "noble is a prisoner of another player",
			mutate: func(state *models.GameState) {
				state.Nobles[0].LocationID = "BBB"
				state.Nobles[0].Status = models.NobleStatusHostage
			},
			player:      "P1",
			destination: "AAA",
			reason:      "noble_not_controlled",
		},
		{
			name: "destination has no army",
			mutate: func(state *models.GameState) {
				state.Armies = state.Armies[1:]
				twoState := state.TerritoryStates["BBB"]
				twoState.Army = nil
				state.TerritoryStates["BBB"] = twoState
			},
			player:      "P1",
			destination: "BBB",
			reason:      "no_army_at_destination",
		},
		{
			name:        "destination holds the player's own army",
			player:      "P1",
			destination: "AAA",
			reason:      "transfer_to_self",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := newState(t)
			if tt.mutate != nil {
				tt.mutate(state)
			}
			validateTestState(t, state)
			resolution, err := ResolveWinter(state, testBalance(), transfer(tt.player, tt.destination))
			if err != nil {
				t.Fatalf("ResolveWinter: %v", err)
			}
			if event := firstRejectedEvent(t, resolution.Events); event.Reason != tt.reason {
				t.Errorf("rejection reason = %q, want %q", event.Reason, tt.reason)
			}
		})
	}
}

func TestResolveWinterRecruitTroop(t *testing.T) {
	t.Run("creates a new army with the next matricule", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		holdAsFiefMember(state, "AAA", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
		setTerritoryResources(state, "BBB", 2)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		army := armyByID(t, resolution.State, "A1")
		if army.OwnerID != "P1" || army.TerritoryID != "AAA" || army.Size != 1 {
			t.Errorf("new army = %#v", army)
		}
		recruits := eventsOfType(resolution.Events, EventTypeRecruit)
		if len(recruits) != 1 || recruits[0].ArmyID != "A1" || recruits[0].OrderID != "O1" || recruits[0].ResourceSpent != 1 {
			t.Errorf("recruit events = %#v, want matricule A1, order O1, and resource spend 1", recruits)
		}
	})

	t.Run("adds one troop to an existing army", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
		)
		holdAsFiefMember(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 2)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := armyByID(t, resolution.State, "A1").Size; got != 3 {
			t.Errorf("army size = %d, want 3", got)
		}
		if len(resolution.State.Armies) != 1 {
			t.Errorf("len(Armies) = %d, want no second army", len(resolution.State.Armies))
		}
	})

	t.Run("requires a free owned noble on a passable neighbor", func(t *testing.T) {
		cases := []struct {
			name     string
			location models.TerritoryID
			owner    models.PlayerID
			status   models.NobleStatus
		}{
			{name: "no noble"},
			{name: "foreign noble", location: "BBB", owner: "P2", status: models.NobleStatusFree},
			{name: "non adjacent location", location: "CCC", owner: "P1", status: models.NobleStatusFree},
			{name: "captured noble", location: "BBB", owner: "P1", status: models.NobleStatusHostage},
			{name: "dungeon noble", location: "BBB", owner: "P1", status: models.NobleStatusDungeon},
		}
		for _, tt := range cases {
			t.Run(tt.name, func(t *testing.T) {
				state := winterTestState(t,
					[]models.Territory{
						territory("AAA", "AAA", "BBB"),
						territory("BBB", "BBB", "AAA", "CCC"),
						territory("CCC", "CCC", "BBB"),
					},
					nil,
				)
				setTerritoryOwner(state, "AAA", "P1")
				setTerritoryOwner(state, "BBB", "P1")
				setTerritoryOwner(state, "CCC", "P1")
				if tt.location != "" {
					addNoble(state, "N1", "ONE", tt.owner, tt.location)
					state.Nobles[0].Status = tt.status
				}
				validateTestState(t, state)

				resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
					"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
				})
				if err != nil {
					t.Fatalf("ResolveWinter: %v", err)
				}
				if event := firstRejectedEvent(t, resolution.Events); event.Reason != "troop_requires_adjacent_noble" {
					t.Errorf("rejection reason = %q, want troop_requires_adjacent_noble", event.Reason)
				}
			})
		}
	})

	t.Run("accepts a free owned noble on the target", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 1)
		addNoble(state, "N1", "ONE", "P1", "AAA")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if recruits := eventsOfType(resolution.Events, EventTypeRecruit); len(recruits) != 1 || recruits[0].OrderID != "O1" {
			t.Errorf("recruit events = %#v, want one successful target recruitment", recruits)
		}
	})

	t.Run("reports the rejection reason", func(t *testing.T) {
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
		setTerritoryResources(state, "AAA", 1)
		// A hostage is no free noble to back the recruitment, but it counts
		// for the troop cap: the two army-held cells keep their troop.
		addNoble(state, "N1", "ONE", "P1", "AAA")
		state.Nobles[0].Status = models.NobleStatusHostage
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		report := BuildTurnReport(state, resolution.State, resolution.Events, nil)
		if report.Winter == nil || len(report.Winter.Investments) != 1 {
			t.Fatalf("winter investments = %#v, want one rejection", report.Winter)
		}
		investment := report.Winter.Investments[0]
		if investment.Outcome != OutcomeFailure || investment.Cost != 0 || investment.Reason != "troop_requires_adjacent_noble" {
			t.Errorf("investment = %#v, want explicit troop_requires_adjacent_noble rejection", investment)
		}
		if investment.Order == nil || investment.Order.TerritoryID != "AAA" {
			t.Errorf("rejected order = %#v, want target AAA", investment.Order)
		}
	})

	t.Run("rejects an uncontrolled target", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "territory_not_controlled" {
			t.Errorf("rejection = %#v", event)
		}
	})
}

func TestResolveWinterConstruction(t *testing.T) {
	t.Run("builds infrastructure on controlled empty tiles", func(t *testing.T) {
		for _, infrastructureType := range []models.InfraType{
			models.InfraTypeMill,
			models.InfraTypeSupplyDepot,
		} {
			t.Run(string(infrastructureType), func(t *testing.T) {
				balance := testBalance()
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
				setTerritoryResources(state, "AAA", 20)
				validateTestState(t, state)

				resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
					"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "BBB", InfraType: infrastructureType}},
				})
				if err != nil {
					t.Fatalf("ResolveWinter: %v", err)
				}
				infrastructure := infrastructureAtState(t, resolution.State, "BBB")
				if infrastructure.Type != infrastructureType || infrastructure.Level != 1 {
					t.Errorf("infrastructure = %#v, want %q level 1", infrastructure, infrastructureType)
				}
				builds := eventsOfType(resolution.Events, EventTypeBuild)
				if len(builds) != 1 || builds[0].InfrastructureType != infrastructureType || builds[0].Level != 1 || builds[0].OrderID != "O1" {
					t.Errorf("build events = %#v", builds)
				}
				wantCost, exists := infrastructureCost(balance.Costs, infrastructureType)
				if !exists || builds[0].ResourceSpent != wantCost {
					t.Errorf("build resource spend = %d, want %d", builds[0].ResourceSpent, wantCost)
				}
			})
		}
	})

	t.Run("upgrades a mill with progressive costs", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		setTerritoryResources(state, "BBB", 12)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {
				{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeMill},
				{ID: "O2", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeMill},
			},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := infrastructureAtState(t, resolution.State, "AAA").Level; got != 3 {
			t.Errorf("mill level = %d, want 3", got)
		}
		upgrades := eventsOfType(resolution.Events, EventTypeUpgrade)
		if len(upgrades) != 2 {
			t.Errorf("upgrade events = %#v", upgrades)
			return
		}
		for index, want := range []struct {
			orderID models.OrderID
			level   int
			cost    int
		}{
			{orderID: "O1", level: 2, cost: 5},
			{orderID: "O2", level: 3, cost: 7},
		} {
			upgrade := upgrades[index]
			if upgrade.Level != want.level || upgrade.OrderID != want.orderID || upgrade.ResourceSpent != want.cost {
				t.Errorf("upgrade[%d] = %#v, want order %s, level %d, cost %d", index, upgrade, want.orderID, want.level, want.cost)
			}
		}
	})

	t.Run("rejects a mill upgrade at the maximum level without payment", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 3, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		setTerritoryResources(state, "BBB", 10)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeMill}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := infrastructureAtState(t, resolution.State, "AAA").Level; got != 3 {
			t.Errorf("mill level = %d, want unchanged level 3", got)
		}
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 5 {
			t.Errorf("funding stock = %d, want 5 after conservation without payment", got)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "mill_max_level_reached" {
			t.Errorf("rejection = %#v, want mill_max_level_reached", event)
		} else if event.ResourceSpent != 0 {
			t.Errorf("rejected resource spend = %d, want 0", event.ResourceSpent)
		}
	})

	t.Run("mill requires a productive adjacent tile when the target is empty", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(state, "AAA", "P1")
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeMill}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "mill_requires_productive_neighbor" {
			t.Errorf("rejection = %#v", event)
		}

		state = winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 3)
		validateTestState(t, state)
		resolution, err = ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "BBB", InfraType: models.InfraTypeMill}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter(adjacent productive): %v", err)
		}
		if infrastructure := infrastructureAtState(t, resolution.State, "BBB"); infrastructure.Type != models.InfraTypeMill {
			t.Errorf("infrastructure = %#v, want mill", infrastructure)
		}
	})

	t.Run("isolated mill can still be upgraded, paying from its own stock", func(t *testing.T) {
		// The productive-neighbor requirement only gates building a new
		// mill: an isolated mill already standing can always be upgraded,
		// since it can now pay for itself (see #195).
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeMill}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := infrastructureAtState(t, resolution.State, "AAA").Level; got != 2 {
			t.Errorf("isolated mill level = %d, want 2 after a self-funded upgrade", got)
		}
		upgrades := eventsOfType(resolution.Events, EventTypeUpgrade)
		if len(upgrades) != 1 || upgrades[0].ResourceSpent != 5 {
			t.Errorf("upgrade events = %#v, want one upgrade spending 5 from the mill's own stock", upgrades)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("mill stock after upgrade = %d, want 0 (5 spent, ceil(0/2) conserved)", got)
		}
	})

	t.Run("mill upgrade pays itself first, then the village its production feeds before the castle", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("MIL", "MIL", "AVI", "ZCH"),
				territory("AVI", "AVI", "MIL"),
				territory("ZCH", "ZCH", "MIL"),
			},
			nil,
		)
		setTerritoryOwner(state, "MIL", "P1")
		setTerritoryOwner(state, "AVI", "P1")
		setTerritoryOwner(state, "ZCH", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "MIL"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AVI"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "ZCH"})
		setTerritoryResources(state, "MIL", 2)
		setTerritoryResources(state, "AVI", 100)
		setTerritoryResources(state, "ZCH", 3)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "MIL", InfraType: models.InfraTypeMill}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := infrastructureAtState(t, resolution.State, "MIL").Level; got != 2 {
			t.Errorf("mill level = %d, want 2", got)
		}
		// Cost 5 = 2 from the mill's own stock, plus 3 from the village at
		// AVI, the village the mill's production feeds (a village beats a
		// castle); the castle at ZCH is left alone.
		if got := resolution.State.TerritoryStates["ZCH"].Resources; got != 2 {
			t.Errorf("castle stock = %d, want untouched by payment, only halved by winter conservation to 2", got)
		}
		if got := resolution.State.TerritoryStates["AVI"].Resources; got != 49 {
			t.Errorf("village stock = %d, want 97 after paying 3, halved by winter conservation to 49", got)
		}
	})

	// A village fortified by C C keeps its own InfraType and, since it never
	// becomes a castle, is never eligible for the automatic first-capital
	// assignment either (that assignment keys off the order's InfraType, but
	// electing a capital still requires an actual controlled castle, GDD §8).
	t.Run("C C on a village fortifies it in place without electing a capital", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 10)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeCastle}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		infrastructure := infrastructureAtState(t, resolution.State, "AAA")
		if infrastructure.ID != "I1" || infrastructure.Type != models.InfraTypeVillage || !infrastructure.Fortified {
			t.Errorf("infrastructure = %#v, want fortified village I1", infrastructure)
		}
		for _, player := range resolution.State.Players {
			if player.ID == "P1" && player.CapitalCastleID != nil {
				t.Errorf("capital = %q, want none: a fortified village is not a castle", *player.CapitalCastleID)
			}
		}
		capitalEvents := eventsOfType(resolution.Events, EventTypeCapitalElected)
		fortifyEvents := eventsOfType(resolution.Events, EventTypeFortify)
		if len(capitalEvents) != 0 || len(fortifyEvents) != 1 || fortifyEvents[0].OrderID != "O1" || fortifyEvents[0].ResourceSpent != testBalance().Costs.Castle {
			t.Errorf("events = %#v, want a single fortify event for order O1 and no capital election", resolution.Events)
		}
	})

	t.Run("village fortification preserves the village stock", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Castle = 0
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeCastle}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
			t.Errorf("fortified village stock = %d, want ceil(5/2)=3", got)
		}
	})

	// TestResolveWinterConstruction/village_already_fortified locks in #193:
	// a second C C on an already-fortified village is rejected with no
	// charge.
	t.Run("village already fortified", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA", Fortified: true})
		setTerritoryResources(state, "AAA", 10)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeCastle}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "village_already_fortified" {
			t.Errorf("rejection = %#v", event)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 5 {
			t.Errorf("stock = %d, want ceil(10/2)=5 after conservation without payment", got)
		}
	})

	t.Run("rejects construction on an occupied infrastructure or uncontrolled tile", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {
				{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeSupplyDepot},
				{ID: "O2", Type: models.WinterOrderTypeBuild, TerritoryID: "BBB", InfraType: models.InfraTypeSupplyDepot},
			},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		rejections := eventsOfType(resolution.Events, EventTypeRejected)
		if len(rejections) != 2 || rejections[0].Reason != "structure_present" || rejections[1].Reason != "territory_not_controlled" {
			t.Errorf("rejections = %#v", rejections)
		}
	})
}

func TestResolveWinterCastleFeedsSupplyOnFollowingActionTurn(t *testing.T) {
	state := winterTestState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB", "DDD"),
			territory("DDD", "DDD", "CCC", "EEE"),
			territory("EEE", "EEE", "DDD"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "EEE", Size: 2}},
	)
	setTerritoryOwner(state, "AAA", "P1")
	setTerritoryOwner(state, "BBB", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	setTerritoryResources(state, "AAA", 10)
	validateTestState(t, state)

	winter, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
		"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "BBB", InfraType: models.InfraTypeCastle}},
	})
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if infrastructure := infrastructureAtState(t, winter.State, "BBB"); infrastructure.Type != models.InfraTypeCastle {
		t.Fatalf("infrastructure = %#v, want castle", infrastructure)
	}
	winter.State.Turn = 5
	winter.State.Season = models.SeasonSpring

	action, err := Resolve(winter.State, testBalance())
	if err != nil {
		t.Fatalf("Resolve(after castle): %v", err)
	}
	if hasFamineEvent(action.Events, "A1") {
		t.Errorf("events = %#v, want new castle source to feed A1", action.Events)
	}
}

func TestResolveWinterStocksAndRepatriation(t *testing.T) {
	t.Run("invests before conserving and repatriating", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 6
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "BBB", 10)
		addNoble(state, "N1", "ONE", "P1", "AAA")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "BBB"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
			t.Errorf("village stock = %d, want 1 after 10-6 -> 4, keeping its reserve of 1", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 2 {
			t.Errorf("capital stock = %d, want the village surplus 3 conserved as ceil(3/2) = 2", got)
		}
		stocks := eventsOfType(resolution.Events, EventTypeWinterStock)
		if len(stocks) != 2 || stocks[1].TerritoryID != "BBB" || stocks[1].StockBefore != 10 || stocks[1].StockAfter != 1 {
			t.Errorf("winter stock events = %#v", stocks)
		}
	})

	t.Run("noncapital castle keeps its reserve of one", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "BBB", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
			t.Errorf("noncapital castle stock = %d, want castle_stock_cap = 1", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 2 {
			t.Errorf("capital stock = %d, want the 4 R surplus conserved as 2", got)
		}
	})

	t.Run("uncontrolled village is conserved but not repatriated", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "BBB", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 3 {
			t.Errorf("uncontrolled village stock = %d, want ceil(5/2)=3", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("capital stock = %d, want no transfer from uncontrolled village", got)
		}
		stocks := eventsOfType(resolution.Events, EventTypeWinterStock)
		if len(stocks) != 2 || stocks[1].TerritoryID != "BBB" || stocks[1].OwnerID != "" || stocks[1].StockBefore != 5 || stocks[1].StockAfter != 3 {
			t.Errorf("neutral winter stock events = %#v, want neutral owner and conservation", stocks)
		}
	})

	t.Run("mill stock is conserved on its own case, not poured into its castle", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "MIL"),
				territory("MIL", "MIL", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "MIL", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "MIL"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "MIL", 7)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["MIL"].Resources; got != 4 {
			t.Errorf("mill stock = %d, want ceil(7/2)=4 kept on its own case", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("capital stock = %d, want nothing from the mill", got)
		}
	})

	t.Run("mill stock stays on its case beside a village that repatriates", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "VIL"),
				territory("VIL", "VIL", "AAA", "MIL"),
				territory("MIL", "MIL", "VIL"),
			},
			nil,
		)
		setTerritoryOwner(state, "VIL", "P1")
		setTerritoryOwner(state, "MIL", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "VIL"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeMill, Level: 1, TerritoryID: "MIL"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "MIL", 9)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		// ceil(9/2)=5 stays on MIL; neither VIL nor the capital receives any.
		want := map[models.TerritoryID]int{"MIL": 5, "VIL": 0, "AAA": 0}
		for territoryID, stock := range want {
			if got := resolution.State.TerritoryStates[territoryID].Resources; got != stock {
				t.Errorf("%s stock = %d, want %d", territoryID, got, stock)
			}
		}
	})

	t.Run("isolated mill keeps its conserved stock", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA", "MIL"),
				territory("MIL", "MIL", "BBB"),
			},
			nil,
		)
		setTerritoryOwner(state, "BBB", "P1")
		setTerritoryOwner(state, "MIL", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "MIL"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "MIL", 7)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["MIL"].Resources; got != 4 {
			t.Errorf("mill stock = %d, want ceil(7/2)=4 kept in place", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("capital stock = %d, want nothing from an isolated mill", got)
		}
	})

	t.Run("mill of a player without a capital keeps its conserved stock", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "MIL"),
				territory("MIL", "MIL", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		setTerritoryOwner(state, "MIL", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "MIL"})
		setTerritoryResources(state, "MIL", 7)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["MIL"].Resources; got != 4 {
			t.Errorf("mill stock = %d, want ceil(7/2)=4 kept in place without a capital", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("castle stock = %d, want nothing poured without a capital", got)
		}
	})

	t.Run("mill keeps its stock when its recipient village is occupied", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("CCC", "CCC", "VIL"),
				territory("VIL", "VIL", "CCC", "MIL"),
				territory("MIL", "MIL", "VIL"),
			},
			[]models.Army{{ID: "A2", OwnerID: "P2", TerritoryID: "VIL", Size: 1}},
		)
		// VIL is a member of P1's barony, occupied by P2's army.
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
			Territories: []models.TerritoryID{"CCC", "VIL", "MIL"}, OwnerID: "P1",
		}}
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "VIL"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeMill, Level: 1, TerritoryID: "MIL"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "MIL", 7)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["MIL"].Resources; got != 4 {
			t.Errorf("mill stock = %d, want ceil(7/2)=4 kept behind the occupied village", got)
		}
		if got := resolution.State.TerritoryStates["CCC"].Resources; got != 0 {
			t.Errorf("capital stock = %d, want nothing through the occupied village", got)
		}
	})

	t.Run("uncontrolled mill keeps its conserved stock", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "MIL"),
				territory("MIL", "MIL", "AAA"),
			},
			nil,
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "MIL"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "MIL", 7)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["MIL"].Resources; got != 4 {
			t.Errorf("mill stock = %d, want ceil(7/2)=4 kept in place", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("capital stock = %d, want nothing from an uncontrolled mill", got)
		}
	})

	t.Run("a player without a capital keeps its controlled stock in place", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(state, "AAA", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
			t.Errorf("stock = %d, want 3 with no repatriation", got)
		}
	})

	t.Run("capital accumulates without a retention cap", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "AAA", 5)
		setTerritoryResources(state, "BBB", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 5 {
			t.Errorf("capital stock = %d, want 5 = ceil((5 + 4 repatriated) / 2)", got)
		}
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
			t.Errorf("noncapital castle stock = %d, want its reserve of 1", got)
		}
	})

	t.Run("a fief settlement repatriates to the fief capital, not the player's capital", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA"),
				territory("CCC", "CCC", "VIL", "EEE"),
				territory("VIL", "VIL", "CCC"),
				territory("EEE", "EEE", "CCC"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
			Territories: []models.TerritoryID{"CCC", "VIL", "EEE"}, OwnerID: "P1",
		}}
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "VIL"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "VIL", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		// VIL keeps 1 and sends 4 to the fief capital CCC, which conserves 2.
		want := map[models.TerritoryID]int{"VIL": 1, "CCC": 2, "AAA": 0}
		for territoryID, stock := range want {
			if got := resolution.State.TerritoryStates[territoryID].Resources; got != stock {
				t.Errorf("%s stock = %d, want %d", territoryID, got, stock)
			}
		}
	})

	t.Run("uses configured conservation and retention caps", func(t *testing.T) {
		balance := testBalance()
		balance.WinterStockDivisor = 3
		balance.VillageStockCap = 0
		balance.CastleStockCap = 0
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "BBB", 5)
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		// The village empties to its cap of 0, the capital hands it 1 R back
		// (ceil(1/3) = 1) and keeps 4, conserved as ceil(4/3) = 2.
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
			t.Errorf("village stock = %d, want the 1 R handed out by the capital", got)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 2 {
			t.Errorf("capital stock = %d, want ceil(4/3)=2", got)
		}
	})
}

func TestResolveWinterCapital(t *testing.T) {
	t.Run("elect capital replaces the current designation", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			nil,
		)
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		setCapital(state, "P1", "I1")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeElectCapital, TerritoryID: "BBB"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := capitalID(t, resolution.State, "P1"); got != "I2" {
			t.Errorf("capital = %q, want I2", got)
		}
		events := eventsOfType(resolution.Events, EventTypeCapitalElected)
		if len(events) != 1 || events[0].InfrastructureID != "I2" || events[0].OrderID != "O1" || events[0].ResourceSpent != 0 || events[0].Automatic {
			t.Errorf("capital events = %#v", events)
		}
	})

	t.Run("election requires a controlled castle", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeElectCapital, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if event := firstRejectedEvent(t, resolution.Events); event.Reason != "capital_requires_controlled_castle" {
			t.Errorf("rejection = %#v", event)
		}
	})

	t.Run("destroyed capital is cleared", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{territory("AAA", "AAA")},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "AAA", 5)
		addNoble(state, "N1", "ONE", "P1", "AAA")
		addNoble(state, "N2", "TWO", "P1", "AAA")
		state.Nobles[1].Status = models.NobleStatusHostage
		addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypePillage, PositionID: "AAA"})
		state.Turn = 1
		state.Season = models.SeasonSpring
		validateTestState(t, state)

		action, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve(pillage) = %v", err)
		}
		for _, player := range action.State.Players {
			if player.ID == "P1" && player.CapitalCastleID != nil {
				t.Errorf("capital = %q, want cleared after destruction", *player.CapitalCastleID)
			}
		}
		if got := action.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("destroyed castle stock = %d, want cleared with the settlement", got)
		}
	})

	t.Run("losing and retaking a castle does not restore its former capital designation", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{territory("AAA", "AAA")},
			[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "AAA", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		setCapital(state, "P1", "I1")
		validateTestState(t, state)

		lost, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve(control loss): %v", err)
		}
		for _, player := range lost.State.Players {
			if player.ID == "P1" && player.CapitalCastleID != nil {
				t.Errorf("capital = %q, want cleared after control loss", *player.CapitalCastleID)
			}
		}
		lost.State.Armies[0].OwnerID = "P1"
		lost.State.Turn = 2
		lost.State.Season = models.SeasonSummer
		retaken, err := Resolve(lost.State, testBalance())
		if err != nil {
			t.Fatalf("Resolve(recapture): %v", err)
		}
		if owner := controllerOf(retaken.State, "AAA"); owner == nil || *owner != "P1" {
			t.Errorf("territory owner = %v, want P1", owner)
		}
		for _, player := range retaken.State.Players {
			if player.ID == "P1" && player.CapitalCastleID != nil {
				t.Errorf("capital = %q, must remain nil until redesignation", *player.CapitalCastleID)
			}
		}
	})
}

func TestResolveWinterTruceMultiPlayerAndDeterminism(t *testing.T) {
	t.Run("rejects the resolver that does not match the current season", func(t *testing.T) {
		winter := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(winter, "AAA", "P1")
		addInfrastructure(winter, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(winter, "AAA", 5)
		validateTestState(t, winter)
		if _, err := Resolve(winter, testBalance()); err == nil || !strings.Contains(err.Error(), "must use ResolveWinter") {
			t.Errorf("Resolve(winter) error = %v", err)
		}
		if winter.Season != models.SeasonWinter || winter.Turn != 4 || winter.TerritoryStates["AAA"].Resources != 5 {
			t.Errorf("Resolve changed a rejected winter input: %#v", winter)
		}

		action := testState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		setTerritoryOwner(action, "AAA", "P1")
		addInfrastructure(action, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setTerritoryResources(action, "AAA", 5)
		validateTestState(t, action)
		if _, err := ResolveWinter(action, testBalance(), nil); err == nil || !strings.Contains(err.Error(), "must use Resolve") {
			t.Errorf("ResolveWinter(action) error = %v", err)
		}
		if action.Season != models.SeasonSpring || action.Turn != 1 || action.TerritoryStates["AAA"].Resources != 5 {
			t.Errorf("ResolveWinter changed a rejected action input: %#v", action)
		}
	})

	t.Run("rejects an unusable winter stock divisor", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		validateTestState(t, state)
		balance := testBalance()
		balance.WinterStockDivisor = 0
		if _, err := ResolveWinter(state, balance, nil); err == nil || !strings.Contains(err.Error(), "winter stock divisor") {
			t.Errorf("ResolveWinter error = %v, want divisor validation", err)
		}
	})

	t.Run("does not resolve chains, combat, or supply", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{territory("AAA", "AAA")},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 10}},
		)
		addNoble(state, "N1", "ONE", "P1", "AAA")
		addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if resolution.State.Turn != state.Turn || resolution.State.Season != state.Season {
			t.Errorf("calendar = %d/%q, want unchanged %d/%q", resolution.State.Turn, resolution.State.Season, state.Turn, state.Season)
		}
		if !reflect.DeepEqual(resolution.State.Chains, state.Chains) || !reflect.DeepEqual(resolution.State.Armies, state.Armies) {
			t.Errorf("winter changed chains or armies: chains=%#v armies=%#v", resolution.State.Chains, resolution.State.Armies)
		}
		for _, forbidden := range []EventType{EventTypeSupply, EventTypeFamine, EventTypeCombat, EventTypeMovement, EventTypeOrderOutcome} {
			if containsEvent(resolution.Events, forbidden) {
				t.Errorf("events = %#v, must not contain %q during winter", resolution.Events, forbidden)
			}
		}
	})

	t.Run("processes players by ID and conserves globally once", func(t *testing.T) {
		balance := testBalance()
		balance.Costs.Troop = 0
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
				territory("CCC", "CCC", "DDD"),
				territory("DDD", "DDD", "CCC"),
			},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		setTerritoryOwner(state, "CCC", "P2")
		setTerritoryOwner(state, "DDD", "P2")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "CCC"})
		setTerritoryResources(state, "AAA", 5)
		setTerritoryResources(state, "CCC", 5)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		addNoble(state, "N2", "TWO", "P2", "DDD")
		validateTestState(t, state)

		resolution, err := ResolveWinter(state, balance, map[models.PlayerID][]models.WinterOrder{
			"P2": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "CCC"}},
			"P1": {{ID: "O1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}},
		})
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		recruits := eventsOfType(resolution.Events, EventTypeRecruit)
		if len(recruits) != 2 || recruits[0].OwnerID != "P1" || recruits[1].OwnerID != "P2" {
			t.Errorf("recruit event order = %#v, want P1 then P2", recruits)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
			t.Errorf("P1 stock = %d, want 3 after one conservation pass", got)
		}
		if got := resolution.State.TerritoryStates["CCC"].Resources; got != 3 {
			t.Errorf("P2 stock = %d, want 3 after one conservation pass", got)
		}
	})

	t.Run("is pure and deterministic", func(t *testing.T) {
		state := winterTestState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)
		state.Seed = "deterministic-winter"
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		setCapital(state, "P1", "I1")
		setTerritoryResources(state, "AAA", 10)
		addNoble(state, "N1", "ONE", "P1", "BBB")
		validateTestState(t, state)
		before := cloneGameState(state)
		ordersByPlayer := map[models.PlayerID][]models.WinterOrder{
			"P1": {
				{ID: "O1", Type: models.WinterOrderTypeRecruitNoble, TerritoryID: "AAA"},
				{ID: "O2", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"},
			},
		}

		first, err := ResolveWinter(state, testBalance(), ordersByPlayer)
		if err != nil {
			t.Fatalf("ResolveWinter(first): %v", err)
		}
		second, err := ResolveWinter(state, testBalance(), ordersByPlayer)
		if err != nil {
			t.Fatalf("ResolveWinter(second): %v", err)
		}
		if !reflect.DeepEqual(first, second) {
			t.Error("same input produced different output")
		}
		if !reflect.DeepEqual(state, before) {
			t.Errorf("ResolveWinter mutated its input: got %#v, want %#v", state, before)
		}
	})

	t.Run("reports an unknown submitted player deterministically", func(t *testing.T) {
		state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
		validateTestState(t, state)
		_, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
			"Z9": nil,
			"A0": nil,
		})
		if err == nil || !strings.Contains(err.Error(), `unknown player "A0"`) {
			t.Errorf("ResolveWinter error = %v, want deterministic A0 error", err)
		}
	})
}

func TestResolveUsesConfiguredBalance(t *testing.T) {
	state := testState(t, []models.Territory{territory("AAA", "AAA")}, nil)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	// No army garrisons AAA: anchor it as P1's capital so control resolution
	// (now ahead of ravitaillement, #208) does not release it as unanchored
	// before income can credit it.
	setCapital(state, "P1", "I1")
	validateTestState(t, state)
	balance := testBalance()
	balance.OccupationIncome = 7

	resolution, err := Resolve(state, balance)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 7 {
		t.Errorf("stock = %d, want configured occupation income 7", got)
	}
}

// handoutState builds a P1 line AAA(capital)-BBB-CCC-DDD of castles and
// villages, with the capital holding capitalStock.
func handoutState(t *testing.T, capitalStock int) *models.GameState {
	t.Helper()
	state := winterTestState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB", "DDD"),
			territory("DDD", "DDD", "CCC"),
		},
		nil,
	)
	for _, id := range []models.TerritoryID{"BBB", "CCC", "DDD"} {
		setTerritoryOwner(state, id, "P1")
	}
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "CCC"})
	addInfrastructure(state, models.Infrastructure{ID: "I4", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "DDD"})
	setCapital(state, "P1", "I1")
	setTerritoryResources(state, "AAA", capitalStock)
	return state
}

func handoutDestinations(events []Event) []models.TerritoryID {
	destinations := make([]models.TerritoryID, 0)
	for _, event := range eventsOfType(events, EventTypeWinterHandout) {
		destinations = append(destinations, event.DestinationID)
	}
	return destinations
}

func TestWinterCapitalHandout(t *testing.T) {
	t.Run("nearest empty nodes first, capital keeps one", func(t *testing.T) {
		state := handoutState(t, 3)
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := handoutDestinations(resolution.Events); !slices.Equal(got, []models.TerritoryID{"BBB", "CCC"}) {
			t.Errorf("handouts = %v, want [BBB CCC]", got)
		}
		want := map[models.TerritoryID]int{"AAA": 1, "BBB": 1, "CCC": 1, "DDD": 0}
		for territoryID, stock := range want {
			if got := resolution.State.TerritoryStates[territoryID].Resources; got != stock {
				t.Errorf("%s stock = %d, want %d", territoryID, got, stock)
			}
		}
	})

	t.Run("a node that already holds stock is skipped", func(t *testing.T) {
		state := handoutState(t, 3)
		setTerritoryResources(state, "BBB", 1)
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := handoutDestinations(resolution.Events); !slices.Equal(got, []models.TerritoryID{"CCC", "DDD"}) {
			t.Errorf("handouts = %v, want [CCC DDD]", got)
		}
	})

	t.Run("a node cut off by an enemy army receives nothing", func(t *testing.T) {
		state := handoutState(t, 9)
		// P2 takes BBB: the line is cut, CCC and DDD are no longer linked.
		setTerritoryOwner(state, "BBB", "P2")
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := handoutDestinations(resolution.Events); len(got) != 0 {
			t.Errorf("handouts = %v, want none: BBB is occupied and CCC, DDD are cut off", got)
		}
	})

	t.Run("a node occupied against its controller receives nothing", func(t *testing.T) {
		state := handoutState(t, 9)
		// BBB, CCC and DDD form a P1 fief but P2 stands on it.
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "BBB",
			Territories: []models.TerritoryID{"BBB", "CCC", "DDD"}, OwnerID: "P1",
		}}
		setTerritoryOwner(state, "DDD", "P2")
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		if got := handoutDestinations(resolution.Events); !slices.Equal(got, []models.TerritoryID{"BBB", "CCC"}) {
			t.Errorf("handouts = %v, want [BBB CCC]", got)
		}
		if got := resolution.State.TerritoryStates["DDD"].Resources; got != 0 {
			t.Errorf("occupied village stock = %d, want 0", got)
		}
	})

	t.Run("depot repatriates its surplus, then keeps its reserve halved", func(t *testing.T) {
		state := handoutState(t, 1)
		setTerritoryResources(state, "CCC", 5)
		validateTestState(t, state)
		resolution, err := ResolveWinter(state, testBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		reserve := testBalance().VillageStockCap
		if got, want := resolution.State.TerritoryStates["CCC"].Resources, (reserve+1)/2; got != want {
			t.Errorf("depot stock = %d, want its reserve %d conserved as %d", got, reserve, want)
		}
	})

	// Guards the ordering in ResolveWinter: the handout runs before the
	// snapshot the prosperity loss is measured against. Taking the snapshot
	// first makes the capital's 3 R look like a 2 R conservation loss and a
	// village is founded.
	t.Run("handouts are not counted as conservation loss", func(t *testing.T) {
		with := handoutState(t, 3)
		validateTestState(t, with)
		balance := testBalance()
		balance.ProsperityLossThreshold = 1
		resolution, err := ResolveWinter(with, balance, nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		// Capital 3 -> hands 2, keeps 1; conservation then loses nothing
		// (ceil(1/2) = 1 each): no prosperity loss is reported.
		for _, event := range resolution.Events {
			if event.Type == EventTypeProsperityFounded {
				t.Errorf("unexpected prosperity event %#v", event)
			}
		}
		total := 0
		for _, state := range resolution.State.TerritoryStates {
			total += state.Resources
		}
		if total != 3 {
			t.Errorf("total stock = %d, want 3 after a lossless handout", total)
		}
	})
}
