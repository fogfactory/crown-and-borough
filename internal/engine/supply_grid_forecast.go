package engine

import (
	"slices"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// SupplyGridForecast is what the map layers draw for the next action turn, or
// the grids alone in winter (economie.md, "Couches de carte"): every player's grids, the cells an enemy
// army cuts out of them, where each mill sends its production and the supply
// lines of the armies. Like every ravitaillement forecast it assumes nothing
// moves before the resolution.
type SupplyGridForecast struct {
	Grids []SupplyGridLayer `json:"grids"`
	// Inactive lists the adjacent pairs of cells that carry no supply: the
	// cells of the grids of two players, or a cell of a grid and an
	// uncontrolled settlement.
	Inactive []SupplyLink           `json:"inactive"`
	Cuts     []SupplyCutLayer       `json:"cuts"`
	Mills    []MillDestinationLayer `json:"mills"`
	Lines    []SupplyLineLayer      `json:"lines"`
}

// SupplyGridLayer is one connected grid of a player: its nodes (castles,
// villages, supply depots, the capital), its cells (the nodes and the
// territories of the player on the chains that link them) and the links between
// nodes.
type SupplyGridLayer struct {
	Owner models.PlayerID      `json:"owner"`
	Nodes []models.TerritoryID `json:"nodes"`
	Cells []models.TerritoryID `json:"cells"`
	Links []SupplyLink         `json:"links"`
}

// SupplyLink joins two nodes of a grid, the smaller id first (an object, not a
// pair: the persisted state holds no nested array). Via lists the territories
// of the chain between them, in order from A to B.
type SupplyLink struct {
	A   models.TerritoryID   `json:"a"`
	B   models.TerritoryID   `json:"b"`
	Via []models.TerritoryID `json:"via,omitempty"`
}

// SupplyCutLayer is a cell that would belong to Owner's grid but for the army
// of By standing on it. Neighbors are the cells of Owner's grids adjacent to
// it: the links the army interrupts. IsNode tells that the cell carries a node
// of Owner (a castle, a village, a supply depot or the capital): it stays a
// node of Owner, cut off from every grid, and its stock is out of Owner's reach.
type SupplyCutLayer struct {
	Owner     models.PlayerID      `json:"owner"`
	Node      models.TerritoryID   `json:"node"`
	By        models.PlayerID      `json:"by"`
	IsNode    bool                 `json:"isNode"`
	Neighbors []models.TerritoryID `json:"neighbors"`
}

// MillDestinationLayer is the single destination of one mill's production.
type MillDestinationLayer struct {
	Mill        models.TerritoryID `json:"mill"`
	Destination models.TerritoryID `json:"destination"`
}

// SupplyDrawLayer is what an army takes from one stock and the route it
// travels.
type SupplyDrawLayer struct {
	Source models.TerritoryID   `json:"source"`
	Amount int                  `json:"amount"`
	Path   []models.TerritoryID `json:"path"`
}

// SupplyCutLine is a stock the army would reach if enemy armies were ignored
// but cannot with them: At is the cell held by an army of By that blocks Path,
// which runs from Source to the army.
type SupplyCutLine struct {
	Source models.TerritoryID   `json:"source"`
	At     models.TerritoryID   `json:"at"`
	By     models.PlayerID      `json:"by"`
	Path   []models.TerritoryID `json:"path"`
}

// SupplyLineLayer is the supply of one army: the stocks it draws from and the
// lines that an enemy army cuts.
type SupplyLineLayer struct {
	Owner models.PlayerID `json:"owner"`
	// Army is the territory the army stands on.
	Army models.TerritoryID `json:"army"`
	// Need is the rations the army asks of the grid, once its local rations
	// are counted; zero when they suffice, and then Draws holds a single
	// zero-amount draw on the nearest stock, if one is in reach.
	Need int `json:"need"`
	// Missing is the part of Need the stocks in reach cannot cover.
	Missing int               `json:"missing"`
	Draws   []SupplyDrawLayer `json:"draws"`
	Cuts    []SupplyCutLine   `json:"cuts"`
}

// gridLayer lists the nodes and the cells of grid and its links, reduced (see
// reduceLinks).
func (ctx *resolutionContext) gridLayer(grid supplyGrid) SupplyGridLayer {
	return SupplyGridLayer{
		Owner: grid.ownerID,
		Nodes: append([]models.TerritoryID{}, grid.nodes...),
		Cells: append([]models.TerritoryID{}, grid.cells...),
		Links: reduceLinks(grid.links, nil),
	}
}

// linkSegment is one step between two adjacent territories of a chain.
type linkSegment struct{ from, to models.TerritoryID }

func segmentOf(a, b models.TerritoryID) linkSegment {
	if b < a {
		a, b = b, a
	}
	return linkSegment{a, b}
}

// reduceLinks keeps the links that draw something new. A link whose chain is
// already covered by shorter ones (a chain through another node, or one that
// runs along shorter chains) or by the drawn segments in covered is left out,
// so lines never stack. Links are read from the shortest, then by node.
func reduceLinks(all []gridLink, covered map[linkSegment]bool) []SupplyLink {
	links := slices.Clone(all)
	sort.SliceStable(links, func(i, j int) bool {
		if len(links[i].path) != len(links[j].path) {
			return len(links[i].path) < len(links[j].path)
		}
		if links[i].a != links[j].a {
			return links[i].a < links[j].a
		}
		return links[i].b < links[j].b
	})
	if covered == nil {
		covered = make(map[linkSegment]bool)
	}
	kept := []SupplyLink{}
	for _, link := range links {
		fresh := false
		for index := 1; index < len(link.path); index++ {
			fresh = fresh || !covered[segmentOf(link.path[index-1], link.path[index])]
		}
		if !fresh {
			continue
		}
		for index := 1; index < len(link.path); index++ {
			covered[segmentOf(link.path[index-1], link.path[index])] = true
		}
		var via []models.TerritoryID
		if len(link.path) > 2 {
			via = slices.Clone(link.path[1 : len(link.path)-1])
		}
		kept = append(kept, SupplyLink{A: link.a, B: link.b, Via: via})
	}
	return kept
}

// addGridLayers adds the grids and the cuts of ownerID to layers.
func (ctx *resolutionContext) addGridLayers(layers *SupplyGridForecast, ownerID models.PlayerID, grids []supplyGrid) {
	for _, grid := range grids {
		layers.Grids = append(layers.Grids, ctx.gridLayer(grid))
	}
	for _, cut := range ctx.gridCuts(ownerID) {
		_, isNode := ctx.gridCellKind(cut.cell, ownerID, ctx.controllerNow)
		layers.Cuts = append(layers.Cuts, SupplyCutLayer{Owner: ownerID, Node: cut.cell, By: ctx.currentArmyAt(cut.cell).OwnerID, IsNode: isNode, Neighbors: append([]models.TerritoryID{}, cut.neighbors...)})
	}
}

// winterGridForecast is the grid layer of a winter state: the grids of every
// player on the current control and armies, what cuts them and the links that
// carry nothing, with no mill destination or supply line (the winter
// repatriation and handout follow these grids).
func winterGridForecast(state *models.GameState, balance assetgen.Balance) *SupplyGridForecast {
	ctx := newResolutionContext(cloneGameState(state), balance)
	layers := &SupplyGridForecast{
		Grids:    []SupplyGridLayer{},
		Inactive: []SupplyLink{},
		Cuts:     []SupplyCutLayer{},
		Mills:    []MillDestinationLayer{},
		Lines:    []SupplyLineLayer{},
	}
	for _, ownerID := range sortedPlayerIDs(ctx.state.Players) {
		ctx.addGridLayers(layers, ownerID, ctx.playerGrids(ownerID, ctx.controllerNow))
	}
	layers.Inactive = ctx.inactiveLinks(layers.Grids)
	return layers
}

// layerTracer holds what the layers of one owner share: its grids on the
// current control, the preference rank of their nodes and the grids as they
// would be without enemy armies.
type layerTracer struct {
	ctx     *resolutionContext
	ownerID models.PlayerID
	ranks   map[models.TerritoryID]int
	ghosts  []ghostGrid
}

// newLayerTracer adds the grids and the cut cells of ownerID to layers.
func (ctx *resolutionContext) newLayerTracer(layers *SupplyGridForecast, ownerID models.PlayerID, grids []supplyGrid) *layerTracer {
	ctx.addGridLayers(layers, ownerID, grids)
	return &layerTracer{ctx: ctx, ownerID: ownerID, ranks: ctx.gridRanks(grids), ghosts: ctx.ghostGrids(ownerID)}
}

// cutLines lists the cut lines of each army of the plan, by territory.
func (tracer *layerTracer) cutLines(plan *supplyPlan, assignments []supplyAssignment, direct []famineCandidate) map[models.TerritoryID][]SupplyCutLine {
	cuts := make(map[models.TerritoryID][]SupplyCutLine)
	for _, assignment := range assignments {
		cuts[assignment.army.TerritoryID] = tracer.ctx.cutLines(plan, assignment.army, assignment.candidates, tracer.ranks, tracer.ghosts)
	}
	for _, candidate := range direct {
		cuts[candidate.army.TerritoryID] = tracer.ctx.cutLines(plan, candidate.army, nil, tracer.ranks, tracer.ghosts)
	}
	return cuts
}

// armyNeed is what an army asks of its grid and what the stocks in reach
// cannot give it.
type armyNeed struct{ need, missing int }

// armyNeeds reads the needs of the armies of the plan: the assigned ones, the
// ones that no stock reaches (direct) and, among the assigned, the starving
// ones the allocation could not feed (famined).
func armyNeeds(assignments []supplyAssignment, direct, famined []famineCandidate) map[models.TerritoryID]armyNeed {
	needs := make(map[models.TerritoryID]armyNeed, len(assignments)+len(direct))
	for _, assignment := range assignments {
		needs[assignment.army.TerritoryID] = armyNeed{need: assignment.demand}
	}
	for _, candidate := range append(slices.Clone(direct), famined...) {
		needs[candidate.army.TerritoryID] = armyNeed{need: candidate.demand, missing: candidate.missing}
	}
	return needs
}

// addLines adds to layers the supply line of each army of the owner that
// draws a stock, has a cut line, lacks rations or has a stock in reach to
// show.
func (tracer *layerTracer) addLines(layers *SupplyGridForecast, plan *supplyPlan, cuts map[models.TerritoryID][]SupplyCutLine, needs map[models.TerritoryID]armyNeed) {
	ctx := tracer.ctx
	for _, army := range liveArmiesForPlayer(ctx, tracer.ownerID) {
		need := needs[army.TerritoryID]
		line := SupplyLineLayer{Owner: tracer.ownerID, Army: army.TerritoryID, Need: need.need, Missing: need.missing, Draws: []SupplyDrawLayer{}, Cuts: cuts[army.TerritoryID]}
		if line.Cuts == nil {
			line.Cuts = []SupplyCutLine{}
		}
		if detail := ctx.supplyConsumption[army.ID]; detail != nil {
			for _, draw := range detail.draws {
				line.Draws = append(line.Draws, SupplyDrawLayer{Source: draw.source, Amount: draw.amount, Path: ctx.routeRanked(draw.source, army.TerritoryID, tracer.ownerID, true, tracer.ranks)})
			}
		}
		if need.need == 0 {
			if candidates := plan.candidatesFor(army.TerritoryID); len(candidates) > 0 {
				source := plan.nearest(candidates).territoryID
				line.Draws = append(line.Draws, SupplyDrawLayer{Source: source, Path: ctx.routeRanked(source, army.TerritoryID, tracer.ownerID, true, tracer.ranks)})
			}
		}
		if len(line.Draws) != 0 || len(line.Cuts) != 0 || need.need != 0 {
			layers.Lines = append(layers.Lines, line)
		}
	}
}

// inactiveLinks lists the links that carry no supply: a node of one player and
// the node of another, or an uncontrolled settlement, at most supply_range
// steps apart with no other node between them. They are reduced like the links
// of the grids.
func (ctx *resolutionContext) inactiveLinks(grids []SupplyGridLayer) []SupplyLink {
	ownerOf := make(map[models.TerritoryID]models.PlayerID)
	for _, grid := range grids {
		for _, nodeID := range grid.Nodes {
			ownerOf[nodeID] = grid.Owner
		}
	}
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if _, inGrid := ownerOf[territoryID]; inGrid || !ctx.hasActiveSettlement(territoryID) {
			continue
		}
		if _, controlled := ctx.controllerNow(territoryID); !controlled {
			ownerOf[territoryID] = ""
		}
	}
	var links []gridLink
	everything := func(models.TerritoryID) bool { return true }
	// A node ends a chain; two nodes of one owner (or two neutral ones) carry nothing to show.
	notANode := func(territoryID models.TerritoryID) bool { _, isNode := ownerOf[territoryID]; return !isNode }
	for _, startID := range sortedTerritoryMap(ownerOf) {
		chains := ctx.shortestChains(startID, everything, notANode, func(territoryID models.TerritoryID) bool { _, isNode := ownerOf[territoryID]; return isNode })
		for _, endID := range sortedTerritoryMap(ownerOf) {
			if startID < endID && ownerOf[startID] != ownerOf[endID] {
				for _, path := range chains[endID] {
					links = append(links, gridLink{a: startID, b: endID, path: path})
				}
			}
		}
	}
	// What the grids already draw is not drawn again.
	covered := make(map[linkSegment]bool)
	for _, grid := range grids {
		for _, link := range grid.Links {
			chain := append(append([]models.TerritoryID{link.A}, link.Via...), link.B)
			for index := 1; index < len(chain); index++ {
				covered[segmentOf(chain[index-1], chain[index])] = true
			}
		}
	}
	return reduceLinks(links, covered)
}

// ghostGrid is a grid of a player as it would be with no enemy army on the
// map: its cells, sorted, and the cells within supply_range of its nodes.
type ghostGrid struct {
	cells []models.TerritoryID
	reach map[models.TerritoryID]int
}

// ghostGrids lists the grids of ownerID as they would be with no enemy army on
// the map, with the cells within supply_range of their nodes.
func (ctx *resolutionContext) ghostGrids(ownerID models.PlayerID) []ghostGrid {
	grids := ctx.buildGrids(ownerID, ctx.controllerNow, true)
	ghosts := make([]ghostGrid, 0, len(grids))
	for _, grid := range grids {
		ghosts = append(ghosts, ghostGrid{cells: grid.cells, reach: ctx.rangeReach(grid.nodes)})
	}
	return ghosts
}

// cutLines lists the stocks of plan's owner an enemy army keeps army from:
// within the range of the grid they belong to when armies are ignored, yet not
// among reached, the candidates the army really has. Only a blocker within
// supply_range of the army counts: a cut farther along the route splits the
// grid, which the grid layer shows, and is no line of this army.
func (ctx *resolutionContext) cutLines(plan *supplyPlan, army models.Army, reached []supplyCandidate, ranks map[models.TerritoryID]int, ghosts []ghostGrid) []SupplyCutLine {
	isReached := make(map[models.TerritoryID]bool, len(reached))
	for _, candidate := range reached {
		isReached[candidate.territoryID] = true
	}
	near := ctx.rangeReach([]models.TerritoryID{army.TerritoryID})
	var lines []SupplyCutLine
	for _, sourceID := range sortedTerritoryMap(plan.sources) {
		if isReached[sourceID] || sourceID == army.TerritoryID || !ctx.ownStock(sourceID, plan.ownerID) {
			continue
		}
		var reach map[models.TerritoryID]int
		if index := slices.IndexFunc(ghosts, func(ghost ghostGrid) bool { return slices.Contains(ghost.cells, sourceID) }); index >= 0 {
			reach = ghosts[index].reach
		} else {
			reach = ctx.rangeReach([]models.TerritoryID{sourceID})
		}
		if _, inRange := reach[army.TerritoryID]; !inRange {
			continue
		}
		path := ctx.routeRanked(sourceID, army.TerritoryID, plan.ownerID, false, ranks)
		for index := 1; index < len(path)-1; index++ {
			if _, closeBy := near[path[index]]; !closeBy {
				continue
			}
			if blocker := ctx.currentArmyAt(path[index]); blocker != nil && blocker.OwnerID != plan.ownerID {
				lines = append(lines, SupplyCutLine{Source: sourceID, At: path[index], By: blocker.OwnerID, Path: append([]models.TerritoryID{}, path...)})
				break
			}
		}
	}
	return lines
}
