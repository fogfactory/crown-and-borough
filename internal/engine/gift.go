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

// findGiftCard finds, in the hand of the player, the first card a gift order
// designates: a bonus card of its kind, or a card of the noble deck of its code.
func findGiftCard(state *models.GameState, playerID models.PlayerID, order models.DeckOrder) (heldCard, bool) {
	if order.Kind != "" {
		if state.SpecialDeck == nil {
			return heldCard{}, false
		}
		for index, cardID := range state.SpecialDeck.Hands[playerID] {
			if cardKind(state.SpecialDeck, cardID) == order.Kind {
				return heldCard{special: true, index: index, kind: order.Kind}, true
			}
		}
		return heldCard{}, false
	}
	card, index, found := state.NobleDeck.HandCardByCode(playerID, order.CardCode)
	if !found {
		return heldCard{}, false
	}
	return heldCard{index: index, code: card.Code, cardType: card.Kind, name: card.Name}, true
}

// heldCardCount counts the cards of the player's hand a gift order could give.
func heldCardCount(state *models.GameState, playerID models.PlayerID, order models.DeckOrder) int {
	count := 0
	if order.Kind != "" {
		if state.SpecialDeck == nil {
			return 0
		}
		for _, cardID := range state.SpecialDeck.Hands[playerID] {
			if cardKind(state.SpecialDeck, cardID) == order.Kind {
				count++
			}
		}
		return count
	}
	if state.NobleDeck == nil {
		return 0
	}
	for _, cardID := range state.NobleDeck.Hands[playerID] {
		if card, found := state.NobleDeck.Card(cardID); found && card.Code == order.CardCode {
			count++
		}
	}
	return count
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
			switch {
			case game.Phase() != models.TurnPhaseRegular:
				reject(giftOutOfSeasonError, i18n.GiftOutOfSeason)
			case !players[gift.order.TargetPlayerID]:
				reject(GiftUnknownPlayer, i18n.GiftUnknownPlayer, string(gift.order.TargetPlayerID))
			case gift.order.TargetPlayerID == giver:
				reject(GiftSelf, i18n.GiftSelf)
			case index > 0:
				reject(GiftLimitSent, i18n.GiftLimitSent)
			case EmbassyTokensOf(game, balance, giver) < 1:
				reject(GiftNoEmbassyToken, i18n.GiftNoEmbassyToken)
			case heldCardCount(game, giver, gift.order)-uses[giver][cardUseKey(gift.order.Kind, gift.order.CardCode)] < 1:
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
			card, held := findGiftCard(ctx.state, giver, order)
			switch {
			case !players[receiver]:
				ctx.rejectGift(giver, order, GiftUnknownPlayer)
			case receiver == giver:
				ctx.rejectGift(giver, order, GiftSelf)
			case EmbassyTokensOf(ctx.state, ctx.balance, giver) < 1:
				ctx.rejectGift(giver, order, GiftNoEmbassyToken)
			case !held:
				ctx.rejectGift(giver, order, GiftCardNotInHand)
			case received[receiver]:
				ctx.rejectGift(giver, order, GiftLimitReceived)
			default:
				received[receiver] = true
				fillEmbassyTokens(ctx.state, ctx.balance)
				ctx.state.EmbassyTokens[giver]--
				ctx.moveCard(giver, receiver, card)
				told := Event{Phase: phaseForSeason(ctx.state.Season), CardKind: card.kind, CardCode: card.code, CardType: card.cardType, CardName: card.name, Season: ctx.state.Season, Year: ctx.state.Year()}
				given, taken := told, told
				given.Type, given.OwnerID, given.OtherPlayerID = EventTypeCardGiven, giver, receiver
				taken.Type, taken.OwnerID, taken.OtherPlayerID = EventTypeCardReceived, receiver, giver
				ctx.events = append(ctx.events, given, taken)
			}
		}
	}
}

// rejectGift tells the giver that a gift did not take place.
func (ctx *resolutionContext) rejectGift(giver models.PlayerID, order models.DeckOrder, reason string) {
	ctx.events = append(ctx.events, Event{
		Type: EventTypeCardGiftRejected, Phase: phaseForSeason(ctx.state.Season), OwnerID: giver, OtherPlayerID: order.TargetPlayerID,
		CardKind: order.Kind, CardCode: order.CardCode, Reason: reason, Season: ctx.state.Season, Year: ctx.state.Year(),
	})
}

// moveCard takes the card out of the giver's hand and appends it to the
// receiver's, in the deck it belongs to.
func (ctx *resolutionContext) moveCard(giver, receiver models.PlayerID, card heldCard) {
	if card.special {
		deck := ctx.state.SpecialDeck
		cardID := deck.Hands[giver][card.index]
		deck.Hands[giver] = slices.Delete(deck.Hands[giver], card.index, card.index+1)
		deck.Hands[receiver] = append(deck.Hands[receiver], cardID)
		return
	}
	deck := ctx.state.NobleDeck
	cardID := deck.Hands[giver][card.index]
	deck.Hands[giver] = slices.Delete(deck.Hands[giver], card.index, card.index+1)
	if deck.Hands == nil {
		deck.Hands = map[models.PlayerID][]models.NobleCardID{}
	}
	deck.Hands[receiver] = append(deck.Hands[receiver], cardID)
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
	deck := ctx.state.SpecialDeck
	cardID := deck.Hands[playerID][index]
	deck.Hands[playerID] = slices.Delete(deck.Hands[playerID], index, index+1)
	deck.Discard = append(deck.Discard, cardID)
	ctx.events = append(ctx.events, Event{
		Type: EventTypeHandOverflowDiscard, Phase: phaseForSeason(ctx.state.Season), OwnerID: playerID,
		CardKind: cardKind(deck, cardID), Season: ctx.state.Season, Year: ctx.state.Year(),
	})
}

func (ctx *resolutionContext) discardOverflowNobleCard(playerID models.PlayerID, index int) {
	deck := ctx.state.NobleDeck
	cardID := deck.Hands[playerID][index]
	deck.Hands[playerID] = slices.Delete(deck.Hands[playerID], index, index+1)
	deck.Discard = append(deck.Discard, cardID)
	card, _ := deck.Card(cardID)
	ctx.events = append(ctx.events, Event{
		Type: EventTypeHandOverflowDiscard, Phase: phaseForSeason(ctx.state.Season), OwnerID: playerID,
		CardCode: card.Code, CardType: card.Kind, CardName: card.Name, Season: ctx.state.Season, Year: ctx.state.Year(),
	})
}

func newHandOverflowRNG(seed string, turn int, playerID models.PlayerID) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|hand-overflow|%d|%s", seed, turn, playerID)))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}
