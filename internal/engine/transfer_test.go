package engine

import (
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// addSenderGrid gives the army standing on territoryID a supply grid: a depot
// the army controls, so that destinations within supply_range of it are in range.
func addSenderGrid(state *models.GameState, territoryID models.TerritoryID) {
	addInfrastructure(state, models.Infrastructure{
		ID: models.InfraID("D" + string(territoryID)), Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: territoryID,
	})
}

// TestResolveTransferFailsForArmyStarvingSinceLastTurn covers #208's point
// that famished_sender now reads the sending army's persisted
// models.Army.Starving flag, carried over from last turn's ravitaillement,
// not a flag computed within this same turn (which no longer runs before
// movement at all).
func TestResolveTransferFailsForArmyStarvingSinceLastTurn(t *testing.T) {
	state := testState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	validateTestState(t, state)

	turn1, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("turn 1 Resolve: %v", err)
	}
	if army := armyByID(t, turn1.State, "A1"); !army.Starving {
		t.Fatalf("A1 after turn 1 = %+v, want starving", army)
	}

	state2 := cloneGameState(turn1.State)
	state2.Territories = append(state2.Territories, territory("BBB", "BBB", "AAA"))
	state2.TerritoryStates["BBB"] = models.TerritoryState{}
	for i := range state2.Territories {
		if state2.Territories[i].ID == "AAA" {
			state2.Territories[i].Borders = append(state2.Territories[i].Borders, models.Border{ID: "BBB", Kind: models.BorderNone})
		}
	}
	// A recipient army of another player at BBB, so the transfer order
	// itself is otherwise valid: only the sender's persisted famine should
	// block it.
	state2.Armies = append(state2.Armies, models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1})
	recipientState := state2.TerritoryStates["BBB"]
	recipientArmyID := models.ArmyID("A2")
	recipientState.Army = &recipientArmyID
	state2.TerritoryStates["BBB"] = recipientState
	state2.NextArmyID = nextArmyID(state2.Armies)
	addNoble(state2, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state2, "AAA")
	addChain(t, state2, "A1", "N1", models.Order{
		Type: models.OrderTypeTransfer, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}, Amount: 1,
	})
	validateTestState(t, state2)

	turn2, err := Resolve(state2, testBalance())
	if err != nil {
		t.Fatalf("turn 2 Resolve: %v", err)
	}
	outcome, found := findOutcome(turn2.Events, "O1")
	if !found || outcome.Reason != "famished_sender" {
		t.Errorf("transfer outcome = %#v, found=%t, want famished_sender", outcome, found)
	}
}

func TestResolveTransferToRecipientArmyAndConsumesLocalCacheFirst(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state, "AAA")
	setTerritoryResources(state, "AAA", 4)
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeTransfer,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"},
		Amount:     1,
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
		t.Errorf("source resources = %d, want 3", got)
	}
	if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
		t.Errorf("target resources = %d, want 1", got)
	}
	event, ok := findEvent(resolution.Events, EventTypeTransfer)
	if !ok || event.OtherArmyID != "A2" || event.ResourceAmount != 1 || event.Partial {
		t.Errorf("transfer event = %#v, want full transfer to A2", event)
	}
}

func TestResolveTransferShortageDoesNotBreakSingleChain(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state, "AAA")
	addChainOrders(t, state, "A1", "N1",
		models.Order{Type: models.OrderTypeTransfer, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}, Amount: 1},
		stayAt("AAA"),
	)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	outcome, ok := findOutcome(resolution.Events, "O1")
	if !ok || outcome.Outcome != OutcomeFailure || outcome.Reason != "insufficient_resources" || outcome.Progression != ProgressionAdvanced {
		t.Errorf("short transfer outcome = %#v, want non-breaking failure", outcome)
	}
	chain := chainOf(resolution.State, "A1")
	if chain == nil || chain.CurrentIndex != 1 || chain.Orders[chain.CurrentIndex].Type != models.OrderTypeManeuver {
		t.Fatalf("chain after shortage = %#v, want advanced to the maneuver", chain)
	}
}

func TestResolveLoopTransferUsesPartialFinalShipment(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state, "AAA")
	// Preset below the requested amount (the army's transfer capacity, 4):
	// transfers now execute before ravitaillement (#208), so nothing else
	// draws from AAA's stock first any more, and the shortfall must come
	// from the preset itself to still force a partial shipment.
	setTerritoryResources(state, "AAA", 3)
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeTransfer,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"},
		Amount:     4,
		Liaison:    models.LiaisonModeLoop,
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
		t.Errorf("source resources = %d, want exhausted cache", got)
	}
	if got := resolution.State.TerritoryStates["BBB"].Resources; got != 3 {
		t.Errorf("target resources = %d, want partial shipment of 3", got)
	}
	event, ok := findEvent(resolution.Events, EventTypeTransfer)
	if !ok || event.ResourceAmount != 3 || !event.Partial {
		t.Errorf("partial transfer event = %#v", event)
	}
	if chainOf(resolution.State, "A1") != nil {
		t.Fatal("completed loop transfer should consume its chain")
	}
}

// transferLineState builds a line of plain territories LAX..., a depot-backed army
// A1 of P1 on LAX holding 4 R, and the given armies; the first order of the
// chain of A1 is a transfer of 1 R to target.
func transferLineState(t *testing.T, size int, target models.TerritoryID, armies ...models.Army) *models.GameState {
	t.Helper()
	state := testState(t, gridLine(size), append([]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "LAX", Size: 1}}, armies...))
	addNoble(state, "N1", "ONE", "P1", "LAX")
	addSenderGrid(state, "LAX")
	setTerritoryResources(state, "LAX", 4)
	addChain(t, state, "A1", "N1", models.Order{
		Type: models.OrderTypeTransfer, PositionID: "LAX", TargetIDs: []models.TerritoryID{target}, Amount: 1,
	})
	return state
}

func requireTransfer(t *testing.T, state *models.GameState) Resolution {
	t.Helper()
	validateTestState(t, state)
	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	return resolution
}

func TestResolveTransferInterceptedByThirdPartyOnFirstPathCell(t *testing.T) {
	state := transferLineState(t, 5, "LDX",
		models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "LDX", Size: 1},
		models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "LBX", Size: 1},
		models.Army{ID: "A4", OwnerID: "P3", TerritoryID: "LCX", Size: 1},
	)
	resolution := requireTransfer(t, state)

	outcome, ok := findOutcome(resolution.Events, "O1")
	if !ok || outcome.Outcome != OutcomeSuccess || outcome.Reason != "transferred_intercepted" {
		t.Fatalf("outcome = %#v, want transferred_intercepted success", outcome)
	}
	event, ok := findEvent(resolution.Events, EventTypeTransfer)
	if !ok || event.InterceptedAt != "LBX" || event.ResourceAmount != 1 {
		t.Errorf("transfer event = %#v, want 1 R intercepted at LBX", event)
	}
	for territoryID, want := range map[models.TerritoryID]int{"LAX": 3, "LBX": 1, "LCX": 0, "LDX": 0} {
		if got := resolution.State.TerritoryStates[territoryID].Resources; got != want {
			t.Errorf("%s resources = %d, want %d", territoryID, got, want)
		}
	}
}

func TestResolveTransferNotInterceptedByReceiverArmyOnPath(t *testing.T) {
	state := transferLineState(t, 5, "LDX",
		models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "LDX", Size: 1},
		models.Army{ID: "A3", OwnerID: "P2", TerritoryID: "LBX", Size: 1},
		models.Army{ID: "A4", OwnerID: "P1", TerritoryID: "LCX", Size: 1},
	)
	resolution := requireTransfer(t, state)

	outcome, ok := findOutcome(resolution.Events, "O1")
	if !ok || outcome.Reason != "transferred" {
		t.Fatalf("outcome = %#v, want transferred", outcome)
	}
	if got := resolution.State.TerritoryStates["LDX"].Resources; got != 1 {
		t.Errorf("target resources = %d, want 1", got)
	}
	if event, _ := findEvent(resolution.Events, EventTypeTransfer); event.InterceptedAt != "" {
		t.Errorf("transfer event = %#v, want no interception", event)
	}
}

// TestResolveTransferInterceptedByArmyMovingOntoPath checks that the path is
// read on the positions of the end of the maneuvers, not of the start of the
// turn.
func TestResolveTransferInterceptedByArmyMovingOntoPath(t *testing.T) {
	state := transferLineState(t, 4, "LDX",
		models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "LDX", Size: 1},
		models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "SPR", Size: 1},
	)
	state.Territories = append(state.Territories, territory("SPR", "SPR", "LBX"))
	for index := range state.Territories {
		if state.Territories[index].ID == "LBX" {
			state.Territories[index].Borders = append(state.Territories[index].Borders, models.Border{ID: "SPR", Kind: models.BorderNone})
		}
	}
	state.TerritoryStates["SPR"] = models.TerritoryState{}
	for _, army := range state.Armies {
		if army.TerritoryID == "SPR" {
			armyID := army.ID
			state.TerritoryStates["SPR"] = models.TerritoryState{Army: &armyID}
		}
	}
	addNoble(state, "N3", "TRE", "P3", "SPR")
	addChain(t, state, "A3", "N3", models.Order{
		Type: models.OrderTypeAttack, PositionID: "SPR", TargetIDs: []models.TerritoryID{"LBX"},
	})
	resolution := requireTransfer(t, state)

	event, ok := findEvent(resolution.Events, EventTypeTransfer)
	if !ok || event.InterceptedAt != "LBX" {
		t.Fatalf("transfer event = %#v, want interception at LBX by the army that moved there", event)
	}
	if got := resolution.State.TerritoryStates["LBX"].Resources; got != 1 {
		t.Errorf("LBX resources = %d, want the intercepted 1 R", got)
	}
}

func TestResolveTransferFromDislodgedSenderDoesNotHappen(t *testing.T) {
	state := transferLineState(t, 3, "LCX",
		models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "LCX", Size: 1},
		models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "LBX", Size: 3},
	)
	addNoble(state, "N3", "TRE", "P3", "LBX")
	addChain(t, state, "A3", "N3", models.Order{
		Type: models.OrderTypeAttack, PositionID: "LBX", TargetIDs: []models.TerritoryID{"LAX"},
	})
	resolution := requireTransfer(t, state)

	outcome, ok := findOutcome(resolution.Events, "O1")
	if !ok || outcome.Outcome != OutcomeFailure || outcome.Reason != "dislodged" {
		t.Fatalf("outcome = %#v, want failed dislodged transfer", outcome)
	}
	if _, found := findEvent(resolution.Events, EventTypeTransfer); found {
		t.Error("a dislodged sender must not transfer")
	}
	if got := resolution.State.TerritoryStates["LCX"].Resources; got != 0 {
		t.Errorf("target resources = %d, want 0", got)
	}
}

func TestResolveTransferRangeFollowsGrids(t *testing.T) {
	build := func(t *testing.T, receiverGridAt models.TerritoryID) *models.GameState {
		state := transferLineState(t, 7, "LFX", models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "LFX", Size: 1})
		if receiverGridAt != "" {
			addInfrastructure(state, models.Infrastructure{ID: "IR", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: receiverGridAt})
			setTerritoryOwner(state, receiverGridAt, "P2")
		}
		return state
	}
	for name, test := range map[string]struct {
		receiverGridAt models.TerritoryID
		want           string
	}{
		"target beyond every grid":               {"", "transfer_out_of_range"},
		"receiver grid reaches, too far from us": {"LGX", "transfer_out_of_range"},
		"receiver grid reaches and meets ours":   {"LDX", "transferred"},
	} {
		t.Run(name, func(t *testing.T) {
			resolution := requireTransfer(t, build(t, test.receiverGridAt))
			outcome, ok := findOutcome(resolution.Events, "O1")
			if !ok || outcome.Reason != test.want {
				t.Fatalf("outcome = %#v, want %s", outcome, test.want)
			}
		})
	}
}

func TestResolveTransferToOwnArmyIsInvalid(t *testing.T) {
	state := transferLineState(t, 3, "LCX", models.Army{ID: "A2", OwnerID: "P1", TerritoryID: "LCX", Size: 1})
	resolution := requireTransfer(t, state)
	outcome, ok := findOutcome(resolution.Events, "O1")
	if !ok || outcome.Outcome != OutcomeInvalid || outcome.Reason != "invalid_transfer_destination" {
		t.Fatalf("outcome = %#v, want invalid_transfer_destination", outcome)
	}
}

func transferPathState(t *testing.T) *models.GameState {
	t.Helper()
	state := testState(t, gridLine(4), []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "LAX", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "LDX", Size: 1},
		{ID: "A3", OwnerID: "P3", TerritoryID: "LBX", Size: 1},
	})
	addNoble(state, "N1", "ONE", "P1", "LAX")
	addSenderGrid(state, "LAX")
	setTerritoryResources(state, "LAX", 4)
	validateTestState(t, state)
	return state
}

func TestResolveTransferDerivesItsPathAtResolutionAndKeepsLoops(t *testing.T) {
	state := transferPathState(t)
	input := OrdersInput{Chains: []ChainSubmission{{Player: "P1", Noble: "ONE", Text: "ONE\n(LAX T LDX 1)"}}}
	report, err := ResolveTurn(state, testBalance(), input)
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	// The army on LBX stands on the route and intercepts the stock.
	if len(report.Orders) != 1 || report.Orders[0].InterceptedAt != "LBX" {
		t.Fatalf("orders = %#v, want the transfer intercepted at LBX", report.Orders)
	}
}

func TestTransferRouterPathsPerOrder(t *testing.T) {
	state := transferPathState(t)
	router := NewTransferRouter(state, testBalance())
	want := []models.TerritoryID{"LAX", "LBX", "LCX", "LDX"}
	orders := []models.Order{
		{Type: models.OrderTypeAttack, PositionID: "LAX", TargetIDs: []models.TerritoryID{"LBX"}},
		{Type: models.OrderTypeTransfer, PositionID: "LAX", TargetIDs: []models.TerritoryID{"LDX"}, Amount: 1},
	}
	for run := 0; run < 2; run++ {
		paths := router.Paths("P1", orders)
		if len(paths) != 2 || paths[0] != nil || !reflect.DeepEqual(paths[1], want) {
			t.Fatalf("paths = %v, want [nil %v]", paths, want)
		}
	}
	if paths := router.Paths("P1", orders[:1]); paths != nil {
		t.Errorf("paths without transfer = %v, want nil", paths)
	}
	if router.ctx == nil {
		t.Fatal("router built no context for a transfer")
	}
	if fresh := NewTransferRouter(state, testBalance()); fresh.Paths("P1", orders[:1]) != nil || fresh.ctx != nil {
		t.Error("a router builds its context only for a transfer order")
	}
	if paths := router.Paths("P1", []models.Order{{Type: models.OrderTypeTransfer, PositionID: "LAX", TargetIDs: []models.TerritoryID{"ZZZ"}}}); len(paths) != 1 || len(paths[0]) != 0 {
		t.Errorf("paths to an unknown cell = %v, want an empty path", paths)
	}
}

func TestPreviewOrdersExposesTransferPath(t *testing.T) {
	state := transferPathState(t)
	input := OrdersInput{Chains: []ChainSubmission{{Player: "P1", Noble: "ONE", Text: "ONE\n(LAX T LDX 1)"}}}
	preview, err := PreviewOrders(state, testBalance(), "P1", input)
	if err != nil {
		t.Fatalf("PreviewOrders: %v", err)
	}
	want := []models.TerritoryID{"LAX", "LBX", "LCX", "LDX"}
	if len(preview.Chains) != 1 || len(preview.Chains[0].Paths) != 1 || !reflect.DeepEqual(preview.Chains[0].Paths[0], want) {
		t.Fatalf("preview chains = %#v, want path %v on the draft", preview.Chains, want)
	}
}

func TestResolveWinterTransferUsesSettlementPaymentAndOnlySettlementTarget(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	state.Turn = 4
	state.Season = models.SeasonWinter
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	setTerritoryResources(state, "AAA", 5)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
		"P1": {{ID: "O1", Type: models.WinterOrderTypeTransfer, SourceID: "AAA", TargetID: "BBB", Amount: 3}},
	})
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 1 {
		t.Errorf("winter source resources = %d, want 1 after payment and conservation", got)
	}
	if got := resolution.State.TerritoryStates["BBB"].Resources; got != 2 {
		t.Errorf("winter target resources = %d, want 2 after conservation", got)
	}
	if events := eventsOfType(resolution.Events, EventTypeTransfer); len(events) != 1 || events[0].ResourceAmount != 3 {
		t.Errorf("winter transfer events = %#v", events)
	}
}

func TestResolveWinterKeepsDepotStockAndLosesBareCache(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	state.Turn = 4
	state.Season = models.SeasonWinter
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "AAA"})
	setTerritoryResources(state, "AAA", 5)
	setTerritoryResources(state, "BBB", 5)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
		t.Errorf("depot stock = %d, want ceil(5/2) conservation", got)
	}
	if got := resolution.State.TerritoryStates["BBB"].Resources; got != 0 {
		t.Errorf("bare cache stock = %d, want winter loss", got)
	}
}

func findEvent(events []Event, eventType EventType) (Event, bool) {
	for _, event := range events {
		if event.Type == eventType {
			return event, true
		}
	}
	return Event{}, false
}

// TestResolveTransferToArmyOccupyingAnotherLordsCell checks that an army that
// only occupies its cell (a fief member it does not own) is a valid
// destination: the stock is laid on the cell.
func TestResolveTransferToArmyOccupyingAnotherLordsCell(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		supplyTerritory("CCC", "CCC", models.TerrainPlain),
		supplyTerritory("DDD", "DDD", models.TerrainPlain),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	// BBB is a member of P3's barony, only occupied (not controlled) by P2's
	// army.
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
		Territories: []models.TerritoryID{"CCC", "BBB", "DDD"}, OwnerID: "P3",
	}}
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state, "AAA")
	setTerritoryResources(state, "AAA", 4)
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeTransfer,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"},
		Amount:     1,
	})
	resolution := requireTransfer(t, state)

	outcome, ok := findOutcome(resolution.Events, "O1")
	if !ok || outcome.Outcome != OutcomeSuccess || outcome.Reason != "transferred" {
		t.Fatalf("outcome = %#v, want a successful transfer", outcome)
	}
	if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
		t.Errorf("target resources = %d, want 1", got)
	}
}

// TestResolveTransferToUncontrolledCastle checks that a castle nobody controls
// is a destination the sender's grid alone can reach.
func TestResolveTransferToUncontrolledCastle(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
	})
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state, "AAA")
	setTerritoryResources(state, "AAA", 4)
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeTransfer,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"},
		Amount:     1,
	})
	resolution := requireTransfer(t, state)

	outcome, ok := findOutcome(resolution.Events, "O1")
	if !ok || outcome.Outcome != OutcomeSuccess {
		t.Fatalf("outcome = %#v, want a successful transfer", outcome)
	}
	if got := resolution.State.TerritoryStates["BBB"].Resources; got != 1 {
		t.Errorf("target resources = %d, want 1", got)
	}
}

// TestResolveWinterTransferRejectsOccupiedSource verifies that a winter
// transfer order cannot debit a settlement occupied against its controller
// (titres.md, #196).
func TestResolveWinterTransferRejectsOccupiedSource(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		supplyTerritory("CCC", "CCC", models.TerrainPlain),
		supplyTerritory("DDD", "DDD", models.TerrainPlain),
	}, []models.Army{
		{ID: "A1", OwnerID: "P2", TerritoryID: "AAA", Size: 1},
	})
	state.Turn = 4
	state.Season = models.SeasonWinter
	// AAA is a member of P1's barony, occupied by P2's army.
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
		Territories: []models.TerritoryID{"CCC", "AAA", "DDD"}, OwnerID: "P1",
	}}
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	setTerritoryResources(state, "AAA", 5)
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
		"P1": {{ID: "O1", Type: models.WinterOrderTypeTransfer, SourceID: "AAA", TargetID: "BBB", Amount: 3}},
	})
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	rejected := eventsOfType(resolution.Events, EventTypeRejected)
	if len(rejected) != 1 || rejected[0].Reason != "territory_occupied_by_other_player" {
		t.Fatalf("rejected events = %#v, want territory_occupied_by_other_player", rejected)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
		t.Errorf("source resources after winter conservation = %d, want 3 (ceil(5/2)), no transfer debit", got)
	}
}

// TestResolveWinterTransferFundsRecipientWhateverPlayerIDs verifies that a
// winter transfer is applied before the management orders of every player, so
// a gift from a higher player identifier still pays the recipient's spending.
func TestResolveWinterTransferFundsRecipientWhateverPlayerIDs(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	state.Turn = 4
	state.Season = models.SeasonWinter
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	setTerritoryResources(state, "BBB", 40)
	validateTestState(t, state)

	cost := testBalance().Costs.Castle
	resolution, err := ResolveWinter(state, testBalance(), map[models.PlayerID][]models.WinterOrder{
		"P1": {{ID: "O1", Type: models.WinterOrderTypeBuild, TerritoryID: "AAA", InfraType: models.InfraTypeCastle}},
		"P2": {{ID: "O2", Type: models.WinterOrderTypeTransfer, SourceID: "BBB", TargetID: "AAA", Amount: cost}},
	})
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if rejected := eventsOfType(resolution.Events, EventTypeRejected); len(rejected) != 0 {
		t.Fatalf("rejected events = %#v, want none", rejected)
	}
	if len(eventsOfType(resolution.Events, EventTypeFortify)) != 1 {
		t.Errorf("events = %#v, want one fortification funded by the gift", resolution.Events)
	}
}

// TestResolveWinterTransferCannotBePassedOn verifies that a donor cannot give
// what it receives in the same winter: gifts are credited after every G is
// debited, so the outcome does not depend on the order of the players.
func TestResolveWinterTransferCannotBePassedOn(t *testing.T) {
	// chain lists the territories from the stock holder to the last recipient;
	// territory AAA/BBB/CCC belong to P1/P2/P3.
	for _, chain := range [][3]models.TerritoryID{{"AAA", "BBB", "CCC"}, {"CCC", "BBB", "AAA"}} {
		state := testState(t, []models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		}, []models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
			{ID: "A3", OwnerID: "P3", TerritoryID: "CCC", Size: 1},
		})
		state.Turn = 4
		state.Season = models.SeasonWinter
		for _, id := range []models.TerritoryID{"AAA", "BBB", "CCC"} {
			addInfrastructure(state, models.Infrastructure{ID: "I" + models.InfraID(id), Type: models.InfraTypeVillage, Level: 1, TerritoryID: id})
		}
		setTerritoryResources(state, chain[0], 10)
		validateTestState(t, state)

		owner := map[models.TerritoryID]models.PlayerID{"AAA": "P1", "BBB": "P2", "CCC": "P3"}
		orders := map[models.PlayerID][]models.WinterOrder{
			owner[chain[0]]: {{ID: "O1", Type: models.WinterOrderTypeTransfer, SourceID: chain[0], TargetID: chain[1], Amount: 10}},
			owner[chain[1]]: {{ID: "O2", Type: models.WinterOrderTypeTransfer, SourceID: chain[1], TargetID: chain[2], Amount: 10}},
		}
		resolution, err := ResolveWinter(state, testBalance(), orders)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		rejected := eventsOfType(resolution.Events, EventTypeRejected)
		if len(rejected) != 1 || rejected[0].Reason != "insufficient_resources" || rejected[0].OrderID != "O2" {
			t.Fatalf("chain %v rejected = %#v, want the relay O2 rejected", chain, rejected)
		}
		if got := resolution.State.TerritoryStates[chain[2]].Resources; got != 0 {
			t.Errorf("chain %v last recipient resources = %d, want 0", chain, got)
		}
	}
}

// TestResolveTransferFromTerritoryOccupiedAgainstItsController checks the
// occupant rule (economie.md, "Territoire occupé contre son contrôleur"): an
// army that occupies a fief member it does not own ships the stock lying there.
func TestResolveTransferFromTerritoryOccupiedAgainstItsController(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
		supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
		supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC", "EEE"),
		supplyTerritory("EEE", "EEE", models.TerrainPlain, "DDD"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	// P1's grid is its capital, three cells from the target.
	addInfrastructure(state, models.Infrastructure{ID: "IC", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "EEE"})
	setCapital(state, "P1", "IC")
	// AAA belongs to P3's barony and is only occupied by P1's army.
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
		Territories: []models.TerritoryID{"CCC", "AAA", "DDD"}, OwnerID: "P3",
	}}
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state, "AAA")
	setTerritoryResources(state, "AAA", 4)
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeTransfer,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"},
		Amount:     1,
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if event, ok := findEvent(resolution.Events, EventTypeTransfer); !ok || event.ResourceAmount != 1 {
		t.Fatalf("transfer event = %#v, want a shipment of 1 R from the occupied stock", event)
	}
}

func TestResolveTransferReportListsTheInterceptedLedgerEntry(t *testing.T) {
	state := transferPathState(t)
	input := OrdersInput{Chains: []ChainSubmission{{Player: "P1", Noble: "ONE", Text: "ONE\n(LAX T LDX 1)"}}}
	report, err := ResolveTurn(state, testBalance(), input)
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	want := TransferReport{
		Chain: report.Orders[0].Chain, Order: report.Orders[0].Order, Army: "A1", Owner: "P1",
		Source: "LAX", Target: "LDX", Recipient: "P2", Requested: 1, Amount: 1,
		Outcome: OutcomeSuccess, Reason: "transferred_intercepted",
		InterceptedAt: "LBX", InterceptorArmy: "A3", InterceptorOwner: "P3",
	}
	if len(report.Transfers) != 1 || report.Transfers[0] != want {
		t.Fatalf("transfers = %#v, want %#v", report.Transfers, want)
	}
	for _, move := range report.Moves {
		if move.Kind == EventTypeTransfer {
			t.Errorf("move %#v: transfers are reported in Transfers only", move)
		}
	}
}

func TestResolveTransferReportListsAFailedTransferWithItsReason(t *testing.T) {
	state := transferPathState(t)
	setTerritoryResources(state, "LAX", 0)
	input := OrdersInput{Chains: []ChainSubmission{{Player: "P1", Noble: "ONE", Text: "ONE\n(LAX T LDX 1)"}}}
	report, err := ResolveTurn(state, testBalance(), input)
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	if len(report.Transfers) != 1 {
		t.Fatalf("transfers = %#v, want one entry", report.Transfers)
	}
	transfer := report.Transfers[0]
	if transfer.Outcome != OutcomeFailure || transfer.Reason != "insufficient_resources" || transfer.Amount != 0 ||
		transfer.Requested != 1 || transfer.Owner != "P1" || transfer.Source != "LAX" || transfer.Target != "LDX" {
		t.Errorf("transfer = %#v, want a failed insufficient_resources entry for 1 R from LAX to LDX", transfer)
	}
}

func TestPreviewWarnsAboutAnArmyOnTheRouteOfATransfer(t *testing.T) {
	state := transferPathState(t)
	warnings := previewWarningsFor(t, state, ChainSubmission{Player: "P1", Noble: "ONE", Text: "ONE\n(LAX T LDX 1)"})
	warning := requireWarning(t, warnings, "transfer_interceptable", WarningLevelWarning)
	if warning.Line != 2 || warning.Noble != "ONE" {
		t.Errorf("warning = %#v, want line 2 of noble ONE", warning)
	}
	if len(warning.MessageArgs) != 3 || warning.MessageArgs[1] != "LBX" {
		t.Errorf("warning args = %v, want the origin, the held cell LBX and the holder", warning.MessageArgs)
	}

	state.Armies[2].OwnerID = "P2"
	clear := previewWarningsFor(t, state, ChainSubmission{Player: "P1", Noble: "ONE", Text: "ONE\n(LAX T LDX 1)"})
	for _, entry := range clear {
		if entry.Code == "transfer_interceptable" {
			t.Errorf("warnings = %#v, want none when only the receiver stands on the route", clear)
		}
	}
}
