package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
	"github.com/fogfactory/crown-and-borough/internal/turn"
)

// Winter line statuses of an orders preview.
const (
	winterLineApplied  = "applied"
	winterLineRejected = "rejected"
	winterLineInvalid  = "invalid"
	winterLineDiscard  = "discard"
)

// OrdersPreviewView is the dry run of a draft returned to the client while
// the player types, so the client never re-implements the order rules.
type OrdersPreviewView struct {
	Errors     []engine.InputError     `json:"errors"`
	Warnings   []engine.PreviewWarning `json:"warnings"`
	Chains     []ChainPreviewView      `json:"chains"`
	Winter     []WinterLinePreviewView `json:"winter"`
	Special    []WinterLinePreviewView `json:"special"`
	WinterCost *WinterCostPreviewView  `json:"winterCost,omitempty"`
	// TroopCap is the troop cap after the drafted winter sheet (winter only).
	TroopCap *TroopCapPreviewView `json:"troopCap,omitempty"`
}

// TroopCapPreviewView is the cap and the troops of the viewer once the drafted
// sheet has run: Vanish troops would disappear at the end of winter.
type TroopCapPreviewView struct {
	Cap    int `json:"cap"`
	Total  int `json:"total"`
	Vanish int `json:"vanish"`
	// Marked is the troops that would vanish, by territory of their army.
	Marked map[models.TerritoryID]int `json:"marked,omitempty"`
	// Breakdown is the cap term by term; its total is Cap.
	Breakdown engine.TroopCapBreakdown `json:"breakdown"`
	// Armies are the armies that would vanish, in the order of the list frozen
	// at the opening of winter.
	Armies []engine.TroopCapMarkedArmy `json:"armies"`
}

// ChainPreviewView lists the order lines of one drafted chain that parse.
type ChainPreviewView struct {
	Noble  models.NobleCode `json:"noble"`
	Orders []OrderView      `json:"orders"`
}

// WinterLinePreviewView is the simulated outcome of one winter line. Reason
// is an engine rejection reason; Message explains a line that does not parse.
type WinterLinePreviewView struct {
	Line           int                    `json:"line"`
	Status         string                 `json:"status"`
	Type           models.WinterOrderType `json:"type,omitempty"`
	Territory      models.TerritoryID     `json:"territory,omitempty"`
	Territories    []models.TerritoryID   `json:"territories,omitempty"`
	Source         models.TerritoryID     `json:"source,omitempty"`
	Target         models.TerritoryID     `json:"target,omitempty"`
	Amount         int                    `json:"amount,omitempty"`
	Infrastructure models.InfraType       `json:"infrastructure,omitempty"`
	Level          int                    `json:"level,omitempty"`
	Noble          models.NobleCode       `json:"noble,omitempty"`
	Cost           int                    `json:"cost,omitempty"`
	// Debits is where Cost is taken from, in payment order: the stocks the
	// map tags with `-X (line)`.
	Debits []StockDebitView `json:"debits,omitempty"`
	// Payers are the stocks that can pay the line, nearest first.
	Payers []models.TerritoryID `json:"payers,omitempty"`
	// Grid is the index in the grids of the cost of the grid that pays the line.
	Grid    *int   `json:"grid,omitempty"`
	Reason  string `json:"reason,omitempty"`
	Message string `json:"message,omitempty"`
}

// WinterCostPreviewView compares what the winter sheet spends with the
// player's payment reserves.
type WinterCostPreviewView struct {
	Spent     int `json:"spent"`
	Given     int `json:"given,omitempty"`
	Available int `json:"available"`
	// Conserved is the player's stock at the end of the simulated winter,
	// after conservation (`z` of "conservation prévue : z/(Y-X)", with
	// Y = available and X = spent).
	Conserved int `json:"conserved"`
	// Stocks follows each stock of the player through the simulated winter.
	Stocks []WinterStockView `json:"stocks,omitempty"`
	// Divisor is the winter stock divisor: a stock keeps its half, rounded up.
	Divisor int `json:"divisor"`
	// Grids splits the figures by supply grid when the player has several;
	// Available is the total of all of them.
	Grids []WinterGridCostView `json:"grids,omitempty"`
}

// WinterGridCostView is the winter spending of one supply grid against its
// own reserves; Nodes are its castles and villages.
type WinterGridCostView struct {
	// Root names the grid: its best-ranked node.
	Root  models.TerritoryID   `json:"root"`
	Nodes []models.TerritoryID `json:"nodes"`
	// Capital tells the grid of the player's capital.
	Capital   bool `json:"capital,omitempty"`
	Spent     int  `json:"spent"`
	Given     int  `json:"given,omitempty"`
	Available int  `json:"available"`
	// Lines is what each sheet line takes from the grid.
	Lines []WinterGridLineView `json:"lines,omitempty"`
}

// WinterGridLineView is the part of a sheet line that a grid pays.
type WinterGridLineView struct {
	Line  int `json:"line"`
	Spent int `json:"spent,omitempty"`
	Given int `json:"given,omitempty"`
}

// WinterStockView is one stock through the end of the simulated winter: what it
// held before, after the sheet, what the repatriation and the handout moved
// (signed), what the conservation divided and what it kept.
type WinterStockView struct {
	Territory          models.TerritoryID `json:"territory"`
	Before             int                `json:"before"`
	AfterSheet         int                `json:"afterSheet"`
	Repatriated        int                `json:"repatriated"`
	Handout            int                `json:"handout"`
	BeforeConservation int                `json:"beforeConservation"`
	After              int                `json:"after"`
	// Grid is the index in the grids of the cost of the grid holding the stock.
	Grid *int `json:"grid,omitempty"`
}

// StockDebitView is the part of a payment taken from one territory's stock.
type StockDebitView struct {
	Territory models.TerritoryID `json:"territory"`
	Amount    int                `json:"amount"`
}

func (h *GamesHandler) preview(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	var request gameOrdersRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_orders_request", err.Error())
		return
	}
	snapshot, err := h.store.State(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	playerID, ok := snapshot.PlayerFor(actor)
	if !ok {
		writeAPIError(w, http.StatusForbidden, "not_member", "only a player of this game can preview orders")
		return
	}
	input, err := turn.NormalizeSubmission(playerID, engine.OrdersInput{
		Chains:  toChainSubmissions(request.Chains),
		Winter:  toWinterSubmissions(request.Winter),
		Special: toDeckSubmissions(request.Special),
	})
	var inputErrors *engine.InputErrors
	if errors.As(err, &inputErrors) {
		writeResolutionError(w, err, i18n.FromRequest(r))
		return
	}
	if err != nil {
		writeStoreError(w, err)
		return
	}
	view, err := previewView(snapshot.State, h.balance, playerID, input, i18n.FromRequest(r))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func previewView(state *models.GameState, balance assetgen.Balance, playerID models.PlayerID, input engine.OrdersInput, language i18n.Language) (OrdersPreviewView, error) {
	preview, err := engine.PreviewOrders(state, balance, playerID, input)
	if err != nil {
		return OrdersPreviewView{}, err
	}
	view := OrdersPreviewView{
		Errors:   make([]engine.InputError, len(preview.Errors)),
		Warnings: make([]engine.PreviewWarning, len(preview.Warnings)),
		Chains:   make([]ChainPreviewView, 0, len(preview.Chains)),
		Winter:   make([]WinterLinePreviewView, 0, len(preview.Winter)),
		Special:  make([]WinterLinePreviewView, 0, len(preview.Special)),
	}
	for index, inputError := range preview.Errors {
		view.Errors[index] = localizedInputError(inputError, language)
	}
	for index, warning := range preview.Warnings {
		warning.InputError = localizedInputError(warning.InputError, language)
		view.Warnings[index] = warning
	}
	for _, chain := range preview.Chains {
		view.Chains = append(view.Chains, chainPreviewView(chain))
	}
	for _, line := range preview.Winter {
		view.Winter = append(view.Winter, winterLineView(line, language))
	}
	for _, line := range preview.Special {
		view.Special = append(view.Special, winterLineView(line, language))
	}
	if preview.WinterCost != nil {
		view.WinterCost = winterCostView(*preview.WinterCost)
	}
	if preview.TroopCap != nil {
		view.TroopCap = &TroopCapPreviewView{Cap: preview.TroopCap.Cap, Total: preview.TroopCap.Total, Vanish: preview.TroopCap.Vanish, Marked: preview.TroopCap.Marked, Breakdown: preview.TroopCap.Breakdown, Armies: preview.TroopCap.Armies}
	}
	return view, nil
}

// chainPreviewView projects the order lines of one chain that parse.
func chainPreviewView(chain engine.ChainPreview) ChainPreviewView {
	orders := make([]OrderView, 0, len(chain.Orders))
	for index, order := range chain.Orders {
		orders = append(orders, projectOrder(order, legsOf(chain.Legs, index), pathOf(chain.Paths, index)))
	}
	return ChainPreviewView{Noble: chain.Noble, Orders: orders}
}

func winterLineView(line engine.WinterLinePreview, language i18n.Language) WinterLinePreviewView {
	view := WinterLinePreviewView{Line: line.Line}
	switch {
	case line.ParseError != nil:
		view.Status = winterLineInvalid
		view.Message = localizedInputError(*line.ParseError, language).Message
	case line.Discard != nil:
		view.Status = winterLineDiscard
	case line.Play != nil:
		view.Status = winterLineRejected
		if line.Applied {
			view.Status = winterLineApplied
		}
		view.Reason = line.Reason
	case line.Order != nil:
		order := line.Order
		view.Status = winterLineRejected
		if line.Applied {
			view.Status = winterLineApplied
		}
		view.Type = order.Type
		view.Territory = line.Territory
		view.Territories = append([]models.TerritoryID(nil), line.Territories...)
		view.Source = order.SourceID
		view.Target = order.TargetID
		view.Amount = order.Amount
		view.Infrastructure = order.InfraType
		view.Level = line.Level
		view.Noble = order.NobleCode
		view.Cost = line.Cost
		for _, debit := range line.Debits {
			view.Debits = append(view.Debits, StockDebitView{Territory: debit.Territory, Amount: debit.Amount})
		}
		view.Payers = append([]models.TerritoryID(nil), line.Payers...)
		view.Grid = line.Grid
		view.Reason = line.Reason
	}
	return view
}

// localizeDiscards renders the discard messages in language from their catalog
// key, in place: the slice comes from a projection and is the caller's own.
// Entries without a key keep their English message.
func localizeDiscards(discards []engine.OrderDiscard, language i18n.Language) []engine.OrderDiscard {
	for index := range discards {
		if key := discards[index].MessageKey; key != "" {
			discards[index].Message = i18n.Translate(language, i18n.Message{Key: key, Args: narrowArgs(discards[index].MessageArgs)})
		}
	}
	return discards
}

// narrowArgs turns the whole numbers that went through a JSON round trip
// (float64) back into ints, so that %d formats still render.
func narrowArgs(args []any) []any {
	narrowed := make([]any, len(args))
	for index, arg := range args {
		if number, ok := arg.(float64); ok && number == float64(int(number)) {
			arg = int(number)
		}
		narrowed[index] = arg
	}
	return narrowed
}

func localizedInputError(inputError engine.InputError, language i18n.Language) engine.InputError {
	if inputError.MessageKey != "" {
		inputError.Message = i18n.Translate(language, i18n.Message{Key: inputError.MessageKey, Args: inputError.MessageArgs})
	}
	return inputError
}

// winterCostView is the JSON view of the winter cost estimate, its stocks and
// its grids.
func winterCostView(cost engine.WinterCostPreview) *WinterCostPreviewView {
	view := &WinterCostPreviewView{Spent: cost.Spent, Given: cost.Given, Available: cost.Available, Conserved: cost.Conserved, Divisor: cost.Divisor}
	for _, stock := range cost.Stocks {
		view.Stocks = append(view.Stocks, WinterStockView(stock))
	}
	for _, grid := range cost.Grids {
		gridView := WinterGridCostView{Root: grid.Root, Nodes: grid.Nodes, Capital: grid.Capital, Spent: grid.Spent, Given: grid.Given, Available: grid.Available}
		for _, line := range grid.Lines {
			gridView.Lines = append(gridView.Lines, WinterGridLineView(line))
		}
		view.Grids = append(view.Grids, gridView)
	}
	return view
}
