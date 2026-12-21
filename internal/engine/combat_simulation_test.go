package engine

import (
	"errors"
	"strings"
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
	t.Run("unknown territory, too many nobles and unknown owner", func(t *testing.T) {
		for _, hypothesis := range []ArmyHypothesis{{Territory: "TZZ"}, {Territory: "TFF", Nobles: 1}, {Territory: "TFF", Nobles: -2}, {Territory: "TGG", Nobles: -1}, {Territory: "TBB", Nobles: 1}} {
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
		simulation, err := SimulateCombat(state, balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TGG", Nobles: 1}}})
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
		simulation, err := SimulateCombat(modifierLine(t), balance, "P1", CombatSimulationInput{Hypotheses: []ArmyHypothesis{{Territory: "TFF", Nobles: -1}}})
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

func TestSimulateCombatSuppliesTheCardsOfThePlayedLines(t *testing.T) {
	text := "P BO TXX TYY\nP BO TXX TYY"
	state := cardLine(t, 6, 6)
	before := cloneGameState(state)
	// Viewed from P2, the house of the lines is found from the army on TXX.
	simulation, err := SimulateCombat(state, testBalance(), "P2", CombatSimulationInput{Special: text})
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
	if len(state.SpecialDeck.Hands["P1"]) != 0 || len(state.SpecialDeck.Cards) != len(before.SpecialDeck.Cards) {
		t.Error("the supplied cards changed the game state")
	}

	t.Run("a card of the hand is used first, one more is supplied per line", func(t *testing.T) {
		state := slaughterLine(t, 6, 6, 1, 0)
		simulation, err := SimulateCombat(state, testBalance(), "P2", CombatSimulationInput{Special: text})
		if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
			t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
		}
		if got := armyByID(t, simulation.Report.State, "A2"); got.Size != 4 {
			t.Errorf("A2 = %+v, want both lines played", got)
		}
	})
	t.Run("preview does not fire card_missing", func(t *testing.T) {
		simulation, err := SimulateCombat(cardLine(t, 6, 6), testBalance(), "P2", CombatSimulationInput{Preview: true, Special: text})
		if err != nil || len(simulation.Errors) != 0 {
			t.Fatalf("SimulateCombat = %v, errors %+v", err, simulation.Errors)
		}
	})
	t.Run("without any deck", func(t *testing.T) {
		state := cardLine(t, 4, 6)
		state.SpecialDeck = nil
		simulation, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{Special: "P BO TXX TYY"})
		if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
			t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
		}
		if state.SpecialDeck != nil {
			t.Error("the supplied card created a deck on the game state")
		}
	})
}

func TestSimulateCombatSupplyOfTunnelAndReinforcement(t *testing.T) {
	for name, text := range map[string]string{"reinforcement": "P RF TXX", "tunnel": "P SO TXX - TYY"} {
		t.Run(name, func(t *testing.T) {
			simulation, err := SimulateCombat(cardLine(t, 4, 6), testBalance(), "P2", CombatSimulationInput{Special: text})
			if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
				t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
			}
			if got := simulation.Report.State.SpecialDeck.Hands["P1"]; len(got) != 0 {
				t.Errorf("hand of P1 = %v, want the card played", got)
			}
		})
	}
}

func TestSimulateCombatOtherCardsAreNotSupplied(t *testing.T) {
	simulation, err := SimulateCombat(cardLine(t, 4, 6), testBalance(), "P1", CombatSimulationInput{Special: "P JU ONE"})
	if err != nil {
		t.Fatalf("SimulateCombat: %v", err)
	}
	if len(simulation.Errors) != 1 || simulation.Errors[0].Source != InputSourceSpecial || simulation.Errors[0].Line != 1 || !strings.HasPrefix(simulation.Errors[0].Code, "card_") {
		t.Fatalf("errors = %+v, want the line refused as a card", simulation.Errors)
	}
}

func TestSimulateCombatDerivesTheHouseOfEachLine(t *testing.T) {
	// Line 1 is P1's attack card (army on TXX), line 2 is blank, line 3 does not
	// parse (the viewer's), line 4 is a reinforcement of the army on TYY (P2's).
	text := "P BO TXX TYY\n\nNOT AN ORDER\nP RF TYY"
	state := cardLine(t, 6, 6)
	simulation, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{Preview: true, Special: text})
	if err != nil {
		t.Fatalf("SimulateCombat: %v", err)
	}
	if len(simulation.Errors) != 1 || simulation.Errors[0].Line != 3 || simulation.Errors[0].Source != InputSourceSpecial || simulation.Errors[0].Player != "P1" {
		t.Fatalf("errors = %+v, want the parse error on line 3 of the typed text", simulation.Errors)
	}
	submissions := deriveSpecial(cloneGameState(state), "P1", text)
	if len(submissions) != 2 || submissions[0].Player != "P1" || submissions[1].Player != "P2" {
		t.Fatalf("submissions = %+v, want P1 then P2", submissions)
	}
	if submissions[0].Text != "P BO TXX TYY\n\nNOT AN ORDER\n" || submissions[1].Text != "\n\n\nP RF TYY" {
		t.Errorf("texts = %q, %q, want the original line numbers kept", submissions[0].Text, submissions[1].Text)
	}
}

func TestSimulateCombatSpecialErrorsNameTheDerivedHouse(t *testing.T) {
	// A justice card is never supplied: its line stays refused, as the viewer's,
	// under its typed number.
	simulation, err := SimulateCombat(cardLine(t, 6, 6), testBalance(), "P2", CombatSimulationInput{Special: "P BO TXX TYY\nP JU ONE"})
	if err != nil {
		t.Fatalf("SimulateCombat: %v", err)
	}
	if len(simulation.Errors) != 1 || simulation.Errors[0].Line != 2 || simulation.Errors[0].Player != "P2" || !strings.HasPrefix(simulation.Errors[0].Code, "card_") {
		t.Fatalf("errors = %+v, want line 2 refused only", simulation.Errors)
	}
}

// supportBoard is a four-cell board: A1 (P1, three troops, noble ONE) can
// attack TCC, held by A3 (P2, four troops, no noble); A2 (P1, one troop) on TBB
// has no noble; AAA, a P1 noble, stands on TDD with a troop of its own.
func supportBoard(t *testing.T) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("TAA", "TAA", "TBB", "TCC", "TDD"),
			territory("TBB", "TBB", "TAA", "TCC", "TDD"),
			territory("TCC", "TCC", "TAA", "TBB", "TDD"),
			territory("TDD", "TDD", "TAA", "TBB", "TCC"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "TAA", Size: 3},
			{ID: "A2", OwnerID: "P1", TerritoryID: "TBB", Size: 1},
			{ID: "A3", OwnerID: "P2", TerritoryID: "TCC", Size: 4},
			{ID: "A4", OwnerID: "P1", TerritoryID: "TDD", Size: 1},
		},
	)
	keepTestArmiesSupplied(state)
	addNoble(state, "N1", "ONE", "P1", "TAA")
	addNoble(state, "N2", "AAA", "P1", "TDD")
	validateTestState(t, state)
	return state
}

// forcesOf reads the forces of the first combat of a report by house.
func forcesOf(t *testing.T, report TurnReport) map[models.PlayerID]int {
	t.Helper()
	if len(report.Combats) != 1 {
		t.Fatalf("combats = %+v, want one", report.Combats)
	}
	forces := map[models.PlayerID]int{}
	for _, contender := range report.Combats[0].Contenders {
		forces[contender.OwnerID] = contender.Force
	}
	return forces
}

func TestSimulateCombatOrdersArmiesWhateverTheirNoble(t *testing.T) {
	// The support is typed for the army on TBB, which no noble commands: it
	// lends its one troop, and no command bonus.
	simulation, err := SimulateCombat(supportBoard(t), testBalance(), "P1", CombatSimulationInput{
		Orders: OrdersInput{Chains: []ChainSubmission{
			{ByArmy: true, Text: "TAA A TCC"},
			{ByArmy: true, Text: "TBB S TAA - TCC"},
		}},
	})
	if err != nil {
		t.Fatalf("SimulateCombat: %v", err)
	}
	if !simulation.Resolved || len(simulation.Errors) != 0 {
		t.Fatalf("resolved %t, errors %+v", simulation.Resolved, simulation.Errors)
	}
	if got := armyByID(t, simulation.Report.State, "A1").TerritoryID; got != "TCC" {
		t.Errorf("A1 stands on %s, want TCC", got)
	}
	if forces := forcesOf(t, simulation.Report); forces["P1"] != 5 || forces["P2"] != 4 {
		t.Errorf("forces = %v, want P1 5 (3 troops, noble, support of 1) against P2 4", forces)
	}
	if len(simulation.Chains) != 2 || simulation.Chains[1].Noble != "TBB" {
		t.Errorf("chains = %+v, want the second keyed by its position", simulation.Chains)
	}
	// Nothing of the stand-in noble stays in the answer: the nobles did not move.
	if len(simulation.Report.State.Nobles) != 2 {
		t.Errorf("nobles = %+v", simulation.Report.State.Nobles)
	}
}

func TestSimulateCombatUncommandedArmyHasNoBonusNorStake(t *testing.T) {
	// A2 (one troop, no noble) attacks A3 (four troops) alone, then with a stake.
	plain, err := SimulateCombat(supportBoard(t), testBalance(), "P1", CombatSimulationInput{
		Orders: OrdersInput{Chains: []ChainSubmission{{ByArmy: true, Text: "TBB A TCC"}}},
	})
	if err != nil || !plain.Resolved {
		t.Fatalf("SimulateCombat = %v, %+v", err, plain.Errors)
	}
	if forces := forcesOf(t, plain.Report); forces["P1"] != 1 {
		t.Errorf("force = %v, want 1: no command bonus without a noble", forces)
	}
	staked, err := SimulateCombat(supportBoard(t), testBalance(), "P1", CombatSimulationInput{
		Orders: OrdersInput{Chains: []ChainSubmission{{ByArmy: true, Text: "TBB A TCC 1"}}},
	})
	if err != nil || !staked.Resolved {
		t.Fatalf("SimulateCombat = %v, %+v", err, staked.Errors)
	}
	if len(staked.Report.Combats) != 0 && staked.Report.Combats[0].Contenders[0].Stake != 0 {
		t.Errorf("combats = %+v, want no stake without a noble", staked.Report.Combats)
	}
	refused := false
	for _, order := range staked.Report.Orders {
		refused = refused || order.Reason == "sacrifice_no_noble"
	}
	if !refused {
		t.Errorf("orders = %+v, want the stake refused (sacrifice_no_noble)", staked.Report.Orders)
	}
	// A noble assumed on TBB gives the bonus back.
	commanded, err := SimulateCombat(supportBoard(t), testBalance(), "P1", CombatSimulationInput{
		Orders:     OrdersInput{Chains: []ChainSubmission{{ByArmy: true, Text: "TBB A TCC"}}},
		Hypotheses: []ArmyHypothesis{{Territory: "TBB", Nobles: 1}},
	})
	if err != nil || !commanded.Resolved {
		t.Fatalf("SimulateCombat = %v, %+v", err, commanded.Errors)
	}
	if forces := forcesOf(t, commanded.Report); forces["P1"] != 2 {
		t.Errorf("force = %v, want 2 with a real noble", forces)
	}
}

func TestSimulateCombatHypotheticalNobleAddsNothingToTheSupport(t *testing.T) {
	simulation, err := SimulateCombat(supportBoard(t), testBalance(), "P1", CombatSimulationInput{
		Orders: OrdersInput{Chains: []ChainSubmission{
			{ByArmy: true, Text: "TAA A TCC"},
			{ByArmy: true, Text: "TBB S TAA - TCC"},
		}},
		Hypotheses: []ArmyHypothesis{{Territory: "TBB", Nobles: 1}},
	})
	if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
		t.Fatalf("SimulateCombat = %v, %+v", err, simulation.Errors)
	}
	if forces := forcesOf(t, simulation.Report); forces["P1"] != 5 || forces["P2"] != 4 {
		t.Errorf("forces = %v, want P1 5 (a support lends its troops only, whatever noble stands with it) against P2 4", forces)
	}
}

func TestSimulateCombatStandInAvoidsTheTargetOfACardOrder(t *testing.T) {
	// P2 plays an assassination on ONE, the first noble of P1 and so the one
	// that would carry the chain of the uncommanded army on TBB: a chain whose
	// emitter dies in the season could be dropped, so another noble carries it.
	state := supportBoard(t)
	addNoble(state, "N3", "THR", "P2", "TCC")
	validateTestState(t, state)
	simulation, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{
		Orders: OrdersInput{
			Chains: []ChainSubmission{{ByArmy: true, Text: "TBB A TCC"}},
		},
		Special: "P AS THR ONE",
	})
	if err != nil || !simulation.Resolved || len(simulation.Errors) != 0 {
		t.Fatalf("SimulateCombat = %v, resolved %t, errors %+v", err, simulation.Resolved, simulation.Errors)
	}
	for _, noble := range simulation.Report.State.Nobles {
		if noble.Code == "ONE" {
			t.Fatalf("ONE survived the assassination: the card did not run")
		}
	}
	if len(simulation.Report.Combats) != 1 {
		t.Fatalf("combats = %+v, want the attack of the uncommanded army to run", simulation.Report.Combats)
	}
}

func TestSimulateCombatPreviewListsTheChainsWithoutResolving(t *testing.T) {
	state := supportBoard(t)
	addNoble(state, "N3", "THR", "P2", "TCC")
	validateTestState(t, state)
	simulation, err := SimulateCombat(state, testBalance(), "P1", CombatSimulationInput{
		Preview: true,
		Orders: OrdersInput{Chains: []ChainSubmission{
			{Player: "P1", ByArmy: true, Text: "TAA A TCC"},
			{Player: "P2", ByArmy: true, Text: "TCC A TBB"},
			{Player: "P1", Noble: "BAD", ByArmy: true, Text: "TDD A TZZ"},
		}},
	})
	if err != nil || !simulation.Resolved {
		t.Fatalf("SimulateCombat = %v, resolved %t", err, simulation.Resolved)
	}
	if simulation.Report.State != nil || len(simulation.Report.Combats) != 0 {
		t.Errorf("a preview resolved the season: %+v", simulation.Report)
	}
	players := map[models.PlayerID]bool{}
	for _, chain := range simulation.Chains {
		players[chain.Player] = true
	}
	if len(simulation.Chains) != 2 || !players["P1"] || !players["P2"] {
		t.Errorf("chains = %+v, want the chains of both houses", simulation.Chains)
	}
	if len(simulation.Errors) != 1 || simulation.Errors[0].Noble != "BAD" || simulation.Errors[0].Source != InputSourceChain {
		t.Errorf("errors = %+v, want the refused line of the bad chain", simulation.Errors)
	}
}
