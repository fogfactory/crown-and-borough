package engine

import (
	"errors"
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestFindSupplyLineUsesGridRangeAndReconstructsPath(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
			supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC", "EEE"),
			supplyTerritory("EEE", "EEE", models.TerrainMountain, "DDD"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "EEE", Size: 2}},
	)
	for _, territoryID := range []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"} {
		setTerritoryOwner(state, territoryID, "P1")
	}
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	// The depots join the castle into one grid: EEE is in range of CCC, and
	// draws on the stock of the castle.
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "BBB"})
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "CCC"})
	setTerritoryResources(state, "AAA", 5)
	validateTestState(t, state)
	before := cloneGameState(state)

	line, err := FindSupplyLine(state, testBalance(), "EEE")
	if err != nil {
		t.Fatalf("FindSupplyLine: %v", err)
	}
	if line.Source == nil || *line.Source != "AAA" {
		t.Fatalf("source = %v, want AAA", line.Source)
	}
	if line.Distance != 4 || line.TerrainProduction != 1 || line.LocalProduction != 1 || line.Rations != 1 || line.TotalDemand != 2 || line.Demand != 1 {
		t.Errorf("line details = %#v, want distance 4, mountain production 1, one ration, total demand 2, and demand 1", line)
	}
	if want := []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE"}; !reflect.DeepEqual(line.Path, want) {
		t.Errorf("path = %v, want %v", line.Path, want)
	}
	if want := []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE"}; !reflect.DeepEqual(line.Reachable, want) {
		t.Errorf("reachable = %v, want %v", line.Reachable, want)
	}
	if !reflect.DeepEqual(state, before) {
		t.Fatal("FindSupplyLine mutated its input")
	}
}

func TestFindSupplyTraversesEnemyTerritoryWithoutArmy(t *testing.T) {
	for _, test := range []struct {
		name string
		kind models.InfraType
	}{
		{name: "empty territory"},
		{name: "castle", kind: models.InfraTypeCastle},
		{name: "village", kind: models.InfraTypeVillage},
		{name: "supply depot", kind: models.InfraTypeSupplyDepot},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := testState(t,
				[]models.Territory{
					supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
					supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
					supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
					supplyTerritory("DDD", "DDD", models.TerrainMountain, "CCC"),
					// Two more members for P2's barony, off the supply path.
					supplyTerritory("XXA", "XXA", models.TerrainPlain),
					supplyTerritory("XXB", "XXB", models.TerrainPlain),
				},
				[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "DDD", Size: 2}},
			)
			addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
			setCapital(state, "P1", "I1")
			if test.kind != "" {
				addInfrastructure(state, models.Infrastructure{ID: "I2", Type: test.kind, Level: 1, TerritoryID: "BBB"})
			}
			// BBB is a member of P2's barony, with no army on it.
			state.Fiefs = []models.Fief{{
				ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "BBB",
				Territories: []models.TerritoryID{"BBB", "XXA", "XXB"}, OwnerID: "P2",
			}}
			validateTestState(t, state)

			line, err := FindSupplyLine(state, testBalance(), "DDD")
			if err != nil {
				t.Fatalf("FindSupplyLine: %v", err)
			}
			if line.Source == nil || *line.Source != "AAA" || line.Distance != 3 {
				t.Errorf("line = %#v, want source AAA at distance 3", line)
			}
			if want := []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"}; !reflect.DeepEqual(line.Path, want) {
				t.Errorf("path = %v, want %v", line.Path, want)
			}
			if want := []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"}; !reflect.DeepEqual(line.Reachable, want) {
				t.Errorf("line reachable = %v, want %v", line.Reachable, want)
			}

			zone, err := FindSupplyZone(state, testBalance(), "AAA")
			if err != nil {
				t.Fatalf("FindSupplyZone: %v", err)
			}
			if want := []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"}; !reflect.DeepEqual(zone.Reachable, want) {
				t.Errorf("zone reachable = %v, want %v", zone.Reachable, want)
			}
		})
	}
}

func TestFindSupplyStopsAtEnemyArmy(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainMountain, "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
		},
	)
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	validateTestState(t, state)

	line, err := FindSupplyLine(state, testBalance(), "CCC")
	if err != nil {
		t.Fatalf("FindSupplyLine: %v", err)
	}
	if line.Source != nil || len(line.Path) != 0 || len(line.Reachable) != 0 {
		t.Errorf("line = %#v, want enemy army to block the source", line)
	}

	zone, err := FindSupplyZone(state, testBalance(), "AAA")
	if err != nil {
		t.Fatalf("FindSupplyZone: %v", err)
	}
	if want := []models.TerritoryID{"AAA"}; !reflect.DeepEqual(zone.Reachable, want) {
		t.Errorf("zone reachable = %v, want %v", zone.Reachable, want)
	}
}

func TestFindSupplyLineHandlesLocalRationsAndMissingSources(t *testing.T) {
	t.Run("local rations", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainPlain)},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)

		line, err := FindSupplyLine(state, testBalance(), "AAA")
		if err != nil {
			t.Fatalf("FindSupplyLine: %v", err)
		}
		if !line.SelfSupplied || line.TerrainProduction != 3 || line.LocalProduction != 3 || line.Rations != 1 || line.TotalDemand != 1 || line.Demand != 0 {
			t.Errorf("line = %#v, want local self-supply", line)
		}
		if line.Source != nil || len(line.Path) != 0 || len(line.Reachable) != 0 {
			t.Errorf("local supply line = %#v, want no remote source or path", line)
		}
	})

	t.Run("source zone on a self-supplied army territory", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
				supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
		)
		setTerritoryOwner(state, "BBB", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		line, err := FindSupplyLine(state, testBalance(), "AAA")
		if err != nil {
			t.Fatalf("FindSupplyLine: %v", err)
		}
		if !line.SelfSupplied || line.TerrainProduction != 3 || line.LocalProduction != 3 || line.Rations != 1 || line.TotalDemand != 1 || line.Demand != 0 || !reflect.DeepEqual(line.Reachable, []models.TerritoryID{"AAA", "BBB"}) {
			t.Errorf("line = %#v, want self-supply and source zone", line)
		}
	})

	t.Run("no reachable source", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
		)

		line, err := FindSupplyLine(state, testBalance(), "AAA")
		if err != nil {
			t.Fatalf("FindSupplyLine: %v", err)
		}
		if line.SelfSupplied || line.TerrainProduction != 1 || line.LocalProduction != 1 || line.Rations != 1 || line.TotalDemand != 2 || line.Demand != 1 || line.Source != nil {
			t.Errorf("line = %#v, want uncovered demand", line)
		}
	})
}

func TestFindSupplyLineBreaksEqualDistanceByTerritoryID(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("ZZZ", "ZZZ", models.TerrainPlain, "MID"),
			supplyTerritory("MID", "MID", models.TerrainMountain, "ZZZ", "AAA"),
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "MID"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "MID", Size: 2}},
	)
	setTerritoryOwner(state, "ZZZ", "P1")
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "ZZZ"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	validateTestState(t, state)

	line, err := FindSupplyLine(state, testBalance(), "MID")
	if err != nil {
		t.Fatalf("FindSupplyLine: %v", err)
	}
	if line.Source == nil || *line.Source != "AAA" {
		t.Fatalf("source = %v, want AAA", line.Source)
	}
	if want := []models.TerritoryID{"AAA", "MID"}; !reflect.DeepEqual(line.Path, want) {
		t.Errorf("path = %v, want %v", line.Path, want)
	}
}

func TestFindSupplyZoneForControlledCastleAndVillage(t *testing.T) {
	for _, test := range []struct {
		name          string
		kind          models.InfraType
		wantReachable []models.TerritoryID
	}{
		{
			name:          "castle",
			kind:          models.InfraTypeCastle,
			wantReachable: []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"},
		},
		{
			name:          "village",
			kind:          models.InfraTypeVillage,
			wantReachable: []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			state := testState(t,
				[]models.Territory{
					supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
					supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
					supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
					supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC", "EEE"),
					supplyTerritory("EEE", "EEE", models.TerrainPlain, "DDD", "FFF"),
					supplyTerritory("FFF", "FFF", models.TerrainPlain, "EEE"),
				},
				nil,
			)
			setTerritoryOwner(state, "AAA", "P1")
			addInfrastructure(state, models.Infrastructure{ID: "I1", Type: test.kind, Level: 1, TerritoryID: "AAA"})
			validateTestState(t, state)

			zone, err := FindSupplyZone(state, testBalance(), "AAA")
			if err != nil {
				t.Fatalf("FindSupplyZone: %v", err)
			}
			if zone.Kind != SupplyLineKindSource || zone.ArmyOwner != "P1" || zone.Source == nil || *zone.Source != "AAA" {
				t.Errorf("zone = %#v, want source AAA owned by P1", zone)
			}
			if !reflect.DeepEqual(zone.Reachable, test.wantReachable) {
				t.Errorf("reachable = %v, want %v", zone.Reachable, test.wantReachable)
			}
			if len(zone.Path) != 0 {
				t.Errorf("source zone path = %v, want no army path", zone.Path)
			}
		})
	}

	t.Run("depot is a grid node", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainPlain)},
			nil,
		)
		setTerritoryOwner(state, "AAA", "P1")
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		zone, err := FindSupplyZone(state, testBalance(), "AAA")
		if err != nil {
			t.Fatalf("FindSupplyZone: %v", err)
		}
		if want := []models.TerritoryID{"AAA"}; !reflect.DeepEqual(zone.Reachable, want) {
			t.Errorf("depot zone = %v, want %v", zone.Reachable, want)
		}
	})

	t.Run("army on a depot is in range of its grid", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain)},
			[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeSupplyDepot, Level: 1, TerritoryID: "AAA"})
		validateTestState(t, state)

		line, err := FindSupplyLine(state, testBalance(), "AAA")
		if err != nil {
			t.Fatalf("FindSupplyLine: %v", err)
		}
		if line.Source == nil || *line.Source != "AAA" || line.Distance != 0 || !reflect.DeepEqual(line.Reachable, []models.TerritoryID{"AAA"}) {
			t.Errorf("line = %#v, want the depot as the army's source node and its zone", line)
		}
	})
}

func TestFindSupplyLineUsesOrdinaryTerritoryCacheAsSource(t *testing.T) {
	state := testState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"), supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA")},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	setTerritoryResources(state, "AAA", 2)
	validateTestState(t, state)

	line, err := FindSupplyLine(state, testBalance(), "AAA")
	if err != nil {
		t.Fatalf("FindSupplyLine: %v", err)
	}
	if line.Source == nil || *line.Source != "AAA" || line.Distance != 0 {
		t.Errorf("cache supply line = %#v, want local source at distance zero", line)
	}
}

func TestFindSupplyPrefersArmyOnAControlledSource(t *testing.T) {
	state := testState(t,
		[]models.Territory{supplyTerritory("AAA", "AAA", models.TerrainPlain)},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	validateTestState(t, state)

	selection, err := FindSupply(state, testBalance(), "AAA")
	if err != nil {
		t.Fatalf("FindSupply: %v", err)
	}
	if selection.Kind != SupplyLineKindArmy || selection.ArmySize != 2 {
		t.Errorf("selection = %#v, want army selection to take precedence", selection)
	}
}

func TestFindSupplyLineRejectsUnavailableTargets(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain),
			supplyTerritory("BBB", "BBB", models.TerrainPlain),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}},
	)

	if _, err := FindSupplyLine(state, testBalance(), "ZZZ"); !errors.Is(err, ErrSupplyLineUnknownTerritory) {
		t.Errorf("unknown territory error = %v, want ErrSupplyLineUnknownTerritory", err)
	}
	if _, err := FindSupplyLine(state, testBalance(), "BBB"); !errors.Is(err, ErrSupplyLineNoArmy) {
		t.Errorf("empty territory error = %v, want ErrSupplyLineNoArmy", err)
	}
	if _, err := FindSupplyZone(state, testBalance(), "BBB"); !errors.Is(err, ErrSupplyLineNoSource) {
		t.Errorf("empty source error = %v, want ErrSupplyLineNoSource", err)
	}
	state.Season = models.SeasonWinter
	if _, err := FindSupplyLine(state, testBalance(), "AAA"); !errors.Is(err, ErrSupplyLineWinter) {
		t.Errorf("winter error = %v, want ErrSupplyLineWinter", err)
	}
	if _, err := FindSupplyZone(state, testBalance(), "AAA"); !errors.Is(err, ErrSupplyLineWinter) {
		t.Errorf("winter source error = %v, want ErrSupplyLineWinter", err)
	}
	if _, err := FindSupply(state, testBalance(), "AAA"); !errors.Is(err, ErrSupplyLineWinter) {
		t.Errorf("winter selection error = %v, want ErrSupplyLineWinter", err)
	}
}

func TestFindTransferProjectsPathRangeAndInterceptions(t *testing.T) {
	state := testState(t, []models.Territory{
		supplyTerritory("AAA", "AAA", models.TerrainPlain, "MID"),
		supplyTerritory("MID", "MID", models.TerrainPlain, "AAA", "BBB"),
		supplyTerritory("BBB", "BBB", models.TerrainPlain, "MID"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	})
	addSenderGrid(state, "AAA")
	line, err := FindTransfer(state, testBalance(), "AAA", "BBB")
	if err != nil {
		t.Fatalf("FindTransfer: %v", err)
	}
	if !line.Reachable || line.RecipientArmy != "A2" || !reflect.DeepEqual(line.Path, []models.TerritoryID{"AAA", "MID", "BBB"}) || len(line.Interceptions) != 0 {
		t.Errorf("transfer line = %#v, want reachable path to recipient army without interception", line)
	}

	third := state.TerritoryStates["MID"]
	armyID := models.ArmyID("A3")
	state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P3", TerritoryID: "MID", Size: 1})
	third.Army = &armyID
	state.TerritoryStates["MID"] = third
	state.NextArmyID = 4
	line, err = FindTransfer(state, testBalance(), "AAA", "BBB")
	if err != nil {
		t.Fatalf("FindTransfer intercepted: %v", err)
	}
	if !line.Reachable || !reflect.DeepEqual(line.Path, []models.TerritoryID{"AAA", "MID", "BBB"}) || !reflect.DeepEqual(line.Interceptions, []models.TerritoryID{"MID"}) {
		t.Errorf("intercepted transfer line = %#v, want the path kept and MID listed", line)
	}

	line, err = FindTransfer(state, testBalance(), "AAA", "AAA")
	if err != nil {
		t.Fatalf("FindTransfer own cell: %v", err)
	}
	if line.Reachable || line.Reason != "invalid_transfer_destination" {
		t.Errorf("own cell transfer line = %#v, want invalid_transfer_destination", line)
	}
}

// TestFindSupplyZoneOccupiedSourceIsUnavailable verifies that a controlled
// castle occupied against its controller behaves as an absent source for
// FindSupplyZone, exactly like an uncontrolled or empty one (titres.md,
// #196).
func TestFindSupplyZoneOccupiedSourceIsUnavailable(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "AAA", Size: 2}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	// AAA is a non-capital member of P1's barony, occupied by P2's army.
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "BBB",
		Territories: []models.TerritoryID{"BBB", "AAA", "CCC"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	if _, err := FindSupplyZone(state, testBalance(), "AAA"); !errors.Is(err, ErrSupplyLineNoSource) {
		t.Errorf("occupied source error = %v, want ErrSupplyLineNoSource", err)
	}
}

func TestFindSupplyZonePotentialIgnoresEnemyArmies(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainPlain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainPlain, "AAA", "CCC"),
			supplyTerritory("CCC", "CCC", models.TerrainPlain, "BBB", "DDD"),
			supplyTerritory("DDD", "DDD", models.TerrainPlain, "CCC", "EEE"),
			supplyTerritory("EEE", "EEE", models.TerrainPlain, "DDD"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 2}},
	)
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	validateTestState(t, state)

	zone, err := FindSupplyZone(state, testBalance(), "AAA")
	if err != nil {
		t.Fatalf("FindSupplyZone: %v", err)
	}
	if want := []models.TerritoryID{"AAA"}; !reflect.DeepEqual(zone.Reachable, want) {
		t.Errorf("reachable = %v, want %v (the army on BBB stops the flux)", zone.Reachable, want)
	}
	if want := []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"}; !reflect.DeepEqual(zone.Potential, want) {
		t.Errorf("potential = %v, want %v", zone.Potential, want)
	}
}
