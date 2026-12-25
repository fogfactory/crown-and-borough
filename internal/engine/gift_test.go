package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func giftBalance() assetgen.Balance {
	balance := testBalance()
	balance.SpecialOrders.HandLimit = 3
	// Nobody draws unless a test says so: the discard pile would feed the draws.
	balance.SpecialOrders.DrawOrdersLimit = 0
	balance.SpecialOrders.EmbassyTokensPerYear = 1
	balance.SpecialOrders.EmbassyTokenCap = 2
	return balance
}

// giftState is a spring with three houses, each holding one territory, a
// special deck of fair weather cards (C1...) and an empty draw pile.
func giftState(t *testing.T, cards int) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{territory("AAA", "AAA", "BBB"), territory("BBB", "BBB", "AAA", "CCC"), territory("CCC", "CCC", "BBB")},
		[]models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
			{ID: "A3", OwnerID: "P3", TerritoryID: "CCC", Size: 1},
		})
	state.Turn = 1
	state.Season = models.SeasonSpring
	state.SpecialDeck = &models.SpecialDeck{
		DrawPile: []models.SpecialCardID{}, Discard: []models.SpecialCardID{},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {}, "P2": {}, "P3": {}},
	}
	for index := 1; index <= cards; index++ {
		state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: models.SpecialCardID("C" + formatCardNumber(index)), Kind: models.CardKindFairWeather})
	}
	return state
}

// holdCards puts the special cards of the given IDs in the hand of the player.
func holdCards(state *models.GameState, playerID models.PlayerID, ids ...models.SpecialCardID) {
	state.SpecialDeck.Hands[playerID] = append(state.SpecialDeck.Hands[playerID], ids...)
}

func giveOrder(card string, kind models.CardKind, target models.PlayerID) models.DeckOrder {
	return models.DeckOrder{ID: "G1", Type: models.DeckOrderTypeGive, Kind: kind, CardCode: card, TargetPlayerID: target}
}

func giftEvents(events []Event) []Event {
	var found []Event
	for _, event := range events {
		switch event.Type {
		case EventTypeCardGiven, EventTypeCardReceived, EventTypeCardGiftRejected, EventTypeHandOverflowDiscard:
			found = append(found, event)
		}
	}
	return found
}

func TestGiftMovesABonusCardAndSpendsAToken(t *testing.T) {
	state := giftState(t, 1)
	holdCards(state, "P1", "C1")
	resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {giveOrder("BT", models.CardKindFairWeather, "P2")},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders() = %v", err)
	}
	hands := resolution.State.SpecialDeck.Hands
	if len(hands["P1"]) != 0 || !reflect.DeepEqual(hands["P2"], []models.SpecialCardID{"C1"}) {
		t.Fatalf("hands = %#v, want C1 moved to P2", hands)
	}
	balance := giftBalance()
	if got := EmbassyTokensOf(resolution.State, balance, "P1"); got != 0 {
		t.Fatalf("P1 tokens = %d, want 0", got)
	}
	if got := EmbassyTokensOf(resolution.State, balance, "P2"); got != 1 {
		t.Fatalf("P2 tokens = %d, want 1", got)
	}
	if len(state.SpecialDeck.Hands["P1"]) != 1 || state.EmbassyTokens != nil {
		t.Fatal("the resolution mutated its input")
	}
	events := giftEvents(resolution.Events)
	if len(events) != 2 || events[0].Type != EventTypeCardGiven || events[0].OwnerID != "P1" || events[0].OtherPlayerID != "P2" || events[0].CardKind != models.CardKindFairWeather ||
		events[1].Type != EventTypeCardReceived || events[1].OwnerID != "P2" || events[1].OtherPlayerID != "P1" || events[1].CardKind != models.CardKindFairWeather {
		t.Fatalf("events = %#v, want card_given then card_received", events)
	}
}

func TestGiftMovesACardOfTheNobleDeckBetweenDifferentKindsOfHands(t *testing.T) {
	state := giftState(t, 1)
	holdCards(state, "P2", "C1")
	giveDignityCard(state, "P1")
	resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {giveOrder(models.DignityBastardCardCode, "", "P2")},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders() = %v", err)
	}
	deck := resolution.State.NobleDeck
	if len(deck.Hands["P1"]) != 0 || len(deck.Hands["P2"]) != 1 || len(resolution.State.SpecialDeck.Hands["P2"]) != 1 {
		t.Fatalf("noble hands = %#v, special hands = %#v, want the dignity card in P2's shared hand", deck.Hands, resolution.State.SpecialDeck.Hands)
	}
	events := giftEvents(resolution.Events)
	if len(events) != 2 || events[1].Type != EventTypeCardReceived || events[1].CardCode != models.DignityBastardCardCode || events[1].CardType != models.NobleCardKindDignity {
		t.Fatalf("events = %#v, want the received dignity card described", events)
	}
}

func TestGiftsInACircleBetweenFullHands(t *testing.T) {
	state := giftState(t, 9)
	holdCards(state, "P1", "C1", "C2", "C3")
	holdCards(state, "P2", "C4", "C5", "C6")
	holdCards(state, "P3", "C7", "C8", "C9")
	resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {giveOrder("BT", models.CardKindFairWeather, "P2")},
		"P2": {giveOrder("BT", models.CardKindFairWeather, "P3")},
		"P3": {giveOrder("BT", models.CardKindFairWeather, "P1")},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders() = %v", err)
	}
	for _, playerID := range []models.PlayerID{"P1", "P2", "P3"} {
		if size := len(resolution.State.SpecialDeck.Hands[playerID]); size != 3 {
			t.Fatalf("%s holds %d cards, want 3", playerID, size)
		}
		if tokens := EmbassyTokensOf(resolution.State, giftBalance(), playerID); tokens != 0 {
			t.Fatalf("%s holds %d tokens, want 0", playerID, tokens)
		}
	}
	// The cards given are the first of each hand: P2 now holds C4... plus C1.
	if got := resolution.State.SpecialDeck.Hands["P2"]; !reflect.DeepEqual(got, []models.SpecialCardID{"C5", "C6", "C1"}) {
		t.Fatalf("P2 hand = %v, want C5 C6 C1", got)
	}
	if len(resolution.State.SpecialDeck.Discard) != 0 {
		t.Fatal("a card was lost in the circle")
	}
}

func TestOnlyTheLowestGiverGivesToAReceiver(t *testing.T) {
	state := giftState(t, 2)
	holdCards(state, "P1", "C1")
	holdCards(state, "P2", "C2")
	resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {giveOrder("BT", models.CardKindFairWeather, "P3")},
		"P2": {giveOrder("BT", models.CardKindFairWeather, "P3")},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders() = %v", err)
	}
	hands := resolution.State.SpecialDeck.Hands
	if !reflect.DeepEqual(hands["P3"], []models.SpecialCardID{"C1"}) || !reflect.DeepEqual(hands["P2"], []models.SpecialCardID{"C2"}) {
		t.Fatalf("hands = %#v, want only C1 given to P3", hands)
	}
	if got := EmbassyTokensOf(resolution.State, giftBalance(), "P2"); got != 1 {
		t.Fatalf("P2 tokens = %d, want the refused gift to keep its token", got)
	}
	rejected := slices.IndexFunc(resolution.Events, func(event Event) bool {
		return event.Type == EventTypeCardGiftRejected && event.OwnerID == "P2" && event.Reason == GiftLimitReceived
	})
	if rejected < 0 {
		t.Fatalf("events = %#v, want a gift_limit_received rejection of P2", giftEvents(resolution.Events))
	}
}

func TestGiftFailsWhenTheGiverNoLongerHoldsTheCardOrHasNoToken(t *testing.T) {
	t.Run("discarded", func(t *testing.T) {
		state := giftState(t, 1)
		holdCards(state, "P1", "C1")
		resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
			"P1": {
				{ID: "O1", Type: models.DeckOrderTypeDiscard, Kind: models.CardKindFairWeather},
				giveOrder("BT", models.CardKindFairWeather, "P2"),
			},
		})
		if err != nil {
			t.Fatalf("ResolveWithDeckOrders() = %v", err)
		}
		if len(resolution.State.SpecialDeck.Hands["P2"]) != 0 || EmbassyTokensOf(resolution.State, giftBalance(), "P1") != 1 {
			t.Fatalf("hands = %#v, want no gift and the token kept", resolution.State.SpecialDeck.Hands)
		}
		if events := giftEvents(resolution.Events); len(events) != 1 || events[0].Type != EventTypeCardGiftRejected || events[0].Reason != GiftCardNotInHand {
			t.Fatalf("events = %#v, want card_not_in_hand", events)
		}
	})
	t.Run("no token", func(t *testing.T) {
		state := giftState(t, 1)
		holdCards(state, "P1", "C1")
		state.EmbassyTokens = map[models.PlayerID]int{"P1": 0, "P2": 1, "P3": 1}
		resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
			"P1": {giveOrder("BT", models.CardKindFairWeather, "P2")},
		})
		if err != nil {
			t.Fatalf("ResolveWithDeckOrders() = %v", err)
		}
		if len(resolution.State.SpecialDeck.Hands["P1"]) != 1 {
			t.Fatal("the card moved without a token")
		}
		if events := giftEvents(resolution.Events); len(events) != 1 || events[0].Reason != GiftNoEmbassyToken {
			t.Fatalf("events = %#v, want no_embassy_token", events)
		}
	})
}

func TestGivenCardCannotBePlayedBeforeTheNextTurn(t *testing.T) {
	// P2 plays the card P1 gives it the same turn: it is not in P2's hand yet,
	// so the play fails the submission, whatever the order of the houses.
	state := giftState(t, 1)
	holdCards(state, "P1", "C1")
	_, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {giveOrder("BT", models.CardKindFairWeather, "P2")},
		"P2": {{ID: "O1", Type: models.DeckOrderTypeDiscard, Kind: models.CardKindFairWeather}},
	})
	if err == nil {
		t.Fatal("the receiver discarded a card it does not hold yet")
	}
}

func TestHandOverflowPurgeIsDeterministicAndPrivate(t *testing.T) {
	build := func() *models.GameState {
		state := giftState(t, 3)
		holdCards(state, "P1", "C1", "C2", "C3")
		giveDignityCard(state, "P1")
		giveNobleCard(state, "P1", "ABC", "Ada", models.SexFemale)
		return state
	}
	resolve := func(state *models.GameState) Resolution {
		resolution, err := ResolveWithDeckOrders(state, giftBalance(), nil)
		if err != nil {
			t.Fatalf("ResolveWithDeckOrders() = %v", err)
		}
		return resolution
	}
	first, second := resolve(build()), resolve(build())
	if !reflect.DeepEqual(first.State.SpecialDeck, second.State.SpecialDeck) || !reflect.DeepEqual(first.State.NobleDeck, second.State.NobleDeck) {
		t.Fatal("two resolutions of the same state purge different cards")
	}
	size := len(first.State.SpecialDeck.Hands["P1"]) + len(first.State.NobleDeck.Hands["P1"])
	if size != giftBalance().SpecialOrders.HandLimit {
		t.Fatalf("hand size = %d after the purge, want the limit", size)
	}
	discarded := 0
	for _, event := range first.Events {
		if event.Type == EventTypeHandOverflowDiscard {
			discarded++
			if event.OwnerID != "P1" {
				t.Fatalf("overflow event = %#v, want it told to P1 only", event)
			}
		}
		if event.Type == EventTypeDeckDiscard {
			t.Fatalf("event %#v: the purge must not emit a public discard", event)
		}
	}
	if discarded != 2 || len(first.State.SpecialDeck.Discard)+len(first.State.NobleDeck.Discard) != 2 {
		t.Fatalf("discarded = %d, want 2 cards lost", discarded)
	}
	// The report tells the owner only.
	report := BuildTurnReport(build(), first.State, first.Events, nil)
	if len(report.Gifts) != 2 || report.Gifts[0].EventType != EventTypeHandOverflowDiscard || report.Gifts[0].Player != "P1" {
		t.Fatalf("gifts = %#v, want two overflow entries for P1", report.Gifts)
	}
}

func TestPurgeComesAfterThePlaysAndGiftsAfterThePurge(t *testing.T) {
	// P1 holds four cards over a limit of three and discards one: nothing is
	// purged. P2 receives a card on a full hand: it keeps it until next turn.
	state := giftState(t, 7)
	holdCards(state, "P1", "C1", "C2", "C3", "C4")
	holdCards(state, "P2", "C5", "C6", "C7")
	resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {
			{ID: "O1", Type: models.DeckOrderTypeDiscard, Kind: models.CardKindFairWeather},
			giveOrder("BT", models.CardKindFairWeather, "P2"),
		},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders() = %v", err)
	}
	for _, event := range resolution.Events {
		if event.Type == EventTypeHandOverflowDiscard {
			t.Fatalf("event %#v: nothing was above the limit when the purge ran", event)
		}
	}
	if len(resolution.State.SpecialDeck.Hands["P2"]) != 4 {
		t.Fatalf("P2 holds %d cards, want the gift to put it over the limit", len(resolution.State.SpecialDeck.Hands["P2"]))
	}
	// The next turn purges the excess.
	next := cloneGameState(resolution.State)
	next.Turn, next.Season = 2, models.SeasonSummer
	again, err := ResolveWithDeckOrders(next, giftBalance(), nil)
	if err != nil {
		t.Fatalf("second ResolveWithDeckOrders() = %v", err)
	}
	if len(again.State.SpecialDeck.Hands["P2"]) != 3 {
		t.Fatalf("P2 holds %d cards after the purge, want 3", len(again.State.SpecialDeck.Hands["P2"]))
	}
}

func TestGiftsAreSettledAfterTheDraws(t *testing.T) {
	// P1 holds a full hand and gives a card: the draw has already happened, so
	// the free place stays empty until the next turn.
	state := giftState(t, 5)
	holdCards(state, "P1", "C1", "C2", "C3")
	state.SpecialDeck.DrawPile = []models.SpecialCardID{"C4", "C5"}
	balance := giftBalance()
	balance.SpecialOrders.DrawOrdersLimit = 2
	resolution, err := ResolveWithDeckOrders(state, balance, map[models.PlayerID][]models.DeckOrder{
		"P1": {giveOrder("BT", models.CardKindFairWeather, "P2")},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders() = %v", err)
	}
	hands := resolution.State.SpecialDeck.Hands
	if len(hands["P1"]) != 2 || len(hands["P2"]) != 3 {
		t.Fatalf("hands = %#v, want P1 at 2 cards (no draw after the gift) and P2 at 3 (two draws, then the gift)", hands)
	}
}

func TestWinterGrantsEmbassyTokensUpToTheCapAndKeepsTheHand(t *testing.T) {
	state := winterDeckState()
	state.Players = append(state.Players, models.Player{ID: "P3", Name: "Three"})
	state.Territories = append(state.Territories, models.Territory{ID: "CCC", Name: "CCC", Terrain: models.TerrainPlain})
	state.Armies = append(state.Armies, models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "CCC", Size: 1})
	state.NextArmyID = 4
	state.TerritoryStates["CCC"] = models.TerritoryState{Army: armyPointer("A3")}
	state.SpecialDeck.Cards = []models.SpecialCard{{ID: "C1", Kind: models.CardKindFairWeather}, {ID: "C2", Kind: models.CardKindFairWeather}, {ID: "C3", Kind: models.CardKindFairWeather}, {ID: "C4", Kind: models.CardKindFairWeather}}
	state.SpecialDeck.DrawPile = []models.SpecialCardID{}
	state.SpecialDeck.Hands = map[models.PlayerID][]models.SpecialCardID{"P1": {"C1", "C2", "C3", "C4"}}
	// P1 spent a token, P2 is at the cap, P3 has no count (a legacy state).
	state.EmbassyTokens = map[models.PlayerID]int{"P1": 0, "P2": 2}
	balance := giftBalance()
	resolution, err := ResolveWinterWithDeckOrders(state, balance, nil, nil)
	if err != nil {
		t.Fatalf("ResolveWinterWithDeckOrders() = %v", err)
	}
	for playerID, want := range map[models.PlayerID]int{"P1": 1, "P2": 2, "P3": 2} {
		if got := EmbassyTokensOf(resolution.State, balance, playerID); got != want {
			t.Errorf("%s tokens = %d, want %d", playerID, got, want)
		}
	}
	if size := len(resolution.State.SpecialDeck.Hands["P1"]); size != 4 {
		t.Fatalf("P1 holds %d cards after the winter, want 4: the winter does not purge", size)
	}
}

func TestGiftInputErrors(t *testing.T) {
	state := giftState(t, 2)
	holdCards(state, "P1", "C1")
	state.EmbassyTokens = map[models.PlayerID]int{"P1": 1, "P2": 0, "P3": 1}
	holdCards(state, "P2", "C2")
	for _, test := range []struct {
		name   string
		player models.PlayerID
		text   string
		want   string
	}{
		{"valid", "P1", "G BT P2", ""},
		{"unknown house", "P1", "G BT P9", GiftUnknownPlayer},
		{"self", "P1", "G BT P1", GiftSelf},
		{"no token", "P2", "G BT P1", GiftNoEmbassyToken},
		{"card not in hand", "P3", "G BT P1", GiftCardNotInHand},
		{"card played the same turn", "P1", "D C BT\nG BT P2", GiftCardNotInHand},
		{"noble card not in hand", "P1", "G ABC P2", GiftCardNotInHand},
		{"two gifts", "P1", "G BT P2\nG BT P3", GiftLimitSent},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := ResolveTurn(state, giftBalance(), OrdersInput{Special: []DeckSubmission{{Player: test.player, Text: test.text}}})
			var inputErrors *InputErrors
			if test.want == "" {
				if err != nil {
					t.Fatalf("ResolveTurn() = %v, want a valid gift", err)
				}
				return
			}
			if !errors.As(err, &inputErrors) || len(inputErrors.Errors) != 1 || inputErrors.Errors[0].Code != test.want ||
				inputErrors.Errors[0].Source != InputSourceSpecial || inputErrors.Errors[0].Line == 0 {
				t.Fatalf("ResolveTurn() = %v, want one %s error on its line", err, test.want)
			}
		})
	}
}

func TestGiftIsRejectedOutsideTheActionSeasons(t *testing.T) {
	state := giftState(t, 1)
	holdCards(state, "P1", "C1")
	state.Turn, state.Season = 4, models.SeasonWinter
	_, err := ResolveTurn(state, giftBalance(), OrdersInput{Special: []DeckSubmission{{Player: "P1", Text: "G BT P2"}}})
	var inputErrors *InputErrors
	if !errors.As(err, &inputErrors) || len(inputErrors.Errors) != 1 || inputErrors.Errors[0].Code != giftOutOfSeasonError {
		t.Fatalf("ResolveTurn() = %v, want a gift_out_of_season error", err)
	}
}

func TestEmbassyTokensStartAtTheYearlyAmount(t *testing.T) {
	balance := giftBalance()
	state := &models.GameState{}
	if got := EmbassyTokensOf(state, balance, "P1"); got != 1 {
		t.Fatalf("a state without counts gives %d tokens, want 1", got)
	}
}

func TestSpecialCardDiscardIsNotRejectedAsInvalid(t *testing.T) {
	state := giftState(t, 1)
	holdCards(state, "P1", "C1")
	resolution, err := ResolveWithDeckOrders(state, giftBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": {{ID: "O1", Type: models.DeckOrderTypeDiscard, Kind: models.CardKindFairWeather}},
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders() = %v", err)
	}
	if reasons := rejectionReasons(resolution.Events); len(reasons) != 0 {
		t.Errorf("rejections = %v, want none for a discard", reasons)
	}
}

// A special card played frees a place for the noble draw of the same turn.
func TestPlayedSpecialCardFreesAPlaceForTheNobleDraw(t *testing.T) {
	build := func() *models.GameState {
		state := giftState(t, 3)
		state.Regions = []models.Region{{ID: "R", Seed: "AAA", Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}}}
		holdCards(state, "P1", "C1", "C2", "C3")
		pileNobleCard(state, "ELE", "Eleonore", models.SexFemale)
		return state
	}
	draw := map[models.PlayerID][]models.WinterOrder{"P1": {{ID: "T1", Type: models.WinterOrderTypeDrawNoble}}}
	play := map[models.PlayerID][]models.DeckOrder{"P1": {{ID: "P1", Type: models.DeckOrderTypePlay, Kind: models.CardKindFairWeather, RegionSeed: "AAA"}}}

	full, err := resolveFromControl(build(), giftBalance(), nil, draw, nil, nil)
	if err != nil {
		t.Fatalf("resolve without a play: %v", err)
	}
	if reasons := rejectionReasons(full.Events); len(reasons) != 1 || reasons[0] != "hand_limit_reached" {
		t.Fatalf("rejections = %v, want hand_limit_reached with a full hand", reasons)
	}

	freed, err := resolveFromControl(build(), giftBalance(), play, draw, nil, nil)
	if err != nil {
		t.Fatalf("resolve with a play: %v", err)
	}
	if reasons := rejectionReasons(freed.Events); len(reasons) != 0 {
		t.Fatalf("rejections = %v, want the draw to use the place of the played card", reasons)
	}
	if hand := freed.State.NobleDeck.Hands["P1"]; len(hand) != 1 {
		t.Errorf("noble hand = %v, want the drawn card", hand)
	}
}
