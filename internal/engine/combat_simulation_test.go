package engine

import (
	"errors"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// modifierLine is a three-cell board: A2 (P1) attacks TGG, which A3 (P2) holds
// with five troops, supported by A1 (P3). Without modifier the attack fails.
func modifierLine(t *testing.T) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("TAA", "TAA", "TFF", "TGG", "TBB"),
			territory("TFF", "TFF", "TAA", "TGG", "TBB"),
			territory("TGG", "TGG", "TAA", "TFF", "TBB"),
			territory("TBB", "TBB", "TAA", "TFF", "TGG"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P3", TerritoryID: "TAA", Size: 1},
			{ID: "A2", OwnerID: "P1", TerritoryID: "TFF", Size: 1},
			{ID: "A3", OwnerID: "P2", TerritoryID: "TGG", Size: 5},
		},
	)
	keepTestArmiesSupplied(state)
	addNoble(state, "N1", "ONE", "P3", "TAA")
	addNoble(state, "N2", "TWO", "P1", "TFF")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeSupport, PositionID: "TAA", TargetIDs: []models.TerritoryID{"TFF", "TGG"}})
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "TFF", TargetIDs: []models.TerritoryID{"TGG"}})
	validateTestState(t, state)
	return state
}

func TestResolveTurnWithModifiers(t *testing.T) {
	balance := testBalance()
	tests := []struct {
		name      string
		modifiers map[models.ArmyID]ArmyModifier
		want      models.TerritoryID
	}{
		{"none", nil, "TFF"},
		{"attack bonus", map[models.ArmyID]ArmyModifier{"A2": {Attack: 5}}, "TGG"},
		{"support bonus", map[models.ArmyID]ArmyModifier{"A1": {Support: 5}}, "TGG"},
		{"attack malus of the supported army only", map[models.ArmyID]ArmyModifier{"A1": {Attack: 5}}, "TFF"},
		{"support bonus on an army that does not support", map[models.ArmyID]ArmyModifier{"A2": {Support: 5}}, "TFF"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := modifierLine(t)
			report, err := ResolveTurnWith(state, balance, OrdersInput{}, test.modifiers)
			if err != nil {
				t.Fatalf("ResolveTurnWith: %v", err)
			}
			if got := armyByID(t, report.State, "A2").TerritoryID; got != test.want {
				t.Errorf("A2 stands on %s, want %s", got, test.want)
			}
			if len(test.modifiers) != 0 && len(report.Combats) != 1 {
				t.Fatalf("combats = %d, want 1", len(report.Combats))
			}
		})
	}
}

func TestResolveTurnWithoutModifiersIsResolveTurn(t *testing.T) {
	state := modifierLine(t)
	plain, err := ResolveTurn(state, testBalance(), OrdersInput{})
	if err != nil {
		t.Fatalf("ResolveTurn: %v", err)
	}
	with, err := ResolveTurnWith(state, testBalance(), OrdersInput{}, map[models.ArmyID]ArmyModifier{})
	if err != nil {
		t.Fatalf("ResolveTurnWith: %v", err)
	}
	if len(plain.Combats) != len(with.Combats) || plain.Combats[0].Contenders[1].Force != with.Combats[0].Contenders[1].Force {
		t.Errorf("an empty modifier set changed the combat: %+v vs %+v", plain.Combats, with.Combats)
	}
}

func TestSimulateCombatAppliesHypothesesWithoutTouchingTheGame(t *testing.T) {
	state := modifierLine(t)
	before := cloneGameState(state)
	simulation, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{
		Hypotheses: []ArmyHypothesis{{Territory: "TFF", Troops: 4}},
	})
	if err != nil {
		t.Fatalf("SimulateCombat: %v", err)
	}
	if !simulation.Resolved {
		t.Fatalf("not resolved: %+v", simulation.Errors)
	}
	if got := armyByID(t, simulation.Report.State, "A2").TerritoryID; got != "TGG" {
		t.Errorf("A2 stands on %s, want TGG with four more troops", got)
	}
	if armyByID(t, state, "A2").Size != 1 || len(state.Armies) != len(before.Armies) {
		t.Error("the hypothesis changed the game state")
	}
	last := simulation.Warnings[len(simulation.Warnings)-1]
	if last.Code != SimulationApproximateCode || last.Level != WarningLevelNote {
		t.Errorf("last warning = %+v, want the approximation note", last)
	}
}

func TestSimulateCombatHypotheses(t *testing.T) {
	balance := testBalance()
	t.Run("a new army on an empty cell needs an owner", func(t *testing.T) {
		_, err := SimulateCombat(modifierLine(t), balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TBB", Troops: 3}}})
		var hypothesisError *HypothesisError
		if !errors.As(err, &hypothesisError) || hypothesisError.Index != 1 {
			t.Fatalf("error = %v, want a hypothesis error", err)
		}
		simulation, err := SimulateCombat(modifierLine(t), balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TBB", Owner: "P2", Troops: 3}}})
		if err != nil || !simulation.Resolved {
			t.Fatalf("SimulateCombat = %v, %+v", err, simulation.Errors)
		}
		if army := armyOn(simulation.Before, "TBB"); army == nil || army.Size != 3 || army.OwnerID != "P2" {
			t.Errorf("army on TBB = %+v, want three P2 troops", army)
		}
	})
	t.Run("troops cannot go below zero", func(t *testing.T) {
		_, err := SimulateCombat(modifierLine(t), balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TGG", Troops: -6}}})
		var hypothesisError *HypothesisError
		if !errors.As(err, &hypothesisError) || hypothesisError.Index != 1 {
			t.Fatalf("error = %v, want a hypothesis error", err)
		}
	})
	t.Run("an army without troops is dissolved", func(t *testing.T) {
		simulation, err := SimulateCombat(modifierLine(t), balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TGG", Troops: -5}}})
		if err != nil || !simulation.Resolved {
			t.Fatalf("SimulateCombat = %v, %+v", err, simulation.Errors)
		}
		if hasArmy(simulation.Before, "A3") {
			t.Error("A3 survived its dissolution")
		}
	})
	t.Run("modifier needs an army", func(t *testing.T) {
		state := modifierLine(t)
		_, err := SimulateCombat(state, balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TGG", Troops: -5}, {Territory: "TGG", Attack: 1}}})
		var hypothesisError *HypothesisError
		if !errors.As(err, &hypothesisError) || hypothesisError.Index != 2 {
			t.Fatalf("error = %v, want hypothesis 2 refused", err)
		}
	})
	t.Run("unknown territory and noble", func(t *testing.T) {
		for _, hypothesis := range []ArmyHypothesis{{Territory: "TZZ"}, {Territory: "TFF", AddNobles: []models.NobleCode{"XXX"}}, {Territory: "TFF", RemoveNobles: []models.NobleCode{"ONE"}}} {
			_, err := SimulateCombat(modifierLine(t), balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{hypothesis}})
			var hypothesisError *HypothesisError
			if !errors.As(err, &hypothesisError) {
				t.Errorf("%+v: error = %v, want a hypothesis error", hypothesis, err)
			}
		}
	})
	t.Run("a noble added to an army commands it", func(t *testing.T) {
		state := modifierLine(t)
		addNoble(state, "N3", "THR", "P2", "TBB")
		simulation, err := SimulateCombat(state, balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TGG", AddNobles: []models.NobleCode{"THR"}}}})
		if err != nil || !simulation.Resolved {
			t.Fatalf("SimulateCombat = %v, %+v", err, simulation.Errors)
		}
		if len(simulation.Report.Combats) != 1 || simulation.Report.Combats[0].Contenders[0].NobleBonus == 0 {
			t.Fatalf("combats = %+v, want the defender to be commanded", simulation.Report.Combats)
		}
		if state.Nobles[len(state.Nobles)-1].LocationID != "TBB" {
			t.Error("the hypothesis moved a noble of the game state")
		}
	})
	t.Run("a noble removed from an army leaves it and its chain", func(t *testing.T) {
		simulation, err := SimulateCombat(modifierLine(t), balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TFF", RemoveNobles: []models.NobleCode{"TWO"}}}})
		if err != nil || !simulation.Resolved {
			t.Fatalf("SimulateCombat = %v, %+v", err, simulation.Errors)
		}
		if got := nobleByID(t, simulation.Before, "N2").LocationID; got == "TFF" {
			t.Errorf("noble still on %s", got)
		}
		if got := armyByID(t, simulation.Report.State, "A2").TerritoryID; got != "TFF" {
			t.Errorf("A2 stands on %s, want it to have lost its attack order", got)
		}
	})
}

func TestSimulateCombatKeepsTheValidOrders(t *testing.T) {
	state := modifierLine(t)
	state.Chains, state.Armies[0].ChainID, state.Armies[1].ChainID = nil, nil, nil
	// The two chains are typed: P1's attack on TGG, and a line that does not parse.
	simulation, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{
		Orders: OrdersInput{Chains: []ChainSubmission{
			{Player: "P1", Noble: "TWO", Text: "TWO\nTFF A TGG"},
			{Player: "P3", Noble: "ONE", Text: "ONE\nNOT AN ORDER"},
		}},
		Hypotheses: []ArmyHypothesis{{Territory: "TFF", Attack: 9}},
	})
	if err != nil {
		t.Fatalf("SimulateCombat: %v", err)
	}
	if !simulation.Resolved || len(simulation.Errors) != 1 || simulation.Errors[0].Noble != "ONE" || simulation.Errors[0].Line != 2 || simulation.Errors[0].Source != InputSourceChain {
		t.Fatalf("simulation = resolved %t, errors %+v, want one chain error on line 2 of ONE", simulation.Resolved, simulation.Errors)
	}
	if got := armyByID(t, simulation.Report.State, "A2").TerritoryID; got != "TGG" {
		t.Errorf("A2 stands on %s, want the valid attack to have run", got)
	}
}

func TestSimulateCombatRefusesWinter(t *testing.T) {
	state := modifierLine(t)
	state.Season = models.SeasonWinter
	if _, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{}); !errors.Is(err, ErrSimulationPhase) {
		t.Errorf("winter error = %v, want ErrSimulationPhase", err)
	}
}

// cardLine is the slaughterLine board without any card in hand: P1 attacks the
// P2 army on TYY, which the simulation is looked at from P2's side.
func cardLine(t *testing.T, attacker, defender int) *models.GameState {
	t.Helper()
	return slaughterLine(t, attacker, defender, 0, 0)
}

func TestSimulateCombatHypotheticalSlaughterOfAnOpposingHouse(t *testing.T) {
	special := []DeckSubmission{{Player: "P1", Text: "P BO TXX TYY\nP BO TXX TYY"}}
	input := CombatSimulationInput{
		Orders: OrdersInput{Special: special},
		Cards:  []CardHypothesis{{Player: "P1", Kind: models.CardKindSlaughter, Count: 2}},
	}
	state := cardLine(t, 6, 6)
	before := cloneGameState(state)
	simulation, err := SimulateCombat(state, testBalance(), "P2", input)
	if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
		t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
	}
	// Two cards cost the defender two troops before the combat: 6 + noble
	// against 4, which the attack wins.
	if got := armyByID(t, simulation.Report.State, "A2"); got.Size != 4 || got.TerritoryID == "TYY" {
		t.Errorf("A2 = %+v, want 4 troops retreated", got)
	}
	if got := simulation.Report.State.SpecialDeck.Hands["P1"]; len(got) != 0 {
		t.Errorf("hand of P1 = %v, want the cards consumed", got)
	}
	if state.SpecialDeck.Hands["P1"] != nil && len(state.SpecialDeck.Hands["P1"]) != 0 || len(state.SpecialDeck.Cards) != len(before.SpecialDeck.Cards) {
		t.Error("the card hypothesis changed the game state")
	}

	t.Run("without the hypothesis the empty hand is refused", func(t *testing.T) {
		simulation, err := SimulateCombat(cardLine(t, 6, 6), testBalance(), "P2", CombatSimulationInput{Orders: OrdersInput{Special: special}})
		if err != nil {
			t.Fatalf("SimulateCombat: %v", err)
		}
		if len(simulation.Errors) == 0 || simulation.Errors[0].Source != InputSourceSpecial || simulation.Errors[0].Player != "P1" {
			t.Fatalf("errors = %+v, want a special order error of P1", simulation.Errors)
		}
		if got := armyByID(t, simulation.Report.State, "A2"); got.Size != 6 {
			t.Errorf("A2 = %+v, want it untouched", got)
		}
	})
	t.Run("one card for two lines runs one and refuses the other", func(t *testing.T) {
		one := input
		one.Cards = []CardHypothesis{{Player: "P1", Kind: models.CardKindSlaughter, Count: 1}}
		simulation, err := SimulateCombat(cardLine(t, 6, 6), testBalance(), "P2", one)
		if err != nil || !simulation.Resolved || len(simulation.Errors) == 0 {
			t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
		}
	})
}

func TestSimulateCombatHypotheticalTunnelAndReinforcement(t *testing.T) {
	t.Run("reinforcement", func(t *testing.T) {
		simulation, err := SimulateCombat(cardLine(t, 4, 6), testBalance(), "P1", CombatSimulationInput{
			Orders: OrdersInput{Special: []DeckSubmission{{Player: "P1", Text: "P RF TXX"}}},
			Cards:  []CardHypothesis{{Player: "P1", Kind: models.CardKindReinforcement, Count: 1}},
		})
		if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
			t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
		}
		if got := simulation.Report.State.SpecialDeck.Hands["P1"]; len(got) != 0 {
			t.Errorf("hand of P1 = %v, want the reinforcement played", got)
		}
	})
	t.Run("tunnel", func(t *testing.T) {
		simulation, err := SimulateCombat(cardLine(t, 4, 6), testBalance(), "P1", CombatSimulationInput{
			Orders: OrdersInput{Special: []DeckSubmission{{Player: "P1", Text: "P SO TXX - TYY"}}},
			Cards:  []CardHypothesis{{Player: "P1", Kind: models.CardKindTunnel, Count: 1}},
		})
		if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
			t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
		}
		if got := simulation.Report.State.SpecialDeck.Hands["P1"]; len(got) != 0 {
			t.Errorf("hand of P1 = %v, want the tunnel played", got)
		}
	})
}

func TestSimulateCombatRefusesCardsThatCannotBeAssumed(t *testing.T) {
	tests := map[string]CardHypothesis{
		"justice":      {Player: "P1", Kind: models.CardKindJustice, Count: 1},
		"plague":       {Player: "P1", Kind: models.CardKindPlague, Count: 1},
		"famine":       {Player: "P1", Kind: models.CardKindFamine, Count: 1},
		"fair weather": {Player: "P1", Kind: models.CardKindFairWeather, Count: 1},
		"unknown kind": {Player: "P1", Kind: "nonsense", Count: 1},
		"unknown":      {Player: "P9", Kind: models.CardKindAmbush, Count: 1},
		"zero":         {Player: "P1", Kind: models.CardKindAmbush, Count: 0},
		"too many":     {Player: "P1", Kind: models.CardKindAmbush, Count: maxHypotheticalCards + 1},
	}
	for name, hypothesis := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := SimulateCombat(cardLine(t, 4, 6), testBalance(), "P1", CombatSimulationInput{Cards: []CardHypothesis{hypothesis}})
			var hypothesisError *HypothesisError
			if !errors.As(err, &hypothesisError) || !hypothesisError.Cards || hypothesisError.Index != 1 {
				t.Fatalf("error = %v, want card hypothesis 1 refused", err)
			}
		})
	}
}

func TestSimulateCombatCardsWithoutADeck(t *testing.T) {
	state := cardLine(t, 4, 6)
	state.SpecialDeck = nil
	simulation, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{
		Orders: OrdersInput{Special: []DeckSubmission{{Player: "P1", Text: "P BO TXX TYY"}}},
		Cards:  []CardHypothesis{{Player: "P1", Kind: models.CardKindSlaughter, Count: 1}},
	})
	if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
		t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
	}
	if state.SpecialDeck != nil {
		t.Error("the card hypothesis created a deck on the game state")
	}
}
