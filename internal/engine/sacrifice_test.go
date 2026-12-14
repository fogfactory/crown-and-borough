package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// sacrificeLine builds TXX -> TYY: A1 (P1, noble N1) attacks TYY held by A2
// (P2, size defender, noble N2 when defenderNoble) with the given stake.
func sacrificeLine(t *testing.T, attacker, defender, stake int, defenderNoble bool) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("TXX", "TXX", "TYY"),
			territory("TYY", "TYY", "TXX", "TZZ"),
			territory("TZZ", "TZZ", "TYY"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "TXX", Size: attacker},
			{ID: "A2", OwnerID: "P2", TerritoryID: "TYY", Size: defender},
		},
	)
	keepTestArmiesSupplied(state)
	addNoble(state, "N1", "ONE", "P1", "TXX")
	if defenderNoble {
		addNoble(state, "N2", "TWO", "P2", "TYY")
	}
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "TXX", TargetIDs: []models.TerritoryID{"TYY"}, Stake: stake})
	validateTestState(t, state)
	return state
}

func resolveSacrifice(t *testing.T, state *models.GameState) *models.GameState {
	t.Helper()
	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	return resolution.State
}

func TestSacrificeFailureLosesTheWholeStake(t *testing.T) {
	// 3 + 1 + 1 = 5 against 6 troops: the attack fails and the stake is lost.
	after := resolveSacrifice(t, sacrificeLine(t, 3, 6, 1, false))
	army := armyByID(t, after, "A1")
	if army.TerritoryID != "TXX" || army.Size != 2 {
		t.Errorf("A1 = %+v, want 2 troops left on TXX", army)
	}
}

func TestSacrificeVictoryLosesOnlyWhatWasNeeded(t *testing.T) {
	// Base force 3+1 = 4 against 4: the stake of 3 is worth 1 troop to win (5 > 4).
	after := resolveSacrifice(t, sacrificeLine(t, 3, 4, 3, false))
	army := armyByID(t, after, "A1")
	if army.TerritoryID != "TYY" || army.Size != 2 {
		t.Errorf("A1 = %+v, want 2 troops on TYY", army)
	}
}

func TestSacrificeVictoryCappedByTheStake(t *testing.T) {
	// 3+1+2 = 6 beats 5, which needed 2.
	after := resolveSacrifice(t, sacrificeLine(t, 3, 5, 2, false))
	if army := armyByID(t, after, "A1"); army.TerritoryID != "TYY" || army.Size != 1 {
		t.Errorf("A1 = %+v, want 1 troop on TYY", army)
	}
	// Needing nothing costs nothing: 3+1+2 = 6 against 2.
	after = resolveSacrifice(t, sacrificeLine(t, 3, 2, 2, false))
	if army := armyByID(t, after, "A1"); army.TerritoryID != "TYY" || army.Size != 3 {
		t.Errorf("A1 = %+v, want 3 troops on TYY", army)
	}
}

func TestSacrificeStakeIsCappedToTheArmySize(t *testing.T) {
	// A stake of 9 on 2 troops is cut to 2: force 2+1+2 = 5 against 9 fails.
	state := sacrificeLine(t, 2, 9, 9, false)
	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	for _, army := range resolution.State.Armies {
		if army.ID == "A1" {
			t.Errorf("A1 survived: %+v, want it wiped out by its stake", army)
		}
	}
	capped := false
	for _, event := range resolution.Events {
		if event.Type == EventTypeSacrifice && event.Reason == "capped" && event.Troops == 2 {
			capped = true
		}
	}
	if !capped {
		t.Errorf("events = %+v, want a capped sacrifice of 2 troops", resolution.Events)
	}
}

func TestSacrificeWipeOutKillsTheNobleWhenNobodyCaptures(t *testing.T) {
	after := resolveSacrifice(t, sacrificeLine(t, 2, 9, 2, false))
	for _, noble := range after.Nobles {
		if noble.ID == "N1" {
			t.Errorf("N1 = %+v, want it dead", noble)
		}
	}
}

func TestSacrificeWipeOutCapturedByAHoldingArmyWithANoble(t *testing.T) {
	after := resolveSacrifice(t, sacrificeLine(t, 2, 9, 2, true))
	noble := nobleByID(t, after, "N1")
	if noble.Status != models.NobleStatusHostage || noble.LocationID != "TYY" {
		t.Fatalf("N1 = %+v, want a hostage on TYY", noble)
	}
}

func TestSacrificeNeedsAFreeNoble(t *testing.T) {
	state := sacrificeLine(t, 3, 2, 2, false)
	state.Nobles[0].Status = models.NobleStatusHostage
	after := resolveSacrifice(t, state)
	if army := armyByID(t, after, "A1"); army.Size != 3 {
		t.Errorf("A1 = %+v, want its 3 troops untouched: the stake needs a free noble", army)
	}
}

func TestSacrificeWipeOutIgnoresADefenderThatLeft(t *testing.T) {
	// A2 (with a noble) attacks away and wins, so it cannot capture the noble
	// of the army whose stake wipes it out on the cell it left.
	state := sacrificeLine(t, 2, 9, 2, true)
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "TYY", TargetIDs: []models.TerritoryID{"TZZ"}})
	validateTestState(t, state)
	after := resolveSacrifice(t, state)
	for _, noble := range after.Nobles {
		if noble.ID == "N1" && noble.Status == models.NobleStatusHostage {
			t.Errorf("N1 = %+v: a defender that left holds nobody", noble)
		}
	}
}
