package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// TestFortificationBonusReplacesCastleWithCityBonus verifies that a fief
// capital's castle defends with the city bonus (2, replacing rather than
// stacking with the plain castle bonus of 1), reported as CastleBonus on the
// combat event exactly like an ordinary castle (titres.md).
func TestFortificationBonusReplacesCastleWithCityBonus(t *testing.T) {
	t.Run("plain castle defends with the castle bonus", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB"),
				territory("BBB", "BBB", "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		// AAA is P1's own capital: a permanent anchor outside any fief, the
		// only thing keeping this empty castle from going inert (#215).
		setCapital(state, "P1", "I1")
		keepTestArmiesSupplied(state)
		addNoble(state, "N1", "ONE", "P2", "BBB")
		addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event, found := combatAt(resolution.Events, "AAA")
		if !found || event.CastleBonus != 1 {
			t.Fatalf("combat at AAA = %#v, found=%t, want castleBonus 1", event, found)
		}
	})

	t.Run("fief capital defends with the city bonus", func(t *testing.T) {
		state := testState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB", "ZZZ"),
				territory("BBB", "BBB", "AAA", "CCC"),
				territory("CCC", "CCC", "BBB"),
				territory("ZZZ", "ZZZ", "AAA"),
			},
			[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "ZZZ", Size: 1}},
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA",
			Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}, OwnerID: "P1",
		}}
		keepTestArmiesSupplied(state)
		addNoble(state, "N1", "ONE", "P2", "ZZZ")
		addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "ZZZ", TargetIDs: []models.TerritoryID{"AAA"}})
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event, found := combatAt(resolution.Events, "AAA")
		if !found || event.CastleBonus != 2 {
			t.Fatalf("combat at AAA = %#v, found=%t, want castleBonus 2 (city)", event, found)
		}
		// The empty castle threshold rises with it: a lone attacker of force 1
		// cannot overcome the city's bonus of 2, so the attack fails outright.
		if outcome, found := outcomeForArmy(resolution.Events, "A1"); !found || outcome.Outcome != OutcomeFailure {
			t.Errorf("A1 outcome = %#v, found=%t, want failure against the city threshold", outcome, found)
		}
	})
}

// TestFortificationBonusFortifiedVillage verifies that a fortified village
// which is a fief's non-capital member (a fief anchors every member, not
// only its capital -- a fortified village can never itself be a fief's
// capital, which always requires an actual castle) defends with the plain
// castle bonus like an anchored castle would (#193), and that the
// auto-capture exception already carved out for castleOwnedByAllAttackers
// suppresses that bonus identically when every attacker already belongs to
// the village's own owner.
func TestFortificationBonusFortifiedVillage(t *testing.T) {
	newFortifiedVillageFiefState := func(t *testing.T, armies []models.Army) *models.GameState {
		t.Helper()
		state := testState(t,
			[]models.Territory{
				territory("AAA", "AAA", "BBB", "ZZZ"),
				territory("BBB", "BBB", "AAA", "CCC"),
				territory("CCC", "CCC", "BBB"),
				territory("ZZZ", "ZZZ", "AAA"),
			},
			armies,
		)
		addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
		addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA", Fortified: true})
		state.Fiefs = []models.Fief{{
			ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
			Territories: []models.TerritoryID{"CCC", "AAA", "BBB"}, OwnerID: "P1",
		}}
		return state
	}

	t.Run("fortified village member defends with the castle bonus", func(t *testing.T) {
		state := newFortifiedVillageFiefState(t, []models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "ZZZ", Size: 1}})
		keepTestArmiesSupplied(state)
		addNoble(state, "N1", "ONE", "P2", "ZZZ")
		addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "ZZZ", TargetIDs: []models.TerritoryID{"AAA"}})
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event, found := combatAt(resolution.Events, "AAA")
		if !found || event.CastleBonus != 1 {
			t.Fatalf("combat at AAA = %#v, found=%t, want castleBonus 1", event, found)
		}
	})

	t.Run("auto-capture exception suppresses the fortified village bonus", func(t *testing.T) {
		state := newFortifiedVillageFiefState(t, []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "ZZZ", Size: 1}})
		keepTestArmiesSupplied(state)
		addNoble(state, "N1", "ONE", "P1", "ZZZ")
		addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "ZZZ", TargetIDs: []models.TerritoryID{"AAA"}})
		validateTestState(t, state)

		resolution, err := Resolve(state, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		event, found := combatAt(resolution.Events, "AAA")
		if !found || event.CastleBonus != 0 {
			t.Fatalf("combat at AAA = %#v, found=%t, want castleBonus 0 (auto-capture exception)", event, found)
		}
	})
}

// TestFortificationBonusAutoCaptureException verifies that a fief owner
// recapturing (or garrisoning) its own empty city gets no defensive bonus at
// all: the exception already carved out for castleOwnedByAllAttackers
// applies identically to the city bonus.
func TestFortificationBonusAutoCaptureException(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB", "CCC"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "AAA", "BBB"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 1}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA",
		Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}, OwnerID: "P1",
	}}
	keepTestArmiesSupplied(state)
	addNoble(state, "N1", "ONE", "P1", "BBB")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	event, found := combatAt(resolution.Events, "AAA")
	if !found || event.CastleBonus != 0 {
		t.Fatalf("combat at AAA = %#v, found=%t, want castleBonus 0 (auto-capture exception)", event, found)
	}
}

// TestFortificationBonusUnanchoredEmptyCastleIsInert checks #215: a castle
// with no fief, no capital and no army standing on it gives no defensive
// bonus at all -- it is inert, like any other unanchored infrastructure --
// unlike the anchored cases covered by
// TestFortificationBonusReplacesCastleWithCityBonus.
func TestFortificationBonusUnanchoredEmptyCastleIsInert(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 1}},
	)
	// AAA is a never-claimed castle: no owner, no fief, no capital, no army.
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	keepTestArmiesSupplied(state)
	addNoble(state, "N1", "ONE", "P2", "BBB")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}})
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	event, found := combatAt(resolution.Events, "AAA")
	if !found || event.CastleBonus != 0 {
		t.Fatalf("combat at AAA = %#v, found=%t, want castleBonus 0 (unanchored castle is inert)", event, found)
	}
	if outcome, found := outcomeForArmy(resolution.Events, "A1"); !found || outcome.Outcome != OutcomeSuccess {
		t.Errorf("A1 outcome = %#v, found=%t, want success against the inert castle", outcome, found)
	}
}

// TestRevoltAgainstCityUsesCityBonus verifies that a revolt against the
// occupant of a fief capital defends with the city bonus.
func TestRevoltAgainstCityUsesCityBonus(t *testing.T) {
	state := effectTestState()
	state.Armies = []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}}
	armyID := models.ArmyID("A1")
	state.TerritoryStates["AAA"] = models.TerritoryState{Army: &armyID}
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA",
		Territories: []models.TerritoryID{"AAA", "BBB"}, OwnerID: "P1",
	}}
	state.NextArmyID = 2
	ctx := newResolutionContext(state, testBalance())
	ctx.pendingRevoltSizes["AAA"] = 2
	enumerateRevoltAttacks(ctx)
	if err := resolveContests(ctx); err != nil {
		t.Fatalf("resolveContests: %v", err)
	}

	event, found := combatAt(ctx.events, "AAA")
	if !found || event.CastleBonus != 2 {
		t.Fatalf("combat at AAA = %#v, found=%t, want castleBonus 2 (city)", event, found)
	}
	// Defense = occupant size (1) + city bonus (2) = 3, which beats a rebel
	// force of 2: the defense holds.
	if event.Defense != 3 || event.Reason != "defense_holds" {
		t.Errorf("event = %#v, want defense 3 holding", event)
	}
}
