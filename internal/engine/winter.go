package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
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
	stockBeforeConservation := winterStocks(ctx)
	ctx.conserveWinterStocks()
	ctx.resolveProsperity(stockBeforeConservation)
	// Mills pour into their castle or village first, so that settlement's
	// repatriation carries the mill stock on to the capital.
	ctx.pourMillStocks()
	ctx.repatriateWinterStocks()
	// Reported after repatriation: a capital replaced this same winter by E C
	// still rapatriates its surplus above as the old capital before losing its
	// anchor here (#215).
	ctx.emitAbandonedControl(ctx.startControl)
	ctx.emitWinterStockEvents(stockBefore)
	// Stage 9: trials filed at stage 3, after everything else of the winter.
	ctx.judgeWinterTrials()
	// Still stage 9: assassinations, then justice, come after the trial verdicts.
	ctx.resolveWinterEventCards()
	// The elections are settled: the call and the candidacies end with the winter.
	state.ElectionCall = nil
	state.Candidacies = nil

	if err := state.Validate(); err != nil {
		return Resolution{}, fmt.Errorf("engine: resolve winter: invalid result: %w", err)
	}
	return Resolution{
		State:  state,
		Events: append([]Event(nil), ctx.events...),
	}, nil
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
		Phase:         winterPhase,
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

func (ctx *resolutionContext) payWinterCost(playerID models.PlayerID, targetID models.TerritoryID, cost int) (int, bool) {
	return ctx.payFromSources(ctx.winterPaymentSources(playerID, targetID), cost)
}

// payFromSources spends cost across sources in order, draining each one
// before moving to the next. It fails without spending anything when the
// combined stock of every source falls short.
func (ctx *resolutionContext) payFromSources(sources []models.TerritoryID, cost int) (int, bool) {
	if cost == 0 {
		return 0, true
	}
	total := 0
	for _, sourceID := range sources {
		total += ctx.state.TerritoryStates[sourceID].Resources
	}
	if total < cost {
		return 0, false
	}
	remaining := cost
	spent := 0
	for _, sourceID := range sources {
		if remaining == 0 {
			break
		}
		state := ctx.state.TerritoryStates[sourceID]
		paid := min(state.Resources, remaining)
		state.Resources -= paid
		ctx.state.TerritoryStates[sourceID] = state
		remaining -= paid
		spent += paid
	}
	return spent, true
}

// millUpgradePaymentSources is the payment order for upgrading the mill at
// millID: its own stock first (the one exception to "only castles and
// villages pay"), then the single settlement its production would be routed
// to (its adjacent castle under the same control, else its adjacent village,
// per millRecipient), then the usual winter payment network as a fallback for
// anything farther out.
func (ctx *resolutionContext) millUpgradePaymentSources(playerID models.PlayerID, millID models.TerritoryID) []models.TerritoryID {
	sources := []models.TerritoryID{millID}
	if recipientID := millRecipientIn(ctx, millID, ctx.controllerAtStart); recipientID != millID && !ctx.occupiedAgainstStartController(recipientID, ctx.currentArmyAt(recipientID)) {
		sources = append(sources, recipientID)
	}
	seen := make(map[models.TerritoryID]bool, len(sources))
	for _, sourceID := range sources {
		seen[sourceID] = true
	}
	for _, sourceID := range ctx.winterPaymentSources(playerID, millID) {
		if seen[sourceID] {
			continue
		}
		sources = append(sources, sourceID)
		seen[sourceID] = true
	}
	return sources
}

func (ctx *resolutionContext) winterPaymentSources(playerID models.PlayerID, targetID models.TerritoryID) []models.TerritoryID {
	distances := ctx.winterDistances(targetID)
	type source struct {
		territoryID models.TerritoryID
		distance    int
		reachable   bool
	}
	sources := make([]source, 0)
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if !ctx.controlsTerritory(playerID, territoryID) || !ctx.hasSettlement(territoryID) {
			continue
		}
		if ctx.occupiedAgainstStartController(territoryID, ctx.currentArmyAt(territoryID)) {
			// A settlement occupied against its controller pays for no
			// winter investment, its own or anyone else's (titres.md).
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
		if sources[i].territoryID != sources[j].territoryID {
			return sources[i].territoryID < sources[j].territoryID
		}
		return sources[i].territoryID < sources[j].territoryID
	})
	ordered := make([]models.TerritoryID, len(sources))
	for index, source := range sources {
		ordered[index] = source.territoryID
	}
	return ordered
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
		if ctx.hasInfrastructure(territoryID, models.InfraTypeSupplyDepot) {
			continue
		}
		// A mill conserves its stock exactly like a castle or village (see
		// #195); pourMillStocks then pours it into the settlement its
		// production feeds, if any (#470).
		if !ctx.hasSettlement(territoryID) && !ctx.hasInfrastructure(territoryID, models.InfraTypeMill) {
			state.Resources = 0
			ctx.state.TerritoryStates[territoryID] = state
			continue
		}
		state.Resources = (state.Resources + ctx.balance.WinterStockDivisor - 1) / ctx.balance.WinterStockDivisor
		ctx.state.TerritoryStates[territoryID] = state
	}
}

// repatriationCapital is the capital a territory's winter stock is brought
// back to: none when the territory has no start-of-winter controller, when
// it is occupied against that controller (its stock stays there and follows
// the normal conservation rule, titres.md), or when the controller has no
// capital. Shared by pourMillStocks and repatriateWinterStocks so a mill and
// a settlement follow the same exceptions.
func (ctx *resolutionContext) repatriationCapital(territoryID models.TerritoryID) (models.TerritoryID, bool) {
	controllerID, controlled := ctx.controllerAtStart(territoryID)
	if !controlled || ctx.occupiedAgainstStartController(territoryID, ctx.currentArmyAt(territoryID)) {
		return "", false
	}
	capitalTerritoryID, _, hasCapital := ctx.capitalTerritory(controllerID)
	return capitalTerritoryID, hasCapital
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

// pourMillStocks moves the whole stock of every mill into its recipient
// (millRecipientIn on the start-of-winter control: the adjacent castle, else
// village, of the same controller), so repatriateWinterStocks then carries it
// on to the capital (#470). The stock stays on an uncontrolled or isolated
// mill (its own recipient), and wherever repatriationCapital finds no
// capital for the mill or its recipient.
func (ctx *resolutionContext) pourMillStocks() {
	for _, millID := range sortedStateTerritoryIDs(ctx) {
		stock := ctx.state.TerritoryStates[millID].Resources
		if stock == 0 || !ctx.hasInfrastructure(millID, models.InfraTypeMill) {
			continue
		}
		recipientID := millRecipientIn(ctx, millID, ctx.controllerAtStart)
		if recipientID == millID {
			continue
		}
		if _, ok := ctx.repatriationCapital(millID); !ok {
			continue
		}
		if _, ok := ctx.repatriationCapital(recipientID); !ok {
			continue
		}
		ctx.moveStock(millID, recipientID, stock)
	}
}

// repatriateWinterStocks sends each castle and village's conserved surplus
// above its cap to its controller's capital.
func (ctx *resolutionContext) repatriateWinterStocks() {
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if !ctx.hasSettlement(territoryID) {
			continue
		}
		capitalTerritoryID, ok := ctx.repatriationCapital(territoryID)
		if !ok || capitalTerritoryID == territoryID {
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
