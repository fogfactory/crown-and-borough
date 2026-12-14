package engine

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestArmyCostAndRationDistribution(t *testing.T) {
	for _, test := range []struct {
		size int
		want int
	}{
		{size: 1, want: 1},
		{size: 2, want: 2},
		{size: 3, want: 4},
		{size: 4, want: 8},
	} {
		if got := armyCost(test.size, testBalance().CostBase); got != test.want {
			t.Errorf("armyCost(%d) = %d, want %d", test.size, got, test.want)
		}
	}

	armies := []models.Army{
		{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
		{ID: "A2", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A3", OwnerID: "P3", TerritoryID: "CCC", Size: 2},
	}
	received := distributeRations(2, armies, testBalance().CostBase)
	if !reflect.DeepEqual(received, map[models.ArmyID]int{"A3": 2}) {
		t.Errorf("ration distribution = %#v, want A3 to receive its full demand first", received)
	}

	original := map[models.TerritoryID]int{"AAA": 1}
	cloned := cloneRations(original)
	original["AAA"] = 2
	if cloned["AAA"] != 1 {
		t.Errorf("cloneRations retained source map: %#v", cloned)
	}
}

func TestResolveSupplyRationsAndEvents(t *testing.T) {
	for _, test := range []struct {
		terrain    models.Terrain
		wantFamine bool
		name       string
	}{
		{terrain: models.TerrainPlain, name: "plain"},
		{terrain: models.TerrainForest, name: "forest"},
		{terrain: models.TerrainHill, name: "hill"},
		{terrain: models.TerrainMountain, name: "mountain"},
		{terrain: models.TerrainSwamp, name: "swamp"},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := testState(t,
				[]models.Territory{supplyTerritory("AAA", "AAA", test.terrain)},
				[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
			)
			validateTestState(t, state)

			resolution, err := Resolve(state, testBalance())
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			if got := hasFamineEvent(resolution.Events, "A1"); got != test.wantFamine {
				t.Errorf("famine = %t, want %t", got, test.wantFamine)
			}
			if test.wantFamine {
				event := famineEventForArmy(t, resolution.Events, "A1")
				if event.TroopsLost != 0 {
					t.Errorf("famine event = %#v, want no loss at the one-troop minimum", event)
				}
				if army := armyByID(t, resolution.State, "A1"); army.Size != 1 {
					t.Errorf("A1 size = %d, want the one-troop minimum", army.Size)
				}
			}
			if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
				t.Errorf("resources = %d, want rations never to change stock", got)
			}
		})
	}

	t.Run("neutral village stores production without supplying an army", func(t *testing.T) {
		// A1 stands on a separate, self-sufficient plain territory rather
		// than on AAA itself: an army standing directly on AAA would capture
		// it before ravitaillement now runs (control resolves first, #208),
		// which is exactly what the capture-feeds-the-same-turn scenario
		// below is about, not this one.
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if hasFamineEvent(resolution.Events, "A1") {
			t.Errorf("events = %#v, want no famine event", resolution.Events)
		}
		event := supplyEventForSource(t, resolution.Events, "AAA")
		if event.OwnerID != "" || event.Production != 1 || event.Demand != 0 || event.StockAfter != 1 {
			t.Errorf("neutral supply event = %#v, want neutral production and stock", event)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 1 {
			t.Errorf("neutral village resources = %d, want 1", got)
		}
	})

	t.Run("neutral supply event reflects auto-pillage in the same phase", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
			// Starving: true simulates a deficit already carried over from a
			// previous turn's warning: only that persistent, second
			// consecutive deficit triggers auto-pillage.
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3, Starving: true}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event := supplyEventForSource(t, resolution.Events, "AAA")
		if event.StockAfter != 0 {
			t.Errorf("neutral supply event stock = %d, want 0 after auto-pillage", event.StockAfter)
		}
		if !hasFamineEvent(resolution.Events, "A1") || !ctxInfrastructurePresent(resolution.State, "I1") || infrastructureLevel(resolution.State, "I1") != 0 {
			t.Errorf("events/state = %#v/%#v, want famine and a village fallen to level 0", resolution.Events, resolution.State)
		}
	})

	t.Run("assigned rations are reported by source", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
		// No army garrisons BBB: anchor it as P1's capital so control
		// resolution (now ahead of ravitaillement, #208) does not release it
		// as unanchored before supply can use it as a source.
		setCapital(state, "P1", "I1")
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event := supplyEventForSource(t, resolution.Events, "BBB")
		// BBB has no mill, so its mill-only production is 0; its territory
		// income (from itself and AAA, both routed to BBB, the only castle)
		// is credited to stock beforehand and covers A1's deficit instead.
		if event.Production != 0 || event.Demand != 1 || !reflect.DeepEqual(event.Rations, map[models.TerritoryID]int{"AAA": 3}) || event.StockConsumed != 1 {
			t.Errorf("supply event = %#v, want no mill production, demand 1, three local rations at AAA, and stock consumed 1", event)
		}
		if hasFamineEvent(resolution.Events, "A1") {
			t.Error("A1 should be supplied after its local ration")
		}
	})
}

func TestResolveSupplyProductionAndStocks(t *testing.T) {
	t.Run("controlled source receives only connected mill production", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
				supplyTerritory("CCC", "CCC", models.TerrainPlain, "DDD"),
				supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC"),
			},
			// P1's army holds BBB's mill: outside every fief and capital, only
			// an army gives the mill a controller to feed (#470). Its local rations (3,
			// plain terrain) comfortably cover its own demand (1), so it never
			// starves and never pillages its own mill.
			[]models.Army{{ID: "A2", OwnerID: "P1", TerritoryID: "BBB", Size: 1}},
		)
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 2, TerritoryID: "BBB"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "CCC"})
		// DDD's mill is never claimed: being neutral, it feeds CCC's neutral
		// village (same allegiance) and keeps nothing on its own case.
		addInfrastructure(state, models.Infrastructure{ID: "I4", Type: models.InfraTypeMill, Level: 5, TerritoryID: "DDD"})
		// No army garrisons AAA: anchor it as P1's capital so control
		// resolution (now ahead of ravitaillement, #208) does not release it
		// as unanchored before supply can use it as a source.
		setCapital(state, "P1", "I1")
		// A noble of P1 on BBB makes its occupation income flow to AAA.
		addNoble(state, "N1", "AAB", "P1", "BBB")
		neutralState := state.TerritoryStates["CCC"]
		neutralState.Resources = 7
		state.TerritoryStates["CCC"] = neutralState
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		// AAA's own territory income (1) plus BBB's (1, BBB has no
		// settlement of its own so it flows to AAA, its closest controlled
		// castle) plus BBB's adjacent mill level 2.
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 4 {
			t.Errorf("controlled castle stock = %d, want territory income 2 plus adjacent mill level 2", got)
		}
		if got := resolution.State.TerritoryStates["CCC"].Resources; got != 13 {
			t.Errorf("neutral village stock = %d, want persisted 7 plus its own production 1 plus DDD's level-5 mill", got)
		}
		if got := resolution.State.TerritoryStates["DDD"].Resources; got != 0 {
			t.Errorf("neutral mill stock = %d, want 0 (its production went to CCC)", got)
		}
		event := supplyEventForSource(t, resolution.Events, "AAA")
		if event.Production != 2 || event.Demand != 0 {
			t.Errorf("source event = %#v, want mill production 2 (territory income is a separate event) and no demand", event)
		}
		neutralEvent := supplyEventForSource(t, resolution.Events, "CCC")
		if neutralEvent.OwnerID != "" || neutralEvent.Production != 6 || neutralEvent.StockAfter != 13 {
			t.Errorf("neutral event = %#v, want the village's 1 plus DDD's mill 5", neutralEvent)
		}
		if len(supplyEvents(resolution.Events)) != 2 {
			t.Errorf("supply events = %#v, want the controlled source and the neutral village events", supplyEvents(resolution.Events))
		}
	})

	t.Run("global deficit consumes the smallest stock then territory ID", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "BBB", models.TerrainPlain, "CCC"),
				supplyTerritory("BBB", "AAA", models.TerrainPlain, "DDD"),
				supplyTerritory("CCC", "CCC", models.TerrainMountain, "AAA"),
				supplyTerritory("DDD", "DDD", models.TerrainPlain, "BBB"),
				supplyTerritory("EEE", "EEE", models.TerrainPlain),
				supplyTerritory("FFF", "FFF", models.TerrainPlain),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 3},
				{ID: "A2", OwnerID: "P1", TerritoryID: "DDD", Size: 1},
				// A3 and A4 anchor BBB and AAA against control resolution's
				// unanchored release, now ahead of ravitaillement (#208):
				// neither carries a fief or a player capital (BBB is a
				// village and could not be one anyway), which the no-capital
				// fallback routing this scenario is about requires to stay
				// absent. Both are fully fed by their own local terrain
				// rations and never touch pooled stock, leaving every
				// assertion below unchanged.
				{ID: "A3", OwnerID: "P1", TerritoryID: "BBB", Size: 1},
				{ID: "A4", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			},
		)
		setTerritoryOwner(state, "AAA", "P1")
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "EEE"})
		addInfrastructure(state, models.Infrastructure{ID: "I4", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "FFF"})
		setTerritoryResources(state, "AAA", 1)
		setTerritoryResources(state, "BBB", 1)
		setTerritoryResources(state, "EEE", 7)
		setTerritoryResources(state, "FFF", 9)
		// Occupation income needs a noble of the occupier on each army's territory.
		addNoble(state, "N1", "AAB", "P1", "AAA")
		addNoble(state, "N2", "BBA", "P1", "BBB")
		addNoble(state, "N3", "CCA", "P1", "CCC")
		addNoble(state, "N4", "DDA", "P1", "DDD")
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
			t.Errorf("AAA stock = %d, want 0 because AAA is consumed first on tie", got)
		}
		// BBB is P1's own closest settlement for both itself and DDD (its
		// component has no castle), so it collects both territories' income
		// and its own village production (1) on top of its preset stock, and
		// its lone army is fully fed by local terrain rations, leaving all of
		// that untouched.
		if got := resolution.State.TerritoryStates["BBB"].Resources; got != 5 {
			t.Errorf("BBB stock = %d, want preset 1 plus territory income 3 plus village production 1", got)
		}
		if got := resolution.State.TerritoryStates["EEE"].Resources; got != 8 {
			t.Errorf("neutral stock = %d, want persisted 7 plus production", got)
		}
		if got := resolution.State.TerritoryStates["FFF"].Resources; got != 10 {
			t.Errorf("neutral non-source stock = %d, want persisted 9 plus production", got)
		}
		// AAA's preset stock (1) plus its own and CCC's territory income (2)
		// is entirely consumed by A1's deficit at CCC.
		if event := supplyEventForSource(t, resolution.Events, "AAA"); event.StockConsumed != 3 {
			t.Errorf("AAA stock consumed = %d, want 3", event.StockConsumed)
		}
		if event := supplyEventForSource(t, resolution.Events, "BBB"); event.StockConsumed != 0 {
			t.Errorf("BBB stock consumed = %d, want 0", event.StockConsumed)
		}
		if hasFamineEvent(resolution.Events, "A1") || hasFamineEvent(resolution.Events, "A2") {
			t.Errorf("events = %#v, want stocks to cover the deficit", resolution.Events)
		}
	})

	t.Run("neutral village accumulates production on every action turn", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainPlain)},
			nil,
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		first, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("first Resolve: %v", err)
		}
		second, err := Resolve(first.State, testBalance())
		if err != nil {
			t.Fatalf("second Resolve: %v", err)
		}
		if got := first.State.TerritoryStates["AAA"].Resources; got != 1 {
			t.Errorf("first neutral stock = %d, want 1", got)
		}
		if got := second.State.TerritoryStates["AAA"].Resources; got != 2 {
			t.Errorf("second neutral stock = %d, want 2", got)
		}
	})

	t.Run("neutral village resolution is deterministic", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
			},
			nil,
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 2, TerritoryID: "BBB"})
		setTerritoryResources(state, "AAA", 7)
		validateTestState(t, state)

		first, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("first Resolve: %v", err)
		}
		second, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("second Resolve: %v", err)
		}
		if !reflect.DeepEqual(first.State, second.State) || !reflect.DeepEqual(first.Events, second.Events) {
			t.Fatalf("neutral village resolutions differ:\nfirst=%#v\nsecond=%#v", first, second)
		}
	})
}

// TestNeutralVillageCaptureFeedsSupplyTheSameTurn mirrors #208's acceptance
// case: a village captured this turn is already a controlled source, its
// territory income already routed to the capital, by the end of this same
// turn -- ravitaillement now resolves after control (progressChainsAndControl),
// not before it.
func TestNeutralVillageCaptureFeedsSupplyTheSameTurn(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addInfrastructure(state, models.Infrastructure{ID: "I0", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	setCapital(state, "P1", "I0")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	setTerritoryResources(state, "BBB", 3)
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeAttack,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"BBB"},
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve capture: %v", err)
	}
	target := resolution.State.TerritoryStates["BBB"]
	if owner := controllerOf(resolution.State, "BBB"); owner == nil || *owner != "P1" {
		t.Errorf("captured village owner = %v, want P1", owner)
	}
	// BBB's own stock carries its preloaded 3 plus the village's production
	// (1, produced into its own stock whoever holds it); its territory income
	// routes to the still-valid capital at AAA instead, this same turn.
	if target.Resources != 4 {
		t.Errorf("captured village stock = %d, want preloaded 3 plus its production 1", target.Resources)
	}
	capturedEvent := supplyEventForSource(t, resolution.Events, "BBB")
	if capturedEvent.OwnerID != "P1" || capturedEvent.Demand != 0 || capturedEvent.Production != 1 || capturedEvent.StockAfter != 4 {
		t.Errorf("capture-turn supply event = %#v, want P1's controlled stock with the village's production 1", capturedEvent)
	}
	// AAA's own income (1) plus BBB's (2, territory + village), both credited
	// to the capital the same turn BBB changes hands.
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
		t.Errorf("capital stock after capture turn = %d, want its own income 1 plus BBB's 2", got)
	}

	next, err := Resolve(resolution.State, testBalance())
	if err != nil {
		t.Fatalf("Resolve after capture: %v", err)
	}
	controlledEvent := supplyEventForSource(t, next.Events, "BBB")
	if controlledEvent.OwnerID != "P1" || controlledEvent.Production != 1 || controlledEvent.StockAfter != 5 {
		t.Errorf("post-capture supply event = %#v, want the village's production 1 on top of the stock", controlledEvent)
	}
	if got := next.State.TerritoryStates["BBB"].Resources; got != 5 {
		t.Errorf("post-capture village stock = %d, want 4 plus a second production of 1", got)
	}
	if got := next.State.TerritoryStates["AAA"].Resources; got != 6 {
		t.Errorf("capital stock before winter = %d, want turn 1's 3 plus a second turn's own income 1 plus BBB's 2", got)
	}

	winter := cloneGameState(next.State)
	winter.Turn = 4
	winter.Season = models.SeasonWinter
	addNoble(winter, "N2", "TWO", "P1", "AAA")
	winterResolution, err := ResolveWinter(winter, testBalance(), map[models.PlayerID][]models.WinterOrder{
		"P1": {{ID: "W1", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "BBB"}},
	})
	if err != nil {
		t.Fatalf("ResolveWinter after capture: %v", err)
	}
	// BBB 5 pays the troop (1) and keeps its reserve of 1 R; its surplus 3
	// joins the capital's 6 before conservation: ceil(9 / 2) = 5.
	if got := winterResolution.State.TerritoryStates["BBB"].Resources; got != 1 {
		t.Errorf("captured village stock after winter = %d, want 1 after payment and repatriation", got)
	}
	if got := winterResolution.State.TerritoryStates["AAA"].Resources; got != 5 {
		t.Errorf("capital stock after winter = %d, want 5 after repatriation then conservation", got)
	}
}

// TestOccupantDrawsFromTheStockOfAnOccupiedTerritory checks that a player's
// army occupying a fief member against its holder feeds on the stock of that
// territory, where the village keeps producing.
func TestOccupantDrawsFromTheStockOfAnOccupiedTerritory(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "AAA", "EEE"),
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "CCC"),
			supplyTerritory("EEE", "EEE", models.TerrainPlain, "CCC"),
		},
		// Mountain: 1 local ration, so a size-3 army (cost 4) needs 3 more.
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "AAA", Size: 3}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
		Territories: []models.TerritoryID{"CCC", "AAA", "EEE"}, OwnerID: "P1",
	}}
	setCapital(state, "P1", "I1")
	setTerritoryResources(state, "AAA", 5)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if hasFamineEvent(resolution.Events, "A1") {
		t.Errorf("events = %#v, want A1 fed by the stock of the territory it occupies", resolution.Events)
	}
	// 5 preset + 1 produced - 3 eaten by the occupant.
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 3 {
		t.Errorf("AAA stock = %d, want 5 + 1 - 3 = 3", got)
	}
	event := supplyEventForSource(t, resolution.Events, "AAA")
	if event.OwnerID != "P2" || event.Demand != 3 || event.StockConsumed != 3 || event.Production != 1 {
		t.Errorf("supply event = %#v, want P2's source covering 3 from the stock, 1 R produced", event)
	}
}

func TestResolveSupplyNetworks(t *testing.T) {
	t.Run("range reaches three edges but no farther without a depot", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
				supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
				supplyTerritory("DDD", "DDD", models.TerrainMountain, "CCC", "EEE"),
				supplyTerritory("EEE", "EEE", models.TerrainMountain, "DDD"),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "DDD", Size: 2},
				{ID: "A2", OwnerID: "P1", TerritoryID: "EEE", Size: 2},
			},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		// No army garrisons AAA: anchor it as P1's capital so control
		// resolution (now ahead of ravitaillement, #208) does not release it
		// as unanchored before supply can use it as a source.
		setCapital(state, "P1", "I1")
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if event := supplyEventForSource(t, resolution.Events, "AAA"); event.Demand != 1 {
			t.Errorf("source demand = %d, want only the range-three army", event.Demand)
		}
		if hasFamineEvent(resolution.Events, "A1") || !hasFamineEvent(resolution.Events, "A2") {
			t.Errorf("events = %#v, want only out-of-range A2 to enter famine", resolution.Events)
		}
	})

	t.Run("source ties use territory ID order", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("ZZZ", "ZZZ", models.TerrainPlain, "MMM"),
				supplyTerritory("MMM", "MMM", models.TerrainMountain, "ZZZ", "AAA"),
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "MMM"),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "MMM", Size: 2},
				// A2 anchors AAA (a village, so it cannot be a capital like
				// ZZZ below) against control resolution's unanchored release,
				// now ahead of ravitaillement (#208); it is fully fed by
				// AAA's own local terrain rations and never competes for the
				// tie-break this scenario is about.
				{ID: "A2", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			},
		)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "ZZZ"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
		setCapital(state, "P1", "I1")
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		events := supplyEvents(resolution.Events)
		if len(events) != 2 || events[0].SourceID != "AAA" || events[1].SourceID != "ZZZ" {
			t.Fatalf("supply event order = %#v, want AAA then ZZZ", events)
		}
		if events[0].Demand != 1 || events[1].Demand != 0 {
			t.Errorf("source demands = %#v, want source AAA to feed A1", events)
		}
	})

	t.Run("controlled depots extend the grid that holds the stock", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
				supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
				supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC", "EEE"),
				supplyTerritory("EEE", "EEE", models.TerrainPlain, "DDD", "FFF"),
				supplyTerritory("FFF", "FFF", models.TerrainMountain, "EEE"),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "FFF", Size: 2},
				// A2, A3 and A4 anchor AAA, BBB and CCC against control
				// resolution's unanchored release, now ahead of
				// ravitaillement (#208), so the castle and both depots stay
				// connected nodes of one grid, whose range reaches FFF only
				// through the last depot. All three are fully fed by their own
				// local terrain rations.
				{ID: "A2", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
				{ID: "A3", OwnerID: "P1", TerritoryID: "BBB", Size: 1},
				{ID: "A4", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			},
		)
		setTerritoryOwner(state, "BBB", "P1")
		setTerritoryOwner(state, "CCC", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "BBB"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "CCC"})
		// Nobles on the army territories make them pay their occupation income
		// to the castle.
		addNoble(state, "N1", "FFA", "P1", "FFF")
		addNoble(state, "N2", "AAB", "P1", "AAA")
		addNoble(state, "N3", "BBA", "P1", "BBB")
		addNoble(state, "N4", "CCA", "P1", "CCC")
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if event := supplyEventForSource(t, resolution.Events, "AAA"); event.Demand != 1 {
			t.Errorf("source demand = %d, want the grid to reach FFF through the depots", event.Demand)
		}
		if hasFamineEvent(resolution.Events, "A1") {
			t.Errorf("events = %#v, want A1 supplied through both depots", resolution.Events)
		}
	})

	t.Run("enemy army blocks the supply network", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
				supplyTerritory("CCC", "CCC", models.TerrainMountain, "BBB"),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 2},
				{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
			},
		)
		setTerritoryOwner(state, "BBB", "P2")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		// No army garrisons AAA: anchor it as P1's capital so control
		// resolution (now ahead of ravitaillement, #208) does not release it
		// as unanchored before supply can use it as a source.
		setCapital(state, "P1", "I1")
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if event := supplyEventForSource(t, resolution.Events, "AAA"); event.Demand != 0 {
			t.Errorf("blocked source demand = %d, want 0", event.Demand)
		}
		if !hasFamineEvent(resolution.Events, "A1") {
			t.Errorf("events = %#v, want direct famine behind enemy army", resolution.Events)
		}
	})

	t.Run("enemy territory without an army does not block the supply network", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
				supplyTerritory("CCC", "CCC", models.TerrainMountain, "BBB"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 2}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		// No army garrisons AAA: anchor it as P1's capital so it stays
		// controlled and usable as a source. BBB is bare ground nobody
		// controls: supplyNetwork only blocks on an army, never on ownership.
		setCapital(state, "P1", "I1")
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if event := supplyEventForSource(t, resolution.Events, "AAA"); event.Demand != 1 {
			t.Errorf("source demand = %d, want the army beyond the enemy territory to be reached", event.Demand)
		}
		if hasFamineEvent(resolution.Events, "A1") {
			t.Errorf("events = %#v, want A1 supplied through enemy territory without an army", resolution.Events)
		}
	})
}

func TestResolveSupplyIsolatedByOwner(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB", "CCC"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
			supplyTerritory("CCC", "CCC", models.TerrainMountain, "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 2},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
		},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	// No army garrisons AAA: anchor it as P1's capital so control resolution
	// (now ahead of ravitaillement, #208) does not release it as unanchored
	// before supply can use it as a source.
	setCapital(state, "P1", "I1")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if event := supplyEventForSource(t, resolution.Events, "AAA"); event.Demand != 1 {
		t.Errorf("source demand = %d, want only P1's army", event.Demand)
	}
	if hasFamineEvent(resolution.Events, "A1") || !hasFamineEvent(resolution.Events, "A2") {
		t.Errorf("events = %#v, want P1 supplied and P2 unfed despite neutral reachability", resolution.Events)
	}
}

func TestResolveSupplyFamineAndAutoPillage(t *testing.T) {
	t.Run("a first-turn deficit only warns: no pillage, no troop lost", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event := famineEventForArmy(t, resolution.Events, "A1")
		if !event.Warned || event.SavedByPillage || event.TroopsLost != 0 || event.InfrastructureID != "" {
			t.Errorf("famine event = %#v, want a bare warning: no pillage, no troop lost", event)
		}
		if army := armyByID(t, resolution.State, "A1"); !army.Starving || army.Size != 3 {
			t.Errorf("A1 = %+v, want Starving set with its full size kept", army)
		}
		if len(resolution.State.Infrastructures) != 1 {
			t.Errorf("infrastructures = %#v, want the mill spared on a first-turn warning", resolution.State.Infrastructures)
		}
		report := BuildTurnReport(state, resolution.State, resolution.Events, nil)
		var consumption *ConsumptionReport
		for index := range report.Consumption {
			if report.Consumption[index].Army == "A1" {
				consumption = &report.Consumption[index]
				break
			}
		}
		if consumption == nil || !consumption.Famine || !consumption.Warned || consumption.TroopsLost != 0 || consumption.SavedByPillage {
			t.Errorf("consumption report = %#v, want a warned famine line with no penalty", report.Consumption)
		}
	})

	t.Run("direct famine can pillage, recover, and credit a controlled settlement", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
				supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
			},
			[]models.Army{
				// Size 3 (not 2): A1's own presence now captures AAA before
				// ravitaillement runs (control resolves first, #208), turning
				// its mill into a legitimate self-supplied source (no
				// same-control neighbor, BBB belongs to P2) instead of the
				// inert neutral one the old turn order left it as. A size-3
				// demand still outstrips that mill's level-1 production, so
				// the deficit -- and the pillage-and-credit point -- survive.
				// Starving: true simulates the deficit already carried over
				// from a previous turn's warning: only a persistent, second
				// consecutive deficit triggers auto-pillage (see the
				// first-turn-warns subtest above).
				{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3, Starving: true},
				{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
			},
		)
		setTerritoryOwner(state, "BBB", "P2")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
		// No army garrisons CCC: anchor it as P1's capital so control
		// resolution (now ahead of ravitaillement, #208) does not release it
		// as unanchored before supply can credit the pillage gain to it.
		setCapital(state, "P1", "I2")
		validateTestState(t, state)

		// This scenario is about direct famine and pillage, not territory
		// income: zeroing it out keeps CCC's pooled stock at 0, so AAA's
		// deficit (see above) cannot be covered from elsewhere in P1's
		// network before the pillage-and-credit point this test is about. A
		// higher-than-default pillage bonus is still needed to make saving a
		// size-3 army's full deficit worth a positive credit.
		balance := testBalance()
		balance.SeigneurialRent = 0
		balance.OccupationIncome = 0
		balance.VillageBonus = 0
		balance.FiefCapitalBonus = 0
		balance.VillageProduction = 0
		balance.PillageBonus = 4
		resolution, err := Resolve(state, balance)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event := famineEventForArmy(t, resolution.Events, "A1")
		if !event.SavedByPillage || event.InfrastructureID != "I1" || event.InfrastructureType != models.InfraTypeMill || event.ResourceCredit != 2 || event.CreditTerritoryID != "CCC" {
			t.Errorf("famine event = %#v, want saved mill pillage credited to CCC", event)
		}
		if len(resolution.State.Infrastructures) != 1 || resolution.State.Infrastructures[0].ID != "I2" {
			t.Errorf("infrastructures = %#v, want only the castle left", resolution.State.Infrastructures)
		}
		// CCC carries no territory income in this scenario (zeroed out), so
		// its only resources are the pillage credit: the bonus of 4 minus
		// the 2 rations A1 still lacked after taking its mill's ration.
		if got := resolution.State.TerritoryStates["CCC"].Resources; got != 2 {
			t.Errorf("credited source resources = %d, want only the pillage credit", got)
		}
		if event := supplyEventForSource(t, resolution.Events, "CCC"); event.StockAfter != 2 {
			t.Errorf("credited source event stock = %d, want 2", event.StockAfter)
		}
	})

	t.Run("the closest assigned army is served first and the pool feeds the farther one", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
				supplyTerritory("CCC", "CCC", models.TerrainMountain, "BBB", "DDD"),
				supplyTerritory("DDD", "DDD", models.TerrainMountain, "CCC"),
			},
			[]models.Army{
				// Starving: true on both simulates a deficit already carried
				// over from a previous turn's warning: only that persistent,
				// second consecutive deficit triggers auto-pillage or troop
				// loss (see the first-turn-warns subtest above).
				{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 2, Starving: true},
				{ID: "A2", OwnerID: "P1", TerritoryID: "DDD", Size: 3, Starving: true},
			},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "BBB"})
		addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeMill, Level: 1, TerritoryID: "DDD"})
		// AAA, BBB and CCC form a fief: BBB carries no army of its own, and
		// outside every fief and capital an unoccupied mill only stocks
		// itself (#470), so it needs this anchor to keep routing to AAA.
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA",
			Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}, OwnerID: "P1",
		}}
		validateTestState(t, state)

		balance := testBalance()
		balance.PillageBonus = 3
		// This scenario is about the famine deficit order, not territory
		// income: zeroing it out avoids AAA's, CCC's and DDD's income
		// cascading into the deficit.
		balance.SeigneurialRent = 0
		balance.OccupationIncome = 0
		balance.VillageBonus = 0
		balance.FiefCapitalBonus = 0
		balance.VillageProduction = 0
		resolution, err := Resolve(state, balance)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		// Both mills feed AAA, the nearest castle of P1 within supply_range
		// (DDD's mill reaches it in three steps, through A1's own cell), so
		// the player's stock holds 2 rations, all of it at AAA. A1, 2 steps
		// away, is served before A2, 3 steps away: A1 takes the 1 ration its
		// demand needs, and A2 is left with the 1 ration that its supplied
		// strength of 2 still needs. A2 then recovers through its own mill:
		// PillageBonus 3 against the 2 rations it still lacks credits 1
		// ration to AAA.
		for _, event := range resolution.Events {
			if event.Type == EventTypeFamine && event.ArmyID == "A1" {
				t.Errorf("A1 famine event = %#v, want A1 fed by the pool A2 left", event)
			}
		}
		a2Event := famineEventForArmy(t, resolution.Events, "A2")
		if !a2Event.SavedByPillage || a2Event.ResourceCredit != 1 || a2Event.CreditTerritoryID != "AAA" || a2Event.InfrastructureID != "I3" || a2Event.SourceID != "AAA" {
			t.Errorf("A2 famine event = %#v, want recovery through its own mill crediting 1 ration to AAA", a2Event)
		}
		if ctxInfrastructurePresent(resolution.State, "I3") {
			t.Error("auto-pillage should remove I3")
		}
	})

	t.Run("negative pillage gain starves a size-three army down to its supplied strength of two", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
			// Starving: true simulates a deficit already carried over from a
			// previous turn's warning: only that persistent, second
			// consecutive deficit triggers auto-pillage or troop loss (see
			// the first-turn-warns subtest above).
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3, Starving: true}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		// The mill's ration leaves A1 2 short: a pillage bonus of 1 cannot
		// cover them.
		balance := testBalance()
		balance.PillageBonus = 1
		resolution, err := Resolve(state, balance)
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event := famineEventForArmy(t, resolution.Events, "A1")
		if event.SavedByPillage || event.InfrastructureID != "I1" || event.InfrastructureType != models.InfraTypeMill || event.Troops != 3 || event.TroopsLost != 1 || event.SuppliedStrength != 2 {
			t.Errorf("famine event = %#v, want an unsaved three-troop army with one troop lost", event)
		}
		if army := armyByID(t, resolution.State, "A1"); army.Size != 2 || army.Starving {
			t.Errorf("A1 size = %d, want 2 (its supplied strength) and famine over", army.Size)
		}
		report := BuildTurnReport(state, resolution.State, resolution.Events, nil)
		var consumption *ConsumptionReport
		for index := range report.Consumption {
			if report.Consumption[index].Army == "A1" {
				consumption = &report.Consumption[index]
				break
			}
		}
		if consumption == nil || !consumption.Famine || consumption.Size != 3 || consumption.TroopsLost != 1 || consumption.SuppliedStrength != 2 {
			t.Errorf("consumption report = %#v, want a famine line for A1 with initial size 3 and one lost troop", report.Consumption)
		}
		if len(resolution.State.Infrastructures) != 0 {
			t.Errorf("infrastructures = %#v, want auto-pillage to remove I1", resolution.State.Infrastructures)
		}
	})
}

func TestResolveSupplyFamineEventOrder(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
			supplyTerritory("CCC", "CCC", models.TerrainMountain),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 3},
			{ID: "A2", OwnerID: "P2", TerritoryID: "CCC", Size: 2},
		},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	// No army garrisons AAA: anchor it as P1's capital so control resolution
	// (now ahead of ravitaillement, #208) does not release it as unanchored
	// before supply can use it as a source.
	setCapital(state, "P1", "I1")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	famines := famineEvents(resolution.Events)
	if len(famines) != 2 || famines[0].ArmyID != "A2" || famines[1].ArmyID != "A1" {
		t.Errorf("famine event order = %#v, want direct famine A2 before assigned famine A1", famines)
	}
}

// TestResolveAssignedFamineTieBreaks mirrors the previous
// TestResolveAssignedFamineTieBreaksAndHasZeroStrength, minus its
// zero-strength-attack half: famine no longer weakens this same turn's
// combat (it only sets models.Army.Starving for next turn, see #208), so a
// famished attacker's force is covered by TestResolveFamineCombatEffects's
// two-turn scenario instead. A2 stays put (no order) here purely to isolate
// the assigned-famine tie-break between AAA and BBB.
func TestResolveAssignedFamineTieBreaks(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("ZZZ", "ZZZ", models.TerrainPlain, "BBB", "AAA", "DDD"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "ZZZ"),
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "ZZZ", "CCC"),
			supplyTerritory("DDD", "DDD", models.TerrainPlain, "ZZZ"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "AAA"),
		},
		[]models.Army{
			// Starving: true simulates a deficit already carried over from a
			// previous turn's warning: only that persistent, second
			// consecutive deficit triggers troop loss.
			{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 2, Starving: true},
			{ID: "A2", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
			{ID: "A3", OwnerID: "P2", TerritoryID: "CCC", Size: 1},
			// A4 holds DDD's mill: outside every fief and capital, only an
			// army gives the mill a controller to feed (#470). Its local rations (3,
			// plain terrain) cover its own demand (1), so it never competes
			// for ZZZ's pooled deficit below.
			{ID: "A4", OwnerID: "P1", TerritoryID: "DDD", Size: 1},
		},
	)
	setTerritoryOwner(state, "DDD", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "ZZZ"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "DDD"})
	// No army garrisons ZZZ: anchor it as P1's capital so control resolution
	// (now ahead of ravitaillement, #208) does not release it as unanchored
	// before supply can use it as a source.
	setCapital(state, "P1", "I1")
	validateTestState(t, state)

	// This scenario is about the assigned-famine tie-break, not territory
	// income: zeroing it out avoids AAA's and BBB's income cascading into
	// ZZZ (the only castle) and perturbing the deficit. ZZZ's baseline
	// production instead comes from the adjacent mill at DDD, exactly
	// matching the old base-production deficit of 1.
	balance := testBalance()
	balance.SeigneurialRent = 0
	balance.OccupationIncome = 0
	balance.VillageBonus = 0
	balance.FiefCapitalBonus = 0
	balance.VillageProduction = 0
	resolution, err := Resolve(state, balance)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// Equal distance and size: the famine strikes the descending trigram
	// first, so AAA is served before BBB.
	event := famineEventForArmy(t, resolution.Events, "A1")
	if event.SavedByPillage || event.SourceID != "ZZZ" {
		t.Errorf("A1 famine event = %#v, want an unsaved source-assigned famine", event)
	}
	if hasFamineEvent(resolution.Events, "A2") {
		t.Errorf("events = %#v, want BBB selected before AAA", resolution.Events)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "BBB" || army.Size != 1 {
		t.Errorf("A1 = %+v, want it to stay at BBB with one troop lost", army)
	}
}

// TestResolveFamineCombatEffects mirrors #208's F2 redesign: famine now
// resolves at the end of the turn, on the army's post-combat position, so it
// can no longer weaken this same turn's own combat. A starving army fights
// at full strength the turn it starves (its combat already resolved before
// ravitaillement runs) and only fights at strength 0 the turn after, if its
// carried-over models.Army.Starving flag is still true by then (unmet demand
// again). Every subtest below therefore spans two Resolve calls: turn 1
// starves the army (no orders, so nothing but ravitaillement happens), turn
// 2 exercises the combat effect.
func TestResolveFamineCombatEffects(t *testing.T) {
	t.Run("attacker fights at full strength the turn it starves, cannot attack the turn after", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
		)
		validateTestState(t, state)

		turn1, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("turn 1 Resolve: %v", err)
		}
		army := armyByID(t, turn1.State, "A1")
		// Turn 1 only warns: Starving is set but no troop is lost yet (a
		// persistent, second consecutive deficit would be needed for that).
		if !army.Starving || army.Size != 2 {
			t.Fatalf("A1 after turn 1 = %+v, want starving with no troop lost yet", army)
		}

		state2 := cloneGameState(turn1.State)
		addNoble(state2, "N1", "ONE", "P1", "AAA")
		state2.Armies = append([]models.Army(nil), state2.Armies...)
		state2.Armies = append(state2.Armies, models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1})
		territoryState := state2.TerritoryStates["BBB"]
		armyID := models.ArmyID("A2")
		territoryState.Army = &armyID
		state2.TerritoryStates["BBB"] = territoryState
		state2.NextArmyID = nextArmyID(state2.Armies)
		addChain(t, state2, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
		validateTestState(t, state2)

		turn2, err := Resolve(state2, testBalance())
		if err != nil {
			t.Fatalf("turn 2 Resolve: %v", err)
		}
		if outcome, found := findOutcome(turn2.Events, "O1"); !found || outcome.Reason != "famished_attacker" {
			t.Errorf("A1 attack outcome = %#v, found=%t, want famished_attacker", outcome, found)
		}
		if army := armyByID(t, turn2.State, "A1"); army.TerritoryID != "AAA" {
			t.Errorf("A1 = %+v, want it to stay put", army)
		}
	})

	t.Run("defender loses force but still retreats, only from the turn after it starves", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB", "CCC"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
				supplyTerritory("CCC", "CCC", models.TerrainPlain, "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
		)
		validateTestState(t, state)

		turn1, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("turn 1 Resolve: %v", err)
		}
		// Turn 1 only warns: Starving is set but no troop is lost yet (a
		// persistent, second consecutive deficit would be needed for that).
		if army := armyByID(t, turn1.State, "A1"); !army.Starving || army.Size != 2 {
			t.Fatalf("A1 after turn 1 = %+v, want starving with no troop lost yet", army)
		}

		state2 := cloneGameState(turn1.State)
		addNoble(state2, "N2", "TWO", "P2", "BBB")
		state2.Armies = append([]models.Army(nil), state2.Armies...)
		state2.Armies = append(state2.Armies, models.Army{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1})
		territoryState := state2.TerritoryStates["BBB"]
		armyID := models.ArmyID("A2")
		territoryState.Army = &armyID
		state2.TerritoryStates["BBB"] = territoryState
		state2.NextArmyID = nextArmyID(state2.Armies)
		addChain(t, state2, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
		validateTestState(t, state2)

		turn2, err := Resolve(state2, testBalance())
		if err != nil {
			t.Fatalf("turn 2 Resolve: %v", err)
		}
		if got := combatContenderForce(t, turn2.Events, "AAA", "A1"); got != 0 {
			t.Errorf("A1 defense force in turn 2 = %d, want 0", got)
		}
		if army := armyByID(t, turn2.State, "A1"); army.TerritoryID != "CCC" {
			t.Errorf("A1 = %+v, want a normal retreat despite zero defense force", army)
		}
	})

	t.Run("support from a starving army remains valid but adds no force, only from the turn after it starves", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB", "CCC"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
				supplyTerritory("CCC", "CCC", models.TerrainMountain, "AAA", "BBB"),
			},
			[]models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
				{ID: "A2", OwnerID: "P1", TerritoryID: "CCC", Size: 2},
			},
		)
		validateTestState(t, state)

		turn1, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("turn 1 Resolve: %v", err)
		}
		// CCC's mountain terrain cannot feed a two-troop army and P1 has no
		// other source anywhere in this scenario, so A2 (the supporter)
		// starves; A1 (fed by AAA's plain terrain alone) does not.
		if army := armyByID(t, turn1.State, "A2"); !army.Starving {
			t.Fatalf("A2 after turn 1 = %+v, want starving", army)
		}
		if army := armyByID(t, turn1.State, "A1"); army.Starving {
			t.Fatalf("A1 after turn 1 = %+v, want fed by its own plain terrain", army)
		}

		state2 := cloneGameState(turn1.State)
		addNoble(state2, "N1", "ONE", "P1", "AAA")
		addNoble(state2, "N2", "TWO", "P1", "CCC")
		state2.Armies = append([]models.Army(nil), state2.Armies...)
		state2.Armies = append(state2.Armies, models.Army{ID: "A3", OwnerID: "P2", TerritoryID: "BBB", Size: 1})
		territoryState := state2.TerritoryStates["BBB"]
		armyID := models.ArmyID("A3")
		territoryState.Army = &armyID
		state2.TerritoryStates["BBB"] = territoryState
		state2.NextArmyID = nextArmyID(state2.Armies)
		addChain(t, state2, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
		addChain(t, state2, "A2", "N2", models.Order{Type: models.OrderTypeSupport, PositionID: "CCC", TargetIDs: []models.TerritoryID{"AAA", "BBB"}})
		validateTestState(t, state2)

		turn2, err := Resolve(state2, testBalance())
		if err != nil {
			t.Fatalf("turn 2 Resolve: %v", err)
		}
		if army := armyByID(t, turn2.State, "A1"); army.TerritoryID != "BBB" {
			t.Errorf("A1 = %+v, want the free noble's bonus alone to still win", army)
		}
		if got := combatContenderForce(t, turn2.Events, "BBB", "A1"); got != 2 {
			t.Errorf("A1 attack force = %d, want army plus noble bonus while the starving support contributes nothing", got)
		}
	})

	t.Run("a starving army cannot attack even an empty territory, only from the turn after it starves", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
		)
		validateTestState(t, state)

		turn1, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("turn 1 Resolve: %v", err)
		}
		// Turn 1 only warns: Starving is set but no troop is lost yet (a
		// persistent, second consecutive deficit would be needed for that).
		if army := armyByID(t, turn1.State, "A1"); !army.Starving || army.Size != 2 {
			t.Fatalf("A1 after turn 1 = %+v, want starving with no troop lost yet", army)
		}

		state2 := cloneGameState(turn1.State)
		addNoble(state2, "N1", "ONE", "P1", "AAA")
		addChain(t, state2, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
		validateTestState(t, state2)

		turn2, err := Resolve(state2, testBalance())
		if err != nil {
			t.Fatalf("turn 2 Resolve: %v", err)
		}
		if army := armyByID(t, turn2.State, "A1"); army.TerritoryID != "AAA" {
			t.Errorf("A1 = %+v, want the invalid attack to leave it on AAA", army)
		}
	})
}

func TestResolveSupplyIsPureAndDeterministic(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
			supplyTerritory("CCC", "CCC", models.TerrainMountain),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 2},
			{ID: "A2", OwnerID: "P2", TerritoryID: "CCC", Size: 2},
		},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "CCC"})
	// No army garrisons AAA: anchor it as P1's capital so control resolution
	// (now ahead of ravitaillement, #208) does not release it as unanchored
	// before supply can use it as a source.
	setCapital(state, "P1", "I1")
	validateTestState(t, state)
	before := cloneGameState(state)

	first, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("first Resolve: %v", err)
	}
	second, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("second Resolve: %v", err)
	}
	if !reflect.DeepEqual(state, before) {
		t.Fatal("Resolve mutated its input during supply")
	}
	if !reflect.DeepEqual(first.State, second.State) || !reflect.DeepEqual(first.Events, second.Events) {
		t.Fatalf("supply resolutions differ:\nfirst=%#v\nsecond=%#v", first, second)
	}
	if event := supplyEventForSource(t, first.Events, "AAA"); !reflect.DeepEqual(event.Rations, map[models.TerritoryID]int(nil)) {
		t.Errorf("supply event rations = %#v, want no BBB ration", event.Rations)
	}
	// CCC has no village or castle in range for its mill (it has no neighbor
	// at all), so it self-supplies: its level-1 production is credited to its
	// own stock and A2 eats it, so no famine or auto-pillage occurs.
	if event := supplyEventForSource(t, first.Events, "CCC"); event.Production != 1 || event.Demand != 1 || event.StockConsumed != 1 {
		t.Errorf("CCC supply event = %#v, want the isolated mill to self-supply A2", event)
	}
	if hasFamineEvent(first.Events, "A2") {
		t.Errorf("events = %#v, want the isolated mill to prevent A2's famine", first.Events)
	}
}

func supplyTerritory(id, code string, terrain models.Terrain, neighbors ...models.TerritoryID) models.Territory {
	territory := territory(id, code, neighbors...)
	territory.Terrain = terrain
	return territory
}

// fixtureAnchorPrefix starts the id of the armies setTerritoryOwner places.
const fixtureAnchorPrefix = "AO"

// setTerritoryOwner makes ownerID control territoryID in a fixture. Control is
// derived from fiefs, capitals and armies, so it cannot be stated directly: a
// territory the owner already controls through a fief or a capital is left as
// is, and any other gets a one-troop army of ownerID standing on it (an anchor
// army of a previous call changes hands instead). Set fiefs and capitals up
// before calling it, or rather do not call it for the territories they cover;
// the territory must not hold another army.
func setTerritoryOwner(state *models.GameState, territoryID models.TerritoryID, ownerID models.PlayerID) {
	if armyID := state.TerritoryStates[territoryID].Army; armyID != nil && strings.HasPrefix(string(*armyID), fixtureAnchorPrefix) {
		for index := range state.Armies {
			if state.Armies[index].ID == *armyID {
				state.Armies[index].OwnerID = ownerID
			}
		}
		return
	}
	if controller, controlled := state.TerritoryController(territoryID); controlled {
		if controller == ownerID {
			return
		}
		panic(fmt.Sprintf("setTerritoryOwner: %s is already controlled by %s", territoryID, controller))
	}
	if state.TerritoryStates[territoryID].Army != nil {
		panic(fmt.Sprintf("setTerritoryOwner: %s holds a neutral army", territoryID))
	}
	armyID := models.ArmyID(fixtureAnchorPrefix + string(territoryID))
	state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: ownerID, TerritoryID: territoryID, Size: 1})
	territoryState := state.TerritoryStates[territoryID]
	territoryState.Army = &armyID
	state.TerritoryStates[territoryID] = territoryState
}

// removeAnchorArmy takes back the anchor army setTerritoryOwner placed on
// territoryID, if any, before a fixture puts a real army there.
func removeAnchorArmy(state *models.GameState, territoryID models.TerritoryID) {
	armyID := state.TerritoryStates[territoryID].Army
	if armyID == nil || !strings.HasPrefix(string(*armyID), fixtureAnchorPrefix) {
		return
	}
	armies := make([]models.Army, 0, len(state.Armies))
	for _, army := range state.Armies {
		if army.ID != *armyID {
			armies = append(armies, army)
		}
	}
	state.Armies = armies
	territoryState := state.TerritoryStates[territoryID]
	territoryState.Army = nil
	state.TerritoryStates[territoryID] = territoryState
}

func setTerritoryResources(state *models.GameState, territoryID models.TerritoryID, resources int) {
	territoryState := state.TerritoryStates[territoryID]
	territoryState.Resources = resources
	state.TerritoryStates[territoryID] = territoryState
}

func supplyEvents(events []Event) []Event {
	result := make([]Event, 0)
	for _, event := range events {
		if event.Type == EventTypeSupply {
			result = append(result, event)
		}
	}
	return result
}

func famineEvents(events []Event) []Event {
	result := make([]Event, 0)
	for _, event := range events {
		if event.Type == EventTypeFamine {
			result = append(result, event)
		}
	}
	return result
}

func supplyEventForSource(t *testing.T, events []Event, sourceID models.TerritoryID) Event {
	t.Helper()
	for _, event := range events {
		if event.Type == EventTypeSupply && event.SourceID == sourceID {
			return event
		}
	}
	t.Fatalf("missing supply event for %q in %#v", sourceID, events)
	return Event{}
}

func famineEventForArmy(t *testing.T, events []Event, armyID models.ArmyID) Event {
	t.Helper()
	for _, event := range events {
		if event.Type == EventTypeFamine && event.ArmyID == armyID {
			return event
		}
	}
	t.Fatalf("missing famine event for %q in %#v", armyID, events)
	return Event{}
}

func hasFamineEvent(events []Event, armyID models.ArmyID) bool {
	for _, event := range events {
		if event.Type == EventTypeFamine && event.ArmyID == armyID {
			return true
		}
	}
	return false
}

func infrastructureLevel(state *models.GameState, infrastructureID models.InfraID) int {
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.ID == infrastructureID {
			return infrastructure.Level
		}
	}
	return -1
}

func ctxInfrastructurePresent(state *models.GameState, infrastructureID models.InfraID) bool {
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.ID == infrastructureID {
			return true
		}
	}
	return false
}

func combatContenderForce(t *testing.T, events []Event, territoryID models.TerritoryID, armyID models.ArmyID) int {
	t.Helper()
	for _, event := range events {
		if event.Type != EventTypeCombat || event.TerritoryID != territoryID {
			continue
		}
		for _, contender := range event.Contenders {
			if contender.ArmyID == armyID {
				return contender.Force
			}
		}
	}
	t.Fatalf("missing combat contender %q at %q in %#v", armyID, territoryID, events)
	return 0
}

// TestSupplyPlanExcludesOccupiedTerritory verifies that a
// controlled settlement occupied against its controller is unusable as a
// supply source by either the controller or the occupant (titres.md,
// economie.md#portée-de-ravitaillement, #196).
func TestSupplyPlanExcludesOccupiedTerritory(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "AAA", Size: 2}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	// AAA is a non-capital member of P1's barony: P2's army occupies it.
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "BBB",
		Territories: []models.TerritoryID{"BBB", "AAA", "CCC"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	ctx := newResolutionContext(cloneGameState(state), testBalance())
	if _, listed := newSupplyPlan(ctx, "P1").sources["AAA"]; listed {
		t.Fatalf("P1 sources list AAA, want it excluded: it is occupied against its controller")
	}
	if sources := newSupplyPlan(ctx, "P2").sources; len(sources) != 0 {
		t.Fatalf("P2 sources = %#v, want none: P2 only occupies AAA, it does not control it", sources)
	}
}

// TestAbandonedVillageKeepsNeutralProduction checks #215's decision 3: once
// released for lack of an anchor, a village keeps its status quo neutral
// production (village_production into its own stock) exactly like one that was
// never claimed -- unlike a mill (see TestUnanchoredMillProducesNothing),
// villages are deliberately not made inert.
func TestAbandonedVillageKeepsNeutralProduction(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if owner := controllerOf(resolution.State, "AAA"); owner != nil {
		t.Fatalf("AAA owner = %v, want nil after A1 departed (test setup drifted)", owner)
	}

	balance := testBalance()
	// Control resolution (now ahead of ravitaillement, #208) already
	// releases AAA as unanchored within this same turn 1, before income
	// runs: AAA is neutral by then, so it only earns the neutral village's
	// own base production (VillageIncome), not the owned territory income
	// (TerritoryIncome plus VillageIncome) it would have kept under A1.
	stockAfterAbandonment := balance.VillageProduction
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != stockAfterAbandonment {
		t.Fatalf("AAA stock after turn 1 = %d, want %d (test setup drifted)", got, stockAfterAbandonment)
	}

	next, err := Resolve(resolution.State, balance)
	if err != nil {
		t.Fatalf("Resolve after abandonment: %v", err)
	}
	if got, want := next.State.TerritoryStates["AAA"].Resources, stockAfterAbandonment+balance.VillageProduction; got != want {
		t.Errorf("abandoned village stock = %d, want %d (turn 1's stock plus this turn's neutral production)", got, want)
	}
	event := supplyEventForSource(t, next.Events, "AAA")
	if event.OwnerID != "" || event.Production != balance.VillageProduction {
		t.Errorf("abandoned village supply event = %#v, want neutral base production %d", event, balance.VillageProduction)
	}
}

// TestDepotOccupiedIsANodeOfTheOccupantOnly verifies that a depot on a
// territory occupied against its controller is in no grid of its controller,
// and a node of the occupant (titres.md, economie.md#portée-de-ravitaillement,
// #196).
func TestDepotOccupiedIsANodeOfTheOccupantOnly(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "AAA", Size: 2}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "AAA"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "BBB",
		Territories: []models.TerritoryID{"BBB", "AAA", "CCC"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	ctx := newResolutionContext(cloneGameState(state), testBalance())
	if node, _ := ctx.gridNodeState("AAA", "P1", ctx.controllerNow); node {
		t.Errorf("AAA is a node of P1's grid, want none: occupied against its controller")
	}
	if node, cut := ctx.gridNodeState("AAA", "P1", ctx.controllerNow); node || !cut {
		t.Errorf("AAA for its controller P1 = %v, %v, want a node cut off every grid", node, cut)
	}
	// The occupant has it as a node of its own: its stock is its to eat.
	if node, _ := ctx.gridNodeState("AAA", "P2", ctx.controllerNow); !node {
		t.Errorf("AAA is no node of P2, want one: P2 occupies it against its controller")
	}
}

// TestDepotIsNoGridNodeWhenUnanchored checks #215: a depot outside every fief
// and capital, once its owner's army leaves and no anchor keeps it, is no
// longer a node of anyone's grid: nobody controls the territory any more.
func TestDepotIsNoGridNodeWhenUnanchored(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "AAA"})
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if owner := controllerOf(resolution.State, "AAA"); owner != nil {
		t.Fatalf("AAA owner = %v, want nil after A1 departed (test setup drifted)", owner)
	}

	ctx := newResolutionContext(cloneGameState(resolution.State), testBalance())
	if node, _ := ctx.gridNodeState("AAA", "P1", ctx.controllerNow); node {
		t.Errorf("AAA is a node of P1's grid, want none: released, no fief/capital/army anchor left")
	}
}

// TestResolveFleeingArmyIsFedBySourceTheSameTurn covers #208's acceptance
// case: an army that flees a starving cell into one with an accessible
// source is fed there this same turn -- ravitaillement resolves on
// post-movement positions, after control.
func TestResolveFleeingArmyIsFedBySourceTheSameTurn(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	setTerritoryResources(state, "BBB", 10)
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if army := armyByID(t, resolution.State, "A1"); army.TerritoryID != "BBB" || army.Starving {
		t.Errorf("A1 = %+v, want it to have moved to BBB and not be starving", army)
	}
	if hasFamineEvent(resolution.Events, "A1") {
		t.Errorf("events = %#v, want no famine: A1's new position BBB has its own source", resolution.Events)
	}
}

// TestResolveManeuverSplitReducesDemandTheSameTurn covers #208's acceptance
// case: a maneuver split executed this turn already reduces the pooled demand
// this same turn's ravitaillement resolves, since it runs on post-movement
// positions.
func TestResolveManeuverSplitReducesDemandTheSameTurn(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{
		Type:       models.OrderTypeManeuver,
		PositionID: "AAA",
		TargetIDs:  []models.TerritoryID{"AAA", "BBB"}, Counts: []int{1, 1},
		NobleAssignments: map[models.TerritoryID][]models.NobleCode{"AAA": {"ONE"}},
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// Split into two one-troop armies (cost 1 each, not the size-2 army's
	// cost 2), each fed by its own mountain terrain's single ration: the
	// split's lower pooled demand already applies this same turn.
	if hasFamineEvent(resolution.Events, "A1") {
		t.Errorf("events = %#v, want the carrier fed after splitting", resolution.Events)
	}
	if hasFamineEvent(resolution.Events, "A2") {
		t.Errorf("events = %#v, want the split group fed too", resolution.Events)
	}
	if !hasArmy(resolution.State, "A2") {
		t.Fatal("the maneuver should have created a second one-troop army at BBB")
	}
}

// TestResolveTransferFeedsRecipientTheSameTurn covers #208's acceptance
// case: a transfer submitted this turn already feeds its recipient this same
// turn's ravitaillement, since transfers execute during movement, ahead of
// ravitaillement.
func TestResolveTransferFeedsRecipientTheSameTurn(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 3},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addSenderGrid(state, "AAA")
	setTerritoryResources(state, "AAA", 10)
	// The transfer lands on BBB, where A2 eats it as the stock of its own cell.
	addChain(t, state, "A1", "N1", models.Order{
		Type: models.OrderTypeTransfer, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}, Amount: 4,
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if hasFamineEvent(resolution.Events, "A2") {
		t.Errorf("events = %#v, want A2 fed by this same turn's transfer", resolution.Events)
	}
}

// TestResolveFaminePillageRuinsFiefCapitalAndKeepsFief covers the auto-pillage
// a same-turn famine triggers on a fief capital's castle: the castle becomes a
// ruin but stays the capital, so the fief and the control it anchors survive.
func TestResolveFaminePillageRuinsFiefCapitalAndKeepsFief(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("CAP", "CAP", models.TerrainMountain, "MEM"),
			supplyTerritory("MEM", "MEM", models.TerrainPlain, "CAP", "OTH"),
			supplyTerritory("OTH", "OTH", models.TerrainPlain, "MEM"),
		},
		// Starving: true simulates a deficit already carried over from a
		// previous turn's warning: only that persistent, second consecutive
		// deficit triggers auto-pillage.
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "CAP", Size: 2, Starving: true}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CAP"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CAP",
		Territories: []models.TerritoryID{"CAP", "MEM", "OTH"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	// This scenario is about the auto-pillage and its fallout, not territory
	// income: zeroing it out keeps the fief's own income from covering A1's
	// deficit before the famine this test is about. A1's demand
	// (armyCost(2)=2) outstrips CAP's single mountain ration, and the
	// balance's default pillage bonus (2) covers the resulting deficit (1)
	// with a non-negative gain, so CAP's castle is auto-pillaged and saves
	// A1 from losing a troop.
	balance := testBalance()
	balance.SeigneurialRent = 0
	balance.OccupationIncome = 0
	balance.VillageBonus = 0
	balance.FiefCapitalBonus = 0
	balance.VillageProduction = 0
	resolution, err := Resolve(state, balance)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	famine := famineEventForArmy(t, resolution.Events, "A1")
	if !famine.SavedByPillage || famine.InfrastructureType != models.InfraTypeCastle {
		t.Fatalf("famine event = %#v, want the capital's castle auto-pillaged and A1 saved", famine)
	}
	if len(resolution.State.Fiefs) != 1 {
		t.Errorf("fiefs = %#v, want F1 kept: a ruined castle stays its fief's capital", resolution.State.Fiefs)
	}
	if owner := controllerOf(resolution.State, "MEM"); owner == nil {
		t.Errorf("MEM owner = nil, want it still held by the fief")
	}
	if owner := controllerOf(resolution.State, "OTH"); owner == nil {
		t.Errorf("OTH owner = nil, want it still held by the fief")
	}
}

// TestResolveFamineRecoveryByTransferClearsStarving covers the player's
// warning-turn reaction the #208 grace period exists for: a resource
// transfer, resolved before ravitaillement in this same turn's movement
// phase, can cover an already-Starving army's demand in time to cancel its
// second, would-be-penalized deficit outright. famished_sender only blocks
// the starving army from sending a transfer of its own (see
// TestResolveTransferFailsForArmyStarvingSinceLastTurn); nothing blocks it
// from receiving one.
func TestResolveFamineRecoveryByTransferClearsStarving(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		},
		[]models.Army{
			// Starving: true simulates the warning A1 already received last
			// turn: a second consecutive deficit would trigger auto-pillage
			// or troop loss, unless this turn's own ravitaillement covers it.
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2, Starving: true},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
		},
	)
	setTerritoryOwner(state, "AAA", "P1")
	setTerritoryOwner(state, "BBB", "P2")
	setTerritoryResources(state, "BBB", 1)
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addSenderGrid(state, "BBB")
	// A1's demand (armyCost(2)=2) outstrips AAA's single mountain ration (1)
	// by exactly 1: A2's transfer of its stocked resource covers that last
	// point before ravitaillement runs.
	addChain(t, state, "A2", "N2", models.Order{
		Type: models.OrderTypeTransfer, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}, Amount: 1,
	})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if hasFamineEvent(resolution.Events, "A1") {
		t.Errorf("events = %#v, want the transfer to cover A1's deficit before famine is evaluated", resolution.Events)
	}
	if army := armyByID(t, resolution.State, "A1"); army.Starving || army.Size != 2 {
		t.Errorf("A1 = %+v, want Starving cleared and its full size kept", army)
	}
}

// TestResolveFirstTurnHasNoFamineBeforeMovement covers #208's acceptance
// case: the very first action turn of a game carries no models.Army.Starving
// from any previous turn, so ctx.famished starts empty and an army destined
// to starve by this same turn's own end still attacks at full strength.
func TestResolveFirstTurnHasNoFamineBeforeMovement(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// Nothing carried into this very first turn from a previous one, so
	// A1's attack lands at full force despite AAA (its starting position)
	// being unable to feed it: only the position it ends this same turn on
	// (BBB, won and fully self-sufficient) matters for this turn's own
	// ravitaillement.
	if got := combatContenderForce(t, resolution.Events, "BBB", "A1"); got != 3 {
		t.Errorf("A1 attack force = %d, want army (2) plus noble bonus (1)", got)
	}
}
