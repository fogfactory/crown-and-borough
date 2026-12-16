package engine

import (
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// buyCardinalOrder is N C NNN [R]: the player bids R to promote its bishop NNN
// to cardinal (specs/religieux.md § Nomination et achat d'un cardinal). R is
// at least religion.cardinal_cost and defaults to it. It is a management order
// (stage 2) that only files a bid: the bids are ranked after the gifts and
// before every other management order (resolveCardinalBids), the winners pay
// their own bid and the title is conferred at the investiture. A failed bid
// costs nothing, so its R remain available to the other orders. Cardinals
// obtained by card have their own cap, the number of cardinal cards. A player
// files at most one bid per winter (cardinal_bid_limit).
type buyCardinalOrder struct{ order models.WinterOrder }

// cardinalBid is a filed bid for the cardinal title of a bishop.
type cardinalBid struct {
	playerID models.PlayerID
	noble    models.NobleID
	amount   int
	order    models.WinterOrder
}

func (order buyCardinalOrder) Apply(ctx *ExecutionContext) {
	resolution := ctx.resolution
	playerID := ctx.playerID
	winterOrder := order.order
	nobleID, exists := resolution.noblesByCode[winterOrder.NobleCode]
	noble := resolution.noblesByID[nobleID]
	if !exists || noble == nil {
		resolution.rejectWinterOrder(playerID, winterOrder, "unknown_noble")
		return
	}
	if noble.OwnerID != playerID {
		resolution.rejectWinterOrder(playerID, winterOrder, "noble_not_owned")
		return
	}
	// An excommunicated noble holds no title (stage 1 strips it), so a
	// purchase on it fails here without any payment.
	if !resolution.state.IsBishop(noble.ID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "cardinal_requires_bishop")
		return
	}
	if resolution.hasCardinalPending(noble.ID) || resolution.state.IsCardinal(noble.ID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "already_cardinal")
		return
	}
	if slices.ContainsFunc(resolution.cardinalBids, func(bid cardinalBid) bool { return bid.playerID == playerID }) {
		resolution.rejectWinterOrder(playerID, winterOrder, "cardinal_bid_limit")
		return
	}
	if PurchasedCardinals(resolution.state) >= CardinalPurchaseCap(resolution.state, resolution.balance) {
		resolution.rejectWinterOrder(playerID, winterOrder, "cardinal_cap_reached")
		return
	}
	price := resolution.balance.Religion.CardinalCost
	amount := winterOrder.Amount
	if amount == 0 {
		amount = price
	}
	if amount < price {
		resolution.rejectWinterOrder(playerID, winterOrder, "bid_below_price")
		return
	}
	resolution.cardinalBids = append(resolution.cardinalBids, cardinalBid{
		playerID: playerID, noble: noble.ID, amount: amount, order: winterOrder,
	})
}

// resolveCardinalBids ranks the bids filed at stage 2, before the other
// management orders spend. A player files at most one bid per winter. A bid
// the player cannot afford is rejected first. The highest bids win the free
// places under the purchase cap and their holders pay their own bid; a tie
// that straddles the last place makes every tied bid fail, without payment,
// and leaves the remaining places vacant. Bids with no contention all succeed.
func (ctx *resolutionContext) resolveCardinalBids() {
	bids := ctx.cardinalBids
	ctx.cardinalBids = nil
	affordable := make([]cardinalBid, 0, len(bids))
	for _, bid := range bids {
		stock := 0
		for _, sourceID := range ctx.winterPaymentSources(bid.playerID, ctx.cardinalPayFrom(bid.playerID, ctx.noblesByID[bid.noble]), false) {
			stock += ctx.state.TerritoryStates[sourceID].Resources
		}
		if bid.amount > stock {
			ctx.rejectWinterOrder(bid.playerID, bid.order, "insufficient_resources")
			continue
		}
		affordable = append(affordable, bid)
	}
	slices.SortStableFunc(affordable, func(a, b cardinalBid) int { return b.amount - a.amount })
	places := CardinalPurchaseCap(ctx.state, ctx.balance) - PurchasedCardinals(ctx.state)
	for start := 0; start < len(affordable); {
		end := start
		for end < len(affordable) && affordable[end].amount == affordable[start].amount {
			end++
		}
		group := affordable[start:end]
		if len(group) <= places {
			for _, bid := range group {
				ctx.winCardinalBid(bid)
			}
			places -= len(group)
			start = end
			continue
		}
		// A tie over the last places, or no place left, stops the ranking:
		// every remaining bid fails and the places left stay vacant.
		for _, bid := range affordable[start:] {
			reason := "cardinal_outbid"
			if places > 0 && bid.amount == group[0].amount {
				reason = "cardinal_bid_tied"
			}
			ctx.rejectWinterOrder(bid.playerID, bid.order, reason)
		}
		return
	}
}

func (ctx *resolutionContext) cardinalPayFrom(playerID models.PlayerID, noble *models.Noble) models.TerritoryID {
	if capitalID, _, hasCapital := ctx.capitalTerritory(playerID); hasCapital {
		return capitalID
	}
	return noble.LocationID
}

// winCardinalBid takes the winning bid from the player's reserves and queues
// the promotion for the investiture.
func (ctx *resolutionContext) winCardinalBid(bid cardinalBid) {
	noble := ctx.noblesByID[bid.noble]
	// The bid was checked against the stock just before: nothing spends in
	// between, so the payment cannot fall short.
	spent, debits, _ := ctx.payWinterCost(bid.playerID, ctx.cardinalPayFrom(bid.playerID, noble), bid.amount)
	ctx.pendingCardinals = append(ctx.pendingCardinals, pendingCardinal{noble: noble.ID})
	ctx.events = append(ctx.events, Event{
		Type:          EventTypeCardinalPurchase,
		Phase:         winterPhase,
		OwnerID:       bid.playerID,
		OrderID:       bid.order.ID,
		NobleID:       noble.ID,
		NobleCode:     models.NobleCode(noble.Code),
		NobleName:     ctx.state.NobleDisplayName(*noble),
		ResourceSpent: spent,
		Debits:        debits,
	})
}

// pendingCardinal is a bishop whose cardinal title was bought this winter and
// is conferred at the investiture.
type pendingCardinal struct {
	noble models.NobleID
}

func (ctx *resolutionContext) hasCardinalPending(id models.NobleID) bool {
	return slices.ContainsFunc(ctx.pendingCardinals, func(pending pendingCardinal) bool { return pending.noble == id }) ||
		slices.ContainsFunc(ctx.cardinalBids, func(bid cardinalBid) bool { return bid.noble == id })
}

// playCardinalCard is D N XXX CAR: it plays a cardinal card of the noble deck
// on one of the player's own bishops (specs/religieux.md § Nomination et
// achat d'un cardinal). It is free; the number of cardinal cards in the deck
// is its cap. Like any dignity card it is played at any time: the noble is a
// cardinal at once, so it votes and counts in the elections of the same winter
// (only elected and bought titles wait for the investiture).
func (ctx *resolutionContext) playCardinalCard(playerID models.PlayerID, order models.WinterOrder, noble *models.Noble, handIndex int) {
	switch {
	case noble.OwnerID != playerID:
		ctx.rejectWinterOrder(playerID, order, "noble_not_owned")
		return
	case !ctx.state.IsBishop(noble.ID):
		ctx.rejectWinterOrder(playerID, order, "cardinal_requires_bishop")
		return
	case ctx.state.IsCardinal(noble.ID) || ctx.hasCardinalPending(noble.ID):
		ctx.rejectWinterOrder(playerID, order, "already_cardinal")
		return
	}
	ctx.consumeNobleCard(playerID, handIndex, noble.ID)
	noble.Dignities = append(noble.Dignities, models.DignityCardinal)
	ctx.state.Cardinals = append(ctx.state.Cardinals, noble.ID)
	ctx.events = append(ctx.events, Event{
		Type:      EventTypeDignity,
		Phase:     winterPhase,
		OwnerID:   playerID,
		OrderID:   order.ID,
		NobleID:   noble.ID,
		NobleCode: models.NobleCode(noble.Code),
		NobleName: ctx.state.NobleDisplayName(*noble),
		Dignity:   models.DignityCardinal,
	})
}

// excommunicate excommunicates a noble and takes the religious titles it holds.
// A cardinal obtained by card gives its card back to the discard pile; a
// purchased one frees its place under the purchase cap.
func (ctx *resolutionContext) excommunicate(excommunication models.Excommunication) {
	ctx.state.Excommunicate(excommunication)
	if noble := ctx.noblesByID[excommunication.Noble]; noble != nil && noble.Has(models.DignityCardinal) {
		ctx.removeDignity(noble, models.DignityCardinal)
	}
}

// investPurchasedCardinals confers the cardinal titles bought this winter. A
// noble that lost its bishopric or was excommunicated since gets nothing and
// the payment is not refunded (the stage order makes this case rare).
func (ctx *resolutionContext) investPurchasedCardinals() {
	pending := ctx.pendingCardinals
	ctx.pendingCardinals = nil
	for _, promotion := range pending {
		noble := ctx.noblesByID[promotion.noble]
		if noble == nil {
			continue
		}
		_, excommunicated := ctx.state.ExcommunicationOf(noble.ID)
		if excommunicated || !ctx.state.IsBishop(noble.ID) || ctx.state.IsCardinal(noble.ID) {
			continue
		}
		ctx.state.Cardinals = append(ctx.state.Cardinals, noble.ID)
		ctx.events = append(ctx.events, Event{
			Type:      EventTypeInvestiture,
			Phase:     winterPhase,
			OwnerID:   noble.OwnerID,
			NobleID:   noble.ID,
			NobleCode: models.NobleCode(noble.Code),
			NobleName: ctx.state.NobleDisplayName(*noble),
			Reason:    "cardinal",
		})
	}
}
