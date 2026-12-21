package api

import (
	"log"
	"net/http"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// Request headers by which the observer host views a game as one of its houses.
const (
	// ViewAsHeader names the house (P1, P2…) whose view the observer takes.
	ViewAsHeader = "X-View-As"
	// ViewAsModeHeader is "read" (default) or "write". In write mode the
	// observer acts as the house: orders and chat messages are recorded under
	// its name.
	ViewAsModeHeader = "X-View-As-Mode"
)

const (
	viewAsRead  = "read"
	viewAsWrite = "write"
)

// viewAsRoutes lists the routes an observer may call while viewing as a house,
// by their mux pattern ("METHOD path"), and whether each one needs the write mode. Every other
// route (lobby, invitation, Discord webhook, resolution) stays out of reach of
// the substitution.
var viewAsRoutes = map[string]bool{
	"GET /api/games/{id}":                       false,
	"GET /api/games/{id}/map":                   false,
	"GET /api/games/{id}/state":                 false,
	"GET /api/games/{id}/balance":               false,
	"GET /api/games/{id}/supply":                false,
	"GET /api/games/{id}/projection":            false,
	"GET /api/games/{id}/my-submission":         false,
	"GET /api/games/{id}/reports":               false,
	"GET /api/games/{id}/reports/{index}":       false,
	"GET /api/games/{id}/chronicle":             false,
	"GET /api/games/{id}/rules":                 false,
	"GET /api/games/{id}/messages":              false,
	"POST /api/games/{id}/orders/preview":       false,
	"POST /api/games/{id}/victory/simulate":     false,
	"POST /api/games/{id}/combat/simulate":      false,
	"POST /api/games/{id}/orders":               true,
	"POST /api/games/{id}/messages":             true,
	"POST /api/games/{id}/messages/read":        true,
	"POST /api/games/{id}/messages/acknowledge": true,
}

// viewAs replaces the observer host by the house it views as, so that every
// handler projects and acts exactly as for that house. It answers false after
// writing the error when the request is refused. Requests without the header
// are left untouched.
func (h *GamesHandler) viewAs(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) (store.Actor, bool) {
	house := strings.TrimSpace(r.Header.Get(ViewAsHeader))
	if house == "" {
		return actor, true
	}
	mode := strings.ToLower(strings.TrimSpace(r.Header.Get(ViewAsModeHeader)))
	if mode == "" {
		mode = viewAsRead
	}
	if mode != viewAsRead && mode != viewAsWrite {
		writeAPIError(w, http.StatusBadRequest, "invalid_view_as", "the view mode must be read or write")
		return store.Actor{}, false
	}
	snapshot, err := h.store.Get(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return store.Actor{}, false
	}
	if !store.IsSpectator(snapshot.SpectatorUID, actor) {
		writeAPIError(w, http.StatusForbidden, "view_as_forbidden", "only the observer host can view the game as a house")
		return store.Actor{}, false
	}
	needsWrite, allowed := viewAsRoutes[r.Pattern]
	if !allowed {
		writeAPIError(w, http.StatusForbidden, "view_as_unavailable", "this request cannot be made as a house")
		return store.Actor{}, false
	}
	if needsWrite && mode != viewAsWrite {
		writeAPIError(w, http.StatusForbidden, "view_as_read_only", "the observer views this house in read-only mode")
		return store.Actor{}, false
	}
	for _, slot := range snapshot.Players {
		if slot.ID != models.PlayerID(house) {
			continue
		}
		// A development slot nobody claimed is addressed by its player ID.
		impersonated := store.Actor{ID: strings.TrimSpace(slot.ActorID)}
		if !slot.Assigned() {
			if !actor.Development || strings.TrimSpace(slot.ActorID) != "" {
				break
			}
			impersonated = store.Actor{ID: string(slot.ID), Development: true}
		}
		if needsWrite {
			log.Printf("api: observer %s acts as house %s in game %s: %s %s", actor.ID, slot.ID, id, r.Method, r.URL.Path)
		}
		return impersonated, true
	}
	writeAPIError(w, http.StatusConflict, "view_as_unavailable", "this house is not played by a member")
	return store.Actor{}, false
}
