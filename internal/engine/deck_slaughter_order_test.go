package engine

import (
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// slaughterLine builds TXX -> TYY: A1 (P1, noble N1) attacks TYY held by A2
// (P2, size defender) with the given stake; TZZ and TWW are free next to TYY.
// P1 holds `cards` slaughter cards.
func slaughterLine(t *testing.T, attacker, defender, stake, cards int) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("TXX", "TXX", "TYY"),
			territory("TYY", "TYY", "TXX", "TZZ", "TWW"),
			territory("TZZ", "TZZ", "TYY"),
			territory("TWW", "TWW", "TYY"),
		},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "TXX", Size: attacker},
			{ID: "A2", OwnerID: "P2", TerritoryID: "TYY", Size: defender},
		},
	)
	keepTestArmiesSupplied(state)
	addNoble(state, "N1", "ONE", "P1", "TXX")
	addChain(t, state, "A1", "N1", models.Order{Type: models.OrderTypeAttack, PositionID: "TXX", TargetIDs: []models.TerritoryID{"TYY"}, Stake: stake})
	deck := &models.SpecialDeck{
		DrawPile: []models.SpecialCardID{}, Discard: []models.SpecialCardID{},
		Hands: map[models.PlayerID][]models.SpecialCardID{},
	}
	for index := 0; index < cards; index++ {
		id := models.SpecialCardID("C" + string(rune('1'+index)))
		deck.Cards = append(deck.Cards, models.SpecialCard{ID: id, Kind: models.CardKindSlaughter})
		deck.Hands["P1"] = append(deck.Hands["P1"], id)
	}
	state.SpecialDeck = deck
	validateTestState(t, state)
	return state
}

func slaughterOrders(source, target models.TerritoryID, cards int) map[models.PlayerID][]models.DeckOrder {
	var list []models.DeckOrder
	for index := 0; index < cards; index++ {
		list = append(list, models.DeckOrder{
			ID: models.OrderID("O" + string(rune('1'+index))), Type: models.DeckOrderTypePlay, Kind: models.CardKindSlaughter,
			SourceTerritoryID: source, TargetTerritoryID: target,
		})
	}
	return map[models.PlayerID][]models.DeckOrder{"P1": list}
}

func resolveSlaughter(t *testing.T, state *models.GameState, cards int) Resolution {
	t.Helper()
	resolution, err := ResolveWithDeckOrders(state, testBalance(), slaughterOrders("TXX", "TYY", cards))
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	return resolution
}

func slaughterEventOf(t *testing.T, events []Event, armyID models.ArmyID) Event {
	t.Helper()
	for _, event := range eventsOfType(events, EventTypeSlaughter) {
		if event.ArmyID == armyID {
			return event
		}
	}
	t.Fatalf("no slaughter event for %s in %#v", armyID, eventsOfType(events, EventTypeSlaughter))
	return Event{}
}

func TestSlaughterVictoryWithoutStakeCostsTheDefenderOneTroop(t *testing.T) {
	// 4 + 1 noble = 5 against 3: the attack wins, the loser retreats with the
	// troops the slaughter left it.
	resolution := resolveSlaughter(t, slaughterLine(t, 4, 3, 0, 1), 1)
	if got := armyByID(t, resolution.State, "A1"); got.TerritoryID != "TYY" || got.Size != 4 {
		t.Fatalf("A1 = %#v, want the whole army on TYY", got)
	}
	if got := armyByID(t, resolution.State, "A2"); got.Size != 2 || got.TerritoryID == "TYY" {
		t.Fatalf("A2 = %#v, want 2 troops retreated", got)
	}
	event := slaughterEventOf(t, resolution.Events, "A2")
	if event.Troops != 1 || event.SizeBefore != 3 || event.SizeAfter != 2 || event.Cards != 1 || event.PreviousOwnerID != "P2" || event.OwnerID != "P1" {
		t.Fatalf("slaughter event = %#v", event)
	}
	if got := resolution.State.SpecialDeck.Hands["P1"]; len(got) != 0 {
		t.Fatalf("hand = %#v, want the card consumed", got)
	}
}

func TestSlaughterVictoryMirrorsTheSacrificeLoss(t *testing.T) {
	// 3 troops, a stake of 2 and a noble make 6 against 5: the victory needs
	// 2 troops of the stake, which the defender loses too.
	resolution := resolveSlaughter(t, slaughterLine(t, 3, 5, 2, 1), 1)
	if got := armyByID(t, resolution.State, "A1"); got.Size != 1 {
		t.Fatalf("A1 = %#v, want the 2 troops of the sacrifice lost", got)
	}
	if got := armyByID(t, resolution.State, "A2"); got.Size != 3 {
		t.Fatalf("A2 = %#v, want 2 troops lost", got)
	}
}

func TestSlaughterFailureCostsHalfTheSacrificeRoundedDown(t *testing.T) {
	cases := map[string]struct{ stake, defenderLoss int }{
		"no stake":     {0, 1},
		"stake of 1":   {1, 1},
		"stake of 3":   {3, 1},
		"stake of 4":   {4, 2},
		"stake of 5":   {5, 2},
		"stake of two": {2, 1},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			resolution := resolveSlaughter(t, slaughterLine(t, 6, 40, test.stake, 1), 1)
			if got := armyByID(t, resolution.State, "A2"); got.Size != 40-test.defenderLoss || got.TerritoryID != "TYY" {
				t.Fatalf("A2 = %#v, want %d troops left on TYY", got, 40-test.defenderLoss)
			}
			if got := armyByID(t, resolution.State, "A1"); got.TerritoryID != "TXX" || got.Size != 6-test.stake {
				t.Fatalf("A1 = %#v, want the stake lost and no move", got)
			}
		})
	}
}

func TestSlaughterSeveralCardsAddOneTroopEach(t *testing.T) {
	resolution := resolveSlaughter(t, slaughterLine(t, 4, 3, 0, 3), 3)
	// Max(1, 0) + 2 = 3, capped at the 3 troops of the defender.
	if hasArmy(resolution.State, "A2") {
		t.Fatalf("A2 survived, want it destroyed by 3 cards")
	}
	event := slaughterEventOf(t, resolution.Events, "A2")
	if event.Troops != 3 || event.Cards != 3 {
		t.Fatalf("slaughter event = %#v", event)
	}

	resolution = resolveSlaughter(t, slaughterLine(t, 4, 6, 0, 2), 2)
	if got := armyByID(t, resolution.State, "A2"); got.Size != 4 {
		t.Fatalf("A2 = %#v, want 1 + 1 troops lost", got)
	}
}

func TestSlaughterStrikesEveryAdversaryButNotTheAttackersOwnArmies(t *testing.T) {
	state := slaughterLine(t, 1, 6, 0, 1)
	// A3 (P3) attacks TYY from TZZ, A4 (P1, the attacker's house) from TWW.
	state.Armies = append(state.Armies,
		models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "TZZ", Size: 3},
		models.Army{ID: "A4", OwnerID: "P1", TerritoryID: "TWW", Size: 3})
	for _, territoryID := range []models.TerritoryID{"TZZ", "TWW"} {
		territoryState := state.TerritoryStates[territoryID]
		armyID := models.ArmyID("A3")
		if territoryID == "TWW" {
			armyID = "A4"
		}
		territoryState.Army = &armyID
		state.TerritoryStates[territoryID] = territoryState
	}
	state.NextArmyID = nextArmyID(state.Armies)
	keepTestArmiesSupplied(state)
	addNoble(state, "N3", "TRI", "P3", "TZZ")
	addNoble(state, "N4", "QUA", "P1", "TWW")
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeAttack, PositionID: "TZZ", TargetIDs: []models.TerritoryID{"TYY"}})
	addChain(t, state, "A4", "N4", models.Order{Type: models.OrderTypeAttack, PositionID: "TWW", TargetIDs: []models.TerritoryID{"TYY"}})
	validateTestState(t, state)
	resolution := resolveSlaughter(t, state, 1)
	// A1 (force 2) is beaten by the 6-troop defender: one troop for each
	// adversary, the defender and the P3 attacker, none for the P1 army.
	if got := armyByID(t, resolution.State, "A2"); got.Size != 5 {
		t.Fatalf("A2 = %#v, want 1 troop lost", got)
	}
	if got := armyByID(t, resolution.State, "A3"); got.Size != 2 {
		t.Fatalf("A3 = %#v, want 1 troop lost", got)
	}
	if got := armyByID(t, resolution.State, "A4"); got.Size != 3 {
		t.Fatalf("A4 = %#v, want its owner's army spared", got)
	}
	if events := eventsOfType(resolution.Events, EventTypeSlaughter); len(events) != 2 {
		t.Fatalf("slaughter events = %#v, want one per adversary", events)
	}
}

func TestSlaughterDestroysAnAdversaryThatDoesNotRetreatAndCapturesItsNobles(t *testing.T) {
	state := slaughterLine(t, 4, 1, 0, 1)
	addNoble(state, "N2", "TWA", "P2", "TYY")
	validateTestState(t, state)
	resolution := resolveSlaughter(t, state, 1)
	if hasArmy(resolution.State, "A2") {
		t.Fatalf("A2 survived, want it destroyed")
	}
	if retreats := eventsOfType(resolution.Events, EventTypeRetreat); len(retreats) != 0 {
		t.Fatalf("retreats = %#v, want none", retreats)
	}
	destroyed := eventsOfType(resolution.Events, EventTypeArmyDestroyed)
	if len(destroyed) != 1 || destroyed[0].ArmyID != "A2" || destroyed[0].Reason != "slaughter" {
		t.Fatalf("destroyed events = %#v", destroyed)
	}
	noble := nobleByID(t, resolution.State, "N2")
	if noble.Status != models.NobleStatusHostage || noble.LocationID != "TYY" {
		t.Fatalf("N2 = %#v, want a hostage on TYY", noble)
	}
	if holder := armyByID(t, resolution.State, "A1"); holder.TerritoryID != "TYY" || holder.OwnerID != "P1" {
		t.Fatalf("A1 = %#v, want the P1 army to hold the hostage", holder)
	}
	captures := eventsOfType(resolution.Events, EventTypeCapture)
	if len(captures) != 1 || captures[0].CaptorPlayerID != "P1" || captures[0].ArmyID != "A1" {
		t.Fatalf("captures = %#v", captures)
	}
}

func TestSlaughterOnAFailedAttackHoldsTheNoblesOfAnAdversaryWhereTheAttackerStays(t *testing.T) {
	// A1 (force 2) fails against the 6-troop defender; the 1-troop P3 attack
	// from TZZ is destroyed by the slaughter, and its noble is captured by A1,
	// which stays on TXX.
	state := slaughterLine(t, 1, 6, 0, 1)
	state.Armies = append(state.Armies, models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "TZZ", Size: 1})
	territoryState := state.TerritoryStates["TZZ"]
	armyID := models.ArmyID("A3")
	territoryState.Army = &armyID
	state.TerritoryStates["TZZ"] = territoryState
	state.NextArmyID = nextArmyID(state.Armies)
	keepTestArmiesSupplied(state)
	addNoble(state, "N3", "TRI", "P3", "TZZ")
	addChain(t, state, "A3", "N3", models.Order{Type: models.OrderTypeAttack, PositionID: "TZZ", TargetIDs: []models.TerritoryID{"TYY"}})
	validateTestState(t, state)
	resolution := resolveSlaughter(t, state, 1)
	if hasArmy(resolution.State, "A3") {
		t.Fatalf("A3 survived, want it destroyed")
	}
	noble := nobleByID(t, resolution.State, "N3")
	if noble.Status != models.NobleStatusHostage || noble.LocationID != "TXX" {
		t.Fatalf("N3 = %#v, want a hostage on TXX", noble)
	}
	if holder := armyByID(t, resolution.State, "A1"); holder.TerritoryID != "TXX" || holder.OwnerID != "P1" {
		t.Fatalf("A1 = %#v, want the P1 army to hold the hostage", holder)
	}
	if got := armyByID(t, resolution.State, "A2"); got.Size != 5 {
		t.Fatalf("A2 = %#v, want 1 troop lost", got)
	}
}

func TestSlaughterAdversaryDestroyedBeforeTheAmbushLeavesTheAmbushVoid(t *testing.T) {
	state := slaughterLine(t, 4, 1, 0, 1)
	addNoble(state, "N2", "TWA", "P2", "TYY")
	state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "C9", Kind: models.CardKindAmbush})
	state.SpecialDeck.Hands["P1"] = append(state.SpecialDeck.Hands["P1"], "C9")
	validateTestState(t, state)
	deckOrders := slaughterOrders("TXX", "TYY", 1)
	deckOrders["P1"] = append(deckOrders["P1"], models.DeckOrder{
		ID: "O9", Type: models.DeckOrderTypePlay, Kind: models.CardKindAmbush, SourceTerritoryID: "TXX", TargetTerritoryID: "TYY",
	})
	resolution, err := ResolveWithDeckOrders(state, testBalance(), deckOrders)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	ambushes := eventsOfType(resolution.Events, EventTypeAmbush)
	if len(ambushes) != 1 || ambushes[0].Reason != AmbushVoidReason {
		t.Fatalf("ambush events = %#v, want one void ambush", ambushes)
	}
	if captures := eventsOfType(resolution.Events, EventTypeCapture); len(captures) != 1 || captures[0].NobleID != "N2" {
		t.Fatalf("captures = %#v, want the slaughter capture only", captures)
	}
}

func TestSlaughterHasNoAdversaryOnAnEmptyTarget(t *testing.T) {
	state := slaughterLine(t, 4, 3, 0, 2)
	state.Armies = state.Armies[:1]
	territoryState := state.TerritoryStates["TYY"]
	territoryState.Army = nil
	state.TerritoryStates["TYY"] = territoryState
	validateTestState(t, state)
	resolution := resolveSlaughter(t, state, 2)
	events := eventsOfType(resolution.Events, EventTypeSlaughter)
	if len(events) != 2 || events[0].Reason != SlaughterVoidReason || events[1].Reason != SlaughterVoidReason || events[0].OrderID == events[1].OrderID {
		t.Fatalf("slaughter events = %#v, want one void event per card", events)
	}
}

func TestSlaughterIsRejectedWithoutAPlannedAttack(t *testing.T) {
	state := slaughterLine(t, 4, 3, 0, 1)
	_, err := ResolveWithDeckOrders(state, testBalance(), slaughterOrders("TXX", "TZZ", 1))
	if err == nil || !strings.Contains(err.Error(), "slaughter_no_attack") {
		t.Fatalf("error = %v, want slaughter_no_attack", err)
	}
	if got := state.SpecialDeck.Hands["P1"]; len(got) != 1 {
		t.Fatalf("hand = %#v, want the card kept", got)
	}
}

func TestSlaughterIsParsed(t *testing.T) {
	state := slaughterLine(t, 4, 3, 0, 1)
	parsed, parseErrors := orders.ParseDeckOrders("P BO TXX TYY\n", state)
	if len(parseErrors) != 0 || len(parsed) != 1 {
		t.Fatalf("ParseDeckOrders: %v, %v", parsed, parseErrors)
	}
	if order := parsed[0]; order.Kind != models.CardKindSlaughter || order.SourceTerritoryID != "TXX" || order.TargetTerritoryID != "TYY" {
		t.Fatalf("order = %#v", order)
	}
	for _, line := range []string{"P BO TXX", "P BO TXX ZZZ", "P BO TXX TYY TZZ"} {
		if _, parseErrors := orders.ParseDeckOrders(line+"\n", state); len(parseErrors) == 0 {
			t.Errorf("%q must be rejected", line)
		}
	}
}

func TestSlaughterStrikesWhenTheAttackerIsWipedOutByItsOwnSacrifice(t *testing.T) {
	// A1 (2 troops, noble) stakes everything against the 3-troop A2 and its
	// noble: the attack wins at the price of the whole army, so three cards
	// take 2 + 2 troops and destroy A2 as well. Nobody captures the noble of
	// A2: it dies.
	state := slaughterLine(t, 2, 3, 2, 3)
	addNoble(state, "N2", "TWA", "P2", "TYY")
	validateTestState(t, state)
	resolution := resolveSlaughter(t, state, 3)
	if hasArmy(resolution.State, "A1") || hasArmy(resolution.State, "A2") {
		t.Fatalf("armies = %#v, want both gone", resolution.State.Armies)
	}
	if err := resolution.State.Validate(); err != nil {
		t.Fatalf("resolved state is invalid: %v", err)
	}
	var dead []models.NobleID
	for _, removed := range resolution.State.RemovedNobles {
		if removed.Cause == models.DeathCauseSlaughter {
			dead = append(dead, removed.ID)
		}
	}
	if len(dead) != 1 || dead[0] != "N2" {
		t.Fatalf("slaughter deaths = %v, want N2", dead)
	}
	if captures := eventsOfType(resolution.Events, EventTypeCapture); len(captures) != 0 {
		t.Fatalf("captures = %#v, want none", captures)
	}
}

func TestSlaughterOnAnotherPlayersAttackStrikesForTheAttacker(t *testing.T) {
	state := slaughterLine(t, 4, 3, 0, 1)
	state.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{"P3": {"C1"}}
	validateTestState(t, state)
	deckOrders := slaughterOrders("TXX", "TYY", 1)
	deckOrders["P3"], deckOrders["P1"] = deckOrders["P1"], nil
	resolution, err := ResolveWithDeckOrders(state, testBalance(), deckOrders)
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if got := armyByID(t, resolution.State, "A2"); got.Size != 2 {
		t.Fatalf("A2 = %#v, want 1 troop lost", got)
	}
	if event := slaughterEventOf(t, resolution.Events, "A2"); event.OwnerID != "P3" {
		t.Fatalf("slaughter event = %#v, want the card of P3", event)
	}
}

func TestSlaughterStrikesTheDefenderThatWinsAHeadToHead(t *testing.T) {
	// A1 (2 + noble) and A2 (6 + noble) attack each other: A2 wins into TXX,
	// and the slaughter of P1 still costs it a troop.
	state := slaughterLine(t, 2, 6, 0, 1)
	addNoble(state, "N2", "TWA", "P2", "TYY")
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "TYY", TargetIDs: []models.TerritoryID{"TXX"}})
	validateTestState(t, state)
	resolution := resolveSlaughter(t, state, 1)
	if got := armyByID(t, resolution.State, "A2"); got.Size != 5 || got.TerritoryID != "TXX" {
		t.Fatalf("A2 = %#v, want 5 troops on TXX", got)
	}
	if event := slaughterEventOf(t, resolution.Events, "A2"); event.Troops != 1 || event.SizeBefore != 6 {
		t.Fatalf("slaughter event = %#v", event)
	}
}

func TestSlaughterDestroysTheHeadToHeadWinnerWhichDoesNotMove(t *testing.T) {
	// A2 (2 + noble) beats A1 (1 + noble) head-to-head, but two cards take its
	// 2 troops: it is destroyed, does not enter TXX, and its noble is captured.
	state := slaughterLine(t, 1, 2, 0, 2)
	addNoble(state, "N2", "TWA", "P2", "TYY")
	addChain(t, state, "A2", "N2", models.Order{Type: models.OrderTypeAttack, PositionID: "TYY", TargetIDs: []models.TerritoryID{"TXX"}})
	validateTestState(t, state)
	resolution := resolveSlaughter(t, state, 2)
	if hasArmy(resolution.State, "A2") {
		t.Fatalf("A2 survived, want it destroyed")
	}
	for _, army := range resolution.State.Armies {
		if army.OwnerID == "P2" {
			t.Fatalf("army %#v of P2 survived", army)
		}
	}
	destroyed := eventsOfType(resolution.Events, EventTypeArmyDestroyed)
	if len(destroyed) != 1 || destroyed[0].ArmyID != "A2" || destroyed[0].Reason != "slaughter" {
		t.Fatalf("destroyed events = %#v", destroyed)
	}
	if moves := eventsOfType(resolution.Events, EventTypeMovement); len(moves) != 0 {
		t.Fatalf("movements = %#v, want none", moves)
	}
	if noble := nobleByID(t, resolution.State, "N2"); noble.Status != models.NobleStatusHostage {
		t.Fatalf("N2 = %#v, want a hostage", noble)
	}
	if captures := eventsOfType(resolution.Events, EventTypeCapture); len(captures) != 1 || captures[0].CaptorPlayerID != "P1" {
		t.Fatalf("captures = %#v, want one by P1", captures)
	}
}
