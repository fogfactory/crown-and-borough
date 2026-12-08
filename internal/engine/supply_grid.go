package engine

import (
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// supplyGrid is one connected set of a player's supply nodes (economie.md,
// "Grille de ravitaillement"). nodes is sorted by territory id. cutBy lists,
// sorted, the cells next to a node of the grid that would be nodes of the same
// player but for an enemy army standing on them.
type supplyGrid struct {
	ownerID models.PlayerID
	nodes   []models.TerritoryID
	cutBy   []models.TerritoryID
}

// gridNodeState classifies a territory for ownerID: whether it would be a
// supply node, and whether an enemy army (any army of another owner) cuts it.
// A node is a cell of one of the owner's fiefs, the owner's capital outside a
// fief, or an active castle, village or supply depot the owner controls in
// view and nobody occupies against it. supply_range is the same from every
// node, so the kind of node carries no bonus.
func (ctx *resolutionContext) gridNodeState(territoryID models.TerritoryID, ownerID models.PlayerID, view controlView) (node, cut bool) {
	army := ctx.currentArmyAt(territoryID)
	wouldBeNode := false
	if fief := ctx.fiefContaining(territoryID); fief != nil && fief.OwnerID == ownerID {
		wouldBeNode = true
	} else if capitalOwner, isCapital := ctx.capitalOwnerAt(territoryID); isCapital && capitalOwner == ownerID {
		wouldBeNode = true
	} else if infrastructure := ctx.infrastructureAt(territoryID); infrastructure != nil &&
		(ctx.state.IsActiveSettlement(*infrastructure) || infrastructure.Type == models.InfraTypeSupplyDepot) {
		wouldBeNode = controlledBy(view, ownerID, territoryID) && !occupiedAgainst(view, territoryID, army)
	}
	if !wouldBeNode {
		return false, false
	}
	if army != nil && army.OwnerID != ownerID {
		return false, true
	}
	return true, false
}

// gridCuts lists, sorted, the cells that would be supply nodes of ownerID but
// for an enemy army standing on them, read on the current control.
func (ctx *resolutionContext) gridCuts(ownerID models.PlayerID) []models.TerritoryID {
	var cuts []models.TerritoryID
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if _, cut := ctx.gridNodeState(territoryID, ownerID, ctx.controllerNow); cut {
			cuts = append(cuts, territoryID)
		}
	}
	return cuts
}

// playerGrids splits the supply nodes of ownerID, as controlled in view, into
// connected grids over the support graph. A node alone is a grid of one node.
// Grids are sorted by their smallest territory id.
func (ctx *resolutionContext) playerGrids(ownerID models.PlayerID, view controlView) []supplyGrid {
	var nodes []models.TerritoryID
	cuts := make(map[models.TerritoryID]bool)
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		node, cut := ctx.gridNodeState(territoryID, ownerID, view)
		switch {
		case node:
			nodes = append(nodes, territoryID)
		case cut:
			cuts[territoryID] = true
		}
	}

	grids := make([]supplyGrid, 0)
	for _, component := range ctx.connectedComponents(nodes) {
		grid := supplyGrid{ownerID: ownerID, nodes: component}
		cutSeen := make(map[models.TerritoryID]bool)
		for _, nodeID := range component {
			for _, neighborID := range ctx.sortedNeighbors(nodeID) {
				if cuts[neighborID] && !cutSeen[neighborID] {
					cutSeen[neighborID] = true
					grid.cutBy = append(grid.cutBy, neighborID)
				}
			}
		}
		sortTerritoryIDs(grid.cutBy)
		grids = append(grids, grid)
	}
	return grids
}

// connectedComponents splits cells, sorted by territory id, into the connected
// sets they form over the support graph. Each component is sorted by territory
// id, and the components by their smallest id.
func (ctx *resolutionContext) connectedComponents(sortedCells []models.TerritoryID) [][]models.TerritoryID {
	cells := make(map[models.TerritoryID]bool, len(sortedCells))
	for _, cellID := range sortedCells {
		cells[cellID] = true
	}
	components := make([][]models.TerritoryID, 0)
	visited := make(map[models.TerritoryID]bool, len(cells))
	for _, startID := range sortedCells {
		if visited[startID] {
			continue
		}
		component := []models.TerritoryID{}
		visited[startID] = true
		queue := []models.TerritoryID{startID}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			component = append(component, current)
			for _, neighborID := range ctx.sortedNeighbors(current) {
				if cells[neighborID] && !visited[neighborID] {
					visited[neighborID] = true
					queue = append(queue, neighborID)
				}
			}
		}
		sortTerritoryIDs(component)
		components = append(components, component)
	}
	return components
}

// gridCoverage returns the distance from the nearest node of grid to every
// cell within supply_range of it (multi-source BFS). The flux never enters a
// cell held by an army of another owner.
func (ctx *resolutionContext) gridCoverage(grid supplyGrid, ownerID models.PlayerID) map[models.TerritoryID]int {
	return ctx.rangeBFS(grid.nodes, func(territoryID models.TerritoryID) bool {
		army := ctx.currentArmyAt(territoryID)
		return army != nil && army.OwnerID != ownerID
	})
}

// supplyRoute returns a shortest path from from to to over the support graph
// that crosses no cell held by an army of another owner (the endpoints
// excepted), or nil when there is none. Among the shortest paths it prefers,
// step by step, cells that are grid nodes of ownerID (village, then castle,
// then any other node), then the smallest territory id.
func (ctx *resolutionContext) supplyRoute(from, to models.TerritoryID, ownerID models.PlayerID) []models.TerritoryID {
	return ctx.route(from, to, ownerID, true)
}

// transferRoute is supplyRoute over the whole support graph, armies ignored:
// an action-turn transfer picks its path before any army moves, and the armies
// found on it at resolution intercept the stock instead of blocking it.
//
// The node ranks of an owner are computed once per context: transfer routes
// are traced on the control of the start of the turn.
func (ctx *resolutionContext) transferRoute(from, to models.TerritoryID, ownerID models.PlayerID) []models.TerritoryID {
	ranks, cached := ctx.transferRanks[ownerID]
	if !cached {
		ranks = ctx.nodeRanks(ownerID)
		if ctx.transferRanks == nil {
			ctx.transferRanks = make(map[models.PlayerID]map[models.TerritoryID]int)
		}
		ctx.transferRanks[ownerID] = ranks
	}
	return ctx.routeRanked(from, to, ownerID, false, ranks)
}

func (ctx *resolutionContext) route(from, to models.TerritoryID, ownerID models.PlayerID, armiesBlock bool) []models.TerritoryID {
	return ctx.routeRanked(from, to, ownerID, armiesBlock, ctx.nodeRanks(ownerID))
}

// nodeRanks is the preference rank of each grid node of ownerID on the current
// control (see gridNodeRank). A caller tracing many routes for one owner on a
// board that does not change computes it once and uses routeRanked.
func (ctx *resolutionContext) nodeRanks(ownerID models.PlayerID) map[models.TerritoryID]int {
	return ctx.gridRanks(ctx.playerGrids(ownerID, ctx.controllerNow))
}

// gridRanks is the preference rank of each node of grids.
func (ctx *resolutionContext) gridRanks(grids []supplyGrid) map[models.TerritoryID]int {
	rank := make(map[models.TerritoryID]int)
	for _, grid := range grids {
		for _, nodeID := range grid.nodes {
			rank[nodeID] = ctx.gridNodeRank(nodeID)
		}
	}
	return rank
}

func (ctx *resolutionContext) routeRanked(from, to models.TerritoryID, ownerID models.PlayerID, armiesBlock bool, rank map[models.TerritoryID]int) []models.TerritoryID {
	if ctx.territoriesByID[from] == nil || ctx.territoriesByID[to] == nil {
		return nil
	}
	if from == to {
		return []models.TerritoryID{from}
	}
	passable := func(territoryID models.TerritoryID) bool {
		if !armiesBlock || territoryID == from || territoryID == to {
			return true
		}
		army := ctx.currentArmyAt(territoryID)
		return army == nil || army.OwnerID == ownerID
	}

	// Distance to the target, searched from it over the support edges, which
	// are symmetric (models.GameState.Validate), and stopped once from is
	// reached: every cell closer to the target than from is known by then.
	toTarget := map[models.TerritoryID]int{to: 0}
	queue := []models.TerritoryID{to}
	for len(queue) > 0 {
		if _, reached := toTarget[from]; reached {
			break
		}
		current := queue[0]
		queue = queue[1:]
		for _, neighborID := range ctx.sortedNeighbors(current) {
			if _, seen := toTarget[neighborID]; !seen && passable(neighborID) {
				toTarget[neighborID] = toTarget[current] + 1
				queue = append(queue, neighborID)
			}
		}
	}
	if _, reachable := toTarget[from]; !reachable {
		return nil
	}

	path := []models.TerritoryID{from}
	for current := from; current != to; {
		var best models.TerritoryID
		for _, neighborID := range ctx.sortedNeighbors(current) {
			distance, onRoute := toTarget[neighborID]
			if !onRoute || distance != toTarget[current]-1 || !passable(neighborID) {
				continue
			}
			if best == "" || rank[neighborID] > rank[best] {
				best = neighborID
			}
		}
		path = append(path, best)
		current = best
	}
	return path
}

// rangeReach returns the cells within supply_range of any of nodes over the
// support graph, with their distance, armies ignored: the reach of a transfer,
// which armies intercept rather than block.
func (ctx *resolutionContext) rangeReach(nodes []models.TerritoryID) map[models.TerritoryID]int {
	return ctx.rangeBFS(nodes, nil)
}

// rangeBFS is the multi-source breadth-first search over the support graph
// from sources, out to supply_range: the distance of every cell reached. The
// search never enters a cell blocked reports true (nil: none).
func (ctx *resolutionContext) rangeBFS(sources []models.TerritoryID, blocked func(models.TerritoryID) bool) map[models.TerritoryID]int {
	distance := make(map[models.TerritoryID]int, len(sources))
	queue := make([]models.TerritoryID, 0, len(sources))
	for _, sourceID := range sources {
		distance[sourceID] = 0
		queue = append(queue, sourceID)
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if distance[current] >= ctx.balance.SupplyRange {
			continue
		}
		for _, neighborID := range ctx.sortedNeighbors(current) {
			if _, seen := distance[neighborID]; seen || (blocked != nil && blocked(neighborID)) {
				continue
			}
			distance[neighborID] = distance[current] + 1
			queue = append(queue, neighborID)
		}
	}
	return distance
}

// gridNodeRank orders the grid nodes a supply route prefers: a village, then a
// castle, then any other node (fief cell or depot).
func (ctx *resolutionContext) gridNodeRank(territoryID models.TerritoryID) int {
	if infrastructure := ctx.infrastructureAt(territoryID); infrastructure != nil {
		switch infrastructure.Type {
		case models.InfraTypeVillage:
			return 3
		case models.InfraTypeCastle:
			return 2
		}
	}
	return 1
}

// gridOrderFrom lists the nodes of grid other than start in breadth-first
// order from start over the grid, trigram tie-break within one distance.
func (ctx *resolutionContext) gridOrderFrom(grid supplyGrid, start models.TerritoryID) []models.TerritoryID {
	inGrid := make(map[models.TerritoryID]bool, len(grid.nodes))
	for _, nodeID := range grid.nodes {
		inGrid[nodeID] = true
	}
	order := make([]models.TerritoryID, 0, len(grid.nodes))
	seen := map[models.TerritoryID]bool{start: true}
	for layer := []models.TerritoryID{start}; len(layer) > 0; {
		next := make([]models.TerritoryID, 0)
		for _, current := range layer {
			for _, neighborID := range ctx.sortedNeighbors(current) {
				if inGrid[neighborID] && !seen[neighborID] {
					seen[neighborID] = true
					next = append(next, neighborID)
				}
			}
		}
		sortTerritoryIDs(next)
		order = append(order, next...)
		layer = next
	}
	return order
}
