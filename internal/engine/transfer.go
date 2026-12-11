package engine

import (
	"maps"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// assessTransfer checks the destination of an action-turn transfer sent by an
// army of senderID standing on sourceID, on the control and the positions of
// the start of the turn (economie.md, "Transfert de ressources"). The
// destination is a castle, village or supply depot, or the cell of an army
// of another owner; it is in range when the sender's grid reaches it within
// supply_range. A destination held by another player is also in range when
// that player's grid reaches it and the two grids come within supply_range of
// each other. It returns the intent (without path nor sender army) and the
// reason the order is invalid, "" when it is valid, and the cells within range.
func (ctx *resolutionContext) assessTransfer(senderID models.PlayerID, sourceID, targetID models.TerritoryID) (transferIntent, string, map[models.TerritoryID]int) {
	intent := transferIntent{sourceID: sourceID, targetID: targetID}
	if targetArmy := ctx.startArmyAt(targetID); targetArmy != nil {
		if targetArmy.OwnerID == senderID {
			return intent, "invalid_transfer_destination", nil
		}
		intent.recipientArmyID = targetArmy.ID
		if targetArmy.OwnerID != models.NeutralPlayerID {
			if !PlayerAlive(ctx.state, targetArmy.OwnerID) {
				return intent, "invalid_transfer_destination", nil
			}
			intent.recipientPlayer = targetArmy.OwnerID
		}
	} else {
		infrastructure := ctx.infrastructureAt(targetID)
		if infrastructure == nil || !(ctx.state.IsActiveSettlement(*infrastructure) || infrastructure.Type == models.InfraTypeSupplyDepot) {
			return intent, "invalid_transfer_destination", nil
		}
		if controllerID, controlled := ctx.controllerAtStart(targetID); controlled {
			if controllerID == senderID || !PlayerAlive(ctx.state, controllerID) {
				return intent, "invalid_transfer_destination", nil
			}
			intent.recipientPlayer = controllerID
		}
	}

	reach := ctx.rangeReach(ctx.gridNodes(senderID))
	_, inRange := reach[targetID]
	if intent.recipientPlayer != "" {
		receiverNodes := ctx.gridNodes(intent.recipientPlayer)
		receiverReach := ctx.rangeReach(receiverNodes)
		if _, reached := receiverReach[targetID]; reached && gridsTouch(reach, receiverNodes) {
			maps.Copy(reach, receiverReach)
			inRange = true
		}
	}
	if !inRange {
		return intent, "transfer_out_of_range", reach
	}
	return intent, "", reach
}

// gridsTouch reports whether the grid whose nodes are given comes within
// supply_range of the grid that reach covers.
func gridsTouch(reach map[models.TerritoryID]int, nodes []models.TerritoryID) bool {
	return slices.ContainsFunc(nodes, func(nodeID models.TerritoryID) bool {
		_, close := reach[nodeID]
		return close
	})
}

// TransferRouter gives the route of transfer orders on a game, over the whole
// support graph, armies ignored, on the control of the game as it stands. It
// builds its resolution context, a copy of the game, once and only when a
// transfer order shows up, and reuses it for every list of orders.
type TransferRouter struct {
	game    *models.GameState
	balance assetgen.Balance
	ctx     *resolutionContext
}

func NewTransferRouter(game *models.GameState, balance assetgen.Balance) *TransferRouter {
	return &TransferRouter{game: game, balance: balance}
}

// Paths returns, per order of orders sent by ownerID, the cells from its
// position to its destination (nil for the other orders and for a destination
// no route leads to), or nil when orders holds no transfer.
func (router *TransferRouter) Paths(ownerID models.PlayerID, orders []models.Order) [][]models.TerritoryID {
	var paths [][]models.TerritoryID
	for index, order := range orders {
		if order.Type != models.OrderTypeTransfer || len(order.TargetIDs) != 1 {
			continue
		}
		if router.ctx == nil {
			router.ctx = newResolutionContext(cloneGameState(router.game), router.balance)
		}
		if paths == nil {
			paths = make([][]models.TerritoryID, len(orders))
		}
		paths[index] = router.ctx.transferRoute(order.PositionID, order.TargetIDs[0], ownerID)
	}
	return paths
}

// gridNodes lists, sorted, the nodes of every grid of ownerID at the start of
// the turn.
func (ctx *resolutionContext) gridNodes(ownerID models.PlayerID) []models.TerritoryID {
	nodes := make([]models.TerritoryID, 0)
	for _, grid := range ctx.playerGrids(ownerID, ctx.controllerAtStart) {
		nodes = append(nodes, grid.nodes...)
	}
	sortTerritoryIDs(nodes)
	return nodes
}

// interceptionCell returns the first cell of the path after the sender that
// holds an army owned by neither the sender nor the receiver, on the positions
// reached once the maneuvers are settled, or "" when the stock gets through.
func (ctx *resolutionContext) interceptionCell(intent *transferIntent, senderID models.PlayerID) models.TerritoryID {
	if cells := ctx.interceptionCells(intent.path, senderID, intent); len(cells) != 0 {
		return cells[0]
	}
	return ""
}

// interceptionCells lists, in path order, the cells after the sender that hold
// an army owned by neither the sender nor the receiver. The army the transfer
// is addressed to is the receiver's, a neutral one included.
func (ctx *resolutionContext) interceptionCells(path []models.TerritoryID, senderID models.PlayerID, intent *transferIntent) []models.TerritoryID {
	cells := make([]models.TerritoryID, 0)
	for _, cellID := range path[min(1, len(path)):] {
		army := ctx.currentArmyAt(cellID)
		if army == nil || army.OwnerID == senderID || army.OwnerID == intent.recipientPlayer {
			continue
		}
		if intent.recipientArmyID != "" && army.ID == intent.recipientArmyID {
			continue
		}
		cells = append(cells, cellID)
	}
	return cells
}

// executeTransfers resolves the transfers once the combats, retreats and
// maneuvers are settled: a sender that was dislodged has already failed. The
// stock goes to the target, or is laid on the first cell of the path held by
// an army that is neither the sender's nor the receiver's.
func executeTransfers(ctx *resolutionContext) {
	for _, armyID := range sortedArmyMap(ctx.records) {
		record := ctx.records[armyID]
		if record.outcome != "" || record.order.Type != models.OrderTypeTransfer {
			continue
		}
		army := ctx.armiesByID[armyID]
		if army == nil {
			record.fail("army_destroyed")
			continue
		}
		intent := ctx.transfers[armyID]
		if intent == nil {
			record.invalidate("invalid_transfer_destination")
			continue
		}
		if ctx.famished[army.ID] {
			record.fail("famished_sender")
			continue
		}
		if record.order.Amount > armyCost(army.Size, ctx.balance.CostBase) {
			record.invalidate("transfer_over_capacity")
			continue
		}
		sourceState := ctx.state.TerritoryStates[intent.sourceID]
		if sourceState.Resources == 0 {
			record.fail("insufficient_resources")
			continue
		}
		amount := record.order.Amount
		partial := false
		if sourceState.Resources < amount {
			if record.order.Liaison != models.LiaisonModeLoop {
				record.fail("insufficient_resources")
				continue
			}
			amount = sourceState.Resources
			partial = true
		}
		sourceState.Resources -= amount
		ctx.state.TerritoryStates[intent.sourceID] = sourceState

		dropID := intent.targetID
		var interceptor *models.Army
		interceptedAt := ctx.interceptionCell(intent, army.OwnerID)
		if interceptedAt != "" {
			dropID = interceptedAt
			interceptor = ctx.currentArmyAt(interceptedAt)
		}
		dropState := ctx.state.TerritoryStates[dropID]
		dropState.Resources += amount
		ctx.state.TerritoryStates[dropID] = dropState

		record.outcome = OutcomeSuccess
		record.reason = "transferred"
		switch {
		case interceptedAt != "":
			record.reason = "transferred_intercepted"
		case partial:
			record.reason = "transferred_partially"
		}
		event := Event{
			Type:           EventTypeTransfer,
			Phase:          4,
			ArmyID:         army.ID,
			OtherArmyID:    intent.recipientArmyID,
			ChainID:        record.chainID,
			OrderID:        record.order.ID,
			OrderType:      record.order.Type,
			OwnerID:        army.OwnerID,
			SourceID:       intent.sourceID,
			TargetID:       intent.targetID,
			InterceptedAt:  interceptedAt,
			ResourceAmount: amount,
			Partial:        partial,
			Outcome:        OutcomeSuccess,
			Reason:         record.reason,

			RecipientPlayerID: intent.recipientPlayer,
		}
		if interceptor != nil {
			event.InterceptorArmyID, event.InterceptorOwnerID = interceptor.ID, interceptor.OwnerID
		}
		ctx.events = append(ctx.events, event)
	}
}
