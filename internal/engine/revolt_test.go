package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// revoltBalance fixes the rebel roll of every revolt card to size troops.
func revoltBalance(size int) assetgen.Balance {
	balance := testBalance()
	balance.SpecialOrders.Effects.RevoltArmyMinSize = size
	balance.SpecialOrders.Effects.RevoltArmyMaxSize = size
	return balance
}

func revoltTestState(t *testing.T, territories []models.Territory, armies []models.Army) *models.GameState {
	t.Helper()
	state := testState(t, territories, armies)
	state.Regions = []models.Region{{ID: "ROS", Seed: "ROS", Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}}}
	state.Auguries[1] = models.YearAugury{
		Year:       1,
		Capacities: map[models.Season]int{models.SeasonSpring: 1, models.SeasonSummer: 1, models.SeasonAutumn: 1},
		Calamities: []models.Calamity{{CardID: "C9", Kind: models.CardKindFamine, Season: models.SeasonSpring, Year: 1, RegionSeed: "ROS"}},
	}
	state.SpecialDeck = &models.SpecialDeck{
		Cards:    []models.SpecialCard{{ID: "C1", Kind: models.CardKindRevolt}, {ID: "C9", Kind: models.CardKindFamine}},
		DrawPile: []models.SpecialCardID{},
		Discard:  []models.SpecialCardID{},
		Hands:    map[models.PlayerID][]models.SpecialCardID{"P1": {"C1"}},
	}
	return state
}

func neutralArmyAt(t *testing.T, state *models.GameState, territoryID models.TerritoryID) *models.Army {
	t.Helper()
	for index := range state.Armies {
		army := &state.Armies[index]
		if army.OwnerID == models.NeutralPlayerID && army.TerritoryID == territoryID {
			return army
		}
	}
	t.Fatalf("armies = %#v, want a neutral army at %q", state.Armies, territoryID)
	return nil
}

func TestRevoltPlacesNeutralArmyOnUnownedTerritory(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	setTerritoryOwner(state, "AAA", "P1")
	validateTestState(t, state)
	balance := testBalance()
	balance.SpecialOrders.Effects.RevoltArmyMinSize = 1
	balance.SpecialOrders.Effects.RevoltArmyMaxSize = 1
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
		"P1": {{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"}},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	rebels := neutralArmyAt(t, resolution.State, "BBB")
	if rebels.Size != 1 {
		t.Fatalf("rebel size = %d, want the fixed one-troop roll", rebels.Size)
	}
	if occupant := resolution.State.TerritoryStates["BBB"].Army; occupant == nil || *occupant != rebels.ID {
		t.Fatalf("BBB occupancy = %#v, want the rebel army", resolution.State.TerritoryStates["BBB"].Army)
	}
	rollFound := false
	for _, event := range resolution.Events {
		if event.Type == EventTypeNeutralArmy && event.TerritoryID == "BBB" && event.Troops == rebels.Size {
			rollFound = true
		}
	}
	if !rollFound {
		t.Fatalf("events = %#v, want a neutral army event carrying the one-troop roll", resolution.Events)
	}
}

func TestRevoltResolvesAsCombatOnOccupiedTerritory(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
		},
	)
	setTerritoryOwner(state, "AAA", "P1")
	validateTestState(t, state)
	balance := revoltBalance(3)
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
		"P1": {{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"}},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	// The rebels fight at the fixed roll of 3; the supply phase then feeds them
	// like any neutral army, so their final size is not asserted here.
	rebels := neutralArmyAt(t, resolution.State, "BBB")
	if occupant := resolution.State.TerritoryStates["BBB"].Army; occupant == nil || *occupant != rebels.ID {
		t.Fatalf("BBB occupancy = %#v, want the rebels in control", resolution.State.TerritoryStates["BBB"].Army)
	}
	retreated := false
	for _, army := range resolution.State.Armies {
		if army.ID == "A2" {
			if army.TerritoryID != "CCC" {
				t.Fatalf("A2 = %#v, want it to retreat to the empty CCC", army)
			}
			retreated = true
		}
	}
	if !retreated {
		t.Fatal("A2 disappeared instead of retreating")
	}
	combatFound := false
	for _, event := range resolution.Events {
		if event.Type == EventTypeCombat && event.TerritoryID == "BBB" && event.WinnerArmyID == rebels.ID {
			combatFound = true
			for _, contender := range event.Contenders {
				if !contender.Defender && contender.Force != 3 {
					t.Fatalf("rebel force = %d, want the fixed roll of 3", contender.Force)
				}
			}
		}
	}
	if !combatFound {
		t.Fatalf("events = %#v, want a revolt combat won by the rebels at BBB", resolution.Events)
	}
}

// TestRevoltOnVacatedTerritoryStaysNeutral checks #215: a rebel army placed
// on a territory its former controller just vacated does not inherit
// control -- a NEUTRAL army occupies without administering, exactly like on
// any other territory -- and the former controller does not keep it either,
// since it carries no fief or capital anchor and none of its own armies
// remain there.
func TestRevoltOnVacatedTerritoryStaysNeutral(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 1}},
	)
	setTerritoryOwner(state, "BBB", "P1")
	addNoble(state, "N1", "ONE", "P1", "BBB")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"CCC"}})
	validateTestState(t, state)
	balance := testBalance()
	balance.SpecialOrders.Effects.RevoltArmyMinSize = 1
	balance.SpecialOrders.Effects.RevoltArmyMaxSize = 1
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
		"P1": {{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"}},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	rebels := neutralArmyAt(t, resolution.State, "BBB")
	if rebels.Size != 1 {
		t.Fatalf("rebel size = %d, want the fixed one-troop roll", rebels.Size)
	}
	if owner := controllerOf(resolution.State, "BBB"); owner != nil {
		t.Errorf("BBB owner = %v, want nil (P1 lost its anchor and the rebels never take control)", owner)
	}
}

func TestRevoltRefusedInWinter(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainPlain)},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	setTerritoryOwner(state, "AAA", "P1")
	ctx := newResolutionContext(state, testBalance())
	definition := cardDefinitions[models.CardKindRevolt]
	if ok, reason := definition.CanPlay(&ExecutionContext{resolution: ctx, season: models.SeasonWinter}, models.DeckOrder{TargetTerritoryID: "AAA"}); ok || reason != "deck_order_out_of_season" {
		t.Fatalf("winter revolt = %t/%q, want false/deck_order_out_of_season", ok, reason)
	}
}

func TestNeutralArmyStarvesWithoutLocalRations(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
		nil,
	)
	setTerritoryOwner(state, "AAA", "P1")
	state.Armies = []models.Army{{ID: "A1", OwnerID: models.NeutralPlayerID, TerritoryID: "AAA", Size: 3}}
	state.NextArmyID = 2
	armyID := models.ArmyID("A1")
	aaaState := state.TerritoryStates["AAA"]
	aaaState.Army = &armyID
	state.TerritoryStates["AAA"] = aaaState
	validateTestState(t, state)
	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	starved := neutralArmyAt(t, resolution.State, "AAA")
	if starved.Size != 2 {
		t.Fatalf("starving neutral army = %d troops, want 2 after one loss", starved.Size)
	}
	report := BuildTurnReport(state, resolution.State, resolution.Events, nil)
	found := false
	for _, effect := range report.SeasonEffects {
		if effect.Kind == EventTypeFamine && effect.Territory == "AAA" && effect.SizeBefore == 3 && effect.SizeAfter == 2 {
			found = true
		}
	}
	if !found {
		t.Fatalf("season effects = %#v, want a neutral famine line at AAA from 3 to 2 troops", report.SeasonEffects)
	}
}

func TestRevoltIsCanceledWhenFamineIsCountered(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)
	setTerritoryOwner(state, "AAA", "P1")
	state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "C2", Kind: models.CardKindAbundantHarvest})
	state.SpecialDeck.Hands["P1"] = append(state.SpecialDeck.Hands["P1"], "C2")
	validateTestState(t, state)
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {
			{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindAbundantHarvest, RegionSeed: "ROS"},
			{ID: "O2", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"},
		},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	for _, army := range resolution.State.Armies {
		if army.OwnerID == models.NeutralPlayerID {
			t.Fatalf("armies = %#v, want no rebel army after the bad harvest was countered", resolution.State.Armies)
		}
	}
	canceled := false
	restored := false
	for _, event := range resolution.Events {
		if event.Type == EventTypeCardCanceled && event.CardKind == models.CardKindRevolt && event.TerritoryID == "BBB" {
			canceled = true
		}
		if event.Type == EventTypeDeckRestore && event.OwnerID == "P1" && event.CardKind == models.CardKindRevolt {
			restored = true
		}
	}
	if !canceled {
		t.Fatalf("events = %#v, want a canceled revolt card at BBB", resolution.Events)
	}
	if !restored {
		t.Fatalf("events = %#v, want the revolt card restored to its player", resolution.Events)
	}
	if got := resolution.State.SpecialDeck.Hands["P1"]; len(got) != 1 || got[0] != "C1" {
		t.Fatalf("P1 hand = %#v, want the canceled revolt card back", got)
	}
	if got := resolution.State.SpecialDeck.Discard; len(got) != 1 || got[0] != "C2" {
		t.Fatalf("discard = %#v, want only the abundant harvest", got)
	}
}

func TestNeutralRebelRetreatsWhenDefeated(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 3},
		},
	)
	validateTestState(t, state)
	balance := testBalance()
	balance.SpecialOrders.Effects.RevoltArmyMinSize = 1
	balance.SpecialOrders.Effects.RevoltArmyMaxSize = 1
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
		"P1": {{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"}},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if occupant := resolution.State.TerritoryStates["BBB"].Army; occupant == nil || *occupant != "A2" {
		t.Fatalf("BBB occupancy = %#v, want the holder to keep the territory", resolution.State.TerritoryStates["BBB"].Army)
	}
	rebels := neutralArmyAt(t, resolution.State, "CCC")
	if rebels.Size != 1 {
		t.Fatalf("rebel size = %d, want the crushed rebellion to retreat with one troop", rebels.Size)
	}
	combatFound := false
	for _, event := range resolution.Events {
		if event.Type == EventTypeCombat && event.TerritoryID == "BBB" && event.Reason == "defense_holds" {
			combatFound = true
		}
	}
	if !combatFound {
		t.Fatalf("events = %#v, want a revolt combat held by the defense at BBB", resolution.Events)
	}
}

func TestFindSupplyServesNeutralArmy(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
		nil,
	)
	setTerritoryOwner(state, "AAA", "P1")
	state.Armies = []models.Army{{ID: "A1", OwnerID: models.NeutralPlayerID, TerritoryID: "AAA", Size: 3}}
	state.NextArmyID = 2
	armyID := models.ArmyID("A1")
	aaaState := state.TerritoryStates["AAA"]
	aaaState.Army = &armyID
	state.TerritoryStates["AAA"] = aaaState
	validateTestState(t, state)

	line, err := FindSupply(state, testBalance(), "AAA")
	if err != nil {
		t.Fatalf("FindSupply: %v", err)
	}
	if line.ArmyOwner != models.NeutralPlayerID || line.ArmySize != 3 {
		t.Fatalf("supply line = %#v, want the neutral three-troop army", line)
	}
	if line.TotalDemand != 4 || line.FamineRations != 1 || line.LocalProduction != 0 || line.Rations != 0 {
		t.Fatalf("supply line = %#v, want demand 4 with the only local ration lost to the famine", line)
	}
	if line.SelfSupplied || line.Source != nil {
		t.Fatalf("supply line = %#v, want an unfed neutral army without any source", line)
	}
}

// A holder crushed by a revolt that merges into a friendly army or is destroyed
// loses its command chain: no chain may keep pointing at the vanished army.
func TestRevoltRemovingAChainedHolderDropsItsChain(t *testing.T) {
	for _, test := range []struct {
		name     string
		friendly bool
	}{
		{name: "merged into a friendly army", friendly: true},
		{name: "destroyed without retreat", friendly: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			territories := []models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
			}
			armies := []models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 5},
				{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
			}
			regionTerritories := []models.TerritoryID{"AAA", "BBB"}
			if test.friendly {
				territories = []models.Territory{
					supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
					supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
					supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
				}
				armies = append(armies, models.Army{ID: "A3", OwnerID: "P2", TerritoryID: "CCC", Size: 2})
				regionTerritories = append(regionTerritories, "CCC")
			}
			state := revoltTestState(t, territories, armies)
			setTerritoryOwner(state, "AAA", "P1")
			addNoble(state, "N2", "TWO", "P2", "BBB")
			addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"BBB"}, Counts: []int{models.ManeuverRest}, PositionID: "BBB", Liaison: models.LiaisonModeLoop})
			state.Regions[0].Territories = regionTerritories
			state.SpecialDeck.Hands["P1"] = []models.SpecialCardID{"C1", "C2"}
			state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "C2", Kind: models.CardKindRevolt})
			validateTestState(t, state)
			balance := testBalance()
			balance.SpecialOrders.Effects.RevoltArmyMinSize = 2
			balance.SpecialOrders.Effects.RevoltArmyMaxSize = 2
			resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
				"P1": {
					{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"},
					{ID: "O2", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"},
				},
			})
			if err != nil {
				t.Fatalf("ResolveWithDeckOrders: %v", err)
			}
			if len(resolution.State.Chains) != 0 {
				t.Fatalf("chains = %#v, want the vanished holder's chain dropped", resolution.State.Chains)
			}
		})
	}
}

// TestRevoltDefeatedHolderMergesItsTroopsIntoFriendlyHost checks that a holder
// dislodged by a revolt with no empty territory to fall back to is absorbed by
// a friendly army (host gains N-1 troops) and that the gain is kept.
func TestRevoltDefeatedHolderMergesItsTroopsIntoFriendlyHost(t *testing.T) {
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P2", TerritoryID: "CCC", Size: 1},
		},
	)
	setTerritoryOwner(state, "AAA", "P1")
	validateTestState(t, state)
	balance := revoltBalance(3)
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
		"P1": {{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"}},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	found := false
	for _, army := range resolution.State.Armies {
		if army.ID == "A3" {
			found = true
			if army.Size != 2 {
				t.Fatalf("A3 size = %d, want 2 (1 + the 1 troop absorbed from A2)", army.Size)
			}
		}
	}
	if !found {
		t.Fatalf("armies = %#v, want the host A3 to survive", resolution.State.Armies)
	}
}

// twoRevoltsTestState holds two P2 armies (BBB, DDD) that share a single empty
// fallback (CCC) and two revolt cards held by P1.
func twoRevoltsTestState(t *testing.T, ownerOfD models.PlayerID) *models.GameState {
	t.Helper()
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
			supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: ownerOfD, TerritoryID: "DDD", Size: 2},
		},
	)
	state.Regions = []models.Region{{ID: "ROS", Seed: "ROS", Territories: []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"}}}
	state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "C2", Kind: models.CardKindRevolt})
	state.SpecialDeck.Hands["P1"] = []models.SpecialCardID{"C1", "C2"}
	setTerritoryOwner(state, "AAA", "P1")
	validateTestState(t, state)
	return state
}

func resolveTwoRevolts(t *testing.T, state *models.GameState) Resolution {
	t.Helper()
	balance := revoltBalance(3)
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
		"P1": {
			{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"},
			{ID: "O2", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "DDD"},
		},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	return resolution
}

// TestRevoltsSharingAFallbackNeverStackArmies checks that two holders beaten in
// the same turn do not both fall back onto the same empty territory: the first
// takes it, the second is absorbed by it as by any friendly army.
func TestRevoltsSharingAFallbackNeverStackArmies(t *testing.T) {
	resolution := resolveTwoRevolts(t, twoRevoltsTestState(t, "P2"))
	var host *models.Army
	for index := range resolution.State.Armies {
		if resolution.State.Armies[index].TerritoryID == "CCC" {
			host = &resolution.State.Armies[index]
		}
	}
	if host == nil || host.OwnerID != "P2" || host.Size != 3 {
		t.Fatalf("armies = %#v, want one P2 army of 3 troops on CCC (2 + 1 absorbed)", resolution.State.Armies)
	}
}

// TestRevoltsSharingAFallbackDestroyBothHoldersOfDifferentOwners checks the
// standard retreat rule on revolt losers: two armies of different owners with no
// way out but the same empty territory are both destroyed.
func TestRevoltsSharingAFallbackDestroyBothHoldersOfDifferentOwners(t *testing.T) {
	resolution := resolveTwoRevolts(t, twoRevoltsTestState(t, "P3"))
	for _, army := range resolution.State.Armies {
		if army.ID == "A2" || army.ID == "A3" || army.TerritoryID == "CCC" {
			t.Fatalf("army = %#v, want both holders destroyed and CCC empty", army)
		}
	}
	collisions := 0
	for _, event := range resolution.Events {
		if event.Type == EventTypeArmyDestroyed && event.Reason == "retreat_collision" {
			collisions++
		}
	}
	if collisions != 2 {
		t.Fatalf("events = %#v, want two retreat_collision destructions", resolution.Events)
	}
}

// revoltBattleState: P2's army A2 on BBB, P2's army A3 on DDD attacking P1's
// army A1 on CCC with A2's support (its own 2 plus the noble bonus, tied with the defense of 3 without the support), and a
// revolt of 3 on BBB played by P1.
func revoltBattleState(t *testing.T, a2Order models.Order) *models.GameState {
	t.Helper()
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC", "EEE"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
			supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC"),
			supplyTerritory("EEE", "EEE", models.TerrainPlain, "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 3},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P2", TerritoryID: "DDD", Size: 2},
		},
	)
	state.Regions[0].Territories = []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE"}
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "TRI", "P2", "DDD")
	addChain(t, state, "A2", "N2", a2Order)
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	validateTestState(t, state)
	return state
}

func resolveRevoltBattle(t *testing.T, state *models.GameState, revolt bool) Resolution {
	t.Helper()
	balance := revoltBalance(3)
	orders := map[models.PlayerID][]models.DeckOrder{}
	if revolt {
		orders["P1"] = []models.DeckOrder{{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindRevolt, TargetTerritoryID: "BBB"}}
	}
	resolution, err := ResolveWithDeckOrders(state, balance, orders)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	return resolution
}

func revoltArmy(resolution Resolution, id models.ArmyID) (models.Army, bool) {
	for _, army := range resolution.State.Armies {
		if army.ID == id {
			return army, true
		}
	}
	return models.Army{}, false
}

// TestRevoltCutsTheSupportOfTheAttackedHolder checks that a revolt is an attack
// on its territory: the support the holder gives from it is cut, as by any
// attack on a supporter.
func TestRevoltCutsTheSupportOfTheAttackedHolder(t *testing.T) {
	support := models.Order{Type: models.OrderTypeSupport, PositionID: "BBB", TargetIDs: []models.TerritoryID{"DDD", "CCC"}}
	without := resolveRevoltBattle(t, revoltBattleState(t, support), false)
	if army, found := revoltArmy(without, "A3"); !found || army.TerritoryID != "CCC" {
		t.Fatalf("without a revolt A3 = %#v, found=%t, want it to take CCC with the support", army, found)
	}
	resolution := resolveRevoltBattle(t, revoltBattleState(t, support), true)
	if army, found := revoltArmy(resolution, "A3"); !found || army.TerritoryID != "DDD" {
		t.Fatalf("with a revolt A3 = %#v, found=%t, want the attack to fail without the cut support", army, found)
	}
	cut := false
	for _, event := range resolution.Events {
		if event.Type == EventTypeCombat && event.TerritoryID == "CCC" {
			for _, supporter := range event.CutSupporterIDs {
				cut = cut || supporter == "A2"
			}
		}
	}
	if !cut {
		t.Fatalf("events = %#v, want A2's support cut at CCC", resolution.Events)
	}
}

// TestRevoltDoesNotCatchAHolderThatAttacksAway checks the simultaneity: a holder
// that moves out of the revolting territory is not dislodged, and the rebels
// take the empty territory.
func TestRevoltDoesNotCatchAHolderThatAttacksAway(t *testing.T) {
	away := models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"EEE"}}
	resolution := resolveRevoltBattle(t, revoltBattleState(t, away), true)
	if army, found := revoltArmy(resolution, "A2"); !found || army.TerritoryID != "EEE" || army.Size != 2 {
		t.Fatalf("A2 = %#v, found=%t, want it intact on EEE", army, found)
	}
	if rebels := neutralArmyAt(t, resolution.State, "BBB"); rebels.Size == 0 {
		t.Fatalf("rebels = %#v, want an army on the vacated BBB", rebels)
	}
}

// TestRevoltDislodgesAManeuveringHolderWhoLeavesNoDefense checks the maneuver
// rules against a revolt: the maneuver defends with the troops it keeps (none
// when everything leaves), a dislodged army retreats whole and does not
// maneuver, and the rebels settle on its territory.
func TestRevoltDislodgesAManeuveringHolderWhoLeavesNoDefense(t *testing.T) {
	for _, counts := range [][]int{{-1}, {1}} {
		maneuver := models.Order{Type: models.OrderTypeManeuver, PositionID: "BBB", TargetIDs: []models.TerritoryID{"EEE"}, Counts: counts}
		state := revoltBattleState(t, maneuver)
		for index := range state.Armies {
			if state.Armies[index].ID == "A2" {
				state.Armies[index].Size = 3
			}
		}
		resolution := resolveRevoltBattle(t, state, true)
		army, found := revoltArmy(resolution, "A2")
		if !found || army.TerritoryID != "AAA" || army.Size != 3 {
			t.Fatalf("counts %v: A2 = %#v, found=%t, want it whole on AAA, without maneuvering", counts, army, found)
		}
		neutralArmyAt(t, resolution.State, "BBB")
		for _, other := range resolution.State.Armies {
			if other.TerritoryID == "EEE" {
				t.Fatalf("counts %v: army %#v on EEE, want the dislodged army's maneuver dropped", counts, other)
			}
		}
	}
}

// revoltArrivalState: P2's army A2 holds BBB against a revolt of 3, and P2's
// army A5 (3 troops, on from) sends a group of one troop to dest by maneuver.
func revoltArrivalState(t *testing.T, from, dest models.TerritoryID) *models.GameState {
	t.Helper()
	state := revoltTestState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB", "FFF"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC", "EEE"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
			supplyTerritory("EEE", "EEE", models.TerrainPlain, "BBB"),
			supplyTerritory("FFF", "FFF", models.TerrainPlain, "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A5", OwnerID: "P2", TerritoryID: from, Size: 3},
		},
	)
	state.Regions[0].Territories = []models.TerritoryID{"AAA", "BBB", "CCC", "EEE", "FFF"}
	addNoble(state, "N5", "FIV", "P2", from)
	addChain(t, state, "A5", "N5", models.Order{Type: models.OrderTypeManeuver, PositionID: from, TargetIDs: []models.TerritoryID{dest}, Counts: []int{1}})
	validateTestState(t, state)
	return state
}

// TestManeuverGroupBoundForTheRebelTerritoryReturnsToItsOrigin checks the
// arrival rule: a group whose destination ends the turn held by the rebels
// goes back to its origin.
func TestManeuverGroupBoundForTheRebelTerritoryReturnsToItsOrigin(t *testing.T) {
	resolution := resolveRevoltBattle(t, revoltArrivalState(t, "EEE", "BBB"), true)
	if army, found := revoltArmy(resolution, "A5"); !found || army.TerritoryID != "EEE" || army.Size != 3 {
		t.Fatalf("A5 = %#v, found=%t, want its group back on EEE with 3 troops", army, found)
	}
	neutralArmyAt(t, resolution.State, "BBB")
}

// TestManeuverGroupJoinsTheArmyRetreatingToItsDestination checks the arrival
// rule against a revolt retreat: the retreats settle first, so the group
// merges into the dislodged holder that fell back on its destination.
func TestManeuverGroupJoinsTheArmyRetreatingToItsDestination(t *testing.T) {
	resolution := resolveRevoltBattle(t, revoltArrivalState(t, "FFF", "AAA"), true)
	if army, found := revoltArmy(resolution, "A2"); !found || army.TerritoryID != "AAA" || army.Size != 3 {
		t.Fatalf("A2 = %#v, found=%t, want the retreated holder (2) merged with the group (1) on AAA", army, found)
	}
	if army, found := revoltArmy(resolution, "A5"); !found || army.TerritoryID != "FFF" || army.Size != 2 {
		t.Fatalf("A5 = %#v, found=%t, want 2 troops left on FFF", army, found)
	}
}

// TestRevoltAndAnAttackOnTheSameTerritoryResolveTogether checks that the rebels
// are one attacker among the others: a stronger attack takes the territory, the
// holder is dislodged, and the beaten rebels retreat like it, each to its own
// fallback.
func TestRevoltAndAnAttackOnTheSameTerritoryResolveTogether(t *testing.T) {
	state := revoltArrivalState(t, "EEE", "BBB")
	state.Chains = nil
	for index := range state.Armies {
		state.Armies[index].ChainID = nil
		if state.Armies[index].ID == "A5" {
			state.Armies[index].OwnerID = "P3"
		}
	}
	state.Nobles = nil
	addNoble(state, "N5", "FIV", "P3", "EEE")
	addChain(t, state, "A5", "N5", models.Order{Type: models.OrderTypeAttack, PositionID: "EEE", TargetIDs: []models.TerritoryID{"BBB"}})
	validateTestState(t, state)
	resolution := resolveRevoltBattle(t, state, true)
	if army, found := revoltArmy(resolution, "A5"); !found || army.TerritoryID != "BBB" {
		t.Fatalf("A5 = %#v, found=%t, want the strongest attack to take BBB", army, found)
	}
	if army, found := revoltArmy(resolution, "A2"); !found || army.TerritoryID != "AAA" {
		t.Fatalf("A2 = %#v, found=%t, want the holder fallen back on AAA", army, found)
	}
	for _, army := range resolution.State.Armies {
		if army.OwnerID == models.NeutralPlayerID && army.TerritoryID == "BBB" {
			t.Fatalf("army %#v on BBB, want the beaten rebels gone from it", army)
		}
	}
}
