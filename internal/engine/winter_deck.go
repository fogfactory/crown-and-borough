package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// validateDeckOrders checks the special orders of a winter sheet: only the
// event cards (Assassination, Justice) are played in winter, and an illegal
// play is rejected alone when applied, never by failing the winter. Nothing is
// discarded or drawn in winter.
func validateDeckOrders(game *models.GameState, deckOrders map[models.PlayerID][]models.DeckOrder) error {
	players := make(map[models.PlayerID]bool, len(game.Players))
	for _, player := range game.Players {
		players[player.ID] = true
	}
	for _, playerID := range sortedDeckPlayerIDs(deckOrders) {
		if !players[playerID] {
			return fmt.Errorf("engine: resolve winter: unknown player %q", playerID)
		}
		for _, order := range deckOrders[playerID] {
			switch order.Type {
			case models.DeckOrderTypeAppeaseRite, models.DeckOrderTypeAppeasePaid:
				// Rejected at submission; ignored here rather than failing the winter.
			case models.DeckOrderTypePlay:
				if !isWinterEventCard(order.Kind) {
					return fmt.Errorf("engine: resolve winter: deck order %q is not playable in winter", order.Kind)
				}
			case models.DeckOrderTypeDiscard:
				return fmt.Errorf("engine: resolve winter: cards are discarded in the action seasons")
			default:
				return fmt.Errorf("engine: resolve winter: invalid deck order %q", order.Type)
			}
		}
	}
	return nil
}

func cardKind(deck *models.SpecialDeck, cardID models.SpecialCardID) models.CardKind {
	if deck == nil {
		return ""
	}
	for _, card := range deck.Cards {
		if card.ID == cardID {
			return card.Kind
		}
	}
	return ""
}

// retireCurrentAugury ends the year: every calamity card scheduled for it has
// been applied, so the cards go to the discard pile (and are reshuffled into
// the draw pile with it) instead of staying out of the deck for good, and the
// augury is dropped.
func retireCurrentAugury(ctx *resolutionContext) {
	year := ctx.state.Year()
	augury, exists := ctx.state.Auguries[year]
	if !exists {
		return
	}
	if deck := ctx.state.SpecialDeck; deck != nil {
		for _, calamity := range augury.Calamities {
			deck.Discard = append(deck.Discard, calamity.CardID)
		}
	}
	delete(ctx.state.Auguries, year)
}

// winterEventCard is a card played on the winter sheet (Assassination,
// Justice): its card is consumed at the start of stage 8, before the hands are
// refilled, and its effect applies at stage 9, after the trial verdicts. The
// effects of the cards played the same winter follow deckOrderRank.
type winterEventCard interface {
	CardDefinition
	// applyWinterEffect applies the effect of a play whose card is already
	// consumed and whose order is still playable.
	applyWinterEffect(ctx *resolutionContext, playerID models.PlayerID, order models.DeckOrder)
}

var winterEventCards = map[models.CardKind]winterEventCard{
	models.CardKindAssassination: assassinationCardDefinition{},
	models.CardKindJustice:       justiceCardDefinition{},
}

// isWinterEventCard tells the cards played on a winter sheet besides the
// discards (specs/ordres-speciaux.md).
func isWinterEventCard(kind models.CardKind) bool {
	return winterEventCards[kind] != nil
}

// reserveWinterEventCards takes, before the hands are refilled (start of
// stage 8 of specs/hiver.md), the event cards of the winter sheets: players by
// identifier, then sheet order. An order that is illegal now is rejected and
// keeps its card; the others consume it and wait for stage 9. Every other card
// kind is only played in an action season.
func reserveWinterEventCards(ctx *resolutionContext, deckOrders map[models.PlayerID][]models.DeckOrder) {
	for _, playerID := range sortedPlayerIDs(ctx.state.Players) {
		for _, order := range deckOrders[playerID] {
			if order.Type != models.DeckOrderTypePlay || !isWinterEventCard(order.Kind) {
				continue
			}
			execution := &ExecutionContext{resolution: ctx, playerID: playerID, season: ctx.state.Season}
			if playable, reason := winterEventCards[order.Kind].CanPlay(execution, order); !playable {
				ctx.rejectDeckOrderReason(playerID, order, reason)
				continue
			}
			if ctx.applyDeckCardOrder(playerID, order) {
				ctx.winterEventPlays = append(ctx.winterEventPlays, deckOrderIntent{playerID: playerID, order: order})
			}
		}
	}
}

// resolveWinterEventCards applies, at stage 9 after the trial verdicts, the
// cards reserved at stage 8: assassinations, then justice (deckOrderRank). The
// card is already consumed: an order whose target or commissioner has left the
// game since (executed by a trial, for instance) is rejected and the card is
// spent without effect.
func (ctx *resolutionContext) resolveWinterEventCards() {
	plays := ctx.winterEventPlays
	ctx.winterEventPlays = nil
	sort.SliceStable(plays, func(i, j int) bool { return deckOrderRank(plays[i].order) < deckOrderRank(plays[j].order) })
	for _, play := range plays {
		card := winterEventCards[play.order.Kind]
		execution := &ExecutionContext{resolution: ctx, playerID: play.playerID, season: ctx.state.Season}
		if playable, reason := card.CanPlay(execution, play.order); !playable {
			ctx.rejectDeckOrderReason(play.playerID, play.order, reason)
			continue
		}
		card.applyWinterEffect(ctx, play.playerID, play.order)
	}
}

// resolveWinterDeckOrders closes the calamity year at stage 8 of the winter: the
// calamities that struck the year go to the discard pile, then the rituals
// bend the draw and each calamity set aside during the year receives its
// season and its region for the next one. Nothing is drawn in winter.
func resolveWinterDeckOrders(ctx *resolutionContext) {
	retireCurrentAugury(ctx)
	defer ctx.concludeRitual()
	ctx.assignSetAsideCalamities()
}

// refillHands draws the event cards of an action season, after the discards
// and the cards played (which free their places) and after the noble draws.
// A player draws at most draw_orders_limit cards across both decks: a noble
// draw of the turn uses one of them. Players come by increasing identifier.
func (ctx *resolutionContext) refillHands() {
	for _, playerID := range sortedPlayerIDs(ctx.state.Players) {
		draws := ctx.balance.SpecialOrders.DrawOrdersLimit
		if ctx.nobleDraws[playerID] {
			draws--
		}
		for draw := 0; draw < draws; draw++ {
			if !ctx.drawUsefulDeckCard(playerID) {
				break
			}
		}
	}
}

// drawUsefulDeckCard gives the player the next bonus card of the draw pile. A
// calamity met on the way is set aside for the winter, or discarded when the
// year has no free place left for it, and the draw goes on.
func (ctx *resolutionContext) drawUsefulDeckCard(playerID models.PlayerID) bool {
	if ctx.state.SpecialDeck == nil || ctx.handSize(playerID) >= ctx.balance.SpecialOrders.HandLimit {
		return false
	}
	cycle := len(ctx.state.SpecialDeck.DrawPile) + len(ctx.state.SpecialDeck.Discard)
	for processed := 0; processed < cycle; processed++ {
		cardID, ok := ctx.drawDeckCard()
		if !ok {
			return false
		}
		kind := cardKind(ctx.state.SpecialDeck, cardID)
		if kind.IsBonus() {
			ctx.state.SpecialDeck.Hands[playerID] = append(ctx.state.SpecialDeck.Hands[playerID], cardID)
			ctx.events = append(ctx.events, Event{Type: EventTypeDeckDraw, Phase: phaseForSeason(ctx.state.Season), OwnerID: playerID, CardID: cardID, CardKind: kind, Season: ctx.state.Season, Year: ctx.state.Year()})
			return true
		}
		if kind.IsCalamity() {
			ctx.setAsideCalamity(cardID)
		}
	}
	return false
}

// setAsideCalamity keeps the calamity card for the winter assignment; the
// year holds at most three calamities per slot, the others are discarded.
func (ctx *resolutionContext) setAsideCalamity(cardID models.SpecialCardID) {
	deck := ctx.state.SpecialDeck
	if len(deck.SetAside) >= ctx.balance.SpecialOrders.CalamityCapacityFor(len(ctx.state.Players)) {
		deck.Discard = append(deck.Discard, cardID)
		return
	}
	deck.SetAside = append(deck.SetAside, cardID)
}

// assignSetAsideCalamities gives every calamity set aside during the year its
// season and its region in the augury of the next year, in the order they were
// met. A calamity that finds no place goes to the discard pile.
func (ctx *resolutionContext) assignSetAsideCalamities() {
	deck := ctx.state.SpecialDeck
	if deck == nil {
		return
	}
	setAside := deck.SetAside
	deck.SetAside = nil
	for _, cardID := range setAside {
		if !ctx.programCalamity(cardID, cardKind(deck, cardID)) {
			deck.Discard = append(deck.Discard, cardID)
		}
	}
}

func (ctx *resolutionContext) drawDeckCard() (models.SpecialCardID, bool) {
	if ctx.state.SpecialDeck == nil {
		return "", false
	}
	if len(ctx.state.SpecialDeck.DrawPile) == 0 {
		if len(ctx.state.SpecialDeck.Discard) == 0 {
			return "", false
		}
		ctx.state.SpecialDeck.DrawPile = append([]models.SpecialCardID(nil), ctx.state.SpecialDeck.Discard...)
		ctx.state.SpecialDeck.Discard = []models.SpecialCardID{}
		ctx.specialReshuffles++
		shuffleSpecialIDs(newReshuffleRNG(ctx.state.Seed, ctx.state.Turn, ctx.specialReshuffles), ctx.state.SpecialDeck.DrawPile)
	}
	cardID := ctx.state.SpecialDeck.DrawPile[0]
	ctx.state.SpecialDeck.DrawPile = ctx.state.SpecialDeck.DrawPile[1:]
	return cardID, true
}

func (ctx *resolutionContext) programCalamity(cardID models.SpecialCardID, kind models.CardKind) bool {
	if ctx.state.SpecialDeck == nil || len(ctx.state.Regions) == 0 {
		return false
	}
	year := ctx.state.Year() + 1
	augury := ctx.state.Auguries[year]
	if augury.Year == 0 {
		augury.Year = year
		slots := ctx.balance.SpecialOrders.CalamitySlotsFor(len(ctx.state.Players))
		augury.Capacities = map[models.Season]int{
			models.SeasonSpring: slots,
			models.SeasonSummer: slots,
			models.SeasonAutumn: slots,
		}
		augury.Calamities = []models.Calamity{}
	}
	counts := map[models.Season]int{}
	for _, calamity := range augury.Calamities {
		counts[calamity.Season]++
	}
	// The season is drawn at random among those that still have a free slot,
	// so the first calamities of a winter do not always fall in spring.
	free := make([]models.Season, 0, 3)
	for _, candidate := range []models.Season{models.SeasonSpring, models.SeasonSummer, models.SeasonAutumn} {
		if counts[candidate] < augury.Capacities[candidate] {
			free = append(free, candidate)
		}
	}
	if len(free) == 0 {
		return false
	}
	season := free[newCalamitySeasonRNG(ctx.state.Seed, ctx.state.Turn, cardID).IntN(len(free))]
	seeds := make([]models.TerritoryID, len(ctx.state.Regions))
	for index, region := range ctx.state.Regions {
		seeds[index] = region.Seed
	}
	sort.Slice(seeds, func(i, j int) bool { return seeds[i] < seeds[j] })
	regionRNG := newCalamityRegionRNG(ctx.state.Seed, ctx.state.Turn, cardID)
	regionSeed, bent := ctx.ritualRegion(kind, season, augury.Calamities, seeds, regionRNG, seeds[regionRNG.IntN(len(seeds))])
	augury.Calamities = append(augury.Calamities, models.Calamity{CardID: cardID, Kind: kind, Year: year, Season: season, RegionSeed: regionSeed, Ritual: bent})
	ctx.state.Auguries[year] = augury
	ctx.events = append(ctx.events, Event{Type: EventTypeCalamityScheduled, Phase: winterPhase, CardID: cardID, CardKind: kind, RegionSeed: regionSeed, Season: season, Year: year, Ritual: bent})
	return true
}

func newReshuffleRNG(seed string, turn, count int) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|special-reshuffle|%d|%d", seed, turn, count)))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}

func newCalamityRegionRNG(seed string, turn int, cardID models.SpecialCardID) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|calamity-region|%d|%s", seed, turn, cardID)))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}

func newCalamitySeasonRNG(seed string, turn int, cardID models.SpecialCardID) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|calamity-season|%d|%s", seed, turn, cardID)))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}

func shuffleSpecialIDs(rng *rand.Rand, values []models.SpecialCardID) {
	for index := len(values) - 1; index > 0; index-- {
		swap := rng.IntN(index + 1)
		values[index], values[swap] = values[swap], values[index]
	}
}
