package engine

import (
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// SupplyGridForecast is what the map layers draw for the next action turn
// (economie.md, "Couches de carte"): every player's grids, the cells an enemy
// army cuts out of them, where each mill sends its production and the supply
// lines of the armies. Like every ravitaillement forecast it assumes nothing
// moves before the resolution.
type SupplyGridForecast struct {
	Grids []SupplyGridLayer      `json:"grids"`
	Cuts  []SupplyCutLayer       `json:"cuts"`
	Mills []MillDestinationLayer `json:"mills"`
	Lines []SupplyLineLayer      `json:"lines"`
}

// SupplyGridLayer is one connected grid of a player: its nodes and the links
// between adjacent nodes.
type SupplyGridLayer struct {
	Owner models.PlayerID      `json:"owner"`
	Nodes []models.TerritoryID `json:"nodes"`
	Links []SupplyLink         `json:"links"`
}

// SupplyLink joins two adjacent nodes of a grid, the smaller id first (an
// object, not a pair: the persisted state holds no nested array).
type SupplyLink struct {
	A models.TerritoryID `json:"a"`
	B models.TerritoryID `json:"b"`
}

// SupplyCutLayer is a cell that would be a node of Owner's grid but for the
// army of By standing on it.
type SupplyCutLayer struct {
	Owner models.PlayerID    `json:"owner"`
	Node  models.TerritoryID `json:"node"`
	By    models.PlayerID    `json:"by"`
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
// but cannot with them: At is the enemy-held cell blocking Path, which runs
// from Source up to At.
type SupplyCutLine struct {
	Source models.TerritoryID   `json:"source"`
	At     models.TerritoryID   `json:"at"`
	Path   []models.TerritoryID `json:"path"`
}

// SupplyLineLayer is the supply of one army: the stocks it draws from and the
// lines that an enemy army cuts.
type SupplyLineLayer struct {
	Owner models.PlayerID `json:"owner"`
	// Army is the territory the army stands on.
	Army  models.TerritoryID `json:"army"`
	Draws []SupplyDrawLayer  `json:"draws"`
	Cuts  []SupplyCutLine    `json:"cuts"`
}

// gridLayer lists the nodes of grid and the links between adjacent nodes.
func (ctx *resolutionContext) gridLayer(grid supplyGrid) SupplyGridLayer {
	layer := SupplyGridLayer{Owner: grid.ownerID, Nodes: append([]models.TerritoryID{}, grid.nodes...), Links: []SupplyLink{}}
	inGrid := make(map[models.TerritoryID]bool, len(grid.nodes))
	for _, nodeID := range grid.nodes {
		inGrid[nodeID] = true
	}
	for _, nodeID := range grid.nodes {
		for _, neighborID := range ctx.sortedNeighbors(nodeID) {
			if inGrid[neighborID] && nodeID < neighborID {
				layer.Links = append(layer.Links, SupplyLink{A: nodeID, B: neighborID})
			}
		}
	}
	return layer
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
	cuts := ctx.gridCuts(ownerID)
	for _, grid := range grids {
		layers.Grids = append(layers.Grids, ctx.gridLayer(grid))
	}
	for _, nodeID := range cuts {
		layers.Cuts = append(layers.Cuts, SupplyCutLayer{Owner: ownerID, Node: nodeID, By: ctx.currentArmyAt(nodeID).OwnerID})
	}
	return &layerTracer{ctx: ctx, ownerID: ownerID, ranks: ctx.gridRanks(grids), ghosts: ctx.ghostGrids(grids, cuts)}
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

// addLines adds to layers the supply line of each army of the owner that
// draws a stock or has a cut line.
func (tracer *layerTracer) addLines(layers *SupplyGridForecast, cuts map[models.TerritoryID][]SupplyCutLine) {
	ctx := tracer.ctx
	for _, army := range liveArmiesForPlayer(ctx, tracer.ownerID) {
		line := SupplyLineLayer{Owner: tracer.ownerID, Army: army.TerritoryID, Draws: []SupplyDrawLayer{}, Cuts: cuts[army.TerritoryID]}
		if line.Cuts == nil {
			line.Cuts = []SupplyCutLine{}
		}
		if detail := ctx.supplyConsumption[army.ID]; detail != nil {
			for _, draw := range detail.draws {
				line.Draws = append(line.Draws, SupplyDrawLayer{Source: draw.source, Amount: draw.amount, Path: ctx.routeRanked(draw.source, army.TerritoryID, tracer.ownerID, true, tracer.ranks)})
			}
		}
		if len(line.Draws) != 0 || len(line.Cuts) != 0 {
			layers.Lines = append(layers.Lines, line)
		}
	}
}

// ghostGrid is a grid of a player as it would be with no enemy army on the
// map: its cells (nodes and cut cells), sorted, and the cells within
// supply_range of them, armies ignored.
type ghostGrid struct {
	cells []models.TerritoryID
	reach map[models.TerritoryID]int
}

// ghostGrids joins the nodes of grids and the cut cells into connected sets.
func (ctx *resolutionContext) ghostGrids(grids []supplyGrid, cuts []models.TerritoryID) []ghostGrid {
	cells := slices.Clone(cuts)
	for _, grid := range grids {
		cells = append(cells, grid.nodes...)
	}
	slices.Sort(cells)
	components := ctx.connectedComponents(cells)
	ghosts := make([]ghostGrid, 0, len(components))
	for _, component := range components {
		ghosts = append(ghosts, ghostGrid{cells: component, reach: ctx.rangeReach(component)})
	}
	return ghosts
}

// cutLines lists the stocks of plan's owner an enemy army keeps army from:
// within the range of the grid they belong to when armies are ignored, yet not
// among reached, the candidates the army really has.
func (ctx *resolutionContext) cutLines(plan *supplyPlan, army models.Army, reached []supplyCandidate, ranks map[models.TerritoryID]int, ghosts []ghostGrid) []SupplyCutLine {
	isReached := make(map[models.TerritoryID]bool, len(reached))
	for _, candidate := range reached {
		isReached[candidate.territoryID] = true
	}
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
			if blocker := ctx.currentArmyAt(path[index]); blocker != nil && blocker.OwnerID != plan.ownerID {
				lines = append(lines, SupplyCutLine{Source: sourceID, At: path[index], Path: append([]models.TerritoryID{}, path[:index+1]...)})
				break
			}
		}
	}
	return lines
}
