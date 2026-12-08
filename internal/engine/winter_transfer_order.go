package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

type transferOrder struct{ order models.WinterOrder }

func (order transferOrder) Apply(ctx *ExecutionContext) {
	resolution := ctx.resolution
	playerID := ctx.playerID
	winterOrder := order.order
	if !resolution.territoryExists(winterOrder.SourceID) || !resolution.territoryExists(winterOrder.TargetID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "unknown_territory")
		return
	}
	if winterOrder.SourceID == winterOrder.TargetID {
		resolution.rejectWinterOrder(playerID, winterOrder, "transfer_same_territory")
		return
	}
	if winterOrder.Amount < 1 {
		resolution.rejectWinterOrder(playerID, winterOrder, "invalid_transfer_amount")
		return
	}
	if !resolution.controlsTerritory(playerID, winterOrder.SourceID) || !resolution.hasSettlement(winterOrder.SourceID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "transfer_source_not_settlement")
		return
	}
	if resolution.rejectIfOccupied(playerID, winterOrder, winterOrder.SourceID) {
		return
	}
	targetControllerID, targetControlled := resolution.controllerAtStart(winterOrder.TargetID)
	if !targetControlled || targetControllerID == playerID || !PlayerAlive(resolution.state, targetControllerID) || !resolution.hasActiveSettlement(winterOrder.TargetID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "transfer_target_not_settlement")
		return
	}
	spent, debits, paid := resolution.payWinterCost(playerID, winterOrder.SourceID, winterOrder.Amount)
	if !paid {
		resolution.rejectWinterOrder(playerID, winterOrder, "insufficient_resources")
		return
	}
	resolution.pendingGifts = append(resolution.pendingGifts, pendingGift{targetID: winterOrder.TargetID, amount: winterOrder.Amount})
	orderCopy := winterOrder
	resolution.events = append(resolution.events, Event{
		Type:           EventTypeTransfer,
		Phase:          winterPhase,
		OwnerID:        playerID,
		OrderID:        winterOrder.ID,
		SourceID:       winterOrder.SourceID,
		TargetID:       winterOrder.TargetID,
		ResourceAmount: winterOrder.Amount,
		ResourceSpent:  spent,
		Debits:         debits,
		Outcome:        OutcomeSuccess,
		WinterOrder:    &orderCopy,
	})
}

// creditPendingGifts lands the credits of the winter G orders, once all of them
// have been debited.
func (ctx *resolutionContext) creditPendingGifts() {
	for _, gift := range ctx.pendingGifts {
		territoryState := ctx.state.TerritoryStates[gift.targetID]
		territoryState.Resources += gift.amount
		ctx.state.TerritoryStates[gift.targetID] = territoryState
	}
	ctx.pendingGifts = nil
}
