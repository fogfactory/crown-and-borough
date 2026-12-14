package engine

import (
	"slices"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// supplyGrid is one connected set of a player's supply nodes (economie.md,
// "Grille de ravitaillement"). nodes are the castles, active villages, supply
// depots and the capital of the owner, sorted by territory id: the sources of
// the grid. An army is never a node. Two nodes are linked when a chain of
// passable territories (the ones the owner controls and the ones nobody
// controls or occupies) at most supply_range steps long joins them; links
// holds the shortest such chain of each linked pair. cells are the nodes and the
// territories of the owner on those chains, sorted.
type supplyGrid struct {
	ownerID models.PlayerID
	cells   []models.TerritoryID
	nodes   []models.TerritoryID
	links   []gridLink
}

// gridLink is the shortest chain joining the nodes a < b, endpoints included.
type gridLink struct {
	a, b models.TerritoryID
	path []models.TerritoryID
}

// gridCellKind classifies a territory for ownerID, armies apart: whether it
// links a grid (it belongs to the owner's fiefs or is its capital, or the owner
// controls it in view and nobody occupies it against that control) and whether
// it is a node of it (it carries the capital, an active castle or village, or a
// supply depot: a bare territory, one with a mill alone, or one an army stands
// on links but is no node). supply_range is the same from every node, so the
// kind of node carries no bonus.
func (ctx *resolutionContext) gridCellKind(territoryID models.TerritoryID, ownerID models.PlayerID, view controlView) (link, node bool) {
	infrastructure := ctx.infrastructureAt(territoryID)
	carriesNode := infrastructure != nil && (ctx.state.IsActiveSettlement(*infrastructure) || infrastructure.Type == models.InfraTypeSupplyDepot)
	if fief := ctx.fiefContaining(territoryID); fief != nil && fief.OwnerID == ownerID {
		return true, carriesNode
	}
	if capitalOwner, isCapital := ctx.capitalOwnerAt(territoryID); isCapital && capitalOwner == ownerID {
		return true, true
	}
	if controlledBy(view, ownerID, territoryID) && !occupiedAgainst(view, territoryID, ctx.currentArmyAt(territoryID)) {
		return true, carriesNode
	}
	return false, false
}

// gridPassable reports whether a supply chain of ownerID crosses territoryID:
// the territories the owner controls, and the ones nobody controls or
// occupies. A territory controlled by another player, or occupied by an army
// that is not the owner's (another player's or a neutral one), is not. With
// ghost, armies are ignored: the territory is judged as if no enemy army stood
// on it.
func (ctx *resolutionContext) gridPassable(territoryID models.TerritoryID, ownerID models.PlayerID, view controlView, ghost bool) bool {
	army := ctx.currentArmyAt(territoryID)
	enemy := army != nil && army.OwnerID != ownerID
	if link, _ := ctx.gridCellKind(territoryID, ownerID, view); link {
		return ghost || !enemy
	}
	if ghost {
		_, anchored := ctx.anchorOwner(territoryID)
		_, controlled := view(territoryID)
		return !anchored && (!controlled || enemy)
	}
	_, controlled := view(territoryID)
	return !controlled && army == nil
}

// gridNodeState reports whether a territory is a supply node of ownerID in
// view, and whether an enemy army occupies the node (it stays a node of the
// owner, out of every grid).
func (ctx *resolutionContext) gridNodeState(territoryID models.TerritoryID, ownerID models.PlayerID, view controlView) (node, cut bool) {
	_, node = ctx.gridCellKind(territoryID, ownerID, view)
	if army := ctx.currentArmyAt(territoryID); node && army != nil && army.OwnerID != ownerID {
		return false, true
	}
	return node, false
}

// playerGrids splits the supply nodes of ownerID, as controlled in view, into
// grids. A node alone is a grid of one node. Grids are sorted by their
// smallest territory id.
func (ctx *resolutionContext) playerGrids(ownerID models.PlayerID, view controlView) []supplyGrid {
	return ctx.buildGrids(ownerID, view, false)
}

// buildGrids is playerGrids; with ghost the enemy armies are ignored, which
// gives the grids as they would be without them.
func (ctx *resolutionContext) buildGrids(ownerID models.PlayerID, view controlView, ghost bool) []supplyGrid {
	var nodes []models.TerritoryID
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		node, cut := ctx.gridNodeState(territoryID, ownerID, view)
		if node || (ghost && cut) {
			nodes = append(nodes, territoryID)
		}
	}
	isNode := make(map[models.TerritoryID]bool, len(nodes))
	for _, nodeID := range nodes {
		isNode[nodeID] = true
	}
	passable := func(territoryID models.TerritoryID) bool {
		return isNode[territoryID] || ctx.gridPassable(territoryID, ownerID, view, ghost)
	}

	var links []gridLink
	for _, startID := range nodes {
		chains := ctx.shortestChains(startID, passable, func(territoryID models.TerritoryID) bool { return true }, func(territoryID models.TerritoryID) bool { return isNode[territoryID] })
		for _, endID := range nodes {
			if startID < endID {
				for _, path := range chains[endID] {
					links = append(links, gridLink{a: startID, b: endID, path: path})
				}
			}
		}
	}

	component := make(map[models.TerritoryID]models.TerritoryID, len(nodes))
	var root func(models.TerritoryID) models.TerritoryID
	root = func(nodeID models.TerritoryID) models.TerritoryID {
		if component[nodeID] == nodeID {
			return nodeID
		}
		component[nodeID] = root(component[nodeID])
		return component[nodeID]
	}
	for _, nodeID := range nodes {
		component[nodeID] = nodeID
	}
	for _, link := range links {
		if from, to := root(link.a), root(link.b); from != to {
			if to < from {
				from, to = to, from
			}
			component[to] = from
		}
	}
	byRoot := make(map[models.TerritoryID]*supplyGrid)
	var roots []models.TerritoryID
	for _, nodeID := range nodes {
		rootID := root(nodeID)
		if byRoot[rootID] == nil {
			byRoot[rootID] = &supplyGrid{ownerID: ownerID}
			roots = append(roots, rootID)
		}
		grid := byRoot[rootID]
		grid.nodes = append(grid.nodes, nodeID)
	}
	for _, link := range links {
		grid := byRoot[root(link.a)]
		grid.links = append(grid.links, link)
	}
	grids := make([]supplyGrid, 0, len(roots))
	for _, rootID := range roots {
		grid := byRoot[rootID]
		cells := make(map[models.TerritoryID]bool)
		for _, nodeID := range grid.nodes {
			cells[nodeID] = true
		}
		for _, link := range grid.links {
			for _, cellID := range link.path {
				if own, _ := ctx.gridCellKind(cellID, ownerID, view); own {
					cells[cellID] = true
				}
			}
		}
		grid.cells = sortedTerritoryMap(cells)
		grids = append(grids, *grid)
	}
	sort.SliceStable(grids, func(i, j int) bool { return grids[i].nodes[0] < grids[j].nodes[0] })
	return grids
}

// shortestChains lists, for each territory within supply_range steps of
// startID, all its shortest chains from startID (in id order), crossing only the territories passable accepts; a territory that
// expands rejects is reached but not crossed (startID always is). Chains are
// only built for the territories wanted accepts: the callers read the ends
// that are nodes, and every shortest chain of a cell is costly to enumerate.
func (ctx *resolutionContext) shortestChains(startID models.TerritoryID, passable, expands, wanted func(models.TerritoryID) bool) map[models.TerritoryID][][]models.TerritoryID {
	parents := map[models.TerritoryID][]models.TerritoryID{startID: nil}
	depth := map[models.TerritoryID]int{startID: 0}
	queue := []models.TerritoryID{startID}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if depth[current] >= ctx.balance.SupplyRange || (current != startID && !expands(current)) {
			continue
		}
		for _, neighborID := range ctx.sortedNeighbors(current) {
			if !passable(neighborID) {
				continue
			}
			if known, seen := depth[neighborID]; seen {
				if known == depth[current]+1 {
					parents[neighborID] = append(parents[neighborID], current)
				}
				continue
			}
			depth[neighborID] = depth[current] + 1
			parents[neighborID] = []models.TerritoryID{current}
			queue = append(queue, neighborID)
		}
	}
	var chainsTo func(territoryID models.TerritoryID) [][]models.TerritoryID
	chainsTo = func(territoryID models.TerritoryID) [][]models.TerritoryID {
		if territoryID == startID {
			return [][]models.TerritoryID{{startID}}
		}
		var chains [][]models.TerritoryID
		for _, parentID := range parents[territoryID] {
			for _, chain := range chainsTo(parentID) {
				chains = append(chains, append(slices.Clone(chain), territoryID))
			}
		}
		return chains
	}
	result := make(map[models.TerritoryID][][]models.TerritoryID, len(depth))
	for territoryID := range depth {
		if territoryID != startID && wanted(territoryID) {
			result[territoryID] = chainsTo(territoryID)
		}
	}
	return result
}

// gridCut is a territory an enemy army stands on that a supply chain of the
// owner would cross but for that army (or a node it occupies), with the cells
// next to it on those chains.
type gridCut struct {
	cell      models.TerritoryID
	neighbors []models.TerritoryID
}

// gridCuts lists, sorted by territory, the territories an enemy army (any army
// of another owner) keeps a supply chain of ownerID from crossing, read on the
// current control.
func (ctx *resolutionContext) gridCuts(ownerID models.PlayerID) []gridCut {
	neighbors := make(map[models.TerritoryID][]models.TerritoryID)
	blocked := func(cellID models.TerritoryID) bool {
		army := ctx.currentArmyAt(cellID)
		return army != nil && army.OwnerID != ownerID
	}
	for _, grid := range ctx.buildGrids(ownerID, ctx.controllerNow, true) {
		for _, nodeID := range grid.nodes {
			if _, known := neighbors[nodeID]; !known && blocked(nodeID) {
				neighbors[nodeID] = nil
			}
		}
		for _, link := range grid.links {
			for index, cellID := range link.path {
				if !blocked(cellID) {
					continue
				}
				if _, known := neighbors[cellID]; !known {
					neighbors[cellID] = nil
				}
				for _, next := range []int{index - 1, index + 1} {
					if next >= 0 && next < len(link.path) && !slices.Contains(neighbors[cellID], link.path[next]) {
						neighbors[cellID] = append(neighbors[cellID], link.path[next])
					}
				}
			}
		}
	}
	cuts := make([]gridCut, 0, len(neighbors))
	for _, cellID := range sortedTerritoryMap(neighbors) {
		sortTerritoryIDs(neighbors[cellID])
		cuts = append(cuts, gridCut{cell: cellID, neighbors: neighbors[cellID]})
	}
	return cuts
}

// gridCoverage returns the distance from the nearest node of grid to every
// cell within supply_range of it (multi-source BFS), under the cutting rule of
// the grid links: see coverageBFS. view is the control the caller reads.
func (ctx *resolutionContext) gridCoverage(grid supplyGrid, ownerID models.PlayerID, view controlView) map[models.TerritoryID]int {
	return ctx.coverageBFS(grid.nodes, ownerID, view, false)
}

// coverageBFS is the multi-source breadth-first search from sources, out to
// supply_range, of the cells the supply of ownerID reaches. The flux crosses
// the cells the owner controls in view and the ones nobody controls or
// occupies (gridPassable); a cell controlled by another player is reached but
// not crossed, and a cell occupied by an army that is not the owner's is neither
// reached nor crossed. With ghost the armies are ignored, as in the ghost grids.
func (ctx *resolutionContext) coverageBFS(sources []models.TerritoryID, ownerID models.PlayerID, view controlView, ghost bool) map[models.TerritoryID]int {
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
			if _, seen := distance[neighborID]; seen {
				continue
			}
			if army := ctx.currentArmyAt(neighborID); !ghost && army != nil && army.OwnerID != ownerID {
				continue
			}
			distance[neighborID] = distance[current] + 1
			if ctx.gridPassable(neighborID, ownerID, view, ghost) {
				queue = append(queue, neighborID)
			}
		}
	}
	return distance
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

// gridOrderFrom lists the nodes of grid other than start by increasing
// distance from start along the links of the grid (a link is as long as its
// chain), trigram tie-break within one distance.
func (ctx *resolutionContext) gridOrderFrom(grid supplyGrid, start models.TerritoryID) []models.TerritoryID {
	distance := map[models.TerritoryID]int{start: 0}
	for settled := false; !settled; {
		settled = true
		for _, link := range grid.links {
			length := len(link.path) - 1
			for _, ends := range [][2]models.TerritoryID{{link.a, link.b}, {link.b, link.a}} {
				if known, reached := distance[ends[0]]; reached {
					if current, seen := distance[ends[1]]; !seen || known+length < current {
						distance[ends[1]] = known + length
						settled = false
					}
				}
			}
		}
	}
	order := make([]models.TerritoryID, 0, len(grid.nodes))
	for _, nodeID := range grid.nodes {
		if _, reached := distance[nodeID]; reached && nodeID != start {
			order = append(order, nodeID)
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		if distance[order[i]] != distance[order[j]] {
			return distance[order[i]] < distance[order[j]]
		}
		return order[i] < order[j]
	})
	return order
}
