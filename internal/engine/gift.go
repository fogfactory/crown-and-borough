package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// Reasons of a rejected gift, as input error codes at submission and as the
// reason of a card_gift_rejected event at resolution
// (specs/ordres-speciaux.md § Dons de cartes).
const (
	GiftNoEmbassyToken   = "no_embassy_token"
	GiftCardNotInHand    = "card_not_in_hand"
	GiftSelf             = "gift_self"
	GiftUnknownPlayer    = "unknown_player"
	GiftLimitSent        = "gift_limit_sent"
	GiftLimitReceived    = "gift_limit_received"
	giftOutOfSeasonError = "gift_out_of_season"
)

// EmbassyTokensOf is the number of embassy tokens of a house: the stored count,
// or special_orders.embassy_tokens_per_year for a house the state has no count
// for yet (a state saved before the field existed).
func EmbassyTokensOf(state *models.GameState, balance assetgen.Balance, playerID models.PlayerID) int {
	if tokens, stored := state.EmbassyTokens[playerID]; stored {
		return tokens
	}
	return balance.SpecialOrders.EmbassyTokensPerYear
}

// fillEmbassyTokens gives the state a count for every house, defaulting the
// houses that have none.
func fillEmbassyTokens(state *models.GameState, balance assetgen.Balance) {
	tokens := make(map[models.PlayerID]int, len(state.Players))
	for _, player := range state.Players {
		tokens[player.ID] = EmbassyTokensOf(state, balance, player.ID)
	}
	state.EmbassyTokens = tokens
}

// grantEmbassyTokens is the winter income of embassy tokens: every house gains
// embassy_tokens_per_year of them, up to embassy_token_cap.
func (ctx *resolutionContext) grantEmbassyTokens() {
	fillEmbassyTokens(ctx.state, ctx.balance)
	config := ctx.balance.SpecialOrders
	for playerID, tokens := range ctx.state.EmbassyTokens {
		ctx.state.EmbassyTokens[playerID] = min(tokens+config.EmbassyTokensPerYear, max(tokens, config.EmbassyTokenCap))
	}
}

// heldCard is a card of a hand, in its deck.
type heldCard struct {
	special  bool
	index    int
	kind     models.CardKind
	code     string
	cardType models.NobleCardKind
	name     string
}

// handMatches lists, in the hand of the player, the cards a gift order
// designates: the bonus cards of its kind, or the cards of the noble deck of
// its code.
func handMatches(state *models.GameState, playerID models.PlayerID, order models.DeckOrder) []heldCard {
	var matches []heldCard
	if order.Kind != "" {
		if state.SpecialDeck == nil {
			return nil
		}
		for index, cardID := range state.SpecialDeck.Hands[playerID] {
			if cardKind(state.SpecialDeck, cardID) == order.Kind {
				matches = append(matches, heldCard{special: true, index: index, kind: order.Kind})
			}
		}
		return matches
	}
	if state.NobleDeck == nil {
		return nil
	}
	for index, cardID := range state.NobleDeck.Hands[playerID] {
		if card, found := state.NobleDeck.Card(cardID); found && card.Code == order.CardCode {
			matches = append(matches, heldCard{index: index, code: card.Code, cardType: card.Kind, name: card.Name})
		}
	}
	return matches
}

// giftRejection is the reason code a gift is refused for whatever the turn,
// or "": unknown receiver, own house, no embassy token, no card left to give
// (available counts the cards of the hand not already spent by the same orders).
func giftRejection(state *models.GameState, balance assetgen.Balance, players map[models.PlayerID]bool, giver models.PlayerID, order models.DeckOrder, available int) string {
	switch {
	case !players[order.TargetPlayerID]:
		return GiftUnknownPlayer
	case order.TargetPlayerID == giver:
		return GiftSelf
	case EmbassyTokensOf(state, balance, giver) < 1:
		return GiftNoEmbassyToken
	case available < 1:
		return GiftCardNotInHand
	}
	return ""
}

// cardUseKey identifies the card a gift, a discard or a play names: a bonus
// kind or a noble deck code.
func cardUseKey(kind models.CardKind, code string) string {
	if kind != "" {
		return "kind:" + string(kind)
	}
	return "code:" + code
}

// giftInputErrors checks the gift lines of the special texts of a submission
// batch, line by line, so that a draft can drop just the faulty line: unknown
// or own house, no embassy token, a card the house does not hold once the
// discards and plays of the same orders are counted, a second gift, a gift
// outside the action seasons. The lines that do not parse are left to the
// parser.
func giftInputErrors(game *models.GameState, balance assetgen.Balance, players map[models.PlayerID]bool, submissions []DeckSubmission) []InputError {
	var found []InputError
	type lineOrders struct {
		line  int
		order models.DeckOrder
	}
	uses := map[models.PlayerID]map[string]int{}
	gifts := map[models.PlayerID][]lineOrders{}
	var giverOrder []models.PlayerID
	for _, submission := range submissions {
		if !players[submission.Player] {
			continue
		}
		lines := orders.ParseSpecialLines(submission.Text, game)
		if slices.ContainsFunc(lines, func(line orders.SpecialLine) bool { return line.Error != nil }) {
			continue
		}
		if uses[submission.Player] == nil {
			uses[submission.Player] = map[string]int{}
		}
		for _, line := range lines {
			switch {
			case line.Card != nil:
				if line.Card.CardCode != "" {
					uses[submission.Player][cardUseKey("", line.Card.CardCode)]++
				}
			case line.Deck.Type == models.DeckOrderTypeGive:
				if len(gifts[submission.Player]) == 0 {
					giverOrder = append(giverOrder, submission.Player)
				}
				gifts[submission.Player] = append(gifts[submission.Player], lineOrders{line: line.Line, order: *line.Deck})
			case line.Deck.Type == models.DeckOrderTypeDiscard || line.Deck.Type == models.DeckOrderTypePlay:
				uses[submission.Player][cardUseKey(line.Deck.Kind, "")]++
			}
		}
	}
	for _, giver := range giverOrder {
		for index, gift := range gifts[giver] {
			reject := func(code, key string, args ...any) {
				found = append(found, newInputError(giver, "", gift.line, code, key, args...))
			}
			if game.Phase() != models.TurnPhaseRegular {
				reject(giftOutOfSeasonError, i18n.GiftOutOfSeason)
				continue
			}
			if index > 0 {
				reject(GiftLimitSent, i18n.GiftLimitSent)
				continue
			}
			available := len(handMatches(game, giver, gift.order)) - uses[giver][cardUseKey(gift.order.Kind, gift.order.CardCode)]
			switch giftRejection(game, balance, players, giver, gift.order, available) {
			case GiftUnknownPlayer:
				reject(GiftUnknownPlayer, i18n.GiftUnknownPlayer, string(gift.order.TargetPlayerID))
			case GiftSelf:
				reject(GiftSelf, i18n.GiftSelf)
			case GiftNoEmbassyToken:
				reject(GiftNoEmbassyToken, i18n.GiftNoEmbassyToken)
			case GiftCardNotInHand:
				reject(GiftCardNotInHand, i18n.GiftCardNotInHand, gift.order.CardCode)
			}
		}
	}
	return found
}

// resolveGifts settles the card gifts of an action turn, after the draws:
// houses by increasing identifier, a house giving at most one card. A gift is
// made only if the giver still holds the card, has an embassy token, the
// receiver exists and has not received a card this turn already (the lowest
// giver wins); it spends one token, then moves the card from a hand to the
// other, whatever the deck the card comes from. Nothing is reported to a house
// but its own gifts.
func (ctx *resolutionContext) resolveGifts(deckOrders map[models.PlayerID][]models.DeckOrder) {
	players := playerSet(ctx.state)
	received := map[models.PlayerID]bool{}
	for _, giver := range sortedPlayerIDs(ctx.state.Players) {
		attempted := false
		for _, order := range deckOrders[giver] {
			if order.Type != models.DeckOrderTypeGive {
				continue
			}
			if attempted {
				ctx.rejectGift(giver, order, GiftLimitSent)
				continue
			}
			attempted = true
			receiver := order.TargetPlayerID
			matches := handMatches(ctx.state, giver, order)
			if reason := giftRejection(ctx.state, ctx.balance, players, giver, order, len(matches)); reason != "" {
				ctx.rejectGift(giver, order, reason)
				continue
			}
			if received[receiver] {
				ctx.rejectGift(giver, order, GiftLimitReceived)
				continue
			}
			card := matches[0]
			received[receiver] = true
			fillEmbassyTokens(ctx.state, ctx.balance)
			ctx.state.EmbassyTokens[giver]--
			ctx.moveCard(giver, receiver, card)
			given, taken := ctx.cardEvent(EventTypeCardGiven, giver), ctx.cardEvent(EventTypeCardReceived, receiver)
			given.OtherPlayerID, taken.OtherPlayerID = receiver, giver
			for _, event := range []*Event{&given, &taken} {
				event.CardKind, event.CardCode, event.CardType, event.CardName = card.kind, card.code, card.cardType, card.name
			}
			ctx.events = append(ctx.events, given, taken)
		}
	}
}

// cardEvent is an event of the current turn told to one house.
func (ctx *resolutionContext) cardEvent(eventType EventType, owner models.PlayerID) Event {
	return Event{Type: eventType, Phase: phaseForSeason(ctx.state.Season), OwnerID: owner, Season: ctx.state.Season, Year: ctx.state.Year()}
}

// rejectGift tells the giver that a gift did not take place.
func (ctx *resolutionContext) rejectGift(giver models.PlayerID, order models.DeckOrder, reason string) {
	event := ctx.cardEvent(EventTypeCardGiftRejected, giver)
	event.OtherPlayerID, event.CardKind, event.CardCode, event.Reason = order.TargetPlayerID, order.Kind, order.CardCode, reason
	ctx.events = append(ctx.events, event)
}

// moveCard takes the card out of the giver's hand and appends it to the
// receiver's, in the deck it belongs to.
func (ctx *resolutionContext) moveCard(giver, receiver models.PlayerID, card heldCard) {
	if card.special {
		transferCard(ctx.state.SpecialDeck.Hands, giver, receiver, card.index)
		return
	}
	deck := ctx.state.NobleDeck
	if deck.Hands == nil {
		deck.Hands = map[models.PlayerID][]models.NobleCardID{}
	}
	transferCard(deck.Hands, giver, receiver, card.index)
}

// transferCard moves the card at index of the giver's hand to the end of the
// receiver's.
func transferCard[T any](hands map[models.PlayerID][]T, giver, receiver models.PlayerID, index int) {
	cardID := hands[giver][index]
	hands[giver] = slices.Delete(hands[giver], index, index+1)
	hands[receiver] = append(hands[receiver], cardID)
}

// purgeHandOverflow discards at random the cards of a hand above
// special_orders.hand_limit, which only a gift can cause. It runs once the
// discards and the plays of the turn are applied, before the draws. The hand
// is the shared one: bonus cards, then cards of the noble deck, and the cards
// that go are drawn from a generator seeded by the game, the turn and the
// house, so that the same state always loses the same cards. They go to the
// discard pile of their deck, and only their owner is told.
func (ctx *resolutionContext) purgeHandOverflow() {
	limit := ctx.balance.SpecialOrders.HandLimit
	for _, playerID := range sortedPlayerIDs(ctx.state.Players) {
		excess := ctx.handSize(playerID) - limit
		if excess <= 0 {
			continue
		}
		var special, noble []int
		if deck := ctx.state.SpecialDeck; deck != nil {
			for index := range deck.Hands[playerID] {
				special = append(special, index)
			}
		}
		if deck := ctx.state.NobleDeck; deck != nil {
			for index := range deck.Hands[playerID] {
				noble = append(noble, index)
			}
		}
		lost := newHandOverflowRNG(ctx.state.Seed, ctx.state.Turn, playerID).Perm(len(special) + len(noble))[:excess]
		slices.Sort(lost)
		// The cards go from the end of each hand, so that the indexes hold.
		for position := len(lost) - 1; position >= 0; position-- {
			if lost[position] >= len(special) {
				ctx.discardOverflowNobleCard(playerID, noble[lost[position]-len(special)])
			}
		}
		for position := len(lost) - 1; position >= 0; position-- {
			if lost[position] < len(special) {
				ctx.discardOverflowSpecialCard(playerID, special[lost[position]])
			}
		}
	}
}

func (ctx *resolutionContext) discardOverflowSpecialCard(playerID models.PlayerID, index int) {
	cardID := ctx.discardSpecialHandCard(playerID, index)
	event := ctx.cardEvent(EventTypeHandOverflowDiscard, playerID)
	event.CardKind = cardKind(ctx.state.SpecialDeck, cardID)
	ctx.events = append(ctx.events, event)
}

func (ctx *resolutionContext) discardOverflowNobleCard(playerID models.PlayerID, index int) {
	deck := ctx.state.NobleDeck
	card, _ := deck.Card(deck.Hands[playerID][index])
	ctx.discardHandCard(playerID, index)
	event := ctx.cardEvent(EventTypeHandOverflowDiscard, playerID)
	event.CardCode, event.CardType, event.CardName = card.Code, card.Kind, card.Name
	ctx.events = append(ctx.events, event)
}

func newHandOverflowRNG(seed string, turn int, playerID models.PlayerID) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|hand-overflow|%d|%s", seed, turn, playerID)))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}
