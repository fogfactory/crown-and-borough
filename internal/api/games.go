package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/notify"
	"github.com/fogfactory/crown-and-borough/internal/rhythm"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// GamesHandler serves the multi-game API. It deliberately receives the actor
// resolver as a dependency: the local test server can use ?player while a
// hosted server can resolve Firebase identity into the same store.Actor.
type GamesHandler struct {
	store            store.GameStore
	rules            assetgen.Rules
	balance          assetgen.Balance
	actor            ActorResolver
	profiles         store.ProfileStore
	requireProfile   bool
	strictMembership bool
	inviteBaseURL    string
	creatorGate      CreatorGate
	chat             *store.ChatService
	notifier         Notifier
	discord          *notify.DiscordService
	candidateMaps    *candidateMapCache
	supplyForecasts  *supplyForecastCache
	sweeper          *DueSweeper
	mux              *http.ServeMux
}

type GamesHandlerOptions struct {
	Actor            ActorResolver
	Balance          assetgen.Balance
	Profiles         store.ProfileStore
	RequireProfile   bool
	StrictMembership bool
	InviteBaseURL    string
	CreatorGate      CreatorGate
	// Chat serves the message routes; nil (hotseat) answers them with 404.
	Chat *store.ChatService
	// Notifier sends the email notifications once a response is written; nil
	// (hotseat) sends none.
	Notifier Notifier
	// Discord serves the host's Discord webhook routes and the game view flag;
	// nil (hotseat) answers the routes with 404.
	Discord *notify.DiscordService
}

// Notifier is the email notification hook of the handlers. Its methods run
// after the response was written and never report failures.
type Notifier interface {
	TurnStarted(ctx context.Context, snapshot store.GameSnapshot)
	MessagePosted(ctx context.Context, result store.ChatPostResult)
}

// notificationTimeout bounds the notifications run after a response.
const notificationTimeout = 10 * time.Second

// closeAfterNotifications asks the client not to reuse the connection of a
// response that notifications follow: its next request would otherwise wait
// behind them on a keep-alive connection. It must be called before the
// response is written.
func (h *GamesHandler) closeAfterNotifications(w http.ResponseWriter) {
	if h.notifier != nil {
		w.Header().Set("Connection", "close")
	}
}

// afterResponse runs send synchronously once the response is complete, on a
// context that outlives the request (the client may already have gone) but
// not the timeout. It is synchronous on purpose: a serverless runtime may
// throttle the CPU of work left running after the handler returns. It does
// nothing without a notifier.
func (h *GamesHandler) afterResponse(r *http.Request, send func(ctx context.Context)) {
	if h.notifier == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), notificationTimeout)
	defer cancel()
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("notify: panic: %v", recovered)
		}
	}()
	send(ctx)
}

func NewGamesHandler(gameStore store.GameStore, rules assetgen.Rules, resolve ActorResolver) http.Handler {
	return NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{Actor: resolve})
}

func NewGamesHandlerWithOptions(gameStore store.GameStore, rules assetgen.Rules, options GamesHandlerOptions) *GamesHandler {
	profiles := options.Profiles
	if profiles == nil {
		profiles, _ = gameStore.(store.ProfileStore)
	}
	creatorGate := options.CreatorGate
	if creatorGate == nil {
		creatorGate = AllowAllCreatorGate{}
	}
	h := &GamesHandler{
		store:            gameStore,
		rules:            rules,
		balance:          options.Balance,
		actor:            options.Actor,
		profiles:         profiles,
		requireProfile:   options.RequireProfile,
		strictMembership: options.StrictMembership,
		inviteBaseURL:    options.InviteBaseURL,
		creatorGate:      creatorGate,
		chat:             options.Chat,
		notifier:         options.Notifier,
		discord:          options.Discord,
		candidateMaps:    newCandidateMapCache(),
		supplyForecasts:  newSupplyForecastCache(),
	}
	if resolver, ok := gameStore.(store.DueResolver); ok {
		h.sweeper = NewDueSweeper(resolver, options.Notifier)
	}
	h.mux = h.routes()
	return h
}

// NewDevGamesHandler is a convenience constructor for the local multi-game
// test server. Production callers should pass BearerActorResolver instead.
func NewDevGamesHandler(gameStore store.GameStore, rules assetgen.Rules, defaultPlayer string) http.Handler {
	return NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{Actor: DevActorResolver(defaultPlayer)})
}

func (h *GamesHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h.store == nil {
		writeAPIError(w, http.StatusInternalServerError, "store_unavailable", "game store is not configured")
		return
	}
	// Reads are the occasion to resolve the turns whose deadline passed while
	// no tick was running (a server scaled to zero). Writes are not: an order
	// sent just after a deadline must be refused, not land in the next turn.
	if h.sweeper != nil && r.Method == http.MethodGet {
		h.sweeper.Opportunistic(r.Context())
	}
	h.mux.ServeHTTP(w, r)
}

// RunSweeper resolves the due turns at startup and then every sweep interval
// until ctx is done. It makes no request to the server itself, so it never
// keeps a scaled-to-zero instance alive; it does nothing for a store that
// cannot resolve due turns.
func (h *GamesHandler) RunSweeper(ctx context.Context) {
	if h.sweeper != nil {
		h.sweeper.Run(ctx)
	}
}

// gameResourceHandler is a route handler that already has its actor and game
// ID resolved; see withActor.
type gameResourceHandler func(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID)

// withActor resolves the acting identity and the {id} path value once, so
// individual routes only deal with their own resource logic. On failure it
// has already written the error response.
func (h *GamesHandler) withActor(next gameResourceHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, ok := h.resolveActor(w, r)
		if !ok {
			return
		}
		id := store.GameID(r.PathValue("id"))
		actor, ok = h.viewAs(w, r, actor, id)
		if !ok {
			return
		}
		next(w, r, actor, id)
	}
}

// routes wires the games API surface on a dedicated mux, using method- and
// wildcard-qualified patterns so unmatched methods and paths fall back to the
// standard library's own 404/405 handling.
func (h *GamesHandler) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/games", h.list)
	mux.HandleFunc("POST /api/games", h.create)
	mux.HandleFunc("GET /api/games/{id}", h.withActor(h.detail))
	mux.HandleFunc("GET /api/games/{id}/map", h.withActor(h.getMap))
	mux.HandleFunc("GET /api/games/{id}/state", h.withActor(h.getState))
	mux.HandleFunc("GET /api/games/{id}/balance", h.withActor(h.getBalance))
	mux.HandleFunc("GET /api/games/{id}/supply", h.withActor(h.getSupply))
	mux.HandleFunc("GET /api/games/{id}/projection", h.withActor(h.getProjection))
	mux.HandleFunc("POST /api/games/{id}/orders", h.withActor(h.submit))
	mux.HandleFunc("POST /api/games/{id}/orders/preview", h.withActor(h.preview))
	mux.HandleFunc("POST /api/games/{id}/victory/simulate", h.withActor(h.simulateVictory))
	mux.HandleFunc("GET /api/games/{id}/my-submission", h.withActor(h.mySubmission))
	mux.HandleFunc("GET /api/games/{id}/submitted-orders", h.withActor(h.submittedOrders))
	mux.HandleFunc("POST /api/games/{id}/join", h.withActor(h.join))
	mux.HandleFunc("GET /api/games/{id}/invite", h.withActor(h.invite))
	mux.HandleFunc("POST /api/games/{id}/house-name", h.withActor(h.renameHouse))
	mux.HandleFunc("GET /api/games/{id}/join-preview", h.withActor(h.joinPreview))
	mux.HandleFunc("PUT /api/games/{id}/seed-vote", h.withActor(h.setSeedVote))
	mux.HandleFunc("PUT /api/games/{id}/arms-preferences", h.withActor(h.setArmsPreferences))
	mux.HandleFunc("POST /api/games/{id}/confirm", h.withActor(h.confirmLobby))
	mux.HandleFunc("GET /api/games/{id}/seed-candidates/{index}/map", h.withActor(h.seedCandidateMap))
	mux.HandleFunc("POST /api/games/{id}/resolve", h.withActor(h.resolve))
	mux.HandleFunc("GET /api/games/{id}/reports", h.withActor(h.reportsList))
	mux.HandleFunc("GET /api/games/{id}/reports/{index}", h.withActor(h.report))
	mux.HandleFunc("GET /api/games/{id}/rules", h.withActor(h.getRules))
	mux.HandleFunc("GET /api/games/{id}/messages", h.withActor(h.listMessages))
	mux.HandleFunc("POST /api/games/{id}/messages", h.withActor(h.postMessage))
	mux.HandleFunc("POST /api/games/{id}/messages/read", h.withActor(h.markChannelRead))
	mux.HandleFunc("POST /api/games/{id}/messages/acknowledge", h.withActor(h.acknowledgeChannel))
	mux.HandleFunc("GET /api/games/{id}/discord-webhook", h.withActor(h.getDiscordWebhook))
	mux.HandleFunc("PUT /api/games/{id}/discord-webhook", h.withActor(h.putDiscordWebhook))
	mux.HandleFunc("DELETE /api/games/{id}/discord-webhook", h.withActor(h.deleteDiscordWebhook))
	mux.HandleFunc("POST /api/games/{id}/discord-webhook/test", h.withActor(h.testDiscordWebhook))
	mux.HandleFunc("POST /api/games/{id}/discord-webhook/preview", h.withActor(h.previewDiscordWebhook))
	return mux
}

func (h *GamesHandler) list(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.resolveActor(w, r)
	if !ok {
		return
	}
	games, err := h.store.List(r.Context(), actor)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	response := make([]gameListView, 0, len(games))
	for _, game := range games {
		response = append(response, makeGameListView(game, actor))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *GamesHandler) create(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.resolveActor(w, r)
	if !ok {
		return
	}
	if !h.creatorGate.Allowed(actor) {
		writeAPIError(w, http.StatusForbidden, "creator_not_allowed", "only authorized accounts can create games")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	request, err := decodeCreateRequest(r)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_game_request", err.Error())
		return
	}
	if h.requireProfile {
		profile, profileErr := h.requireCompletedProfile(r, actor)
		if profileErr != nil {
			h.writeProfileRequirementError(w, profileErr)
			return
		}
		request = applyProfileToCreateRequest(request, profile)
	}
	if h.strictMembership {
		request.StrictMembership = true
	}
	var (
		snapshot   store.GameSnapshot
		invitation store.InvitationSecret
	)
	if creator, ok := h.store.(interface {
		CreateWithInvitation(context.Context, store.Actor, store.CreateRequest) (store.GameCreation, error)
	}); ok {
		creation, createErr := creator.CreateWithInvitation(r.Context(), actor, request)
		if createErr != nil {
			writeStoreError(w, createErr)
			return
		}
		snapshot = creation.Snapshot
		invitation = creation.Invitation
	} else {
		var createErr error
		snapshot, createErr = h.store.Create(r.Context(), actor, request)
		if createErr != nil {
			writeStoreError(w, createErr)
			return
		}
	}
	response := makeAuthenticatedGameDetailView(snapshot, actor)
	if invitation.Code == "" {
		if inviter, ok := h.store.(interface {
			CreateInvitation(context.Context, store.Actor, store.GameID) (store.InvitationSecret, error)
		}); ok {
			var inviteErr error
			invitation, inviteErr = inviter.CreateInvitation(r.Context(), actor, snapshot.ID)
			if inviteErr != nil {
				writeStoreError(w, inviteErr)
				return
			}
		}
	}
	if invitation.Code != "" {
		response.InviteCode = invitation.Code
		response.InviteURL = buildInviteURL(h.inviteBaseURL, invitation.GameID, invitation.Code)
	}
	writeJSON(w, http.StatusCreated, response)
}

func (h *GamesHandler) detail(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	snapshot, err := h.store.Get(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	view := makeAuthenticatedGameDetailView(snapshot, actor)
	// Every player learns that the game name and turn leave for a third party.
	view.DiscordWebhook = h.discordWebhookActive(r.Context(), id)
	writeJSON(w, http.StatusOK, view)
}

func (h *GamesHandler) getMap(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	mapData, err := h.store.Map(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapData)
}

func (h *GamesHandler) getState(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	snapshot, viewerID, err := h.viewerState(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.playerStateView(snapshot, viewerID))
}

// playerStateView is the body of GET /api/games/{id}/state.
type playerStateView struct {
	StateView
	Revision store.Revision `json:"revision"`
	// Required lists the houses the current turn waits for.
	Required []models.PlayerID `json:"required"`
	rhythmView
}

func (h *GamesHandler) playerStateView(snapshot store.GameSnapshot, viewerID models.PlayerID) playerStateView {
	return playerStateView{
		StateView:  h.projectForViewer(snapshot, viewerID),
		Revision:   snapshot.Revision,
		Required:   requiredPlayerIDs(snapshot.State),
		rhythmView: newRhythmView(snapshot),
	}
}

// requiredPlayerIDs lists, in player order, the houses the turn of state waits for.
func requiredPlayerIDs(state *models.GameState) []models.PlayerID {
	required := engine.RequiredPlayers(state)
	ids := []models.PlayerID{}
	for _, player := range state.Players {
		if required[player.ID] {
			ids = append(ids, player.ID)
		}
	}
	return ids
}

// rhythmView is the pace of a game and the UTC instant its current turn
// resolves by itself, as every game view shows them; both are absent without a
// rhythm.
type rhythmView struct {
	Rhythm       *rhythm.Rhythm `json:"rhythm,omitempty"`
	TurnDeadline *time.Time     `json:"turnDeadline,omitempty"`
}

func newRhythmView(snapshot store.GameSnapshot) rhythmView {
	view := rhythmView{Rhythm: snapshot.Rhythm}
	if snapshot.TurnDeadline != nil {
		deadline := snapshot.TurnDeadline.UTC()
		view.TurnDeadline = &deadline
	}
	return view
}

// viewerState loads the game state with the actor's viewer identity.
func (h *GamesHandler) viewerState(ctx context.Context, actor store.Actor, id store.GameID) (store.GameSnapshot, models.PlayerID, error) {
	snapshot, err := h.store.State(ctx, actor, id)
	if err != nil {
		return store.GameSnapshot{}, "", err
	}
	viewerID, ok := snapshot.ViewerFor(actor)
	if !ok {
		return store.GameSnapshot{}, "", store.ErrNotMember
	}
	return snapshot, viewerID, nil
}

// PlayerState returns the projection of the game the actor sees (the body of
// GET /api/games/{id}/state) with the labels naming a bug report.
func (h *GamesHandler) PlayerState(ctx context.Context, actor store.Actor, id store.GameID) (PlayerGameView, error) {
	snapshot, viewerID, err := h.viewerState(ctx, actor, id)
	if err != nil {
		return PlayerGameView{}, err
	}
	game := PlayerGameView{
		GameName: snapshot.Name,
		PlayerID: viewerID,
		View:     h.playerStateView(snapshot, viewerID),
	}
	if snapshot.Started() {
		game.Turn = snapshot.State.Turn
		for _, player := range snapshot.State.Players {
			if player.ID == viewerID {
				game.PlayerName = player.Name
			}
		}
	}
	return game, nil
}

func (h *GamesHandler) getBalance(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	if _, err := h.store.Get(r.Context(), actor, id); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, winterCostsView(h.balance))
}

func (h *GamesHandler) getSupply(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	territory := models.TerritoryID(r.URL.Query().Get("territory"))
	if territory == "" {
		writeAPIError(w, http.StatusBadRequest, "territory_required", "a territory is required")
		return
	}
	if target := models.TerritoryID(r.URL.Query().Get("target")); target != "" {
		transferStore, ok := h.store.(store.TransferSupplyStore)
		if !ok {
			writeAPIError(w, http.StatusInternalServerError, "supply_failed", "transfer overlay is unavailable")
			return
		}
		line, err := transferStore.TransferSupply(r.Context(), actor, id, territory, target)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, line)
		return
	}
	// special carries the viewer's drafted deck orders, so the projection
	// reflects the cards they intend to play this turn.
	line, err := h.store.Supply(r.Context(), actor, id, territory, r.URL.Query().Get("special"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, line)
}

// parseDraftedDeckOrders parses a special-orders draft line by line, keeping
// the lines that parse: a half-typed line must not drop the cards drafted on
// the others, as the draft is projected while it is still being written.
func parseDraftedDeckOrders(text string, state *models.GameState) []models.DeckOrder {
	var parsed []models.DeckOrder
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		lineOrders, parseErrors := orders.ParseDeckOrders(line, state)
		if len(parseErrors) != 0 {
			continue
		}
		parsed = append(parsed, lineOrders...)
	}
	for index := range parsed {
		parsed[index].ID = models.OrderID(fmt.Sprintf("O%d", index+1))
	}
	return parsed
}

// getProjection is the viewer's state projected with the special cards they
// drafted (the "special" query parameter): the same body as GET state, whose
// income, mill and ration forecasts reflect the regional bonus cards they
// intend to play. Lines that do not parse project no card.
func (h *GamesHandler) getProjection(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	snapshot, viewerID, err := h.viewerState(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	var deckOrders map[models.PlayerID][]models.DeckOrder
	if viewerID != models.SpectatorViewer {
		if parsed := parseDraftedDeckOrders(r.URL.Query().Get("special"), snapshot.State); len(parsed) != 0 {
			deckOrders = map[models.PlayerID][]models.DeckOrder{viewerID: parsed}
		}
	}
	writeJSON(w, http.StatusOK, playerStateView{
		StateView: projectStateForViewerWith(snapshot.State, &viewerID, h.balance, deckOrders),
		Revision:  snapshot.Revision,
	})
}

func (h *GamesHandler) getRules(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	if _, err := h.store.Get(r.Context(), actor, id); err != nil {
		writeStoreError(w, err)
		return
	}
	h.serveRules(w, r)
}

func methodNotAllowed(w http.ResponseWriter, method string) {
	w.Header().Set("Allow", method)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (h *GamesHandler) submit(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	var request gameOrdersRequest
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_orders_request", err.Error())
		return
	}
	switch request.Status {
	case "":
		request.Status = store.OrdersSubmitted
	case store.OrdersDraft, store.OrdersSubmitted:
	default:
		writeAPIError(w, http.StatusBadRequest, "invalid_orders_status", "status must be \"draft\" or \"submitted\"")
		return
	}
	if request.Force && request.Status == store.OrdersDraft {
		writeAPIError(w, http.StatusBadRequest, "invalid_orders_status", "a draft cannot be forced")
		return
	}
	expectedRevision := request.Revision
	if request.Force && expectedRevision == 0 {
		snapshot, err := h.store.Get(r.Context(), actor, id)
		if err != nil {
			writeStoreError(w, err)
			return
		}
		expectedRevision = snapshot.Revision
	}
	result, err := h.store.Submit(r.Context(), actor, id, store.SubmitRequest{
		Chains:           toChainSubmissions(request.Chains),
		Winter:           toWinterSubmissions(request.Winter),
		Special:          toDeckSubmissions(request.Special),
		Status:           request.Status,
		Force:            request.Force,
		ExpectedRevision: expectedRevision,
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
	h.writeSubmitResult(w, r, actor, result)
}

func toChainSubmissions(requests []chainOrderRequest) []engine.ChainSubmission {
	chains := make([]engine.ChainSubmission, len(requests))
	for index, request := range requests {
		chains[index] = engine.ChainSubmission{Noble: request.Noble, Text: request.Text}
	}
	return chains
}

func toWinterSubmissions(requests []winterOrderRequest) []engine.WinterSubmission {
	winter := make([]engine.WinterSubmission, len(requests))
	for index, request := range requests {
		winter[index] = engine.WinterSubmission{Lines: request.Lines}
	}
	return winter
}

func (h *GamesHandler) mySubmission(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	submission, err := h.store.MySubmission(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	chains := make([]chainSubmissionView, len(submission.Orders.Chains))
	for index, chain := range submission.Orders.Chains {
		chains[index] = chainSubmissionView{
			Noble: chain.Noble,
			Text:  chain.Text,
		}
	}
	var winter *winterSubmissionView
	if len(submission.Orders.Winter) > 0 {
		winter = &winterSubmissionView{
			Lines: submission.Orders.Winter[0].Lines,
		}
	}
	var special []specialSubmissionView
	for _, deck := range submission.Orders.Special {
		special = append(special, specialSubmissionView{Text: deck.Text})
	}
	writeJSON(w, http.StatusOK, mySubmissionView{
		Turn:    submission.Turn,
		Season:  submission.Season,
		Status:  submission.Status,
		Chains:  chains,
		Winter:  winter,
		Special: special,
	})
}

func (h *GamesHandler) submittedOrders(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	snapshot, err := h.store.Get(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if !store.IsSpectator(snapshot.SpectatorUID, actor) {
		writeAPIError(w, http.StatusForbidden, "spectator_only", "submitted orders are visible only to the observer host")
		return
	}
	if !snapshot.Started() {
		writeStoreError(w, store.ErrGameNotStarted)
		return
	}
	response := submittedOrdersView{
		Turn:        snapshot.State.Turn,
		Season:      snapshot.State.Season,
		Submissions: make([]submittedPlayerOrdersView, 0, len(snapshot.Submissions)),
	}
	for _, player := range snapshot.Players {
		input, submitted := snapshot.Submissions[player.ID]
		if !submitted {
			continue
		}
		chains := make([]chainSubmissionView, len(input.Chains))
		for index, chain := range input.Chains {
			chains[index] = chainSubmissionView{Noble: chain.Noble, Text: chain.Text}
		}
		var winter *winterSubmissionView
		if len(input.Winter) > 0 {
			winter = &winterSubmissionView{Lines: input.Winter[0].Lines}
		}
		preview, err := previewView(snapshot.State, h.balance, player.ID, input, i18n.FromRequest(r))
		if err != nil {
			writeStoreError(w, err)
			return
		}
		response.Submissions = append(response.Submissions, submittedPlayerOrdersView{
			Player:  player.ID,
			Chains:  chains,
			Winter:  winter,
			Preview: preview,
		})
	}
	writeJSON(w, http.StatusOK, response)
}

func toDeckSubmissions(requests []deckOrderRequest) []engine.DeckSubmission {
	deck := make([]engine.DeckSubmission, len(requests))
	for index, request := range requests {
		deck[index] = engine.DeckSubmission{Text: request.Text}
	}
	return deck
}

func (h *GamesHandler) join(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	joiner, ok := h.store.(store.InvitationGameStore)
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "join_unavailable", "game invitations are not configured")
		return
	}
	if h.requireProfile {
		if _, err := h.requireCompletedProfile(r, actor); err != nil {
			h.writeProfileRequirementError(w, err)
			return
		}
	}
	var request joinGameRequest
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_join_request", err.Error())
		return
	}
	result, err := joiner.Join(r.Context(), actor, id, request.InviteCode, store.JoinOptions{
		HouseName:       request.HouseName,
		SeedRanking:     request.SeedRanking,
		ArmsPreferences: request.ArmsPreferences,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	response := joinResponse(result.Snapshot, actor, result.Player, result.Joined)
	status := http.StatusOK
	if result.Joined {
		status = http.StatusCreated
	}
	if !result.Started {
		writeJSON(w, status, response)
		return
	}
	// The join took the last slot: tell the houses their turn started.
	h.closeAfterNotifications(w)
	writeJSONFlushed(w, status, response)
	h.afterResponse(r, func(ctx context.Context) { h.notifier.TurnStarted(ctx, result.Snapshot) })
}

// joinPreview describes a game to a member or to the holder of its
// invitation code, before joining: what is needed to prepare a house name
// and a vote.
func (h *GamesHandler) joinPreview(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	previewer, ok := h.store.(store.LobbyStore)
	if !ok {
		writeAPIError(w, http.StatusNotFound, "not_found", "invitations are not configured")
		return
	}
	preview, err := previewer.JoinPreview(r.Context(), actor, id, r.URL.Query().Get("inviteCode"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	view := joinPreviewView{
		ID:             preview.ID,
		Name:           preview.Name,
		Players:        preview.Players,
		Seated:         preview.Seated,
		Incognito:      preview.Incognito,
		Started:        preview.Started,
		Member:         preview.Member,
		SeedCandidates: seedCandidateViews(preview.SeedCandidates),
		Rhythm:         preview.Rhythm,
	}
	writeJSON(w, http.StatusOK, view)
}

// joinResponse is the caller's view of a game they joined or renamed a house
// in. The houses are drawn once the last slot is taken, so a game still in its
// lobby has no player to show.
func joinResponse(snapshot store.GameSnapshot, actor store.Actor, player store.PlayerSlot, joined bool) gameJoinResponse {
	response := gameJoinResponse{
		gameDetailView: makeAuthenticatedGameDetailView(snapshot, actor),
		Joined:         joined,
	}
	if snapshot.Started() {
		// The detail already computed who the turn waits for.
		for _, slot := range response.Players {
			if slot.ID == player.ID {
				response.Player = slot
			}
		}
	}
	return response
}

type joinPreviewView struct {
	ID             store.GameID        `json:"id"`
	Name           string              `json:"name"`
	Players        int                 `json:"players"`
	Seated         int                 `json:"seated"`
	Incognito      bool                `json:"incognito"`
	Started        bool                `json:"started"`
	Member         bool                `json:"member"`
	SeedCandidates []seedCandidateView `json:"seedCandidates"`
	// Rhythm is the pace of the game, absent without one.
	Rhythm *rhythm.Rhythm `json:"rhythm,omitempty"`
}

// renameHouse sets the name of the actor's house (a pending name in the lobby,
// a rename once started) and announces a rename in the public chat.
func (h *GamesHandler) renameHouse(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	renamer, ok := h.store.(interface {
		RenameHouse(context.Context, store.Actor, store.GameID, string) (store.RenameResult, error)
	})
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "rename_unavailable", "house names cannot be changed in this mode")
		return
	}
	var request houseNameRequest
	if err := decodeJSONBody(w, r, 4<<10, &request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_house_name_request", err.Error())
		return
	}
	result, err := renamer.RenameHouse(r.Context(), actor, id, request.Name)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if h.chat != nil && result.Snapshot.Started() && result.PreviousName != result.Player.Name {
		// The rename is committed: a failed announcement must not undo it.
		if _, chatErr := h.chat.PostHouseRenamed(r.Context(), actor, id, result.PreviousName, result.Player.Name); chatErr != nil {
			log.Printf("chat: announce house rename: %v", chatErr)
		}
	}
	response := joinResponse(result.Snapshot, actor, result.Player, false)
	writeJSON(w, http.StatusOK, response)
}

// setSeedVote records the caller's ranking of the candidate seeds.
func (h *GamesHandler) setSeedVote(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	voter, ok := h.store.(store.LobbyStore)
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "vote_unavailable", "seed votes are not available in this mode")
		return
	}
	var request seedVoteRequest
	if err := decodeJSONBody(w, r, 4<<10, &request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_seed_vote_request", err.Error())
		return
	}
	snapshot, err := voter.SetSeedVote(r.Context(), actor, id, request.Ranking)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeAuthenticatedGameDetailView(snapshot, actor))
}

// setArmsPreferences records the caller's arms preferences (tinctures and
// charges sorted into ranked, indifferent and last-resort zones, a charge
// color, one meuble and its color); they are resolved with everyone's when the
// lobby closes and never shown to the other members.
func (h *GamesHandler) setArmsPreferences(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	lobby, ok := h.store.(store.LobbyStore)
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "arms_unavailable", "arms preferences are not available in this mode")
		return
	}
	var request store.ArmsPreferences
	if err := decodeJSONBody(w, r, 4<<10, &request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_arms_preferences_request", err.Error())
		return
	}
	snapshot, err := lobby.SetArmsPreferences(r.Context(), actor, id, request)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, makeAuthenticatedGameDetailView(snapshot, actor))
}

// confirmLobby is the creator's confirmation that their house name and vote
// are final. The creator holds a seat from the creation, so the game waits for
// this before it starts; when every slot is taken it starts right here.
func (h *GamesHandler) confirmLobby(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	lobby, ok := h.store.(store.LobbyStore)
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "confirm_unavailable", "the lobby cannot be confirmed in this mode")
		return
	}
	result, err := lobby.ConfirmLobby(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	response := joinResponse(result.Snapshot, actor, result.Player, false)
	if !result.Started {
		writeJSON(w, http.StatusOK, response)
		return
	}
	// The confirmation took the game to its start: tell the houses.
	h.closeAfterNotifications(w)
	writeJSONFlushed(w, http.StatusOK, response)
	h.afterResponse(r, func(ctx context.Context) { h.notifier.TurnStarted(ctx, result.Snapshot) })
}

// seedCandidateMap serves the map of one candidate seed, generated for the
// game's player count. It reveals nothing but the map. The generation is cached
// by game and candidate (already marshalled, with its ETag) since it is not
// cheap; the browser may keep it too.
func (h *GamesHandler) seedCandidateMap(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	lobby, ok := h.store.(store.LobbyStore)
	if !ok {
		writeAPIError(w, http.StatusNotFound, "not_found", "seed candidates are not available in this mode")
		return
	}
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || index < 0 {
		writeAPIError(w, http.StatusNotFound, "not_found", "candidate not found")
		return
	}
	// A member, or the holder of an invitation code, may look: checked on every
	// call (one read), the cache and the browser only save the generation.
	preview, err := lobby.JoinPreview(r.Context(), actor, id, r.URL.Query().Get("inviteCode"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	entry, err := h.candidateMaps.get(string(id)+"#"+strconv.Itoa(index), func() (store.CandidateMap, error) {
		return lobby.SeedCandidateMap(id, preview.Players, index)
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("ETag", entry.etag)
	if r.Header.Get("If-None-Match") == entry.etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(entry.body)
}

type seedVoteRequest struct {
	Ranking []int `json:"ranking"`
}

func (h *GamesHandler) invite(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	inviter, ok := h.store.(interface {
		CreateInvitation(context.Context, store.Actor, store.GameID) (store.InvitationSecret, error)
	})
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "invite_unavailable", "game invitations are not configured")
		return
	}
	secret, err := inviter.CreateInvitation(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, invitationView{
		GameID:     secret.GameID,
		InviteCode: secret.Code,
		InviteURL:  buildInviteURL(h.inviteBaseURL, secret.GameID, secret.Code),
	})
}

func (h *GamesHandler) resolve(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	snapshot, err := h.store.Get(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if strings.TrimSpace(snapshot.CreatedBy) != strings.TrimSpace(actor.ID) {
		writeStoreError(w, store.ErrNotCreator)
		return
	}
	var result store.SubmitResult
	if revisioned, ok := h.store.(store.RevisionedGameStore); ok {
		result, err = revisioned.ResolveAt(r.Context(), actor, id, snapshot.Revision)
	} else {
		result, err = h.store.Resolve(r.Context(), actor, id)
	}
	if err != nil {
		writeStoreError(w, err)
		return
	}
	h.writeSubmitResult(w, r, actor, result)
}

func (h *GamesHandler) reportsList(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	records, err := h.store.Reports(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	response := make([]reportSummaryView, len(records))
	for index, record := range records {
		response[index] = reportSummaryView{Index: index, Header: record.Report.Header}
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *GamesHandler) report(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil || index < 0 {
		writeAPIError(w, http.StatusNotFound, "report_not_found", "report index not found")
		return
	}
	record, err := h.store.Report(r.Context(), actor, id, index)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	playerID, ok := h.viewerIDForGame(r.Context(), actor, id)
	if !ok {
		writeAPIError(w, http.StatusForbidden, "not_member", "actor is not a member of this game")
		return
	}
	writeJSON(w, http.StatusOK, projectReportFor(r, record.Report, playerID, record.Privacy))
}

// projectReportFor is projectReport with the messages in the language of the
// request: every route that serves a report to a reader goes through it.
func projectReportFor(r *http.Request, report engine.TurnReport, viewer models.PlayerID, privacy *models.PrivacyMeta) TurnReportView {
	view := projectReport(report, viewer, privacy)
	view.Discards = localizeDiscards(view.Discards, i18n.FromRequest(r))
	return view
}

// writeSubmitResult answers a submit or resolve request, then tells the houses
// a turn started when the request resolved it.
func (h *GamesHandler) writeSubmitResult(w http.ResponseWriter, r *http.Request, actor store.Actor, result store.SubmitResult) {
	playerID, ok := result.Snapshot.PlayerFor(actor)
	viewerID := playerID
	if !ok && store.IsSpectator(result.Snapshot.SpectatorUID, actor) {
		ok = true
		viewerID = models.SpectatorViewer
	}
	if !ok {
		writeAPIError(w, http.StatusForbidden, "not_member", "actor is not a member of this game")
		return
	}
	response := gameOrdersResponse{
		Status:    result.Status,
		Player:    result.Player,
		Submitted: result.Submitted,
		Remaining: result.Remaining,
		Resolved:  result.Resolved,
		Forced:    result.Forced,
		Revision:  result.Snapshot.Revision,
		State:     h.projectForViewer(result.Snapshot, viewerID),
		Required:  requiredPlayerIDs(result.Snapshot.State),

		rhythmView: newRhythmView(result.Snapshot),
	}
	if result.Report != nil {
		report := projectReportFor(r, result.Report.Report, viewerID, result.Report.Privacy)
		response.Report = &report
	}
	if result.Resolved {
		h.closeAfterNotifications(w)
	}
	writeJSONFlushed(w, http.StatusOK, response)
	if result.Resolved {
		h.afterResponse(r, func(ctx context.Context) { h.notifier.TurnStarted(ctx, result.Snapshot) })
	}
}

func (h *GamesHandler) viewerIDForGame(ctx context.Context, actor store.Actor, id store.GameID) (models.PlayerID, bool) {
	snapshot, err := h.store.Get(ctx, actor, id)
	if err != nil {
		return "", false
	}
	return snapshot.ViewerFor(actor)
}

func (h *GamesHandler) serveRules(w http.ResponseWriter, r *http.Request) {
	document, ok := h.rules.Document(r.URL.Query().Get("lang"))
	if !ok {
		http.Error(w, "rules translation not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(document)
}

func (h *GamesHandler) resolveActor(w http.ResponseWriter, r *http.Request) (store.Actor, bool) {
	actor, err := actorFromRequest(r, h.actor)
	if err != nil {
		writeActorError(w, err)
		return store.Actor{}, false
	}
	return actor, true
}

func writeStoreError(w http.ResponseWriter, err error) {
	var inputErrors *engine.InputErrors
	switch {
	case errors.As(err, &inputErrors):
		writeResolutionError(w, err, i18n.English)
	case errors.Is(err, store.ErrUnknownGame), errors.Is(err, store.ErrInvalidReport):
		writeAPIError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, store.ErrNotMember):
		writeAPIError(w, http.StatusForbidden, "not_member", "actor is not a member of this game")
	case errors.Is(err, store.ErrNotCreator):
		writeAPIError(w, http.StatusForbidden, "not_creator", err.Error())
	case errors.Is(err, store.ErrInvalidPlayers):
		writeAPIError(w, http.StatusBadRequest, "invalid_players", err.Error())
	case errors.Is(err, store.ErrInvalidYears):
		writeAPIError(w, http.StatusBadRequest, "invalid_years", err.Error())
	case errors.Is(err, store.ErrInvalidRhythm):
		writeAPIError(w, http.StatusBadRequest, "invalid_rhythm", err.Error())
	case errors.Is(err, store.ErrResolutionEngaged):
		writeAPIError(w, http.StatusConflict, "resolution_engaged", "the turn deadline has passed: the automatic resolution is engaged and orders can no longer change")
	case errors.Is(err, store.ErrGameFull):
		writeAPIError(w, http.StatusConflict, "game_full", err.Error())
	case errors.Is(err, store.ErrInvalidInvitation), errors.Is(err, store.ErrInvitationInactive):
		writeAPIError(w, http.StatusForbidden, "invalid_invitation", "the invitation is invalid or inactive")
	case errors.Is(err, store.ErrSpectator):
		writeAPIError(w, http.StatusConflict, "spectator_only", "the game creator is an observer and cannot join a player slot")
	case errors.Is(err, store.ErrProfileRequired):
		writeAPIError(w, http.StatusBadRequest, "profile_required", err.Error())
	case errors.Is(err, store.ErrRevisionConflict):
		writeAPIError(w, http.StatusConflict, "revision_conflict", err.Error())
	case errors.Is(err, store.ErrGameNotStarted):
		writeAPIError(w, http.StatusConflict, "game_not_started", err.Error())
	case errors.Is(err, store.ErrNameLocked):
		writeAPIError(w, http.StatusConflict, "house_name_locked", err.Error())
	case errors.Is(err, store.ErrHouseNameTaken):
		writeAPIError(w, http.StatusConflict, "house_name_taken", err.Error())
	case errors.Is(err, store.ErrGameStarted):
		writeAPIError(w, http.StatusConflict, "game_started", err.Error())
	case errors.Is(err, store.ErrInvalidSeedRanking):
		writeAPIError(w, http.StatusBadRequest, "invalid_seed_ranking", err.Error())
	case errors.Is(err, store.ErrInvalidArmsPreferences):
		writeAPIError(w, http.StatusBadRequest, "invalid_arms_preferences", err.Error())
	case errors.Is(err, store.ErrInvalidCandidate):
		writeAPIError(w, http.StatusNotFound, "not_found", err.Error())
	case errors.Is(err, store.ErrInvalidDisplayName):
		writeAPIError(w, http.StatusBadRequest, "invalid_house_name", "house name must contain between one and thirty-two characters")
	case errors.Is(err, store.ErrGameFinished), errors.Is(err, store.ErrEliminated):
		writeAPIError(w, http.StatusConflict, "game_not_playable", err.Error())
	case errors.Is(err, engine.ErrSupplyLineWinter):
		writeAPIError(w, http.StatusConflict, "supply_unavailable", err.Error())
	case errors.Is(err, engine.ErrSupplyLineUnknownTerritory), errors.Is(err, engine.ErrSupplyLineNoSource), errors.Is(err, engine.ErrSupplyLineNoArmy):
		writeAPIError(w, http.StatusNotFound, "supply_target_not_found", err.Error())
	default:
		writeAPIError(w, http.StatusBadRequest, "invalid_orders", err.Error())
	}
}

func (h *GamesHandler) requireCompletedProfile(r *http.Request, actor store.Actor) (store.PlayerProfile, error) {
	if h.profiles == nil {
		return store.PlayerProfile{}, store.ErrProfileRequired
	}
	profile, err := h.profiles.EnsureProfile(r.Context(), actor)
	if err != nil {
		return store.PlayerProfile{}, err
	}
	if strings.TrimSpace(profile.DisplayName) == "" {
		return store.PlayerProfile{}, store.ErrProfileRequired
	}
	return profile, nil
}

func (h *GamesHandler) writeProfileRequirementError(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrProfileRequired) {
		writeAPIError(w, http.StatusBadRequest, "profile_required", "complete the player profile before creating or joining a game")
		return
	}
	writeAPIError(w, http.StatusInternalServerError, "profile_unavailable", "profile could not be loaded")
}

func applyProfileToCreateRequest(request store.CreateRequest, profile store.PlayerProfile) store.CreateRequest {
	request.StrictMembership = true
	players := make([]engine.PlayerInit, len(request.Players))
	copy(players, request.Players)
	for index := range players {
		players[index].ID = ""
		players[index].Name = ""
	}
	if len(players) > 0 && !request.Spectate && !request.Incognito {
		players[0].Name = profile.DisplayName
	}
	request.Players = players
	return request
}

func buildInviteURL(baseURL string, gameID store.GameID, code string) string {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = "http://localhost:5173"
	}
	return baseURL + "/join?gameId=" + url.QueryEscape(string(gameID)) + "&inviteCode=" + url.QueryEscape(code)
}

type gameOrdersRequest struct {
	Chains   []chainOrderRequest  `json:"chains"`
	Winter   []winterOrderRequest `json:"winter"`
	Special  []deckOrderRequest   `json:"special"`
	Force    bool                 `json:"force,omitempty"`
	Revision store.Revision       `json:"revision,omitempty"`
	// Status is "draft" (saved unsealed, no engine validation) or "submitted"
	// (sealed, validated); empty means "submitted".
	Status store.OrdersStatus `json:"status,omitempty"`
}

type deckOrderRequest struct {
	Text string `json:"text"`
}

type chainOrderRequest struct {
	Noble models.NobleCode `json:"noble"`
	Text  string           `json:"text"`
}

type winterOrderRequest struct {
	Lines string `json:"lines"`
}

type houseNameRequest struct {
	Name string `json:"name"`
}

type joinGameRequest struct {
	InviteCode string `json:"inviteCode"`
	// HouseName and SeedRanking are the optional lobby entry of the joiner,
	// counted even when this join starts the game.
	HouseName   string `json:"houseName,omitempty"`
	SeedRanking []int  `json:"seedRanking,omitempty"`
	// ArmsPreferences are the arms the joiner would like (see
	// store.ArmsPreferences).
	ArmsPreferences store.ArmsPreferences `json:"armsPreferences,omitempty"`
}

type mySubmissionView struct {
	Turn   int           `json:"turn"`
	Season models.Season `json:"season"`
	// Status is "pending" (nothing recorded), "draft" or "submitted".
	Status  store.OrdersStatus      `json:"status"`
	Chains  []chainSubmissionView   `json:"chains"`
	Winter  *winterSubmissionView   `json:"winter,omitempty"`
	Special []specialSubmissionView `json:"special,omitempty"`
}

type submittedOrdersView struct {
	Turn        int                         `json:"turn"`
	Season      models.Season               `json:"season"`
	Submissions []submittedPlayerOrdersView `json:"submissions"`
}

type submittedPlayerOrdersView struct {
	Player  models.PlayerID       `json:"player"`
	Chains  []chainSubmissionView `json:"chains"`
	Winter  *winterSubmissionView `json:"winter,omitempty"`
	Preview OrdersPreviewView     `json:"preview"`
}

type chainSubmissionView struct {
	Noble models.NobleCode `json:"noble"`
	Text  string           `json:"text"`
}

type winterSubmissionView struct {
	Lines string `json:"lines"`
}

// specialSubmissionView is the text of the player's special-card sheet.
type specialSubmissionView struct {
	Text string `json:"text"`
}

type gameOrdersResponse struct {
	Status    string            `json:"status"`
	Player    models.PlayerID   `json:"player"`
	Submitted []models.PlayerID `json:"submitted"`
	Remaining []models.PlayerID `json:"remaining"`
	Resolved  bool              `json:"resolved"`
	Forced    bool              `json:"forced,omitempty"`
	Revision  store.Revision    `json:"revision"`
	State     StateView         `json:"state"`
	// Required lists the houses the turn after this response waits for.
	Required []models.PlayerID `json:"required"`
	Report   *TurnReportView   `json:"report,omitempty"`
	// After a resolution, the deadline is the new turn's.
	rhythmView
}

type gameListView struct {
	ID        store.GameID                              `json:"id"`
	Name      string                                    `json:"name"`
	Seed      string                                    `json:"seed"`
	YearCount int                                       `json:"yearCount"`
	Scores    map[models.PlayerID]engine.ScoreBreakdown `json:"scores"`
	Status    store.Status                              `json:"status"`
	Players   []PlayerSlotView                          `json:"players"`
	// CalendarPosition is flattened (turn, calendarTurn, year, season, phase);
	// it is zero while the lobby is open.
	models.CalendarPosition
	Revision  store.Revision `json:"revision"`
	Spectator bool           `json:"spectator"`
	Incognito bool           `json:"incognito"`
	// Started is true once every player slot is taken; an incognito game
	// accepts orders only then.
	Started bool `json:"started"`
	// Seated counts the player slots taken so far.
	Seated int `json:"seated"`
	rhythmView
}

type gameDetailView struct {
	ID        store.GameID                              `json:"id"`
	Name      string                                    `json:"name"`
	Seed      string                                    `json:"seed"`
	YearCount int                                       `json:"yearCount"`
	Scores    map[models.PlayerID]engine.ScoreBreakdown `json:"scores"`
	Status    store.Status                              `json:"status"`
	Winner    *models.PlayerID                          `json:"winner,omitempty"`
	Players   []PlayerSlotView                          `json:"players"`
	models.CalendarPosition
	Revision        store.Revision  `json:"revision"`
	CurrentPlayer   models.PlayerID `json:"currentPlayer,omitempty"`
	CanInvite       bool            `json:"canInvite,omitempty"`
	InviteAvailable bool            `json:"inviteAvailable"`
	InviteCode      string          `json:"inviteCode,omitempty"`
	InviteURL       string          `json:"inviteUrl,omitempty"`
	Spectator       bool            `json:"spectator"`
	Incognito       bool            `json:"incognito"`
	Started         bool            `json:"started"`
	Seated          int             `json:"seated"`
	// DiscordWebhook is true while the game announces to a Discord webhook.
	// Only the boolean is ever exposed.
	DiscordWebhook bool `json:"discordWebhook"`
	rhythmView
	// Lobby is present while the lobby is open.
	Lobby *lobbyView `json:"lobby,omitempty"`
}

type PlayerSlotView struct {
	ID   models.PlayerID `json:"id"`
	Name string          `json:"name"`
	// Color is the color of the house's tincture, empty until the game starts.
	Color string `json:"color"`
	// Submitted is true when the house sealed its orders.
	Submitted bool `json:"submitted"`
	// OrdersStatus is "pending", "draft" or "submitted", public to every
	// participant; a draft's content never is.
	OrdersStatus store.OrdersStatus `json:"ordersStatus"`
	Required     bool               `json:"required"`
	// AccountName is the account behind the house, shown beside the house
	// name; absent in incognito games.
	AccountName string `json:"accountName,omitempty"`
	// NameLocked is true once the house submitted orders: an incognito game
	// then keeps its name.
	NameLocked bool `json:"nameLocked"`
}

type invitationView struct {
	GameID     store.GameID `json:"gameId"`
	InviteCode string       `json:"inviteCode"`
	InviteURL  string       `json:"inviteUrl"`
}

type gameJoinResponse struct {
	gameDetailView
	Player PlayerSlotView `json:"player"`
	Joined bool           `json:"joined"`
}

type reportSummaryView struct {
	Index  int                     `json:"index"`
	Header models.CalendarPosition `json:"header"`
}

func makeGameListView(snapshot store.GameSnapshot, actor store.Actor) gameListView {
	return gameListView{
		ID:               snapshot.ID,
		Name:             snapshot.Name,
		Seed:             snapshot.Seed,
		YearCount:        snapshot.YearCount,
		Scores:           snapshot.Scores,
		Status:           snapshot.Status,
		Players:          makePlayerSlotViews(snapshot),
		CalendarPosition: snapshotCalendar(snapshot),
		Revision:         snapshot.Revision,
		Incognito:        snapshot.Incognito,
		Started:          snapshot.Started(),
		Seated:           store.SeatedCount(snapshot.Players),

		rhythmView: newRhythmView(snapshot),
		Spectator: strings.TrimSpace(snapshot.SpectatorUID) != "" &&
			strings.TrimSpace(snapshot.SpectatorUID) == strings.TrimSpace(actor.ID),
	}
}

func makeGameDetailView(snapshot store.GameSnapshot) gameDetailView {
	return gameDetailView{
		ID:               snapshot.ID,
		Name:             snapshot.Name,
		Seed:             snapshot.Seed,
		YearCount:        snapshot.YearCount,
		Scores:           snapshot.Scores,
		Status:           snapshot.Status,
		Winner:           snapshot.Winner,
		Players:          makePlayerSlotViews(snapshot),
		CalendarPosition: snapshotCalendar(snapshot),
		Revision:         snapshot.Revision,
		Incognito:        snapshot.Incognito,
		Started:          snapshot.Started(),
		Seated:           store.SeatedCount(snapshot.Players),
		Lobby:            makeLobbyView(snapshot),

		rhythmView: newRhythmView(snapshot),
	}
}

// snapshotCalendar is the calendar position of a game; a game still in its
// lobby has not begun and has the zero position.
func snapshotCalendar(snapshot store.GameSnapshot) models.CalendarPosition {
	if !snapshot.Started() {
		return models.CalendarPosition{}
	}
	return snapshot.State.Calendar()
}

// lobbyView is the caller's own part of a game whose lobby is open: the seeds
// put to the vote, their own ranking (never anyone else's) and the house name
// they entered.
type lobbyView struct {
	SeedCandidates []seedCandidateView `json:"seedCandidates"`
	SeedRanking    []int               `json:"seedRanking"`
	HouseName      string              `json:"houseName"`
	// ArmsPreferences are the arms the caller would like, resolved when the
	// lobby closes; the lists are never null.
	ArmsPreferences store.ArmsPreferences `json:"armsPreferences"`
	// AwaitingCreator is true until the creator confirms their own house name
	// and vote; the game does not start before.
	AwaitingCreator bool `json:"awaitingCreator"`
}

type seedCandidateView struct {
	Index int    `json:"index"`
	Seed  string `json:"seed"`
}

func makeLobbyView(snapshot store.GameSnapshot) *lobbyView {
	if snapshot.Lobby == nil || snapshot.Started() {
		return nil
	}
	view := &lobbyView{
		SeedCandidates:  seedCandidateViews(snapshot.Lobby.SeedCandidates),
		SeedRanking:     snapshot.Lobby.SeedRanking,
		HouseName:       snapshot.Lobby.HouseName,
		ArmsPreferences: snapshot.Lobby.Arms.Normalized(),
		AwaitingCreator: snapshot.AwaitingCreator,
	}
	return view
}

func seedCandidateViews(seeds []string) []seedCandidateView {
	views := make([]seedCandidateView, len(seeds))
	for index, seed := range seeds {
		views[index] = seedCandidateView{Index: index, Seed: seed}
	}
	return views
}

func makeAuthenticatedGameDetailView(snapshot store.GameSnapshot, actor store.Actor) gameDetailView {
	view := makeGameDetailView(snapshot)
	if snapshot.Started() {
		// A game in its lobby has not drawn its houses yet.
		view.CurrentPlayer, _ = snapshot.PlayerFor(actor)
	}
	view.CanInvite = strings.TrimSpace(snapshot.CreatedBy) != "" &&
		strings.TrimSpace(snapshot.CreatedBy) == strings.TrimSpace(actor.ID)
	view.InviteAvailable = view.CanInvite && !store.SlotsFilled(snapshot.Players)
	view.Spectator = store.IsSpectator(snapshot.SpectatorUID, actor)
	return view
}

// makePlayerSlotViews lists the houses of the game; the players the turn waits
// for are computed once for all of them.
func makePlayerSlotViews(snapshot store.GameSnapshot) []PlayerSlotView {
	var required map[models.PlayerID]bool
	if snapshot.Started() {
		required = engine.RequiredPlayers(snapshot.State)
	}
	views := make([]PlayerSlotView, len(snapshot.Players))
	for index, player := range snapshot.Players {
		views[index] = makePlayerSlotView(player, snapshot, required[player.ID])
	}
	return views
}

func makePlayerSlotView(player store.PlayerSlot, snapshot store.GameSnapshot, required bool) PlayerSlotView {
	_, submitted := snapshot.Submissions[player.ID]
	return PlayerSlotView{
		ID:           player.ID,
		Name:         player.Name,
		Color:        player.Color,
		Submitted:    submitted,
		OrdersStatus: snapshot.OrdersStatusOf(player.ID),
		Required:     required,
		AccountName:  player.AccountName,
		NameLocked:   player.NameLocked,
	}
}

type createGameBody struct {
	Name     string `json:"name"`
	Seed     string `json:"seed"`
	Years    int    `json:"years"`
	Spectate bool   `json:"spectate,omitempty"`
	// Incognito hides the accounts behind the houses; see store.CreateRequest.
	Incognito bool            `json:"incognito,omitempty"`
	Players   json.RawMessage `json:"players"`
	// Rhythm is the optional pace of the game; absent means no deadline.
	Rhythm *rhythm.Rhythm `json:"rhythm,omitempty"`
}

func decodeCreateRequest(r *http.Request) (store.CreateRequest, error) {
	var body createGameBody
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return store.CreateRequest{}, err
	}
	players, err := decodeCreatePlayers(body.Players)
	if err != nil {
		return store.CreateRequest{}, err
	}
	return store.CreateRequest{Name: body.Name, Seed: body.Seed, Players: players, YearCount: body.Years, Spectate: body.Spectate, Incognito: body.Incognito, Rhythm: body.Rhythm}, nil
}

func decodeCreatePlayers(raw json.RawMessage) ([]engine.PlayerInit, error) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return nil, fmt.Errorf("players must be provided")
	}
	var names []string
	if err := json.Unmarshal(raw, &names); err == nil {
		players := make([]engine.PlayerInit, len(names))
		for index, name := range names {
			players[index] = engine.PlayerInit{Name: name}
		}
		return players, nil
	}
	var players []engine.PlayerInit
	if err := json.Unmarshal(raw, &players); err == nil {
		return players, nil
	}
	var count int
	if err := json.Unmarshal(raw, &count); err == nil && count >= 0 {
		players = make([]engine.PlayerInit, count)
		return players, nil
	}
	return nil, fmt.Errorf("players must be an array of names or player objects")
}
