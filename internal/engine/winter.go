package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"
	"sort"
	"strconv"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

const winterPhase = 6

// ResolveWinter applies direct winter management orders without resolving
// chains, movement, combat, supply, or the calendar. It clones the input so
// callers can safely retain the state they submitted.
func ResolveWinter(
	game *models.GameState,
	balance assetgen.Balance,
	orders map[models.PlayerID][]models.WinterOrder,
) (Resolution, error) {
	return ResolveWinterWithDeckOrders(game, balance, orders, nil)
}

func ResolveWinterWithDeckOrders(
	game *models.GameState,
	balance assetgen.Balance,
	orders map[models.PlayerID][]models.WinterOrder,
	deckOrders map[models.PlayerID][]models.DeckOrder,
) (Resolution, error) {
	if game == nil {
		return Resolution{}, fmt.Errorf("engine: resolve winter: nil game state")
	}
	if err := game.Validate(); err != nil {
		return Resolution{}, fmt.Errorf("engine: resolve winter: invalid game state: %w", err)
	}
	switch game.Phase() {
	case models.TurnPhaseRegular:
		return Resolution{}, fmt.Errorf("engine: resolve winter: %s state must use Resolve", game.Season)
	case models.TurnPhaseCandidacy:
		return Resolution{}, fmt.Errorf("engine: resolve winter: the candidacy turn must use ResolveTurn")
	}
	if balance.WinterStockDivisor < 1 {
		return Resolution{}, fmt.Errorf("engine: resolve winter: winter stock divisor must be > 0")
	}
	if balance.ProsperityLossThreshold < 1 {
		return Resolution{}, fmt.Errorf("engine: resolve winter: prosperity loss threshold must be > 0")
	}
	if err := validateWinterPlayers(game, orders); err != nil {
		return Resolution{}, err
	}
	if err := validateDeckOrders(game, deckOrders); err != nil {
		return Resolution{}, err
	}

	state := cloneGameState(game)
	ctx := newResolutionContext(state, balance)
	stockBefore := winterStocks(ctx)
	ctx.freezeDemobilization()
	firstNameRNG := newWinterRNG(state.Seed, state.Turn)
	// The winter resolves in the stages of specs/hiver.md. Stage 0 freezes the
	// registry of open elections.
	ctx.openWinterElections()
	// Stage 1: papal sanctions, before every other order.
	ctx.resolvePapalSanctions(orders)
	// Stage 2a: royal orders, before the management orders that read them.
	ctx.resolveRoyalOrders(orders, firstNameRNG)
	// Stage 2: management orders, players by identifier then sheet order.
	// Candidacies and votes are only recorded here, they resolve in stage 6.
	// Resource transfers (G) run first, in one pass, so that a gift funds the
	// recipient's spending whatever the player identifiers are. Gifts are
	// debited as they come but credited at the end of the pass: a donor cannot
	// give what it receives, and the order of the G orders does not matter.
	ctx.executeManagementOrders(orders, firstNameRNG, transferPass)
	ctx.creditPendingGifts()
	// The cardinal bids are filed and ranked before the other orders spend:
	// only the winners are paid, so the R of a failed bid stay available.
	ctx.executeManagementOrders(orders, firstNameRNG, cardinalBidPass)
	ctx.resolveCardinalBids()
	ctx.executeManagementOrders(orders, firstNameRNG, otherOrderPass)
	// Stage 3: inquiries of cardinals and of the pope.
	ctx.resolveInquiries(orders)
	ctx.fileWinterTrials(orders)
	// Stage 4: marriage dissolutions of the pope.
	ctx.resolveDissolutions(orders)
	ctx.state.RefreshQueen()
	// Stage 5: marriages.
	ctx.resolveMarriages()
	ctx.state.RefreshQueen()
	// Stage 6: elections, counted on one snapshot; stage 7: investiture.
	ctx.resolveWinterElections()
	ctx.investWinterTitles()
	ctx.investPurchasedCardinals()
	ctx.state.RefreshQueen()
	// Assassination and justice cards are consumed first; their death is
	// applied at stage 9.
	reserveWinterEventCards(ctx, deckOrders)
	// The houses earn their embassy tokens. A hand a gift left over the limit
	// keeps its excess through the winter, which has no discard order: the next
	// action turn purges it.
	ctx.grantEmbassyTokens()
	// Stage 8: end of winter (calamities of the next year, vacant fiefs,
	// stocks, prosperity).
	resolveWinterDeckOrders(ctx)
	// No calamity resolves in winter: the winter turn schedules the following
	// year's calamities but applies none.
	ctx.resolveVacantFiefsAtWinterEnd()
	// Prosperity measures conservation loss only, not stock spent or moved by
	// winter/deck orders above: snapshot right before conservation runs, not
	// stockBefore (captured pre-orders, used only by emitWinterStockEvents
	// for the whole-turn stock report).
	// Repatriation first: each settlement outside a capital keeps its reserve
	// and sends the rest to the capital, which then conserves it with its own
	// stock (economie.md, "Hiver").
	// Distribution next: the capital shares what it holds with the empty nodes
	// of its grid, so that conservation leaves each of them a resource. It runs
	// before the snapshot: a handout is not a conservation loss.
	afterSheet := winterStocks(ctx)
	ctx.repatriateWinterStocks()
	afterRepatriation := winterStocks(ctx)
	ctx.distributeCapitalStocks()
	stockBeforeConservation := winterStocks(ctx)
	ctx.conserveWinterStocks()
	trace := winterTrace(afterSheet, afterRepatriation, stockBeforeConservation, winterStocks(ctx))
	ctx.resolveProsperity(stockBeforeConservation)
	// Reported after repatriation: a capital replaced this same winter by E C
	// still rapatriates its surplus above as the old capital before losing its
	// anchor here (#215).
	ctx.emitAbandonedControl(ctx.startControl)
	ctx.emitWinterStockEvents(stockBefore)
	// Stage 9: trials filed at stage 3, after everything else of the winter.
	ctx.judgeWinterTrials()
	// Still stage 9: assassinations, then justice, come after the trial verdicts.
	ctx.resolveWinterEventCards()
	// The troops still in excess of the cap vanish, once every order, trial
	// and death of the winter has moved it.
	ctx.disbandTroopsInExcess()
	// The elections are settled: the call and the candidacies end with the winter.
	state.ElectionCall = nil
	state.Candidacies = nil

	if err := state.Validate(); err != nil {
		return Resolution{}, fmt.Errorf("engine: resolve winter: invalid result: %w", err)
	}
	return Resolution{
		State:       state,
		Events:      append([]Event(nil), ctx.events...),
		WinterTrace: trace,
	}, nil
}

// winterTrace joins the stocks of the four steps of the end of a winter, by
// territory, for the stocks that held something at one of them.
func winterTrace(afterSheet, afterRepatriation, beforeConservation, after map[models.TerritoryID]int) []WinterStockTrace {
	var trace []WinterStockTrace
	for _, territoryID := range sortedTerritoryMap(after) {
		step := WinterStockTrace{
			Territory:          territoryID,
			AfterSheet:         afterSheet[territoryID],
			AfterRepatriation:  afterRepatriation[territoryID],
			BeforeConservation: beforeConservation[territoryID],
			After:              after[territoryID],
		}
		if step.AfterSheet > 0 || step.After > 0 || step.BeforeConservation > 0 {
			trace = append(trace, step)
		}
	}
	return trace
}

func validateWinterPlayers(game *models.GameState, orders map[models.PlayerID][]models.WinterOrder) error {
	players := playerSet(game)
	playerIDs := make([]models.PlayerID, 0, len(orders))
	for playerID := range orders {
		playerIDs = append(playerIDs, playerID)
	}
	sort.Slice(playerIDs, func(i, j int) bool { return playerIDs[i] < playerIDs[j] })
	for _, playerID := range playerIDs {
		if !players[playerID] {
			return fmt.Errorf("engine: resolve winter: unknown player %q", playerID)
		}
	}
	return nil
}

func (ctx *resolutionContext) rejectWinterOrder(playerID models.PlayerID, order models.WinterOrder, reason string) {
	ctx.rejectWinterOrderAt(playerID, order, reason, "")
}

// rejectWinterOrderAt rejects a winter order like rejectWinterOrder, but
// attributes it to territoryID rather than defaulting to the order's own
// TerritoryID. A found_fief order spans several territories (TerritoryID is
// only the capital), so a rejection caused by one of the other group members
// must point there for the map marker to land on the actual offending
// territory instead of always the capital.
func (ctx *resolutionContext) rejectWinterOrderAt(playerID models.PlayerID, order models.WinterOrder, reason string, territoryID models.TerritoryID) {
	orderCopy := order
	ctx.events = append(ctx.events, Event{
		Type:          EventTypeRejected,
		Phase:         phaseForSeason(ctx.state.Season),
		OwnerID:       playerID,
		OrderID:       order.ID,
		TerritoryID:   territoryID,
		ResourceSpent: 0,
		Reason:        reason,
		WinterOrder:   &orderCopy,
	})
}

func (ctx *resolutionContext) territoryExists(territoryID models.TerritoryID) bool {
	return ctx.territoriesByID[territoryID] != nil
}

// controlsTerritory reports whether playerID controlled territoryID when the
// winter began. Winter orders change fiefs and capitals but never move an army,
// and what they unanchor only takes effect at the end of the winter (see
// emitAbandonedControl), so every winter rule reads the start-of-winter
// control, whatever an earlier order of the same winter did.
func (ctx *resolutionContext) controlsTerritory(playerID models.PlayerID, territoryID models.TerritoryID) bool {
	return controlledBy(ctx.controllerAtStart, playerID, territoryID)
}

func (ctx *resolutionContext) playerByID(playerID models.PlayerID) *models.Player {
	for index := range ctx.state.Players {
		if ctx.state.Players[index].ID == playerID {
			return &ctx.state.Players[index]
		}
	}
	return nil
}

// capitalTerritory returns the castle territory of playerID's capital. A
// capital castle is always controlled by its owner, since a capital is a
// permanent anchor (models.GameState.TerritoryController) and losing the
// control of it clears the designation.
func (ctx *resolutionContext) capitalTerritory(playerID models.PlayerID) (models.TerritoryID, models.InfraID, bool) {
	player := ctx.playerByID(playerID)
	if player == nil || player.CapitalCastleID == nil {
		return "", "", false
	}
	infrastructure := ctx.infrastructuresByID[*player.CapitalCastleID]
	if infrastructure == nil || infrastructure.Type != models.InfraTypeCastle {
		return "", "", false
	}
	return infrastructure.TerritoryID, infrastructure.ID, true
}

func (ctx *resolutionContext) setCapital(playerID models.PlayerID, infrastructureID models.InfraID) {
	player := ctx.playerByID(playerID)
	if player == nil {
		return
	}
	capitalID := infrastructureID
	player.CapitalCastleID = &capitalID
}

func newWinterRNG(seed string, turn int) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|winter-noble|%d", seed, turn)))
	lo := binary.BigEndian.Uint64(digest[:8])
	hi := binary.BigEndian.Uint64(digest[8:16])
	return rand.New(rand.NewPCG(lo, hi))
}

func (ctx *resolutionContext) payWinterCost(playerID models.PlayerID, targetID models.TerritoryID, cost int) (int, []StockDebit, bool) {
	return ctx.payFromSources(playerID, ctx.winterPaymentSources(playerID, targetID, false), cost)
}

// payWinterCostOnGrid pays an investment on a target node from the stocks of
// the grid that holds or reaches it (see winterPaymentSources).
func (ctx *resolutionContext) payWinterCostOnGrid(playerID models.PlayerID, targetID models.TerritoryID, cost int) (int, []StockDebit, bool) {
	return ctx.payFromSources(playerID, ctx.winterPaymentSources(playerID, targetID, true), cost)
}

// payFromSources spends cost across sources in order, draining each one
// before moving to the next. The last resource of a castle, village or supply
// depot is only spent once every other stock is exhausted. It fails without spending
// anything when the combined stock of every source falls short.
func (ctx *resolutionContext) payFromSources(playerID models.PlayerID, sources []models.TerritoryID, cost int) (int, []StockDebit, bool) {
	if cost == 0 {
		return 0, nil, true
	}
	total := 0
	for _, sourceID := range sources {
		total += ctx.state.TerritoryStates[sourceID].Resources
	}
	if total < cost {
		return 0, nil, false
	}
	debits := make([]StockDebit, 0, len(sources))
	debited := make(map[models.TerritoryID]int, len(sources))
	remaining := cost
	for _, lastResort := range []bool{false, true} {
		for _, sourceID := range sources {
			if remaining == 0 {
				break
			}
			state := ctx.state.TerritoryStates[sourceID]
			available := state.Resources
			if !lastResort && ctx.holdsWinterStock(sourceID) {
				available = max(0, available-1)
			}
			paid := min(available, remaining)
			state.Resources -= paid
			ctx.state.TerritoryStates[sourceID] = state
			remaining -= paid
			debited[sourceID] += paid
		}
	}
	for _, sourceID := range sources {
		if amount := debited[sourceID]; amount > 0 {
			debits = append(debits, StockDebit{Territory: sourceID, Amount: amount, Grid: ctx.gridRootOf(playerID, sourceID)})
			delete(debited, sourceID)
		}
	}
	return cost, debits, true
}

// millUpgradePaymentSources is the payment order for upgrading the mill at
// millID: its own stock first (the one exception to "only castles and
// villages pay"), then the usual winter payment, nearest stocks first.
func (ctx *resolutionContext) millUpgradePaymentSources(playerID models.PlayerID, millID models.TerritoryID) []models.TerritoryID {
	return append([]models.TerritoryID{millID}, ctx.winterPaymentSources(playerID, millID, true)...)
}

// winterGridEntry is the grids of a player and, per grid, the cells within
// supply_range of it, read once per winter order. The coverage of a grid is
// filled when a target needs it (nil until then).
type winterGridEntry struct {
	grids    []supplyGrid
	coverage []map[models.TerritoryID]int
	// capitalNodes is the node set of the grid of the capital, built on first
	// use.
	capitalNodes map[models.TerritoryID]bool
	// roots names each grid by its best-ranked node (see gridRoot), on the state
	// the grids were read on.
	roots []models.TerritoryID
}

// coverageOf is the cells within supply_range of grids[index], computed once.
func (entry *winterGridEntry) coverageOf(ctx *resolutionContext, index int, playerID models.PlayerID) map[models.TerritoryID]int {
	if entry.coverage[index] == nil {
		entry.coverage[index] = ctx.gridCoverage(entry.grids[index], playerID)
	}
	return entry.coverage[index]
}

// winterGridEntryOf builds, or reuses until the next winter order has run, the
// grids of playerID on the start-of-winter control and the current armies.
func (ctx *resolutionContext) winterGridEntryOf(playerID models.PlayerID) *winterGridEntry {
	if entry, cached := ctx.winterGridCache[playerID]; cached {
		return entry
	}
	grids := ctx.playerGrids(playerID, ctx.controllerAtStart)
	entry := &winterGridEntry{grids: grids, coverage: make([]map[models.TerritoryID]int, len(grids)), roots: make([]models.TerritoryID, len(grids))}
	for index, grid := range grids {
		entry.roots[index] = ctx.gridRoot(playerID, grid)
	}
	if ctx.winterGridCache == nil {
		ctx.winterGridCache = make(map[models.PlayerID]*winterGridEntry)
	}
	ctx.winterGridCache[playerID] = entry
	return entry
}

// winterGrids lists the grids of playerID, on the start-of-winter control and
// the current armies. The second result is false when the player has none (no
// node at all): the grids then restrict nothing.
func (ctx *resolutionContext) winterGrids(playerID models.PlayerID) ([]supplyGrid, bool) {
	grids := ctx.winterGridEntryOf(playerID).grids
	return grids, len(grids) > 0
}

// winterGridIndexOf is the index of the grid of playerID that a winter order
// aimed at targetID draws on: the one that has it as a node, or else the first
// whose range reaches it (a bare territory next to a village, a territory to
// annex). False when none does: the target is outside every grid of the player.
func (ctx *resolutionContext) winterGridIndexOf(playerID models.PlayerID, targetID models.TerritoryID) (int, bool) {
	entry := ctx.winterGridEntryOf(playerID)
	for index, grid := range entry.grids {
		if slices.Contains(grid.nodes, targetID) {
			return index, true
		}
	}
	for index := range entry.grids {
		if _, reached := entry.coverageOf(ctx, index, playerID)[targetID]; reached {
			return index, true
		}
	}
	return 0, false
}

// winterGridOf is the grid of playerID that a winter order aimed at targetID
// draws on (see winterGridIndexOf).
func (ctx *resolutionContext) winterGridOf(playerID models.PlayerID, targetID models.TerritoryID) (supplyGrid, bool) {
	index, found := ctx.winterGridIndexOf(playerID, targetID)
	if !found {
		return supplyGrid{}, false
	}
	return ctx.winterGridEntryOf(playerID).grids[index], true
}

// winterTargetOutsideGrids reports whether a winter investment aimed at
// targetID cannot be paid at all because the player has grids and none holds or
// reaches the target (reason `target_outside_grids`).
func (ctx *resolutionContext) winterTargetOutsideGrids(playerID models.PlayerID, targetID models.TerritoryID) bool {
	if _, hasGrids := ctx.winterGrids(playerID); !hasGrids {
		return false
	}
	_, inside := ctx.winterGridOf(playerID, targetID)
	return !inside
}

// rejectIfOutsideGrids rejects an investment order aimed at targetID when no
// grid of the player holds or reaches it (`target_outside_grids`), and reports
// whether it did.
func (ctx *resolutionContext) rejectIfOutsideGrids(playerID models.PlayerID, order models.WinterOrder, targetID models.TerritoryID) bool {
	if !ctx.winterTargetOutsideGrids(playerID, targetID) {
		return false
	}
	ctx.rejectWinterOrderAt(playerID, order, "target_outside_grids", targetID)
	return true
}

// gridRootOf names the grid of playerID that holds territoryID (see gridRoot);
// empty when no grid does.
func (ctx *resolutionContext) gridRootOf(playerID models.PlayerID, territoryID models.TerritoryID) models.TerritoryID {
	index, found := ctx.winterGridIndexOf(playerID, territoryID)
	if !found {
		return ""
	}
	return ctx.winterGridEntryOf(playerID).roots[index]
}

// gridNamingRank ranks a node for naming its grid, the lowest rank naming it
// (the opposite polarity of gridNodeRank, which prefers the highest): the
// capital of the player, then the capital of a fief, a castle, a fortified
// village, a village and a supply depot.
func (ctx *resolutionContext) gridNamingRank(playerID models.PlayerID, territoryID models.TerritoryID) int {
	if ctx.isCapitalOf(playerID, territoryID) {
		return 0
	}
	if fief := ctx.state.FiefByCapital(territoryID); fief != nil && fief.OwnerID == playerID {
		return 1
	}
	if infrastructure := ctx.infrastructureAt(territoryID); infrastructure != nil {
		switch {
		case infrastructure.Type == models.InfraTypeCastle:
			return 2
		case infrastructure.Type == models.InfraTypeVillage && infrastructure.Fortified:
			return 3
		case infrastructure.Type == models.InfraTypeVillage:
			return 4
		case infrastructure.Type == models.InfraTypeSupplyDepot:
			return 5
		}
	}
	return 6
}

// gridRoot names a grid by its best-ranked node (see gridNamingRank), the
// smallest territory id among equals: the name stays the same whatever order
// the nodes are listed in.
func (ctx *resolutionContext) gridRoot(playerID models.PlayerID, grid supplyGrid) models.TerritoryID {
	root := grid.nodes[0]
	best := ctx.gridNamingRank(playerID, root)
	for _, nodeID := range grid.nodes[1:] {
		if rank := ctx.gridNamingRank(playerID, nodeID); rank < best || (rank == best && nodeID < root) {
			root, best = nodeID, rank
		}
	}
	return root
}

// capitalGridIndex is the index of the grid of playerID's capital; false
// without a capital or when no grid holds it.
func (ctx *resolutionContext) capitalGridIndex(playerID models.PlayerID) (int, bool) {
	capitalID, _, found := ctx.capitalTerritory(playerID)
	if !found {
		return 0, false
	}
	return ctx.winterGridIndexOf(playerID, capitalID)
}

// capitalGridNodes is the set of nodes of the grid of playerID's capital; empty
// when there is none. Read-only: it is built once per grid read.
func (ctx *resolutionContext) capitalGridNodes(playerID models.PlayerID) map[models.TerritoryID]bool {
	entry := ctx.winterGridEntryOf(playerID)
	if entry.capitalNodes == nil {
		entry.capitalNodes = make(map[models.TerritoryID]bool)
		if index, found := ctx.capitalGridIndex(playerID); found {
			for _, nodeID := range entry.grids[index].nodes {
				entry.capitalNodes[nodeID] = true
			}
		}
	}
	return entry.capitalNodes
}

// holdsWinterStock reports whether the territory carries a castle, a village or
// a supply depot: the infrastructures that keep a reserve and repatriate their
// surplus.
func (ctx *resolutionContext) holdsWinterStock(territoryID models.TerritoryID) bool {
	return ctx.hasSettlement(territoryID) || ctx.hasInfrastructure(territoryID, models.InfraTypeSupplyDepot)
}

// winterPaymentSources lists the stocks that pay for an investment at
// targetID, nearest first, controlled and not occupied against their
// controller. With onGrid they are the castles, villages and supply depots of
// the grid that holds or reaches the target; without it, or when no grid does
// (a territory about to become a capital, a player without a node), every
// castle and village the player controls, and the supply depots of the grid of
// their capital: the fief, rank, annexation, inquiry and cardinal
// orders pay that way. A depot only pays as a node of a grid.
func (ctx *resolutionContext) winterPaymentSources(playerID models.PlayerID, targetID models.TerritoryID, onGrid bool) []models.TerritoryID {
	scope := ctx.winterPayScopeFor(playerID, targetID, onGrid)
	distances := ctx.winterDistances(targetID)
	type source struct {
		territoryID models.TerritoryID
		distance    int
		reachable   bool
	}
	sources := make([]source, 0)
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if !ctx.paysWinter(playerID, territoryID, scope) {
			continue
		}
		distance, reachable := distances[territoryID]
		sources = append(sources, source{territoryID: territoryID, distance: distance, reachable: reachable})
	}
	sort.Slice(sources, func(i, j int) bool {
		if sources[i].reachable != sources[j].reachable {
			return sources[i].reachable
		}
		if sources[i].reachable && sources[i].distance != sources[j].distance {
			return sources[i].distance < sources[j].distance
		}
		return sources[i].territoryID < sources[j].territoryID
	})
	ordered := make([]models.TerritoryID, len(sources))
	for index, source := range sources {
		ordered[index] = source.territoryID
	}
	return ordered
}

// winterPayScope says which stocks of a player may pay a winter investment:
// with restricted, only the castles, villages and supply depots that are nodes
// of the grids listed in nodes; without it, every castle and village, and the
// supply depots listed in depots.
type winterPayScope struct {
	restricted bool
	nodes      map[models.TerritoryID]bool
	depots     map[models.TerritoryID]bool
}

// winterPayScopeFor is the scope of an investment at targetID: the grid that
// holds or reaches it with onGrid, else (or when no grid does) every castle
// and village, and the depots of the grid of the player's capital.
func (ctx *resolutionContext) winterPayScopeFor(playerID models.PlayerID, targetID models.TerritoryID, onGrid bool) winterPayScope {
	if onGrid {
		if grid, found := ctx.winterGridOf(playerID, targetID); found {
			nodes := make(map[models.TerritoryID]bool, len(grid.nodes))
			for _, nodeID := range grid.nodes {
				nodes[nodeID] = true
			}
			return winterPayScope{restricted: true, nodes: nodes, depots: nodes}
		}
	}
	return winterPayScope{depots: ctx.capitalGridNodes(playerID)}
}

// winterReserveScope is the scope of the estimate of a sheet: the nodes of
// every grid of the player, or no restriction when the player has none.
func (ctx *resolutionContext) winterReserveScope(playerID models.PlayerID) winterPayScope {
	grids, restricted := ctx.winterGrids(playerID)
	if !restricted {
		return winterPayScope{}
	}
	nodes := make(map[models.TerritoryID]bool)
	for _, grid := range grids {
		for _, nodeID := range grid.nodes {
			nodes[nodeID] = true
		}
	}
	return winterPayScope{restricted: true, nodes: nodes, depots: nodes}
}

// paysWinter reports whether the stock of territoryID can pay a winter
// investment of playerID within scope: controlled at the start of the winter, a
// castle or village (a ruin still pays from whatever it holds) or a supply
// depot of the scope, and not occupied against its controller, which pays for
// no investment, its own or anyone else's (titres.md).
func (ctx *resolutionContext) paysWinter(playerID models.PlayerID, territoryID models.TerritoryID, scope winterPayScope) bool {
	if !ctx.controlsTerritory(playerID, territoryID) || (scope.restricted && !scope.nodes[territoryID]) {
		return false
	}
	if !ctx.hasSettlement(territoryID) && !(ctx.hasInfrastructure(territoryID, models.InfraTypeSupplyDepot) && scope.depots[territoryID]) {
		return false
	}
	return !ctx.occupiedAgainstStartController(territoryID, ctx.currentArmyAt(territoryID))
}

func (ctx *resolutionContext) winterDistances(startID models.TerritoryID) map[models.TerritoryID]int {
	if !ctx.territoryExists(startID) {
		return map[models.TerritoryID]int{}
	}
	distances := map[models.TerritoryID]int{startID: 0}
	queue := []models.TerritoryID{startID}
	for len(queue) > 0 {
		territoryID := queue[0]
		queue = queue[1:]
		for _, neighborID := range ctx.sortedNeighbors(territoryID) {
			if _, visited := distances[neighborID]; visited {
				continue
			}
			distances[neighborID] = distances[territoryID] + 1
			queue = append(queue, neighborID)
		}
	}
	return distances
}

func (ctx *resolutionContext) millCanBeBuiltAt(territoryID models.TerritoryID) bool {
	if ctx.hasActiveSettlement(territoryID) {
		return true
	}
	for _, neighborID := range ctx.sortedNeighbors(territoryID) {
		if ctx.hasActiveSettlement(neighborID) {
			return true
		}
	}
	return false
}

func isBuildableInfrastructure(infrastructureType models.InfraType) bool {
	switch infrastructureType {
	case models.InfraTypeMill, models.InfraTypeCastle, models.InfraTypeSupplyDepot:
		return true
	}
	return false
}

func infrastructureCost(costs assetgen.Costs, infrastructureType models.InfraType) (int, bool) {
	switch infrastructureType {
	case models.InfraTypeMill:
		return millCostForLevel(costs, 1)
	case models.InfraTypeCastle:
		return costs.Castle, true
	case models.InfraTypeSupplyDepot:
		return costs.SupplyDepot, true
	}
	return 0, false
}

func millCostForLevel(costs assetgen.Costs, targetLevel int) (int, bool) {
	if targetLevel < 1 || targetLevel > len(costs.MillLevels) {
		return 0, false
	}
	return costs.MillLevels[targetLevel-1], true
}

func (ctx *resolutionContext) addWinterInfrastructure(infrastructureType models.InfraType, territoryID models.TerritoryID) *models.Infrastructure {
	infrastructure := models.Infrastructure{
		ID:          NextInfrastructureID(ctx.state.Infrastructures),
		Type:        infrastructureType,
		Level:       infrastructureType.StartingLevel(),
		TerritoryID: territoryID,
	}
	ctx.state.Infrastructures = append(ctx.state.Infrastructures, infrastructure)
	state := ctx.state.TerritoryStates[territoryID]
	infrastructureID := infrastructure.ID
	state.Infrastructures = &infrastructureID
	ctx.state.TerritoryStates[territoryID] = state
	ctx.rebuildIndexes()
	return ctx.infrastructuresByID[infrastructure.ID]
}

// nextNobleID scans both the living nobles and the lineage of removed ones:
// a dead noble's ID must stay reserved forever rather than be handed out
// again to a later recruit (specs/succession.md § Lignée).
func nextNobleID(nobles []models.Noble, removedNobles []models.RemovedNoble) models.NobleID {
	ids := nobleIDs(nobles)
	for _, removed := range removedNobles {
		ids = append(ids, string(removed.ID))
	}
	return models.NobleID(fmt.Sprintf("N%d", nextIDSequence(ids, 'N')))
}

// NextInfrastructureID is the identifier the next infrastructure takes.
func NextInfrastructureID(infrastructures []models.Infrastructure) models.InfraID {
	return models.InfraID(fmt.Sprintf("I%d", nextIDSequence(infrastructureIDs(infrastructures), 'I')))
}

func nextIDSequence(ids []string, prefix byte) int {
	next := 1
	for _, id := range ids {
		if len(id) < 2 || id[0] != prefix {
			continue
		}
		sequence, err := strconv.Atoi(id[1:])
		if err == nil && sequence >= next {
			next = sequence + 1
		}
	}
	return next
}

func nobleIDs(nobles []models.Noble) []string {
	ids := make([]string, len(nobles))
	for index, noble := range nobles {
		ids[index] = string(noble.ID)
	}
	return ids
}

func infrastructureIDs(infrastructures []models.Infrastructure) []string {
	ids := make([]string, len(infrastructures))
	for index, infrastructure := range infrastructures {
		ids[index] = string(infrastructure.ID)
	}
	return ids
}

func winterStocks(ctx *resolutionContext) map[models.TerritoryID]int {
	stocks := make(map[models.TerritoryID]int, len(ctx.state.TerritoryStates))
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		stocks[territoryID] = ctx.state.TerritoryStates[territoryID].Resources
	}
	return stocks
}

func (ctx *resolutionContext) conserveWinterStocks() {
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		state := ctx.state.TerritoryStates[territoryID]
		// A mill or a supply depot conserves its stock exactly like a castle or
		// village (see #195) and keeps it on its own case.
		if !ctx.hasSettlement(territoryID) && !ctx.hasInfrastructure(territoryID, models.InfraTypeMill) &&
			!ctx.hasInfrastructure(territoryID, models.InfraTypeSupplyDepot) {
			state.Resources = 0
			ctx.state.TerritoryStates[territoryID] = state
			continue
		}
		state.Resources = (state.Resources + ctx.balance.WinterStockDivisor - 1) / ctx.balance.WinterStockDivisor
		ctx.state.TerritoryStates[territoryID] = state
	}
}

// repatriationCapital is the capital a territory's winter stock is brought
// back to: the capital of its fief, or the capital of its controller outside a
// fief. None when the territory has no start-of-winter controller, when it is
// occupied against that controller (its stock stays there), when the controller
// has no capital, or when that capital is itself occupied.
func (ctx *resolutionContext) repatriationCapital(territoryID models.TerritoryID) (models.TerritoryID, bool) {
	controllerID, controlled := ctx.controllerAtStart(territoryID)
	if !controlled || ctx.occupiedAgainstStartController(territoryID, ctx.currentArmyAt(territoryID)) {
		return "", false
	}
	capitalTerritoryID, _, hasCapital := ctx.capitalTerritory(controllerID)
	if fief := ctx.territoryFief(controllerID, territoryID); fief != nil {
		capitalTerritoryID, hasCapital = fief.CapitalTerritoryID, true
	}
	if !hasCapital || ctx.occupiedAgainstStartController(capitalTerritoryID, ctx.currentArmyAt(capitalTerritoryID)) {
		return "", false
	}
	return capitalTerritoryID, true
}

// moveStock moves amount resources from one territory's stock to another's.
func (ctx *resolutionContext) moveStock(fromID, toID models.TerritoryID, amount int) {
	from := ctx.state.TerritoryStates[fromID]
	from.Resources -= amount
	ctx.state.TerritoryStates[fromID] = from
	to := ctx.state.TerritoryStates[toID]
	to.Resources += amount
	ctx.state.TerritoryStates[toID] = to
}

// repatriateWinterStocks leaves each castle, village and supply depot outside a
// capital its reserve (village_stock_cap for a village or a depot,
// castle_stock_cap) and sends the rest to the
// capital of its fief, or of its controller outside a fief, when that capital
// is in the same grid: a settlement that is no node (a ruined village), or a
// node the grid does not link to its capital (beyond supply_range, or cut by an
// enemy army), keeps its stock. Grids are read like
// the distribution reads them: on the start-of-winter control and the current
// armies.
func (ctx *resolutionContext) repatriateWinterStocks() {
	grids := make(map[models.PlayerID][]supplyGrid)
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if !ctx.holdsWinterStock(territoryID) {
			continue
		}
		capitalTerritoryID, ok := ctx.repatriationCapital(territoryID)
		if !ok || capitalTerritoryID == territoryID {
			continue
		}
		controllerID, _ := ctx.controllerAtStart(territoryID)
		if ctx.isCapitalOf(controllerID, territoryID) {
			continue
		}
		if _, known := grids[controllerID]; !known {
			grids[controllerID] = ctx.playerGrids(controllerID, ctx.controllerAtStart)
		}
		if !slices.ContainsFunc(grids[controllerID], func(grid supplyGrid) bool {
			return slices.Contains(grid.nodes, territoryID) && slices.Contains(grid.nodes, capitalTerritoryID)
		}) {
			continue
		}
		maximum := ctx.balance.VillageStockCap
		if ctx.hasCastle(territoryID) {
			maximum = ctx.balance.CastleStockCap
		}
		if surplus := ctx.state.TerritoryStates[territoryID].Resources - maximum; surplus > 0 {
			ctx.moveStock(territoryID, capitalTerritoryID, surplus)
		}
	}
}

// distributeCapitalStocks hands out, one R at a time, what each capital holds
// above 1 R to the castles, villages and supply depots of its grid that have
// no stock, nearest first (trigram tie-break). Capitals go player by player:
// the player's capital, then the capitals of its fiefs by trigram. The grid is
// read on the start-of-winter control and the current armies: a node occupied
// against its controller, or cut off from the capital by an enemy army, is not
// part of it and receives nothing (economie.md, "Hiver").
func (ctx *resolutionContext) distributeCapitalStocks() {
	for _, player := range ctx.state.Players {
		capitals := make([]models.TerritoryID, 0)
		if capitalID, _, ok := ctx.capitalTerritory(player.ID); ok {
			capitals = append(capitals, capitalID)
		}
		fiefCapitals := make([]models.TerritoryID, 0)
		for _, fief := range ctx.state.Fiefs {
			if fief.OwnerID == player.ID {
				fiefCapitals = append(fiefCapitals, fief.CapitalTerritoryID)
			}
		}
		sortTerritoryIDs(fiefCapitals)
		for _, capitalID := range fiefCapitals {
			if !slices.Contains(capitals, capitalID) {
				capitals = append(capitals, capitalID)
			}
		}
		grids := ctx.playerGrids(player.ID, ctx.controllerAtStart)
		for _, capitalID := range capitals {
			ctx.distributeFromCapital(player.ID, capitalID, grids)
		}
	}
}

// distributeFromCapital hands out the stock of capitalID to the nodes of its
// grid among grids, the grids of ownerID at the start of the winter.
func (ctx *resolutionContext) distributeFromCapital(ownerID models.PlayerID, capitalID models.TerritoryID, grids []supplyGrid) {
	for _, grid := range grids {
		if !slices.Contains(grid.nodes, capitalID) {
			continue
		}
		for _, nodeID := range ctx.gridOrderFrom(grid, capitalID) {
			if ctx.state.TerritoryStates[capitalID].Resources <= 1 {
				return
			}
			if ctx.occupiedAgainstStartController(nodeID, ctx.currentArmyAt(nodeID)) {
				// A node the player occupies against its controller receives nothing.
				continue
			}
			if ctx.state.TerritoryStates[nodeID].Resources != 0 ||
				!(ctx.hasActiveSettlement(nodeID) || ctx.hasInfrastructure(nodeID, models.InfraTypeSupplyDepot)) {
				continue
			}
			ctx.moveStock(capitalID, nodeID, 1)
			ctx.events = append(ctx.events, Event{
				Type:           EventTypeWinterHandout,
				Phase:          winterPhase,
				OwnerID:        ownerID,
				TerritoryID:    nodeID,
				SourceID:       capitalID,
				DestinationID:  nodeID,
				ResourceAmount: 1,
			})
		}
		return
	}
}

// isCapitalOf reports whether territoryID is the capital of playerID.
func (ctx *resolutionContext) isCapitalOf(playerID models.PlayerID, territoryID models.TerritoryID) bool {
	capitalID, _, ok := ctx.capitalTerritory(playerID)
	return ok && capitalID == territoryID
}

func (ctx *resolutionContext) emitWinterStockEvents(stockBefore map[models.TerritoryID]int) {
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		state := ctx.state.TerritoryStates[territoryID]
		if !ctx.hasSettlement(territoryID) && stockBefore[territoryID] == 0 && state.Resources == 0 {
			continue
		}
		// The control the winter ends on, once emitAbandonedControl has
		// reported what its orders unanchored.
		ownerID, _ := ctx.controllerNow(territoryID)
		ctx.events = append(ctx.events, Event{
			Type:        EventTypeWinterStock,
			Phase:       winterPhase,
			OwnerID:     ownerID,
			TerritoryID: territoryID,
			StockBefore: stockBefore[territoryID],
			StockAfter:  state.Resources,
		})
	}
}

// executeManagementOrders runs the non-royal orders of the sheets, players by
// identifier then sheet order, restricted to one pass: the resource transfers
// (G), the cardinal bids (N C) or every other order.
func (ctx *resolutionContext) executeManagementOrders(orders map[models.PlayerID][]models.WinterOrder, firstNameRNG *rand.Rand, pass managementPass) {
	for _, playerID := range sortedPlayerIDs(ctx.state.Players) {
		for _, order := range orders[playerID] {
			if order.Type.IsRoyal() || passOf(order) != pass {
				continue
			}
			executeWinterOrder(ctx, playerID, order, firstNameRNG)
		}
	}
}

// managementPass splits the management orders of stage 2: the gifts first, the
// cardinal bids next (ranked before any other spending, so that a failed bid
// leaves its R to the remaining orders), then every other order.
type managementPass int

const (
	transferPass managementPass = iota
	cardinalBidPass
	otherOrderPass
)

func passOf(order models.WinterOrder) managementPass {
	switch order.Type {
	case models.WinterOrderTypeTransfer:
		return transferPass
	case models.WinterOrderTypeBuyCardinal:
		return cardinalBidPass
	}
	return otherOrderPass
}
