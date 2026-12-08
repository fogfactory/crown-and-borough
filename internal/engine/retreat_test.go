package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestResolveSelfAttackOnOwnCastle_Size1Succeeds(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	// BBB is P1's own castle: its capital, a permanent anchor with no army.
	setCapital(state, "P1", "I1")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	army := armyByID(t, resolution.State, "A1")
	if army.TerritoryID != "BBB" {
		t.Errorf("A1 territory = %q, want BBB (self-capture should succeed)", army.TerritoryID)
	}
	if bbbOwner := controllerOf(resolution.State, "BBB"); bbbOwner == nil || *bbbOwner != "P1" {
		t.Errorf("BBB owner = %v, want P1", bbbOwner)
	}
}

func TestResolveSelfAttackOnOwnCastle_ContestedByOutsider(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "CCC", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "CCC")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	// BBB is P1's own castle: its capital, a permanent anchor with no army.
	setCapital(state, "P1", "I1")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "AAA", TargetIDs: []models.TerritoryID{"BBB"}})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "CCC", TargetIDs: []models.TerritoryID{"BBB"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// Castle defends with +1 against outsider, causing standoff -> both bounce
	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "AAA" {
		t.Errorf("A1 territory = %q, want AAA after standoff", a1.TerritoryID)
	}
	a2 := armyByID(t, resolution.State, "A2")
	if a2.TerritoryID != "CCC" {
		t.Errorf("A2 territory = %q, want CCC after standoff", a2.TerritoryID)
	}
}

func TestResolveRetreatToControlledEmptyCastle_Bucket1(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
	// CCC is P1's own castle: its capital, a permanent anchor with no army.
	setCapital(state, "P1", "I1")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "CCC" {
		t.Errorf("A1 territory = %q, want CCC after retreat to controlled castle", a1.TerritoryID)
	}
}

func TestResolveRetreatToControlledEmptyCastle_OverridesAttackedTerritory(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA", "DDD"),
			territory("DDD", "DDD", "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P3", TerritoryID: "DDD", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P3", "DDD")
	setNobleStatus(state, "N3", models.NobleStatusHostage)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
	// CCC is P1's own capital: a permanent anchor outside any fief, the only
	// thing keeping this empty, retreating-army-owned castle in bucket 1
	// instead of falling through with every other empty cell (#215).
	setCapital(state, "P1", "I1")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	// A3 attacks CCC (force 1 vs castle bonus 1 -> standoff, bounces back to DDD)
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// Even though CCC was attacked this turn, A1 can retreat there because it is P1's own capital!
	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "CCC" {
		t.Errorf("A1 territory = %q, want CCC (bucket 1 overrides attackedTerritories)", a1.TerritoryID)
	}
}

// TestResolveRetreatNeutralEmptyCastleNowAvailable checks #215: a castle with
// no fief, no capital and no army standing on it is inert, so it no longer
// blocks a retreat into it like a live fortress would.
func TestResolveRetreatNeutralEmptyCastleNowAvailable(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	// CCC is a neutral castle: never owned, no fief, no capital.
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// The inert neutral castle now receives the retreat instead of destroying A1.
	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "CCC" {
		t.Errorf("A1 territory = %q, want CCC (inert neutral castle accepts the retreat)", a1.TerritoryID)
	}
}

// TestResolveRetreatEnemyCapitalCastleExcluded checks that an anchored castle
// -- here an enemy's own capital, still standing without an army on it --
// keeps blocking a retreat, unlike the unanchored case above (#215).
func TestResolveRetreatEnemyCapitalCastleExcluded(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	// CCC is P3's own capital: a permanent anchor that keeps this empty castle
	// standing against a retreat, even without an army of P3's on it.
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
	setCapital(state, "P3", "I1")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// Enemy capital castle cannot be retreated into -> A1 destroyed
	if hasArmy(resolution.State, "A1") {
		t.Error("A1 should be destroyed, an anchored enemy castle cannot receive retreat")
	}
}

func TestResolveRetreatEmptyOtherBeatsFriendlyArmy(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC", "DDD"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA"),
			territory("DDD", "DDD", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P1", TerritoryID: "DDD", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P1", "DDD")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"DDD"}, Counts: []int{models.ManeuverRest}, PositionID: "DDD"})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// CCC is neutral empty without castle (bucket 2). DDD is friendly army (bucket 3).
	// Bucket 2 beats bucket 3!
	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "CCC" {
		t.Errorf("A1 territory = %q, want CCC (bucket 2 preferred over friendly army)", a1.TerritoryID)
	}
	a3 := armyByID(t, resolution.State, "A3")
	if a3.Size != 1 {
		t.Errorf("A3 size = %d, want 1 (should not have been merged into)", a3.Size)
	}
}

func TestResolveRetreatFriendlyArmySequentialMerge(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "EEE"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "DDD", "EEE"),
			territory("DDD", "DDD", "CCC"),
			territory("EEE", "EEE", "AAA", "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P1", TerritoryID: "CCC", Size: 2},
			{ID: "A4", OwnerID: "P2", TerritoryID: "DDD", Size: 3},
			{ID: "A5", OwnerID: "P1", TerritoryID: "EEE", Size: 2},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P1", "CCC")
	addNoble(state, "N4", "FOU", "P2", "DDD")
	addNoble(state, "N5", "FIV", "P1", "EEE")

	// Supply A4 at DDD with a controlled castle and stock
	addInfrastructure(state, models.Infrastructure{ID: "I4", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "DDD"})
	dddState := state.TerritoryStates["DDD"]
	dddState.Resources = 10
	state.TerritoryStates["DDD"] = dddState
	// A1 and A3 both retreat into and fuse with A5 at EEE this same turn,
	// growing it to size 4: ravitaillement now resolves after that fusion,
	// on its exponential cost (#208), which EEE has no other stock to cover.
	setTerritoryResources(state, "EEE", 10)

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"CCC"}, Counts: []int{models.ManeuverRest}, PositionID: "CCC"})
	addChain(t, state, "A4", "N4", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	addChain(t, state, "A5", "N5", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"EEE"}, Counts: []int{models.ManeuverRest}, PositionID: "EEE"})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// A1 (size 1) dislodged from AAA, retreats to EEE -> +1 troop (no loss)
	// A3 (size 2) dislodged from CCC, retreats to EEE -> +(2-1) = +1 troop (1 troop lost)
	// Initial A5: 2 troops. After sequential merge: 2 + 1 + 1 = 4 troops!
	a5 := armyByID(t, resolution.State, "A5")
	if a5.Size != 4 {
		t.Errorf("A5 size = %d, want 4 after sequential merges (2 + 1 + 1)", a5.Size)
	}
	if hasArmy(resolution.State, "A1") {
		t.Error("A1 should be absorbed and not in state.Armies")
	}
	if hasArmy(resolution.State, "A3") {
		t.Error("A3 should be absorbed and not in state.Armies")
	}
	// Nobles N1 and N3 should now be at EEE
	n1 := nobleByID(t, resolution.State, "N1")
	if n1.LocationID != "EEE" {
		t.Errorf("N1 location = %q, want EEE", n1.LocationID)
	}
	n3 := nobleByID(t, resolution.State, "N3")
	if n3.LocationID != "EEE" {
		t.Errorf("N3 location = %q, want EEE", n3.LocationID)
	}

	// Check retreat event fields
	var a1Retreat, a3Retreat *Event
	for i := range resolution.Events {
		e := &resolution.Events[i]
		if e.Type == EventTypeRetreat && e.ArmyID == "A1" {
			a1Retreat = e
		}
		if e.Type == EventTypeRetreat && e.ArmyID == "A3" {
			a3Retreat = e
		}
	}
	if a1Retreat == nil || a1Retreat.DestinationKind != RetreatDestinationFriendlyArmy || a1Retreat.TroopsMerged != 1 || a1Retreat.TroopsLost != 0 {
		t.Errorf("A1 retreat event = %#v, want kind friendly_army, merged 1, lost 0", a1Retreat)
	}
	if a3Retreat == nil || a3Retreat.DestinationKind != RetreatDestinationFriendlyArmy || a3Retreat.TroopsMerged != 1 || a3Retreat.TroopsLost != 1 {
		t.Errorf("A3 retreat event = %#v, want kind friendly_army, merged 1, lost 1", a3Retreat)
	}
}

func TestResolveRetreatFriendlyArmyMultipleSize1(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "EEE"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "DDD", "EEE"),
			territory("DDD", "DDD", "CCC"),
			territory("EEE", "EEE", "AAA", "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			{ID: "A4", OwnerID: "P2", TerritoryID: "DDD", Size: 2},
			{ID: "A5", OwnerID: "P1", TerritoryID: "EEE", Size: 1},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P1", "CCC")
	addNoble(state, "N4", "FOU", "P2", "DDD")
	addNoble(state, "N5", "FIV", "P1", "EEE")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"CCC"}, Counts: []int{models.ManeuverRest}, PositionID: "CCC"})
	addChain(t, state, "A4", "N4", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	addChain(t, state, "A5", "N5", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"EEE"}, Counts: []int{models.ManeuverRest}, PositionID: "EEE"})
	// A1 and A3 both retreat into and fuse with A5 at EEE this same turn,
	// growing it to size 3: ravitaillement now resolves after that fusion,
	// on its exponential cost (#208), which EEE has no other stock to cover.
	setTerritoryResources(state, "EEE", 10)
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// Both size 1 merge: 1 + 1 + 1 = 3
	a5 := armyByID(t, resolution.State, "A5")
	if a5.Size != 3 {
		t.Errorf("A5 size = %d, want 3 (1 + 1 + 1)", a5.Size)
	}
}

func TestResolveRetreatFriendlyArmyDislodgedHostExcluded(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "AAA", "DDD"),
			territory("DDD", "DDD", "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P1", TerritoryID: "CCC", Size: 1},
			{ID: "A4", OwnerID: "P2", TerritoryID: "DDD", Size: 2},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P1", "CCC")
	addNoble(state, "N4", "FOU", "P2", "DDD")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"CCC"}, Counts: []int{models.ManeuverRest}, PositionID: "CCC"})
	addChain(t, state, "A4", "N4", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// Both A1 and A3 are dislodged. A3 cannot be a retreat destination for A1 (host is dislodged),
	// and A1 cannot be for A3. Both destroyed!
	if hasArmy(resolution.State, "A1") {
		t.Error("A1 should be destroyed")
	}
	if hasArmy(resolution.State, "A3") {
		t.Error("A3 should be destroyed")
	}
}

func TestResolveRetreatSupplyLineTieBreakWithinBucket(t *testing.T) {
	// P1 has a castle at SRC.
	// AAA is under attack from BBB.
	// Adjacent empty controlled territories are C1 and C2.
	// C1 is distance 1 from SRC (adjacent to SRC).
	// C2 is distance 2 from SRC (SRC -> INT -> C2).
	// C2 is lexicographically smaller than C1 ("C1" vs "C2"), wait:
	// Let's name them "ZZZ" (adjacent to SRC, distance 1) and "AAA_CLOSE" etc.
	// If territory "ZZZ" is distance 1 to SRC, and territory "DDD" is distance 2 to SRC:
	// "DDD" < "ZZZ" alphabetically.
	// But "ZZZ" is closer to supply source!
	// So "ZZZ" must be chosen over "DDD"!
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "DDD", "ZZZ"),
			territory("BBB", "BBB", "AAA"),
			territory("DDD", "DDD", "AAA", "INT"),
			territory("INT", "INT", "DDD", "SRC"),
			territory("ZZZ", "ZZZ", "AAA", "SRC"),
			territory("SRC", "SRC", "ZZZ", "INT"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	// SRC is P1's own castle: its capital, the supply anchor DDD and ZZZ are
	// ranked against.
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "SRC"})
	setCapital(state, "P1", "I1")

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	a1 := armyByID(t, resolution.State, "A1")
	// ZZZ is distance 1 from SRC; DDD is distance 2 from SRC.
	// Although DDD is alphabetically before ZZZ, ZZZ wins on supply distance!
	if a1.TerritoryID != "ZZZ" {
		t.Errorf("A1 territory = %q, want ZZZ (closer to supply source than DDD)", a1.TerritoryID)
	}
}

func TestResolveRetreatProcessingOrderByOriginTerritory(t *testing.T) {
	// Two armies dislodged at the same time:
	// A10 at AAA (dislodged by A2 from BBB)
	// A1 at ZZZ (dislodged by A3 from YYY)
	// Both have ONLY territory MID as a valid empty retreat destination.
	// Origin territories: AAA vs ZZZ.
	// "AAA" < "ZZZ", so A10 gets processed first and claims MID!
	// A1 has no other choice, collides on MID, so BOTH are destroyed.
	// But what if MID was the only option and A10 claimed it, while ZZZ also tried?
	// Let's test where MID is contested, but AAA army has an alternative ALT!
	// AAA has candidates: MID, ALT.
	// ZZZ has candidate: MID only.
	// If AAA is processed first:
	// AAA claims MID (its first candidate).
	// Then ZZZ is processed: ZZZ has only MID. MID is claimed.
	// Since ZZZ has no alternative, ZZZ collides on MID -> both destroyed.
	// Now what if AAA was at "ZZZ" and ZZZ was at "AAA"?
	// Let's test the claim:
	// Army A (at "AAA") has options [MID].
	// Army B (at "ZZZ") has options [MID, ALT].
	// Because "AAA" is processed first:
	// Army A claims MID.
	// Then Army B (at "ZZZ") is processed: MID is claimed, but Army B has ALT!
	// So Army B takes ALT!
	// Both survive: Army A on MID, Army B on ALT!
	// If armyID ordering was used (A10 vs A1), A1 would have taken MID, and A10 (having no ALT) would collide and both would die!
	// With territory ordering ("AAA" < "ZZZ"): Army at AAA claims MID, army at ZZZ takes ALT!
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "MID"),
			territory("BBB", "BBB", "AAA"),
			territory("MID", "MID", "AAA", "ZZZ"),
			territory("ZZZ", "ZZZ", "YYY", "MID", "ALT"),
			territory("YYY", "YYY", "ZZZ"),
			territory("ALT", "ALT", "ZZZ"),
		},
		[]models.Army{
			{ID: "A10", OwnerID: "P1", TerritoryID: "AAA", Size: 1}, // at AAA
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A1", OwnerID: "P1", TerritoryID: "ZZZ", Size: 1}, // at ZZZ, but armyID "A1" < "A10"!
			{ID: "A3", OwnerID: "P2", TerritoryID: "YYY", Size: 2},
		},
	)
	addNoble(state, "N10", "TEN", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N1", "ONE", "P1", "ZZZ")
	addNoble(state, "N3", "THR", "P2", "YYY")

	addChain(t, state, "A10", "N10", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"ZZZ"}, Counts: []int{models.ManeuverRest}, PositionID: "ZZZ"})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeAttack, PositionID: "YYY", TargetIDs: []models.TerritoryID{"ZZZ"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	// AAA (A10) was processed first by origin territory lex order ("AAA" < "ZZZ"):
	// A10 took MID.
	// ZZZ (A1) was processed second: MID was taken, so A1 took ALT!
	a10 := armyByID(t, resolution.State, "A10")
	if a10.TerritoryID != "MID" {
		t.Errorf("A10 territory = %q, want MID", a10.TerritoryID)
	}
	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "ALT" {
		t.Errorf("A1 territory = %q, want ALT", a1.TerritoryID)
	}
}

func TestResolveRetreatFriendlyHostStarvingRankedLast(t *testing.T) {
	tests := []struct {
		name         string
		suppliedHost bool
		wantHost     models.ArmyID
	}{
		{name: "supplied host beats smaller starving one", suppliedHost: true, wantHost: "A6"},
		{name: "starving host as last resort", suppliedHost: false, wantHost: "A5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			territories := []models.Territory{
				territory("AAA", "AAA", "BBB", "EEE"),
				territory("BBB", "BBB", "AAA"),
				territory("EEE", "EEE", "AAA"),
			}
			armies := []models.Army{
				{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
				{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 3},
				{ID: "A5", OwnerID: "P1", TerritoryID: "EEE", Size: 1, Starving: true},
			}
			if tt.suppliedHost {
				territories[0] = territory("AAA", "AAA", "BBB", "EEE", "FFF")
				territories = append(territories, territory("FFF", "FFF", "AAA"))
				armies = append(armies, models.Army{ID: "A6", OwnerID: "P1", TerritoryID: "FFF", Size: 2})
			}
			state := testState(t, territories, armies)
			addNoble(state, "N1", "ONE", "P1", "AAA")
			addNoble(state, "N2", "TWO", "P2", "BBB")
			addNoble(state, "N5", "FIV", "P1", "EEE")
			addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
			addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
			addChain(t, state, "A5", "N5", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"EEE"}, Counts: []int{models.ManeuverRest}, PositionID: "EEE"})
			if tt.suppliedHost {
				addNoble(state, "N6", "SIX", "P1", "FFF")
				addChain(t, state, "A6", "N6", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"FFF"}, Counts: []int{models.ManeuverRest}, PositionID: "FFF"})
			}
			validateTestState(t, state)

			resolution, err := Resolve(state, testBalance())
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			retreat, ok := retreatForArmy(resolution.Events, "A1")
			if !ok || retreat.HostArmyID != tt.wantHost {
				t.Fatalf("A1 retreat = %+v (found %v), want a merge into %s", retreat, ok, tt.wantHost)
			}
		})
	}
}

func retreatForArmy(events []Event, armyID models.ArmyID) (Event, bool) {
	for _, event := range events {
		if event.Type == EventTypeRetreat && event.ArmyID == armyID {
			return event, true
		}
	}
	return Event{}, false
}

// A retreat onto an empty territory appends to state.Armies; a later retreat
// onto a friendly host in the same turn must still merge into the host that
// ends up in the resolved state (#708). The armies slice is exactly full, so
// the first append reallocates it.
func TestResolveRetreatFriendlyArmyMergeAfterEmptyRetreatAppend(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "FFF"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "DDD", "EEE"),
			territory("DDD", "DDD", "CCC"),
			territory("EEE", "EEE", "CCC"),
			territory("FFF", "FFF", "AAA"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
			{ID: "A3", OwnerID: "P1", TerritoryID: "CCC", Size: 2},
			{ID: "A4", OwnerID: "P2", TerritoryID: "DDD", Size: 3},
			{ID: "A5", OwnerID: "P1", TerritoryID: "EEE", Size: 2},
		},
	)
	state.Armies = state.Armies[:len(state.Armies):len(state.Armies)]
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P1", "CCC")
	addNoble(state, "N4", "FOU", "P2", "DDD")
	addNoble(state, "N5", "FIV", "P1", "EEE")
	setTerritoryResources(state, "EEE", 10)
	setTerritoryResources(state, "FFF", 10)

	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"CCC"}, Counts: []int{models.ManeuverRest}, PositionID: "CCC"})
	addChain(t, state, "A4", "N4", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	addChain(t, state, "A5", "N5", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"EEE"}, Counts: []int{models.ManeuverRest}, PositionID: "EEE"})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if a1 := armyByID(t, resolution.State, "A1"); a1.TerritoryID != "FFF" {
		t.Errorf("A1 territory = %q, want FFF", a1.TerritoryID)
	}
	// A3 (size 2) merges 1 troop into A5 (size 2).
	if a5 := armyByID(t, resolution.State, "A5"); a5.Size != 3 {
		t.Errorf("A5 size = %d, want 3 (2 + 1 merged)", a5.Size)
	}
}

// retreatCollisionState dislodges A1 (AAA) and A3 (CCC), whose only way out is
// the empty territory EEE.
func retreatCollisionState(t *testing.T, a3Owner models.PlayerID) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "EEE"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "DDD", "EEE"),
			territory("DDD", "DDD", "CCC"),
			territory("EEE", "EEE", "AAA", "CCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 3},
			{ID: "A3", OwnerID: a3Owner, TerritoryID: "CCC", Size: 3},
			{ID: "A4", OwnerID: "P2", TerritoryID: "DDD", Size: 4},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", a3Owner, "CCC")
	addNoble(state, "N4", "FOU", "P2", "DDD")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"CCC"}, Counts: []int{models.ManeuverRest}, PositionID: "CCC"})
	addChain(t, state, "A4", "N4", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	validateTestState(t, state)
	return state
}

func TestResolveRetreatSameOwnerSharedEmptyTerritoryMerges(t *testing.T) {
	resolution, err := Resolve(retreatCollisionState(t, "P1"), testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// A1 (AAA, first trigram) takes EEE; A3 (size 3) merges with N-1 = 2 troops.
	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "EEE" || a1.Size != 4 {
		t.Errorf("A1 = %s size %d, want EEE size 4", a1.TerritoryID, a1.Size)
	}
	if hasArmy(resolution.State, "A3") {
		t.Error("A3 should be merged into A1")
	}
	if got := nobleByID(t, resolution.State, "N3").LocationID; got != "EEE" {
		t.Errorf("N3 location = %q, want EEE", got)
	}
	for _, e := range resolution.Events {
		if e.Type == EventTypeArmyDestroyed && (e.ArmyID == "A1" || e.ArmyID == "A3") {
			t.Errorf("unexpected destruction: %#v", e)
		}
		if e.Type == EventTypeRetreat && e.ArmyID == "A3" &&
			(e.DestinationKind != RetreatDestinationFriendlyArmy || e.HostArmyID != "A1" || e.TroopsMerged != 2 || e.TroopsLost != 1) {
			t.Errorf("A3 retreat event = %#v", e)
		}
	}
}

func TestResolveRetreatDifferentOwnersSharedEmptyTerritoryDestroyed(t *testing.T) {
	resolution, err := Resolve(retreatCollisionState(t, "P3"), testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if hasArmy(resolution.State, "A1") || hasArmy(resolution.State, "A3") {
		t.Error("A1 and A3 should both be destroyed")
	}
	destroyed := 0
	for _, e := range resolution.Events {
		if e.Type == EventTypeArmyDestroyed && e.Reason == "retreat_collision" {
			destroyed++
		}
	}
	if destroyed != 2 {
		t.Errorf("retreat_collision destructions = %d, want 2", destroyed)
	}
}

// retreatTripleCollisionState dislodges A1 (AAA, size 2), A3 (CCC, size 3) and
// A5 (FFF, size 2), whose only way out is the empty territory EEE.
func retreatTripleCollisionState(t *testing.T, a5Owner models.PlayerID) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "EEE"),
			territory("BBB", "BBB", "AAA"),
			territory("CCC", "CCC", "DDD", "EEE"),
			territory("DDD", "DDD", "CCC"),
			territory("FFF", "FFF", "GGG", "EEE"),
			territory("GGG", "GGG", "FFF"),
			territory("EEE", "EEE", "AAA", "CCC", "FFF"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 4},
			{ID: "A3", OwnerID: "P1", TerritoryID: "CCC", Size: 3},
			{ID: "A4", OwnerID: "P2", TerritoryID: "DDD", Size: 4},
			{ID: "A5", OwnerID: a5Owner, TerritoryID: "FFF", Size: 2},
			{ID: "A6", OwnerID: "P2", TerritoryID: "GGG", Size: 4},
		},
	)
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "BBB")
	addNoble(state, "N3", "THR", "P1", "CCC")
	addNoble(state, "N4", "FOU", "P2", "DDD")
	addNoble(state, "N5", "FIV", a5Owner, "FFF")
	addNoble(state, "N6", "SIX", "P2", "GGG")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"AAA"}, Counts: []int{models.ManeuverRest}, PositionID: "AAA"})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"CCC"}, Counts: []int{models.ManeuverRest}, PositionID: "CCC"})
	addChain(t, state, "A4", "N4", models.Order{Type: models.OrderTypeAttack, PositionID: "DDD", TargetIDs: []models.TerritoryID{"CCC"}})
	addChain(t, state, "A5", "N5", models.Order{Type: models.OrderTypeManeuver, TargetIDs: []models.TerritoryID{"FFF"}, Counts: []int{models.ManeuverRest}, PositionID: "FFF"})
	addChain(t, state, "A6", "N6", models.Order{Type: models.OrderTypeAttack, PositionID: "GGG", TargetIDs: []models.TerritoryID{"FFF"}})
	validateTestState(t, state)
	return state
}

func TestResolveRetreatThreeSameOwnerArmiesStackOnSharedTerritory(t *testing.T) {
	resolution, err := Resolve(retreatTripleCollisionState(t, "P1"), testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// A1 (AAA) takes EEE: 2 + (3-1) from A3 + (2-1) from A5 = 5.
	a1 := armyByID(t, resolution.State, "A1")
	if a1.TerritoryID != "EEE" || a1.Size != 5 {
		t.Errorf("A1 = %s size %d, want EEE size 5", a1.TerritoryID, a1.Size)
	}
	for _, id := range []models.ArmyID{"A3", "A5"} {
		if hasArmy(resolution.State, id) {
			t.Errorf("%s should be merged into A1", id)
		}
	}
	for _, id := range []models.NobleID{"N1", "N3", "N5"} {
		if got := nobleByID(t, resolution.State, id).LocationID; got != "EEE" {
			t.Errorf("%s location = %q, want EEE", id, got)
		}
	}
}

func TestResolveRetreatMixedOwnersSharedTerritoryDestroysEveryone(t *testing.T) {
	resolution, err := Resolve(retreatTripleCollisionState(t, "P3"), testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	for _, id := range []models.ArmyID{"A1", "A3", "A5"} {
		if hasArmy(resolution.State, id) {
			t.Errorf("%s should be destroyed", id)
		}
	}
	destroyed := 0
	for _, e := range resolution.Events {
		if e.Type == EventTypeArmyDestroyed && e.Reason == "retreat_collision" {
			destroyed++
		}
	}
	if destroyed != 3 {
		t.Errorf("retreat_collision destructions = %d, want 3", destroyed)
	}
}
