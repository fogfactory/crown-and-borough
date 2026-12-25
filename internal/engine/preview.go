package engine

import (
	"errors"
	"fmt"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// OrdersPreview is a dry run of one player's draft against the current state.
// It never changes the game. Unlike ResolveTurn, it keeps going past invalid
// lines so a client can show the valid orders next to the errors, and it
// reports the outcome the winter resolver would give each winter line if the
// player's sheet were resolved alone.
type OrdersPreview struct {
	// Errors lists every problem that would reject the submission, followed by
	// the chains the engine would refuse to receive.
	Errors []InputError
	// Warnings lists what does not reject the submission but may not run as
	// written. It covers the chains already under way (game state) and those of
	// the submission, taken one against the other. Its entries use the shape of
	// Errors: a code, a localizable message, the source and the noble.
	Warnings []PreviewWarning
	// Chains holds, per submitted chain, the order lines that parse.
	Chains []ChainPreview
	// Winter holds one entry per non-empty winter line, in source order.
	Winter []WinterLinePreview
	// Special holds one entry per card order (R N, C N, D N) or malformed line
	// of the special orders, in source order. The other special lines carry no
	// simulated outcome.
	Special []WinterLinePreview
	// WinterCost is set during winter only.
	WinterCost *WinterCostPreview
	// TroopCap is the troop cap of the player once the winter sheet has run,
	// set during winter only.
	TroopCap *TroopCapPreview
}

// TroopCapPreview is the troop cap of the player after the simulated winter
// sheet: Total is the troops before the end of winter drops the excess, Vanish
// the troops that would vanish with it.
type TroopCapPreview struct {
	Cap    int
	Total  int
	Vanish int
	// Marked is the troops that would vanish, by territory of their army.
	Marked map[models.TerritoryID]int
	// Breakdown is the cap term by term, once the sheet has run.
	Breakdown TroopCapBreakdown
	// Armies are the armies the end of winter would demobilize, in the order of
	// the list frozen at the opening of winter.
	Armies []TroopCapMarkedArmy
}

// ChainPreview is the parsed content of one submitted chain.
type ChainPreview struct {
	Noble  models.NobleCode
	Orders []models.Order
	// Legs holds, per order, the legs of a maneuver (nil for other orders), as
	// the army of the player on the first order would take them.
	Legs [][]ManeuverLeg
	// Paths holds, per order, the route of a transfer (nil for other orders).
	Paths [][]models.TerritoryID
}

// WinterLinePreview is one winter line: exactly one of Order, Discard or
// ParseError is set. Applied, Reason, Cost, Level and Territory describe the
// simulated outcome of Order.
type WinterLinePreview struct {
	Line        int
	Order       *models.WinterOrder
	Discard     *models.DeckOrder
	Play        *models.DeckOrder
	ParseError  *InputError
	Applied     bool
	Reason      string
	Cost        int
	Level       int
	Territory   models.TerritoryID
	Territories []models.TerritoryID
	// Debits is where Cost was taken from, in payment order; line numbers
	// are those of the sheet, so the map can tag each stock with the line
	// that spends it.
	Debits []StockDebit
	// Payers are the stocks that can pay the line, nearest to its territory
	// first (the castles and villages of the grid that holds or reaches it),
	// read on the start of the winter; empty when the line pays nothing or its
	// territory is outside every grid.
	Payers []models.TerritoryID
	// Grid is the index in WinterCost.Grids of the grid that pays the line (its
	// first debit, else the grid holding or reaching its territory); nil with a
	// single grid or when no grid does.
	Grid *int
}

// WinterStockPreview is what one stock of the player holds before the winter
// and at the end of the simulated winter, once the sheet, the repatriation, the
// handout and the conservation have run.
type WinterStockPreview struct {
	Territory models.TerritoryID
	Before    int
	// AfterSheet is the stock once the sheet has paid; Repatriated what the
	// repatriation moved (negative: sent to the capital, positive: received);
	// Handout what the handout moved (positive: received, negative: given);
	// BeforeConservation the stock the conservation divides, and After what
	// it keeps.
	AfterSheet         int
	Repatriated        int
	Handout            int
	BeforeConservation int
	After              int
	// Grid is the index in WinterCost.Grids of the grid that holds the stock;
	// nil with a single grid or when no grid does.
	Grid *int
}

// WinterCostPreview compares the resources the simulated winter sheet spends
// with the player's payment reserves (controlled castles and villages).
type WinterCostPreview struct {
	Spent int
	// Given is the sum of the G orders of the sheet: they resolve first and
	// leave Available (net of them) to the other orders.
	Given     int
	Available int
	// Conserved is what the player's stocks hold at the end of the simulated
	// winter, once repatriation, distribution and conservation have run on
	// the sheet's outcome: the interface shows it as the expected
	// conservation of what the sheet leaves (Available - Spent).
	Conserved int
	// Stocks lists the stocks of the player that hold something before or
	// after the simulated winter, by territory.
	Stocks []WinterStockPreview
	// Divisor is the winter stock divisor: a stock keeps its half, rounded up.
	Divisor int
	// Grids lists every supply grid when the player has several, with its own
	// figures: a grid only pays for what it holds or reaches, while Available
	// is the total of all of them.
	Grids []WinterGridCost
}

// WinterGridCost is the winter spending of one supply grid against its own
// reserves.
type WinterGridCost struct {
	// Root names the grid: its best-ranked node (see gridRoot). Nodes are all the
	// castles, villages and depots of the grid.
	Root  models.TerritoryID
	Nodes []models.TerritoryID
	// Capital tells the grid of the player's capital: the one the orders that
	// name no grid (fief, rank, annexation...) draw their depots from.
	Capital   bool
	Spent     int
	Given     int
	Available int
	// Lines is what each line of the sheet spends or gives from the grid, so
	// that the interface can tell the drafted part of the spending.
	Lines []WinterGridLine
}

// WinterGridLine is the part of a sheet line that a grid pays.
type WinterGridLine struct {
	Line  int
	Spent int
	Given int
}

// PreviewOrders dry-runs input, which must already belong to playerID.
func PreviewOrders(game *models.GameState, balance assetgen.Balance, playerID models.PlayerID, input OrdersInput) (OrdersPreview, error) {
	preview := OrdersPreview{Errors: []InputError{}, Warnings: []PreviewWarning{}, Chains: []ChainPreview{}, Winter: []WinterLinePreview{}, Special: []WinterLinePreview{}}
	if game == nil {
		return preview, fmt.Errorf("engine: preview orders: nil game state")
	}

	report, err := ResolveTurn(game, balance, input)
	var inputErrors *InputErrors
	switch {
	case errors.As(err, &inputErrors):
		preview.Errors = append(preview.Errors, inputErrors.Errors...)
	case err != nil:
		return preview, err
	default:
		for _, reception := range report.Receptions {
			if reception.Received {
				continue
			}
			preview.Errors = append(preview.Errors, InputError{
				Player:      reception.Player,
				Noble:       reception.Noble,
				Source:      InputSourceChain,
				Code:        "not_received",
				Message:     reception.Reason,
				MessageKey:  reception.ReasonKey,
				MessageArgs: reception.ReasonArgs,
			})
		}
	}

	appeasementErrors := ValidateAppeasements(game, balance, input)
	markSource(appeasementErrors, 0, InputSourceSpecial)
	preview.Errors = append(preview.Errors, appeasementErrors...)

	if game.Phase() == models.TurnPhaseCandidacy {
		// Only the candidacies read: the rest is in Errors.
		previewCandidacies(&preview, game, balance, playerID, input)
		return preview, nil
	}
	if game.Phase() == models.TurnPhaseRegular {
		preview.Warnings = previewChainWarnings(game, balance, playerID, input)
		router := NewTransferRouter(game, balance)
		for _, submission := range input.Chains {
			chain, _ := orders.ParseChain(submission.Text, game)
			preview.Chains = append(preview.Chains, ChainPreview{
				Noble:  submission.Noble,
				Orders: chain.Orders,
				Legs:   previewManeuverLegs(game, playerID, chain),
				Paths:  router.Paths(playerID, chain.Orders),
			})
		}
		if err := previewSpecialCards(&preview, game, balance, playerID, input); err != nil {
			return preview, err
		}
		preview.Warnings = append(preview.Warnings, rejectedWinterWarnings(playerID, preview.Special, InputSourceSpecial)...)
		// The winter sheet exists in winter only: a line sent outside it was
		// already rejected by the input validation.
		return preview, nil
	}

	lines := make([]string, 0, len(input.Winter))
	for _, submission := range input.Winter {
		lines = append(lines, submission.Lines)
	}
	if err := previewWinter(&preview, game, balance, playerID, strings.Join(lines, "\n")); err != nil {
		return preview, err
	}
	preview.Warnings = append(preview.Warnings, rejectedWinterWarnings(playerID, preview.Winter, InputSourceWinter)...)
	return preview, nil
}

// hidesJusticeOutcome tells a rejection the draft preview must keep silent: a
// Justice card whose target is gone at stage 9, because a card or a trial of
// the same sheet executed them first. The parser only accepts living nobles, so
// showing it would tell the drafting player that the target was liable, which
// is what the card gambles on (specs/ordres-speciaux.md § Justice).
func hidesJusticeOutcome(play models.DeckOrder, event Event) bool {
	return play.Kind == models.CardKindJustice && event.Reason == JusticeUnknownNobleReason
}

// previewSpecialCards simulates the noble-deck card orders (R N, C N, D N) of
// the special orders, which resolve at the start of the turn, and lists them
// with the malformed lines in preview.Special. It only runs outside winter,
// where the winter sheet does not exist.
func previewSpecialCards(preview *OrdersPreview, game *models.GameState, balance assetgen.Balance, playerID models.PlayerID, input OrdersInput) error {
	texts := make([]string, 0, len(input.Special))
	for _, submission := range input.Special {
		if submission.Player == playerID {
			texts = append(texts, submission.Text)
		}
	}
	cardOrders := []models.WinterOrder{}
	discards := []models.DeckOrder{}
	for _, line := range orders.ParseSpecialLines(strings.Join(texts, "\n"), game) {
		entry := WinterLinePreview{Line: line.Line}
		switch {
		case line.Error != nil:
			parseError := newInputError(playerID, "", line.Line, "parse_"+line.Error.Code, line.Error.MessageKey, line.Error.MessageArgs...)
			parseError.Source = InputSourceSpecial
			entry.ParseError = &parseError
		case line.Card != nil:
			order := *line.Card
			order.ID = models.OrderID(fmt.Sprintf("S%d", line.Line))
			cardOrders = append(cardOrders, order)
			entry.Order = &order
		default:
			// The cards discarded or played free the places a noble draw of the
			// same sheet needs: a played card counts as a discarded one here.
			if line.Deck != nil && (line.Deck.Type == models.DeckOrderTypeDiscard || line.Deck.Type == models.DeckOrderTypePlay) {
				discard := *line.Deck
				discard.Type = models.DeckOrderTypeDiscard
				discards = append(discards, discard)
			}
			continue
		}
		preview.Special = append(preview.Special, entry)
	}
	if len(cardOrders) == 0 {
		return nil
	}
	events, _, err := applyCharacterCardOrders(cloneGameState(game), balance, map[models.PlayerID][]models.DeckOrder{playerID: discards}, map[models.PlayerID][]models.WinterOrder{playerID: cardOrders})
	if err != nil {
		return fmt.Errorf("engine: preview card orders: %w", err)
	}
	outcomes := firstOutcomes(events)
	for index := range preview.Special {
		entry := &preview.Special[index]
		if entry.Order == nil {
			continue
		}
		entry.Applied = true
		if event, ok := outcomes[entry.Order.ID]; ok {
			entry.Applied = event.Type != EventTypeRejected
			entry.Reason = event.Reason
			entry.Territory = event.TerritoryID
		}
	}
	return nil
}

func previewWinter(preview *OrdersPreview, game *models.GameState, balance assetgen.Balance, playerID models.PlayerID, text string) error {
	winterOrders := []models.WinterOrder{}
	deckOrders := []models.DeckOrder{}
	for _, line := range orders.ParseWinterSheetLines(text, game) {
		entry := WinterLinePreview{Line: line.Line}
		switch {
		case line.Error != nil:
			parseError := newInputError(playerID, "", line.Line, "parse_"+line.Error.Code, line.Error.MessageKey, line.Error.MessageArgs...)
			parseError.Source = InputSourceWinter
			entry.ParseError = &parseError
		case line.Deck != nil:
			deck := *line.Deck
			deck.ID = models.OrderID(fmt.Sprintf("D%d", line.Line))
			deckOrders = append(deckOrders, deck)
			if deck.Type == models.DeckOrderTypePlay {
				entry.Play = &deck
			} else {
				entry.Discard = &deck
			}
		default:
			order := *line.Winter
			order.ID = models.OrderID(fmt.Sprintf("W%d", line.Line))
			winterOrders = append(winterOrders, order)
			entry.Order = &order
			entry.Territories = append([]models.TerritoryID(nil), order.TerritoryIDs...)
		}
		preview.Winter = append(preview.Winter, entry)
	}

	reserves := winterPaymentReserves(game, balance, playerID, winterOrders)
	cost := &WinterCostPreview{Available: sumStocks(reserves)}
	preview.WinterCost = cost

	resolution, err := ResolveWinterWithDeckOrders(game, balance,
		map[models.PlayerID][]models.WinterOrder{playerID: winterOrders},
		map[models.PlayerID][]models.DeckOrder{playerID: deckOrders},
	)
	if err != nil {
		return fmt.Errorf("engine: preview winter: %w", err)
	}
	events := resolution.Events
	vanish := 0
	marked := map[models.TerritoryID]int{}
	for _, event := range events {
		if event.Type == EventTypeTroopsDisbanded && event.OwnerID == playerID {
			vanish += event.Troops
			marked[event.TerritoryID] += event.Troops
		}
	}
	preview.TroopCap = &TroopCapPreview{
		Cap:       TroopCap(resolution.State, balance.TroopCap, playerID),
		Total:     troopTotal(resolution.State, playerID) + vanish,
		Vanish:    vanish,
		Marked:    marked,
		Breakdown: TroopCapBreakdownOf(resolution.State, balance.TroopCap, playerID),
		Armies:    []TroopCapMarkedArmy{},
	}
	outcomes := firstOutcomes(events)
	cost.Conserved = playerStock(resolution.State, playerID)
	cost.Stocks = winterStockOutcomes(game, resolution.WinterTrace, playerID)
	cost.Divisor = balance.WinterStockDivisor
	startCtx := newResolutionContext(cloneGameState(game), balance)
	if vanish > 0 {
		// Ranking the armies walks the supply graph: only when troops vanish.
		preview.TroopCap.Armies = troopCapMarkedArmies(startCtx, playerID, events)
	}
	gridEntry := startCtx.winterGridEntryOf(playerID)
	// carried is, per grid of the player, what the lines of the sheet spend or
	// give from its stocks.
	carried := make([]WinterGridCost, len(gridEntry.grids))
	gridOfRoot := gridIndexByRoot(gridEntry)
	for index := range preview.Winter {
		entry := &preview.Winter[index]
		if entry.Play != nil {
			// A card played on the winter sheet is valid unless its resolution rejects it.
			entry.Applied = true
			if event, ok := outcomes[entry.Play.ID]; ok && event.Type == EventTypeRejected && !hidesJusticeOutcome(*entry.Play, event) {
				entry.Applied, entry.Reason = false, event.Reason
			}
			continue
		}
		if entry.Order == nil {
			continue
		}
		event, ok := outcomes[entry.Order.ID]
		if !ok {
			if isBallotOrder(*entry.Order) {
				// An accepted candidacy or vote emits no event: only its
				// rejection does, so silence means the line is valid.
				entry.Applied = true
				entry.Territory = winterOrderTerritory(game, *entry.Order)
			}
			continue
		}
		entry.Applied = event.Type != EventTypeRejected
		entry.Reason = event.Reason
		if event.Reason == "marriage_not_reciprocated" {
			// The other player's sheet is private: the preview cannot know
			// whether the marriage will be reciprocated, so the line stays
			// valid and is only flagged as pending.
			entry.Applied = true
			entry.Reason = "marriage_pending"
		}
		if event.Reason == "royal_accord_unused" && royalAccordOnOtherSheet(game, playerID, *entry.Order) {
			// The order an accord authorizes sits on its owner's private sheet:
			// the preview cannot know whether it will be there.
			entry.Applied = true
			entry.Reason = "royal_accord_pending"
		}
		entry.Cost = event.ResourceSpent
		entry.Debits = event.Debits
		if entry.Cost > 0 || event.Reason == "insufficient_resources" || event.Reason == "target_outside_grids" {
			target := winterOrderTerritory(game, *entry.Order)
			if _, found := startCtx.winterGridOf(playerID, target); found {
				entry.Payers = startCtx.winterPaymentSources(playerID, target, true)
			}
		}
		entry.Level = event.Level
		entry.Territory = event.TerritoryID
		if entry.Territory == "" {
			entry.Territory = winterOrderTerritory(game, *entry.Order)
		}
		if entry.Applied {
			if entry.Order.Type == models.WinterOrderTypeTransfer {
				cost.Given += entry.Cost
			} else {
				cost.Spent += entry.Cost
			}
		}
		if len(carried) > 1 {
			previewGridCarry(startCtx, playerID, entry, gridOfRoot, carried)
			entry.Grid = previewLineGrid(startCtx, playerID, entry, gridOfRoot)
		}
	}
	// G orders are paid first: what they give is no longer available to the
	// other orders.
	cost.Available -= cost.Given
	if len(carried) > 1 {
		for index := range cost.Stocks {
			if grid, found := startCtx.winterGridIndexOf(playerID, cost.Stocks[index].Territory); found {
				cost.Stocks[index].Grid = &grid
			}
		}
		cost.Grids = previewWinterGrids(startCtx, playerID, gridEntry.grids, reserves, carried)
	}
	return nil
}

// debitGrid is the grid of the sheet start that a debit was paid from: the one
// its tag names or, when an earlier line of the sheet changed the grids so that
// the name is unknown (a new node became their first), the one holding the
// debited stock.
func debitGrid(ctx *resolutionContext, playerID models.PlayerID, debit StockDebit, gridOfRoot map[models.TerritoryID]int) (int, bool) {
	if index, found := gridOfRoot[debit.Grid]; found {
		return index, true
	}
	return ctx.winterGridIndexOf(playerID, debit.Territory)
}

// previewGridCarry adds what a line spends or gives to the grids its debits
// come from. A refused line debits nothing: it counts for no grid.
func previewGridCarry(ctx *resolutionContext, playerID models.PlayerID, entry *WinterLinePreview, gridOfRoot map[models.TerritoryID]int, carried []WinterGridCost) {
	if entry.Order == nil || !entry.Applied || entry.Cost == 0 {
		return
	}
	gift := entry.Order.Type == models.WinterOrderTypeTransfer
	for _, debit := range entry.Debits {
		index, found := debitGrid(ctx, playerID, debit, gridOfRoot)
		if !found {
			continue
		}
		line := WinterGridLine{Line: entry.Line, Spent: debit.Amount}
		if gift {
			line = WinterGridLine{Line: entry.Line, Given: debit.Amount}
		}
		carried[index].Spent += line.Spent
		carried[index].Given += line.Given
		carried[index].Lines = append(carried[index].Lines, line)
	}
}

// previewLineGrid is the grid that pays a line: the one its first debit names,
// else the one holding or reaching its territory (a refused line); nil when no
// grid does.
func previewLineGrid(ctx *resolutionContext, playerID models.PlayerID, entry *WinterLinePreview, gridOfRoot map[models.TerritoryID]int) *int {
	if entry.Order == nil {
		return nil
	}
	for _, debit := range entry.Debits {
		if index, found := debitGrid(ctx, playerID, debit, gridOfRoot); found {
			return &index
		}
	}
	if entry.Territory == "" {
		return nil
	}
	if index, found := ctx.winterGridIndexOf(playerID, entry.Territory); found {
		return &index
	}
	return nil
}

// gridIndexByRoot finds a grid by its name (see gridRoot), as the debits name it.
func gridIndexByRoot(entry *winterGridEntry) map[models.TerritoryID]int {
	indexes := make(map[models.TerritoryID]int, len(entry.roots))
	for index, root := range entry.roots {
		indexes[root] = index
	}
	return indexes
}

// previewWinterGrids lists every grid of the player with its own reserves,
// net of the gifts it makes.
func previewWinterGrids(ctx *resolutionContext, playerID models.PlayerID, grids []supplyGrid, reserves map[models.TerritoryID]int, carried []WinterGridCost) []WinterGridCost {
	held := make([]int, len(grids))
	for territoryID, amount := range reserves {
		if index, found := ctx.winterGridIndexOf(playerID, territoryID); found {
			held[index] += amount
		}
	}
	entry := ctx.winterGridEntryOf(playerID)
	capitalGrid, hasCapitalGrid := ctx.capitalGridIndex(playerID)
	listed := make([]WinterGridCost, 0, len(grids))
	for index, grid := range grids {
		gridCost := carried[index]
		gridCost.Root = entry.roots[index]
		gridCost.Nodes = append([]models.TerritoryID(nil), grid.nodes...)
		gridCost.Capital = hasCapitalGrid && index == capitalGrid
		gridCost.Available = held[index] - gridCost.Given
		listed = append(listed, gridCost)
	}
	return listed
}

// playerStock is the sum of the stocks of the territories playerID controls.
func playerStock(game *models.GameState, playerID models.PlayerID) int {
	total := 0
	for territoryID, territoryState := range game.TerritoryStates {
		if controller, controlled := game.TerritoryController(territoryID); controlled && controller == playerID {
			total += territoryState.Resources
		}
	}
	return total
}

// royalAccordOnOtherSheet reports whether the order a royal accord authorizes
// belongs to another player's sheet: the owner of the fief for W X and W R,
// the controller of the capital for W F.
func royalAccordOnOtherSheet(game *models.GameState, playerID models.PlayerID, order models.WinterOrder) bool {
	switch order.Type {
	case models.WinterOrderTypeRoyalAnnex, models.WinterOrderTypeRoyalRank:
		for _, fief := range game.Fiefs {
			if fief.CapitalTerritoryID == order.TerritoryID {
				return fief.OwnerID != playerID
			}
		}
	case models.WinterOrderTypeRoyalFound:
		controller, controlled := game.TerritoryController(order.TerritoryID)
		return !controlled || controller != playerID
	}
	return false
}

// winterPaymentReserves is the stock a player can spend on winter orders, by
// territory: the resources of every controlled castle and village and of the
// supply depots that are nodes of a grid, plus the
// stock of any mill targeted by one of winterOrders' build lines, since a mill
// upgrade can pay for itself first (see #195's millUpgradePaymentSources). A
// settlement or mill occupied against its controller is excluded: it pays for
// no investment (titres.md).
func winterPaymentReserves(game *models.GameState, balance assetgen.Balance, playerID models.PlayerID, winterOrders []models.WinterOrder) map[models.TerritoryID]int {
	ctx := newResolutionContext(cloneGameState(game), balance)
	scope := ctx.winterReserveScope(playerID)
	counted := make(map[models.TerritoryID]int)
	for territoryID, territoryState := range game.TerritoryStates {
		if territoryState.Resources > 0 && ctx.paysWinter(playerID, territoryID, scope) {
			counted[territoryID] = territoryState.Resources
		}
	}
	for _, order := range winterOrders {
		if order.Type != models.WinterOrderTypeBuild || order.InfraType != models.InfraTypeMill {
			continue
		}
		if _, done := counted[order.TerritoryID]; done {
			continue
		}
		territoryState, exists := game.TerritoryStates[order.TerritoryID]
		if controller, controlled := game.TerritoryController(order.TerritoryID); !exists || !controlled || controller != playerID {
			continue
		}
		if territoryOccupiedAgainstController(game, order.TerritoryID) {
			continue
		}
		counted[order.TerritoryID] = territoryState.Resources
	}
	return counted
}

// sumStocks adds up the stocks of reserves.
func sumStocks(reserves map[models.TerritoryID]int) int {
	total := 0
	for _, amount := range reserves {
		total += amount
	}
	return total
}

// winterStockOutcomes lists, by territory, the stocks playerID controls at the
// start of the winter that hold something at a step of the simulated one.
func winterStockOutcomes(before *models.GameState, trace []WinterStockTrace, playerID models.PlayerID) []WinterStockPreview {
	var outcomes []WinterStockPreview
	for _, step := range trace {
		controller, controlled := before.TerritoryController(step.Territory)
		if !controlled || controller != playerID {
			continue
		}
		outcomes = append(outcomes, WinterStockPreview{
			Territory:          step.Territory,
			Before:             before.TerritoryStates[step.Territory].Resources,
			AfterSheet:         step.AfterSheet,
			Repatriated:        step.AfterRepatriation - step.AfterSheet,
			Handout:            step.BeforeConservation - step.AfterRepatriation,
			BeforeConservation: step.BeforeConservation,
			After:              step.After,
		})
	}
	return outcomes
}

// winterOrderTerritory locates an order that names a noble or a transfer
// source rather than a territory.
func winterOrderTerritory(game *models.GameState, order models.WinterOrder) models.TerritoryID {
	if order.TerritoryID != "" {
		return order.TerritoryID
	}
	if order.SourceID != "" {
		return order.SourceID
	}
	for _, noble := range game.Nobles {
		if models.NobleCode(noble.Code) == order.NobleCode {
			return noble.LocationID
		}
	}
	return ""
}

// isBallotOrder reports whether the order is an election candidacy or vote.
func isBallotOrder(order models.WinterOrder) bool {
	return order.Type == models.WinterOrderTypeCandidacy || order.Type == models.WinterOrderTypeVote
}

// previewManeuverLegs plans the maneuvers of a drafted chain for the army of
// playerID that receives it, if there is one.
func previewManeuverLegs(game *models.GameState, playerID models.PlayerID, chain models.Chain) [][]ManeuverLeg {
	army := orders.ReceivingArmy(game, chain)
	if army == nil || army.OwnerID != playerID {
		return nil
	}
	return PlanChainManeuvers(game, *army, chain.Orders, 0)
}

// firstOutcomes indexes the first event of each order that has an ID.
func firstOutcomes(events []Event) map[models.OrderID]Event {
	outcomes := make(map[models.OrderID]Event)
	for _, event := range events {
		if _, seen := outcomes[event.OrderID]; event.OrderID != "" && !seen {
			outcomes[event.OrderID] = event
		}
	}
	return outcomes
}

// previewCandidacies lists the K lines of the player's sheet of the candidacy
// turn with the outcome the call would give each of them: the noble is the
// player's and may stand, the election is called, and one candidacy per
// election.
func previewCandidacies(preview *OrdersPreview, game *models.GameState, balance assetgen.Balance, playerID models.PlayerID, input OrdersInput) {
	texts := make([]string, 0, len(input.Winter))
	for _, submission := range input.Winter {
		if submission.Player == playerID {
			texts = append(texts, submission.Lines)
		}
	}
	ctx := candidacyContext(game, balance)
	sheet := strings.Join(texts, "\n")
	for _, line := range orders.ParseWinterSheetLines(sheet, game) {
		entry := WinterLinePreview{Line: line.Line}
		switch {
		case isCandidacyParseError(line):
			parseError := newInputError(playerID, "", line.Line, "parse_"+line.Error.Code, line.Error.MessageKey, line.Error.MessageArgs...)
			parseError.Source = InputSourceWinter
			entry.ParseError = &parseError
		case line.Winter != nil && line.Winter.Type == models.WinterOrderTypeCandidacy:
			order := *line.Winter
			order.ID = models.OrderID(fmt.Sprintf("W%d", line.Line))
			entry.Order = &order
			entry.Territory = winterOrderTerritory(game, order)
			if _, _, reason := ctx.classifyCandidacy(playerID, order); reason != "" {
				entry.Reason = reason
			} else {
				entry.Applied = true
			}
		default:
			continue
		}
		preview.Winter = append(preview.Winter, entry)
	}
}
