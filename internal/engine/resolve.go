package engine

import (
	"fmt"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// Resolve resolves supply and every current chain simultaneously. It validates
// and deep clones game before running its phases, so game is never mutated.
func Resolve(game *models.GameState, balance assetgen.Balance) (Resolution, error) {
	return ResolveWithDeckOrders(game, balance, nil)
}

func ResolveWithDeckOrders(game *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder) (Resolution, error) {
	return resolveFromControl(game, balance, deckOrders, nil, nil, nil)
}

// ResolveWithOrders is ResolveWithDeckOrders plus the character-card orders
// of the noble deck (R N, C N, D N), which can be played in any season and
// are applied before everything else resolves. A noble they bring into play
// takes part in the turn only from the next one.
func ResolveWithOrders(game *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder, cardOrders map[models.PlayerID][]models.WinterOrder) (Resolution, error) {
	return resolveFromControl(game, balance, deckOrders, cardOrders, nil, nil)
}

// isCharacterCardOrder tells the winter orders that play, draw or discard a card
// of the noble deck: they are the only ones accepted outside winter.
func isCharacterCardOrder(orderType models.WinterOrderType) bool {
	switch orderType {
	case models.WinterOrderTypeRecruitNoble, models.WinterOrderTypeClaim, models.WinterOrderTypeDignity,
		models.WinterOrderTypeDrawNoble, models.WinterOrderTypeDiscardNoble:
		return true
	}
	return false
}

// splitNobleDraws separates the noble draws (T N) from the other card orders.
func splitNobleDraws(cardOrders map[models.PlayerID][]models.WinterOrder) (others, draws map[models.PlayerID][]models.WinterOrder) {
	others = make(map[models.PlayerID][]models.WinterOrder, len(cardOrders))
	draws = make(map[models.PlayerID][]models.WinterOrder)
	for playerID, playerOrders := range cardOrders {
		for _, order := range playerOrders {
			if order.Type == models.WinterOrderTypeDrawNoble {
				draws[playerID] = append(draws[playerID], order)
			} else {
				others[playerID] = append(others[playerID], order)
			}
		}
		if _, kept := others[playerID]; !kept {
			others[playerID] = nil
		}
	}
	return others, draws
}

// applyNobleDraws plays the noble draws, once the cards played and discarded of
// the turn have left the hands.
func (ctx *resolutionContext) applyNobleDraws(draws map[models.PlayerID][]models.WinterOrder) {
	rng := newWinterRNG(ctx.state.Seed, ctx.state.Turn)
	for _, playerID := range sortedPlayerIDs(ctx.state.Players) {
		for _, order := range draws[playerID] {
			executeWinterOrder(ctx, playerID, order, rng)
		}
	}
}

// applyCharacterCardOrders plays the card orders on state, in player order
// then sheet order, and returns their events and the players who drew a noble
// card.
func applyCharacterCardOrders(state *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder, cardOrders map[models.PlayerID][]models.WinterOrder) ([]Event, map[models.PlayerID]bool, error) {
	if err := validateWinterPlayers(state, cardOrders); err != nil {
		return nil, nil, err
	}
	for _, playerOrders := range cardOrders {
		for _, order := range playerOrders {
			if !isCharacterCardOrder(order.Type) {
				return nil, nil, fmt.Errorf("engine: resolve: order %q cannot be played outside winter", order.Type)
			}
		}
	}
	ctx := newResolutionContext(state, balance)
	// The discards come first: they free the places a noble draw needs.
	discardDeckCards(ctx, deckOrders)
	firstNameRNG := newWinterRNG(state.Seed, state.Turn)
	for _, playerID := range sortedPlayerIDs(state.Players) {
		// The draw waits for the other card orders of the player: the cards
		// they play or discard free the places it needs.
		var draws []models.WinterOrder
		for _, order := range cardOrders[playerID] {
			if order.Type == models.WinterOrderTypeDrawNoble {
				draws = append(draws, order)
				continue
			}
			executeWinterOrder(ctx, playerID, order, firstNameRNG)
		}
		for _, order := range draws {
			executeWinterOrder(ctx, playerID, order, firstNameRNG)
		}
	}
	return ctx.events, ctx.nobleDraws, nil
}

// resolveFromControl is ResolveWithDeckOrders starting from an explicit
// control snapshot instead of the one derived from game (nil derives it, which
// is what every production caller wants). The adjudication corpus uses it to
// replay states that no derivation can produce, such as an empty castle still
// held by a player who has left, and so check that the phases resolve them
// exactly as they did when control was stored.
func resolveFromControl(game *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder, cardOrders map[models.PlayerID][]models.WinterOrder, startControl map[models.TerritoryID]models.PlayerID, modifiers map[models.ArmyID]ArmyModifier) (Resolution, error) {
	if game == nil {
		return Resolution{}, fmt.Errorf("engine: resolve: nil game state")
	}
	if err := game.Validate(); err != nil {
		return Resolution{}, fmt.Errorf("engine: resolve: invalid game state: %w", err)
	}
	if game.Season == models.SeasonWinter {
		return Resolution{}, fmt.Errorf("engine: resolve: winter state must use ResolveWinter")
	}
	if err := validateActionDeckOrders(game, balance, deckOrders); err != nil {
		return Resolution{}, err
	}
	if err := validateStoredChains(game); err != nil {
		return Resolution{}, err
	}
	state := cloneGameState(game)
	// The noble draws wait for the special cards played below: a card played
	// frees a place like a card discarded.
	cardOrders, draws := splitNobleDraws(cardOrders)
	if err := validateWinterPlayers(state, draws); err != nil {
		return Resolution{}, err
	}
	cardEvents, nobleDraws, err := applyCharacterCardOrders(state, balance, deckOrders, cardOrders)
	if err != nil {
		return Resolution{}, err
	}
	ctx := newResolutionContext(state, balance)
	ctx.modifiers = modifiers
	ctx.events = append(ctx.events, cardEvents...)
	ctx.nobleDraws = nobleDraws
	if startControl != nil {
		ctx.startControl = startControl
	}
	markPendingTaxWindowFiefs(ctx, deckOrders)
	resolveDeckOrders(ctx, deckOrders)
	// The hand is settled in this order: the discards and the plays above, the
	// random loss of the cards a gift put over the limit, the draws, and the
	// gifts of the turn, which arrive too late to be played or lost.
	ctx.purgeHandOverflow()
	ctx.applyNobleDraws(draws)
	ctx.refillHands()
	ctx.resolveGifts(deckOrders)
	resolveSeasonEffects(ctx)

	// Chains are attached before Resolve is called; this function only handles
	// the simultaneous resolution core.
	enumerateIntentions(ctx)
	enumerateRevoltAttacks(ctx)
	applyPendingTunnels(ctx)
	applyPendingAmbushes(ctx)
	applyPendingSlaughters(ctx)
	calculateSupports(ctx)
	if err := resolveContests(ctx); err != nil {
		return Resolution{}, err
	}
	if err := executeMovementsAndRetreats(ctx); err != nil {
		return Resolution{}, err
	}
	applyArrivalPlague(ctx)
	progressChainsAndControl(ctx)
	// Ravitaillement (territory income, rations, mills, famine) resolves last,
	// on the armies' post-combat, post-movement, post-control positions: an
	// army that flees into a source is fed there this same turn, a village
	// captured this turn already feeds from the moment it changes hands
	// (#208). Its famine penalty is never applied this same turn (an army
	// famished here fights at full strength until next turn, see
	// models.Army.Starving); the auto-pillage it can trigger may dissolve a
	// fief capital's castle, so what that dissolution unanchors is reported as
	// abandoned right after, against the control the turn settled on.
	resolveSupply(ctx)
	ctx.emitAbandonedControl(ctx.settledControl)
	if err := ctx.rebuildOccupancy(); err != nil {
		return Resolution{}, err
	}
	if err := state.Validate(); err != nil {
		return Resolution{}, fmt.Errorf("engine: resolve: invalid result: %w", err)
	}
	return Resolution{
		State:  state,
		Events: append([]Event(nil), ctx.events...),
	}, nil
}

// validateStoredChains checks that every stored chain passes the static
// validation it was received under. Execution relies on it and only checks
// world conditions, so a chain that does not is a corrupted state.
func validateStoredChains(game *models.GameState) error {
	for _, chain := range game.Chains {
		if validationErrors := orders.ValidateChain(game, chain); len(validationErrors) != 0 {
			return fmt.Errorf("engine: resolve: chain %q is statically invalid: %w", chain.ID, validationErrors[0])
		}
	}
	return nil
}
