package engine

import (
	"slices"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

type supplySource struct {
	territoryID   models.TerritoryID
	ownerID       models.PlayerID
	demand        int
	rations       map[models.TerritoryID]int
	stockConsumed int
}

// supplyDraw is what one army took from one stock. The route the rations
// followed is only needed by the map layers, which derive it in
// ForecastSupplyWith.
type supplyDraw struct {
	source models.TerritoryID
	amount int
}

// supplyCandidate is a cell an army can draw on, with its distance from the
// army over the support graph.
type supplyCandidate struct {
	territoryID models.TerritoryID
	distance    int
}

type supplyAssignment struct {
	army       models.Army
	demand     int
	source     *supplySource
	candidates []supplyCandidate
	distance   int
}

type famineCandidate struct {
	army   models.Army
	demand int
	// missing is the part of demand the pool could not reach; received is
	// what the army still took from it to feed its supplied strength.
	missing  int
	received int
	sourceID models.TerritoryID
	distance int
}

// pillageOutcome is the infrastructure an already starving army pillages on
// its territory (nil when there is none) and the pillage bonus left once it
// covers the demand the pool left unfed: a gain of zero or more saves the
// army. resolveFamine applies it and the famine forecast reads it.
func (ctx *resolutionContext) pillageOutcome(candidate famineCandidate) (*models.Infrastructure, int) {
	infrastructure := ctx.infrastructureAt(candidate.army.TerritoryID)
	if infrastructure == nil || !infrastructure.IsPillageable() {
		return nil, 0
	}
	return infrastructure, ctx.balance.PillageBonus - (candidate.demand - candidate.received)
}

// rationProductionParts breaks the local ration production of one territory
// into its terrain and good harvest components, plus the terrain rations the
// bad harvest calamity suppresses.
type rationProductionParts struct {
	terrain    int
	bonus      int
	suppressed int
}

func (parts rationProductionParts) total() int {
	return parts.terrain + parts.bonus
}

// sourceProductionParts breaks the stockable production of one source into its
// base, mill, and regional bonus components.
type sourceProductionParts struct {
	base       int
	mill       int
	bonus      int
	suppressed int
}

// plus is the component-wise sum of two production breakdowns.
func (parts sourceProductionParts) plus(other sourceProductionParts) sourceProductionParts {
	return sourceProductionParts{
		base:       parts.base + other.base,
		mill:       parts.mill + other.mill,
		bonus:      parts.bonus + other.bonus,
		suppressed: parts.suppressed + other.suppressed,
	}
}

func (parts sourceProductionParts) total() int {
	return parts.base + parts.mill + parts.bonus
}

// consumptionDetail tracks what one player army demanded and received during
// the supply phase, for the consumption section of the turn report.
type consumptionDetail struct {
	ownerID               models.PlayerID
	territoryID           models.TerritoryID
	sourceID              models.TerritoryID
	size                  int
	demand                int
	receivedLocal         int
	receivedTransfer      int
	famined               bool
	warned                bool
	troopsLost            int
	suppliedStrength      int
	destroyed             bool
	savedByPillage        bool
	pillageInfrastructure models.InfraType
	resourceCredit        int
	creditTerritory       models.TerritoryID
	draws                 []supplyDraw
}

// resolveSupply calculates the complete end-of-turn ravitaillement phase,
// after every order has moved an army or changed control this turn (#208): it
// reads and feeds armies where they actually stand once combat, movement and
// control are settled, not where they started the turn. A famine here never
// weakens the army in this same turn's own combat (already resolved earlier);
// it only sets models.Army.Starving for the penalty the following turn reads
// (see ctx.famished's seeding in newResolutionContext).
func resolveSupply(ctx *resolutionContext) {
	ctx.settledControl = ctx.snapshotControlNow()
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		ctx.supplyStockBefore[territoryID] = ctx.state.TerritoryStates[territoryID].Resources
	}
	// Starving is recomputed in full every turn: clear it here so an army
	// that meets its demand this turn is no longer flagged, then resolveFamine
	// (below) sets it back on whichever one fails to.
	for index := range ctx.state.Armies {
		ctx.state.Armies[index].Starving = false
		ctx.state.Armies[index].StarvingStrength = 0
	}
	resolveTerritoryIncome(ctx)
	receivedRations := resolveRations(ctx)
	// Mill production is captured now, before any famine auto-pillage can
	// remove the infrastructure that just produced it (see #195).
	millProductions := computeMillProduction(ctx)
	produceStocks(ctx, millProductions)
	ctx.emitTitheIncomeEvents()
	allSources := make([]*supplySource, 0)
	isSource := make(map[models.TerritoryID]bool)
	directFamine := make([]famineCandidate, 0)
	assignedFamine := make([]famineCandidate, 0)

	for _, ownerID := range sortedPlayerIDs(ctx.state.Players) {
		plan := newSupplyPlan(ctx, ownerID)
		assignments, direct := assignSupply(ctx, plan, receivedRations)
		directFamine = append(directFamine, direct...)
		assignedFamine = append(assignedFamine, allocateSupply(ctx, plan, assignments)...)
		for _, source := range plan.sortedSources() {
			allSources = append(allSources, source)
			isSource[source.territoryID] = true
			ctx.supplyStockConsumed[source.territoryID] += source.stockConsumed
		}
	}

	for _, source := range allSources {
		ctx.events = append(ctx.events, Event{
			Type:          EventTypeSupply,
			Phase:         6,
			SourceID:      source.territoryID,
			OwnerID:       source.ownerID,
			Production:    ctx.supplySources[source.territoryID].total(),
			Demand:        source.demand,
			Rations:       cloneRations(source.rations),
			StockConsumed: source.stockConsumed,
			StockAfter:    ctx.state.TerritoryStates[source.territoryID].Resources,
		})
	}

	// A producer no army draws from (a neutral village, a territory occupied
	// against its controller where the occupant holds no stock) still reports
	// what it produced.
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if parts, produced := ctx.supplySources[territoryID]; produced && !isSource[territoryID] {
			ctx.events = append(ctx.events, Event{
				Type:       EventTypeSupply,
				Phase:      6,
				SourceID:   territoryID,
				Production: parts.total(),
				StockAfter: ctx.state.TerritoryStates[territoryID].Resources,
			})
		}
	}

	sortFamineOrder(directFamine)
	for _, candidate := range directFamine {
		ctx.resolveFamine(candidate)
	}
	sortFamineOrder(assignedFamine)
	for _, candidate := range assignedFamine {
		ctx.resolveFamine(candidate)
	}
	resolveNeutralFamines(ctx)
	updateSupplyEventStocks(ctx)
	ctx.emitProductionEvents()
	ctx.emitConsumptionEvents()
	ctx.emitMillProductionEvents(millProductions)
}

// resolveNeutralFamines applies the neutral starvation rule: neutral armies
// never lose strength to a famine, but lose one troop when the local
// production of their territory cannot feed them. Unlike player famines
// (resolveFamine), this stays a single-step penalty with no warning turn: the
// two-turn grace period exists so a player can react to a warning by moving
// the army or sending it a transfer, and no player controls a neutral army to
// do either.
func resolveNeutralFamines(ctx *resolutionContext) {
	for _, armyID := range sortedArmyMap(ctx.armiesByID) {
		army := ctx.armiesByID[armyID]
		if army.OwnerID != models.NeutralPlayerID || army.Size <= 1 {
			continue
		}
		local := rationProduction(ctx, army.TerritoryID)
		if local >= armyCost(army.Size, ctx.balance.CostBase) {
			continue
		}
		sizeBefore := army.Size
		army.Size--
		ctx.events = append(ctx.events, Event{
			Type:        EventTypeFamine,
			Phase:       6,
			ArmyID:      army.ID,
			OwnerID:     models.NeutralPlayerID,
			RegionSeed:  regionForTerritory(ctx, army.TerritoryID),
			TerritoryID: army.TerritoryID,
			Troops:      sizeBefore,
			TroopsLost:  1,
			Season:      ctx.state.Season,
			Year:        ctx.state.Year(),
		})
	}
}

// produceStocks credits the physical production of the turn into stocks
// (economie.md, "Production physique"): each village of level 1 or more
// produces into its own stock, each mill into its single destination (see
// millRecipient), and the tithe mill production into the capital of the
// tithing players. Control and occupation play no part: the stock stays on its
// case, whoever holds it, and the occupant of a territory draws from it
// (newSupplyPlan). Weather (bad: 0, fair: doubled) touches villages
// and mills alike; the harvest touches neither.
func produceStocks(ctx *resolutionContext, mills []millProduction) {
	credit := func(territoryID models.TerritoryID, parts sourceProductionParts) {
		if parts.total() == 0 && parts.suppressed == 0 {
			return
		}
		ctx.supplySources[territoryID] = ctx.supplySources[territoryID].plus(parts)
		state := ctx.state.TerritoryStates[territoryID]
		state.Resources += parts.total()
		ctx.state.TerritoryStates[territoryID] = state
	}
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if ctx.hasInfrastructure(territoryID, models.InfraTypeVillage) {
			credit(territoryID, villageWeatherParts(ctx, territoryID))
		}
	}
	for _, mill := range mills {
		credit(mill.destinationID, sourceProductionParts{mill: mill.production, bonus: mill.bonus, suppressed: mill.suppressed})
	}
	if len(ctx.tithesThisTurn) == 0 {
		return
	}
	for _, playerID := range sortedPlayerIDs(ctx.state.Players) {
		if capital, _, ok := ctx.capitalTerritory(playerID); ok {
			credit(capital, sourceProductionParts{mill: ctx.titheProductionAtCapital(capital)})
		}
	}
}

// villageWeatherParts is a village's production adjusted by the weather of its
// region: suppressed by bad weather, doubled (as a bonus) by fair weather.
func villageWeatherParts(ctx *resolutionContext, territoryID models.TerritoryID) sourceProductionParts {
	base := ctx.villageProduction(territoryID)
	region := regionForTerritory(ctx, territoryID)
	switch {
	case base == 0:
		return sourceProductionParts{}
	case ctx.badWeatherRegions[region]:
		return sourceProductionParts{suppressed: base}
	case ctx.fairWeatherRegions[region]:
		return sourceProductionParts{base: base, bonus: base}
	}
	return sourceProductionParts{base: base}
}

func updateSupplyEventStocks(ctx *resolutionContext) {
	for index := range ctx.events {
		if ctx.events[index].Type != EventTypeSupply {
			continue
		}
		state, exists := ctx.state.TerritoryStates[ctx.events[index].SourceID]
		if exists {
			ctx.events[index].StockAfter = state.Resources
		}
	}
}

func resolveRations(ctx *resolutionContext) map[models.ArmyID]int {
	received := make(map[models.ArmyID]int, len(ctx.armiesByID))
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		army := ctx.currentArmyAt(territoryID)
		if army == nil {
			continue
		}
		parts := rationProductionBreakdown(ctx, territoryID)
		ctx.supplyRations[territoryID] = parts
		received[army.ID] = min(parts.total(), armyDemand(ctx, *army))
		if army.OwnerID == models.NeutralPlayerID {
			continue
		}
		detail := ctx.consumptionDetailFor(*army)
		detail.size = army.Size
		detail.ownerID = army.OwnerID
		detail.territoryID = army.TerritoryID
		detail.demand = armyDemand(ctx, *army)
		detail.receivedLocal = received[army.ID]
	}
	return received
}

// rationProductionBreakdown splits the local ration production of a territory
// into terrain and regional bonus parts. The bad harvest calamity suppresses
// all terrain rations of its region; the good harvest bonus doubles them.
func rationProductionBreakdown(ctx *resolutionContext, territoryID models.TerritoryID) rationProductionParts {
	territory := ctx.territoriesByID[territoryID]
	if territory == nil {
		return rationProductionParts{}
	}
	terrain := ctx.balance.RationTerrain[territory.Terrain]
	regionSeed := regionForTerritory(ctx, territoryID)
	switch {
	case ctx.famineRegions[regionSeed]:
		return rationProductionParts{suppressed: terrain}
	case ctx.goodHarvestRegions[regionSeed]:
		return rationProductionParts{terrain: terrain, bonus: terrain}
	}
	return rationProductionParts{terrain: terrain}
}

func rationProduction(ctx *resolutionContext, territoryID models.TerritoryID) int {
	return rationProductionBreakdown(ctx, territoryID).total()
}

// armyCost returns the exponential stockable-resource cost before local rations
// are deducted.
func armyCost(size, costBase int) int {
	cost := 1
	for troops := 1; troops < size; troops++ {
		cost *= costBase
	}
	return cost
}

// distributeRations assigns local production to the largest armies first,
// up to each army's demand. Equal sizes are resolved by the territory trigram;
// a same-territory tie is invalid game data and therefore intentionally
// preserves the input order.
func distributeRations(rations int, armies []models.Army, costBase int) map[models.ArmyID]int {
	received := make(map[models.ArmyID]int, len(armies))
	ordered := append([]models.Army(nil), armies...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Size != ordered[j].Size {
			return ordered[i].Size > ordered[j].Size
		}
		return ordered[i].TerritoryID < ordered[j].TerritoryID
	})
	for _, army := range ordered {
		if rations == 0 {
			break
		}
		granted := min(rations, armyCost(army.Size, costBase))
		received[army.ID] = granted
		rations -= granted
	}
	return received
}

func terrainRationProduction(ctx *resolutionContext, territoryID models.TerritoryID) int {
	territory := ctx.territoriesByID[territoryID]
	if territory == nil {
		return 0
	}
	return ctx.balance.RationTerrain[territory.Terrain]
}

// supplyArea is one area an owner's armies draw rations from: the coverage of
// a grid, or the range around a stock occupied against its controller. nodes
// are the cells that anchor it.
type supplyArea struct {
	coverage map[models.TerritoryID]int
	nodes    []models.TerritoryID
}

// supplyPlan is what ownerID's armies can draw on this turn: every stock cell
// of the owner (sources) and the areas an army must stand in to reach them
// (economie.md, "Grille de ravitaillement").
type supplyPlan struct {
	ctx     *resolutionContext
	ownerID models.PlayerID
	sources map[models.TerritoryID]*supplySource
	ranges  []supplyArea
}

// ownStock reports whether the stock on territoryID is one ownerID may eat: a
// stock on a territory it controls and nobody occupies against it, or the stock
// of a territory one of its armies occupies against the controller
// (economie.md, "Territoire occupé contre son contrôleur"). A controlled
// territory occupied by someone else is no stock for its controller.
func (ctx *resolutionContext) ownStock(territoryID models.TerritoryID, ownerID models.PlayerID) bool {
	if ctx.state.TerritoryStates[territoryID].Resources <= 0 {
		return false
	}
	army := ctx.currentArmyAt(territoryID)
	if controlledBy(ctx.controllerNow, ownerID, territoryID) {
		return !ctx.occupiedAgainstController(territoryID, army)
	}
	return army != nil && army.OwnerID == ownerID && ctx.occupiedAgainstController(territoryID, army)
}

// newSupplyPlan lists the stocks and the supply areas of ownerID. The sources
// are the castles and villages it controls (nodes of its grid even when
// empty), any stock it may eat (see ownStock); the areas are the coverage of
// each grid and the range around each stock occupied against its controller.
func newSupplyPlan(ctx *resolutionContext, ownerID models.PlayerID) *supplyPlan {
	return newSupplyPlanOnGrids(ctx, ownerID, ctx.playerGrids(ownerID, ctx.controllerNow))
}

// newSupplyPlanOnGrids is newSupplyPlan for a caller that already holds the
// grids of ownerID on the current control.
func newSupplyPlanOnGrids(ctx *resolutionContext, ownerID models.PlayerID, grids []supplyGrid) *supplyPlan {
	plan := &supplyPlan{ctx: ctx, ownerID: ownerID, sources: make(map[models.TerritoryID]*supplySource)}
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		army := ctx.currentArmyAt(territoryID)
		occupied := army != nil && army.OwnerID == ownerID && ctx.occupiedAgainstController(territoryID, army)
		switch {
		case controlledBy(ctx.controllerNow, ownerID, territoryID) && !ctx.occupiedAgainstController(territoryID, army):
			if !ctx.hasActiveSettlement(territoryID) && !ctx.ownStock(territoryID, ownerID) {
				continue
			}
		case occupied && ctx.ownStock(territoryID, ownerID):
			grid := supplyGrid{ownerID: ownerID, nodes: []models.TerritoryID{territoryID}}
			plan.ranges = append(plan.ranges, supplyArea{coverage: ctx.gridCoverage(grid, ownerID, ctx.controllerNow), nodes: grid.nodes})
		default:
			continue
		}
		plan.source(territoryID)
	}
	for _, grid := range grids {
		plan.ranges = append(plan.ranges, supplyArea{coverage: ctx.gridCoverage(grid, ownerID, ctx.controllerNow), nodes: grid.nodes})
	}
	return plan
}

// source returns the source of territoryID, creating it on first use.
func (plan *supplyPlan) source(territoryID models.TerritoryID) *supplySource {
	source := plan.sources[territoryID]
	if source == nil {
		source = &supplySource{territoryID: territoryID, ownerID: plan.ownerID, rations: make(map[models.TerritoryID]int)}
		plan.sources[territoryID] = source
	}
	return source
}

func (plan *supplyPlan) sortedSources() []*supplySource {
	sources := make([]*supplySource, 0, len(plan.sources))
	for _, territoryID := range sortedTerritoryMap(plan.sources) {
		sources = append(sources, plan.sources[territoryID])
	}
	return sources
}

// reachableFrom is the union of the areas territoryID stands in, as distances
// from their nodes: the zone a supply line projects for an army there.
func (plan *supplyPlan) reachableFrom(territoryID models.TerritoryID) map[models.TerritoryID]int {
	zone := make(map[models.TerritoryID]int)
	for _, area := range plan.ranges {
		if _, inRange := area.coverage[territoryID]; inRange {
			mergeCoverage(zone, area.coverage)
		}
	}
	return zone
}

// zoneOf is the coverage of the grid territoryID is a node of; a stock cell
// outside every grid covers its own range.
func (plan *supplyPlan) zoneOf(territoryID models.TerritoryID) map[models.TerritoryID]int {
	zone := make(map[models.TerritoryID]int)
	for _, area := range plan.ranges {
		if slices.Contains(area.nodes, territoryID) {
			mergeCoverage(zone, area.coverage)
		}
	}
	if len(zone) == 0 {
		grid := supplyGrid{ownerID: plan.ownerID, nodes: []models.TerritoryID{territoryID}}
		return plan.ctx.gridCoverage(grid, plan.ownerID, plan.ctx.controllerNow)
	}
	return zone
}

func mergeCoverage(into, from map[models.TerritoryID]int) {
	for territoryID, distance := range from {
		if known, seen := into[territoryID]; !seen || distance < known {
			into[territoryID] = distance
		}
	}
}

// nearest is the candidate an army is reported as supplied from: the nearest
// stocked one, or the nearest node of its grid when every stock in reach is
// empty. candidates is not empty and sorted by distance.
func (plan *supplyPlan) nearest(candidates []supplyCandidate) supplyCandidate {
	for _, candidate := range candidates {
		if plan.ctx.state.TerritoryStates[candidate.territoryID].Resources > 0 {
			return candidate
		}
	}
	return candidates[0]
}

// candidatesFor lists, nearest first (then ascending trigram), the cells an
// army standing on territoryID draws on: the stock of its own cell, and the
// stocks and nodes within every area it stands in. Distances are shortest
// paths over the support graph that enter no cell held by an army of another
// owner; a cell no such path reaches is left out.
func (plan *supplyPlan) candidatesFor(territoryID models.TerritoryID) []supplyCandidate {
	ctx := plan.ctx
	chosen := make(map[models.TerritoryID]bool)
	if ctx.ownStock(territoryID, plan.ownerID) {
		chosen[territoryID] = true
	}
	for _, area := range plan.ranges {
		if _, inRange := area.coverage[territoryID]; !inRange {
			continue
		}
		for _, nodeID := range area.nodes {
			chosen[nodeID] = true
		}
		for cellID := range area.coverage {
			if ctx.ownStock(cellID, plan.ownerID) {
				chosen[cellID] = true
			}
		}
	}
	if len(chosen) == 0 {
		return nil
	}
	distances := map[models.TerritoryID]int{territoryID: 0}
	queue := []models.TerritoryID{territoryID}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighborID := range ctx.sortedNeighbors(current) {
			if _, seen := distances[neighborID]; seen {
				continue
			}
			if army := ctx.currentArmyAt(neighborID); army != nil && army.OwnerID != plan.ownerID {
				continue
			}
			distances[neighborID] = distances[current] + 1
			queue = append(queue, neighborID)
		}
	}
	candidates := make([]supplyCandidate, 0, len(chosen))
	for _, cellID := range sortedTerritoryMap(chosen) {
		if distance, reachable := distances[cellID]; reachable {
			candidates = append(candidates, supplyCandidate{territoryID: cellID, distance: distance})
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].distance < candidates[j].distance })
	return candidates
}

func assignSupply(
	ctx *resolutionContext,
	plan *supplyPlan,
	receivedRations map[models.ArmyID]int,
) ([]supplyAssignment, []famineCandidate) {
	assignments := make([]supplyAssignment, 0)
	direct := make([]famineCandidate, 0)
	for _, army := range liveArmiesForPlayer(ctx, plan.ownerID) {
		detail := ctx.consumptionDetailFor(army)
		detail.size = army.Size
		detail.ownerID = army.OwnerID
		detail.territoryID = army.TerritoryID
		if detail.demand == 0 {
			detail.demand = armyDemand(ctx, army)
		}
		demand := armyDemand(ctx, army) - receivedRations[army.ID]
		if demand == 0 {
			continue
		}
		candidates := plan.candidatesFor(army.TerritoryID)
		if len(candidates) == 0 {
			direct = append(direct, famineCandidate{army: army, demand: demand, missing: demand})
			continue
		}
		nearest := plan.nearest(candidates)
		source := plan.source(nearest.territoryID)
		detail.receivedTransfer = demand
		detail.sourceID = source.territoryID
		source.demand += demand
		if receivedRations[army.ID] > 0 {
			source.rations[army.TerritoryID] += receivedRations[army.ID]
		}
		assignments = append(assignments, supplyAssignment{
			army:       army,
			demand:     demand,
			source:     source,
			candidates: candidates,
			distance:   nearest.distance,
		})
	}
	return assignments, direct
}

// allocateSupply feeds one player's armies from the stocks each of them
// reaches, and returns the armies it cannot feed. Armies are served in the
// reverse of the famine order (closest, then smallest, then ascending trigram
// first): each takes its whole demand while the stocks it reaches hold it,
// drawing nearest stock first (its own cell first); one they cannot cover
// starves and takes only what feeds its supplied strength, leaving the rest to
// the armies served after it. Whatever no army takes stays in stock.
func allocateSupply(ctx *resolutionContext, plan *supplyPlan, assignments []supplyAssignment) []famineCandidate {
	sort.SliceStable(assignments, func(i, j int) bool {
		if assignments[i].distance != assignments[j].distance {
			return assignments[i].distance < assignments[j].distance
		}
		if assignments[i].army.Size != assignments[j].army.Size {
			return assignments[i].army.Size < assignments[j].army.Size
		}
		return assignments[i].army.TerritoryID < assignments[j].army.TerritoryID
	})
	candidates := make([]famineCandidate, 0)
	for _, assignment := range assignments {
		available := 0
		for _, candidate := range assignment.candidates {
			available += ctx.state.TerritoryStates[candidate.territoryID].Resources
		}
		taken := assignment.demand
		sourceID := assignment.source.territoryID
		famine := taken > available
		missing := 0
		if famine {
			missing = assignment.demand - available
			taken = starvingIntake(assignment.army.Size, assignment.demand, missing, ctx.balance.CostBase)
		}
		draws := ctx.drawSupply(plan, assignment, taken)
		if len(draws) > 0 {
			sourceID = draws[0].source
		}
		if detail := ctx.supplyConsumption[assignment.army.ID]; detail != nil {
			detail.draws = draws
			detail.sourceID = sourceID
			if famine {
				detail.receivedTransfer = taken
			}
		}
		if famine {
			candidates = append(candidates, famineCandidate{
				army:     assignment.army,
				demand:   assignment.demand,
				missing:  missing,
				received: taken,
				sourceID: sourceID,
				distance: assignment.distance,
			})
		}
	}
	return candidates
}

// drawSupply takes amount rations for the assigned army from the stocks it
// reaches, nearest first, and returns what it took from each.
func (ctx *resolutionContext) drawSupply(plan *supplyPlan, assignment supplyAssignment, amount int) []supplyDraw {
	draws := make([]supplyDraw, 0)
	for _, candidate := range assignment.candidates {
		if amount == 0 {
			break
		}
		state := ctx.state.TerritoryStates[candidate.territoryID]
		drawn := min(state.Resources, amount)
		if drawn == 0 {
			continue
		}
		state.Resources -= drawn
		ctx.state.TerritoryStates[candidate.territoryID] = state
		plan.source(candidate.territoryID).stockConsumed += drawn
		amount -= drawn
		ctx.recordPoolRations(candidate.territoryID, assignment.army.TerritoryID, drawn)
		draws = append(draws, supplyDraw{source: candidate.territoryID, amount: drawn})
	}
	return draws
}

// starvingIntake is what a starving army takes from the pool: the rations its
// supplied strength still needs beyond what it covers on its own (local
// rations and discounts), never more than the pool left it.
func starvingIntake(size, demand, missing, costBase int) int {
	supplied := suppliedStrength(size, missing, costBase)
	if supplied == 0 {
		return 0
	}
	ownCover := armyCost(size, costBase) - demand
	return min(demand-missing, max(0, armyCost(supplied, costBase)-ownCover))
}

// recordPoolRations traces the rations one source dispatched to the armies of
// a dependent territory, for the production ledger of the turn report.
func (ctx *resolutionContext) recordPoolRations(sourceID, territoryID models.TerritoryID, amount int) {
	if amount == 0 {
		return
	}
	if ctx.poolRations[sourceID] == nil {
		ctx.poolRations[sourceID] = make(map[models.TerritoryID]int)
	}
	ctx.poolRations[sourceID][territoryID] += amount
}

// sortFamineOrder puts the famine order first: farthest from the source, then
// largest, then descending trigram. Direct candidates carry no distance.
func sortFamineOrder(candidates []famineCandidate) {
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].distance != candidates[j].distance {
			return candidates[i].distance > candidates[j].distance
		}
		if candidates[i].army.Size != candidates[j].army.Size {
			return candidates[i].army.Size > candidates[j].army.Size
		}
		return candidates[i].army.TerritoryID > candidates[j].army.TerritoryID
	})
}

// suppliedStrength is the largest size an army can field on the rations it
// reaches: the largest s whose cost 2^(s-1) fits in the army's own cost minus
// the rations it is missing. Zero when it reaches no ration at all.
func suppliedStrength(size, missing, costBase int) int {
	reached := armyCost(size, costBase) - missing
	supplied, nextCost := 0, 1
	for supplied < size && nextCost <= reached {
		supplied++
		nextCost *= costBase
	}
	return supplied
}

// destroyStarvedArmy removes an army whose supplied strength is zero. Nobody
// can capture its nobles, so the free nobles of its owner on the territory
// die with it; the territory keeps its controller.
func (ctx *resolutionContext) destroyStarvedArmy(armyID models.ArmyID, territoryID models.TerritoryID, ownerID models.PlayerID) {
	// Chains already progressed this turn: drop the one the army still
	// carries, or it would point at an army that no longer exists.
	if army := ctx.armiesByID[armyID]; army != nil && army.ChainID != nil {
		ctx.removeChain(*army.ChainID)
	}
	ctx.removeArmy(armyID)
	ctx.killFreeNobles(ownerID, territoryID, models.DeathCauseFamine)
}

// killFreeNobles kills the free nobles of ownerID standing on territoryID: the
// nobles of an army that vanished or changed hands with nobody to capture them.
func (ctx *resolutionContext) killFreeNobles(ownerID models.PlayerID, territoryID models.TerritoryID, cause models.DeathCause) {
	var dying []models.Noble
	for _, nobleID := range ctx.noblesAt(territoryID) {
		noble := ctx.noblesByID[nobleID]
		if noble != nil && noble.OwnerID == ownerID && noble.Status == models.NobleStatusFree {
			dying = append(dying, *noble)
		}
	}
	for _, noble := range dying {
		ctx.removeNobleInAction(noble, cause)
	}
}

func (ctx *resolutionContext) resolveFamine(candidate famineCandidate) {
	event := Event{
		Type:        EventTypeFamine,
		Phase:       6,
		ArmyID:      candidate.army.ID,
		OwnerID:     candidate.army.OwnerID,
		TerritoryID: candidate.army.TerritoryID,
		SourceID:    candidate.sourceID,
		Troops:      candidate.army.Size,
	}
	supplied := suppliedStrength(candidate.army.Size, candidate.missing, ctx.balance.CostBase)
	if !ctx.famished[candidate.army.ID] {
		// First turn this army falls into deficit: only a warning. It is
		// marked Starving for next turn's own combat, support and
		// noble-bonus penalty (ctx.famished's seeding in
		// newResolutionContext), but its infrastructure is spared and it
		// keeps every troop this turn, so its owner has this whole next turn
		// to react — move the army away or send it a resource transfer
		// (only the famished sender is blocked, not the recipient) — before
		// a second consecutive deficit triggers the auto-pillage below.
		event.Warned = true
		event.SuppliedStrength = supplied
		if army := ctx.armiesByID[candidate.army.ID]; army != nil {
			army.Starving = true
			army.StarvingStrength = max(0, supplied-1)
		}
		if detail := ctx.supplyConsumption[candidate.army.ID]; detail != nil {
			detail.famined = true
			detail.warned = true
			detail.suppliedStrength = supplied
		}
		ctx.events = append(ctx.events, event)
		return
	}
	if infrastructure, gain := ctx.pillageOutcome(candidate); infrastructure != nil {
		event.InfrastructureID = infrastructure.ID
		event.InfrastructureType = infrastructure.Type
		looted, effect := ctx.pillageInfrastructure(infrastructure.ID)
		event.PillageEffect = effect
		event.SavedByPillage = gain >= 0
		// The stock a ruined source hands over is loot on top of the bonus,
		// credited whether or not the pillage saved the army.
		if credit := max(gain, 0) + looted; credit > 0 {
			if creditTerritoryID := ctx.creditNearestSettlement(candidate.army.TerritoryID, candidate.army.OwnerID, ctx.controllerSettled, credit); creditTerritoryID != "" {
				event.ResourceCredit = credit
				event.CreditTerritoryID = creditTerritoryID
			}
		}
	}
	if !event.SavedByPillage {
		event.SuppliedStrength = supplied
		// The army sheds every troop it cannot feed: it comes back down to
		// its supplied strength, and disappears when it reaches no ration.
		if army := ctx.armiesByID[candidate.army.ID]; army != nil {
			event.TroopsLost = max(0, army.Size-supplied)
			if supplied == 0 {
				event.Destroyed = true
			} else {
				army.Size = min(army.Size, supplied)
			}
		}
	}
	if detail := ctx.supplyConsumption[candidate.army.ID]; detail != nil {
		detail.famined = true
		detail.troopsLost = event.TroopsLost
		detail.suppliedStrength = event.SuppliedStrength
		detail.destroyed = event.Destroyed
		detail.savedByPillage = event.SavedByPillage
		detail.pillageInfrastructure = event.InfrastructureType
		detail.resourceCredit = event.ResourceCredit
		detail.creditTerritory = event.CreditTerritoryID
	}
	ctx.events = append(ctx.events, event)
	if event.Destroyed {
		ctx.events = append(ctx.events, Event{
			Type:        EventTypeArmyDestroyed,
			Phase:       6,
			ArmyID:      candidate.army.ID,
			TerritoryID: candidate.army.TerritoryID,
			Reason:      "famine",
		})
		ctx.destroyStarvedArmy(candidate.army.ID, candidate.army.TerritoryID, candidate.army.OwnerID)
	}
}

func (ctx *resolutionContext) consumptionDetailFor(army models.Army) *consumptionDetail {
	detail, exists := ctx.supplyConsumption[army.ID]
	if !exists {
		detail = &consumptionDetail{}
		ctx.supplyConsumption[army.ID] = detail
	}
	return detail
}

// emitProductionEvents reports one production ledger per territory involved in
// the supply phase: local ration production, stockable source production, and
// the resulting stock movement.
func (ctx *resolutionContext) emitProductionEvents() {
	involved := make(map[models.TerritoryID]bool)
	for territoryID := range ctx.supplySources {
		involved[territoryID] = true
	}
	for territoryID := range ctx.supplyRations {
		involved[territoryID] = true
	}
	seeds := make([]models.TerritoryID, 0, len(involved))
	for territoryID := range involved {
		seeds = append(seeds, territoryID)
	}
	sort.Slice(seeds, func(i, j int) bool { return seeds[i] < seeds[j] })
	for _, territoryID := range seeds {
		rations := ctx.supplyRations[territoryID]
		source := ctx.supplySources[territoryID]
		state := ctx.state.TerritoryStates[territoryID]
		// The control the turn settled on, not the current one: a famine
		// auto-pillage above may have dissolved a fief since the production
		// this ledger reports was credited.
		ownerID, _ := ctx.controllerSettled(territoryID)
		var sentRations map[models.TerritoryID]int
		if dispatch := ctx.poolRations[territoryID]; len(dispatch) > 0 {
			sentRations = make(map[models.TerritoryID]int, len(dispatch))
			for destination, amount := range dispatch {
				sentRations[destination] = amount
			}
		}
		ctx.events = append(ctx.events, Event{
			Type:                 EventTypeProduction,
			Phase:                6,
			TerritoryID:          territoryID,
			RegionSeed:           regionForTerritory(ctx, territoryID),
			OwnerID:              ownerID,
			TerrainRations:       rations.terrain,
			BonusRations:         rations.bonus,
			SuppressedRations:    rations.suppressed,
			BaseProduction:       source.base,
			MillProduction:       source.mill,
			BonusProduction:      source.bonus,
			SuppressedProduction: source.suppressed,
			Production:           rations.total() + source.total(),
			SentRations:          sentRations,
			StockBefore:          ctx.supplyStockBefore[territoryID],
			StockConsumed:        ctx.supplyStockConsumed[territoryID],
			StockAfter:           state.Resources,
			Season:               ctx.state.Season,
			Year:                 ctx.state.Year(),
		})
	}
}

// emitTitheIncomeEvents reports, per tithed bishopric and collecting player,
// the mill production delivered to the player's capital: the same equal share
// titheProductionAtCapital credits.
func (ctx *resolutionContext) emitTitheIncomeEvents() {
	seeds := make([]models.TerritoryID, 0, len(ctx.tithesThisTurn))
	for seed := range ctx.tithesThisTurn {
		seeds = append(seeds, seed)
	}
	sort.Slice(seeds, func(i, j int) bool { return seeds[i] < seeds[j] })
	for _, seed := range seeds {
		collectors := ctx.titheCollectors(seed)
		if len(collectors) == 0 {
			continue
		}
		total := ctx.titheShare(seed, len(collectors))
		if total == 0 {
			continue
		}
		for _, playerID := range collectors {
			capital, _, _ := ctx.capitalTerritory(playerID)
			ctx.events = append(ctx.events, Event{
				Type: EventTypeTitheIncome, Phase: 6, RegionSeed: seed, OwnerID: playerID,
				DestinationID: capital, Production: total,
				Season: ctx.state.Season, Year: ctx.state.Year(),
			})
		}
	}
}

// emitMillProductionEvents reports one line per mill: its level, single
// destination, harvest-and-weather-adjusted production, and any production
// lost to bad weather (see #195). mills is captured before famine's
// auto-pillage can remove the infrastructure that already produced it.
func (ctx *resolutionContext) emitMillProductionEvents(mills []millProduction) {
	for _, mill := range mills {
		var ownerID models.PlayerID
		if mill.ownerID != nil {
			ownerID = *mill.ownerID
		}
		ctx.events = append(ctx.events, Event{
			Type:                 EventTypeMillProduction,
			Phase:                6,
			TerritoryID:          mill.millID,
			RegionSeed:           regionForTerritory(ctx, mill.millID),
			FiefCapitalID:        mill.fiefCapitalID,
			DestinationID:        mill.destinationID,
			OwnerID:              ownerID,
			InfrastructureID:     mill.infrastructureID,
			InfrastructureType:   models.InfraTypeMill,
			Level:                mill.level,
			Production:           mill.production,
			BonusProduction:      mill.bonus,
			SuppressedProduction: mill.suppressed,
			TithedProduction:     mill.tithed,
			Season:               ctx.state.Season,
			Year:                 ctx.state.Year(),
		})
	}
}

// emitConsumptionEvents reports one consumption line per player army, with the
// demand split between local rations and pooled source coverage, plus the
// famine effects when the demand was not met.
func (ctx *resolutionContext) emitConsumptionEvents() {
	armyIDs := make([]models.ArmyID, 0, len(ctx.supplyConsumption))
	for armyID := range ctx.supplyConsumption {
		armyIDs = append(armyIDs, armyID)
	}
	sortArmyIDs(armyIDs)
	for _, armyID := range armyIDs {
		detail := ctx.supplyConsumption[armyID]
		ctx.events = append(ctx.events, Event{
			Type:               EventTypeConsumption,
			Phase:              6,
			ArmyID:             armyID,
			OwnerID:            detail.ownerID,
			TerritoryID:        detail.territoryID,
			SourceID:           detail.sourceID,
			Troops:             detail.size,
			Demand:             detail.demand,
			ReceivedLocal:      detail.receivedLocal,
			ReceivedTransfer:   detail.receivedTransfer,
			TroopsLost:         detail.troopsLost,
			SuppliedStrength:   detail.suppliedStrength,
			Destroyed:          detail.destroyed,
			SavedByPillage:     detail.savedByPillage,
			Warned:             detail.warned,
			InfrastructureType: detail.pillageInfrastructure,
			ResourceCredit:     detail.resourceCredit,
			CreditTerritoryID:  detail.creditTerritory,
			Season:             ctx.state.Season,
			Year:               ctx.state.Year(),
		})
	}
}

func (ctx *resolutionContext) hasSettlement(territoryID models.TerritoryID) bool {
	infrastructure := ctx.infrastructureAt(territoryID)
	return infrastructure != nil && infrastructure.IsSettlement()
}

// hasActiveSettlement is hasSettlement for a castle or village that still
// works as a supply source: a ruin is inert unless it is a fief capital.
func (ctx *resolutionContext) hasActiveSettlement(territoryID models.TerritoryID) bool {
	infrastructure := ctx.infrastructureAt(territoryID)
	return infrastructure != nil && ctx.state.IsActiveSettlement(*infrastructure)
}

func (ctx *resolutionContext) infrastructureAt(territoryID models.TerritoryID) *models.Infrastructure {
	state := ctx.state.TerritoryStates[territoryID]
	if state.Infrastructures == nil {
		return nil
	}
	return ctx.infrastructuresByID[*state.Infrastructures]
}

// liveArmiesForPlayer lists ownerID's armies where they actually stand now:
// resolveSupply resolves at the end of the turn, on post-combat,
// post-movement positions (#208), unlike the frozen start-of-turn snapshot
// ctx.startArmiesByID keeps for the earlier resolution phases.
func liveArmiesForPlayer(ctx *resolutionContext, ownerID models.PlayerID) []models.Army {
	armies := make([]models.Army, 0)
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		army := ctx.currentArmyAt(territoryID)
		if army != nil && army.OwnerID == ownerID {
			armies = append(armies, *army)
		}
	}
	return armies
}

func sortedPlayerIDs(players []models.Player) []models.PlayerID {
	ids := make([]models.PlayerID, 0, len(players))
	for _, player := range players {
		ids = append(ids, player.ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// sortedStateTerritoryIDs lists the territory ids of the state, sorted. The
// slice is shared: callers must not modify it.
func sortedStateTerritoryIDs(ctx *resolutionContext) []models.TerritoryID {
	if ctx.territoryIDs == nil {
		ids := make([]models.TerritoryID, 0, len(ctx.state.Territories))
		for _, territory := range ctx.state.Territories {
			ids = append(ids, territory.ID)
		}
		sortTerritoryIDs(ids)
		ctx.territoryIDs = ids
	}
	return ctx.territoryIDs
}

func cloneRations(source map[models.TerritoryID]int) map[models.TerritoryID]int {
	if len(source) == 0 {
		return nil
	}
	clone := make(map[models.TerritoryID]int, len(source))
	for territoryID, rations := range source {
		clone[territoryID] = rations
	}
	return clone
}
