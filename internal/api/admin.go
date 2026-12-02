package api

import (
	"errors"
	"net/http"

	"github.com/fogfactory/crown-and-borough/internal/store"
)

// AdminHandler serves the admin repair interface under /api/admin/. It is
// apart from the games API: it shares none of its middleware (the client
// version gate, in particular) and answers 404 to anyone but an
// administrator, so the interface stays invisible.
type AdminHandler struct {
	repairs store.AdminGameStore
	actor   ActorResolver
	mux     *http.ServeMux
}

// NewAdminHandler mounts the admin routes on gameStore. A store without the
// repair extension (the hotseat store) serves no admin route at all.
func NewAdminHandler(gameStore store.GameStore, resolve ActorResolver) http.Handler {
	h := &AdminHandler{actor: resolve, mux: http.NewServeMux()}
	h.repairs, _ = gameStore.(store.AdminGameStore)
	if h.repairs == nil {
		return http.NotFoundHandler()
	}
	h.mux.HandleFunc("GET /api/admin/games", h.withAdmin(h.games))
	h.mux.HandleFunc("GET /api/admin/games/{id}/houses", h.withAdmin(h.houses))
	h.mux.HandleFunc("POST /api/admin/games/{id}/add-troops", h.withAdmin(h.repair(store.AdminAddTroops)))
	h.mux.HandleFunc("POST /api/admin/games/{id}/add-mill", h.withAdmin(h.repair(store.AdminAddMill)))
	h.mux.HandleFunc("POST /api/admin/games/{id}/add-resources", h.withAdmin(h.repair(store.AdminAddResources)))
	h.mux.HandleFunc("POST /api/admin/games/{id}/disable-invitation", h.withAdmin(h.disableInvitations))
	return h
}

func (h *AdminHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mux.ServeHTTP(w, r)
}

// adminRoute is a route that already has its administrator and the {id} path
// value.
type adminRoute func(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID)

// withAdmin resolves the actor and lets only an administrator through; every
// other authenticated caller gets the 404 of a route that does not exist.
func (h *AdminHandler) withAdmin(next adminRoute) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, err := actorFromRequest(r, h.actor)
		if err != nil {
			writeActorError(w, err)
			return
		}
		if !actor.Admin {
			http.NotFound(w, r)
			return
		}
		next(w, r, actor, store.GameID(r.PathValue("id")))
	}
}

// decodeAdminRequest reads the parameters of a repair route;
// dryRun is true unless the caller sends "dryRun": false.
func decodeAdminRequest(w http.ResponseWriter, r *http.Request) (store.AdminRequest, bool) {
	request := store.AdminRequest{DryRun: true}
	if err := decodeJSONBody(w, r, 4<<10, &request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_admin_request", err.Error())
		return store.AdminRequest{}, false
	}
	return request, true
}

// repair serves one repair of the game state.
func (h *AdminHandler) repair(action store.AdminAction) adminRoute {
	return func(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
		request, ok := decodeAdminRequest(w, r)
		if !ok {
			return
		}
		request.Action = action
		h.respond(w, func() (store.AdminResult, error) { return h.repairs.Admin(r.Context(), actor, id, request) })
	}
}

// disableInvitations revokes the invitation codes of a game.
func (h *AdminHandler) disableInvitations(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	request, ok := decodeAdminRequest(w, r)
	if !ok {
		return
	}
	h.respond(w, func() (store.AdminResult, error) {
		return h.repairs.AdminDisableInvitations(r.Context(), actor, id, request.DryRun)
	})
}

func (h *AdminHandler) respond(w http.ResponseWriter, run func() (store.AdminResult, error)) {
	result, err := run()
	if err != nil {
		writeAdminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, result)
}

// houses lists the houses and their capitals for the admin screen.
func (h *AdminHandler) houses(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	houses, err := h.repairs.AdminHouses(r.Context(), actor, id)
	if err != nil {
		writeAdminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Houses []store.AdminHouse `json:"houses"`
	}{Houses: houses})
}

// games lists the games in progress for the admin screen's picker.
func (h *AdminHandler) games(w http.ResponseWriter, r *http.Request, actor store.Actor, _ store.GameID) {
	games, err := h.repairs.AdminGames(r.Context(), actor)
	if err != nil {
		writeAdminError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Games []store.AdminGame `json:"games"`
	}{Games: games})
}

func writeAdminError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrInvalidAdminRequest):
		writeAPIError(w, http.StatusBadRequest, "invalid_admin_request", err.Error())
	case errors.Is(err, store.ErrAdminUnknownTerritory), errors.Is(err, store.ErrAdminUnknownPlayer):
		writeAPIError(w, http.StatusBadRequest, "invalid_admin_target", err.Error())
	case errors.Is(err, store.ErrAdminPlayerEliminated),
		errors.Is(err, store.ErrAdminTerritoryOccupied),
		errors.Is(err, store.ErrAdminTerritoryUncontrolled),
		errors.Is(err, store.ErrAdminInfrastructurePresent),
		errors.Is(err, store.ErrAdminOrdersInvalidated):
		writeAPIError(w, http.StatusConflict, "admin_refused", err.Error())
	default:
		// Unknown game, game not started or finished, resolution in
		// progress, a state that would not validate: the games mapping.
		writeStoreError(w, err)
	}
}
