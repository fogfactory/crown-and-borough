package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

func adminTestHandler(t *testing.T) (http.Handler, store.GameSnapshot) {
	t.Helper()
	gameStore, _ := newGamesTestStore(t)
	created, err := gameStore.Create(context.Background(), store.Actor{ID: "P1"}, store.CreateRequest{
		Seed: "api-admin", Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	resolve := func(r *http.Request) (store.Actor, error) {
		switch r.Header.Get("X-Test-User") {
		case "admin":
			return store.Actor{ID: "root", Admin: true}, nil
		case "":
			return store.Actor{}, ErrUnauthorized
		}
		return store.Actor{ID: "P1"}, nil
	}
	return NewAdminHandler(gameStore, resolve), created
}

func adminCall(handler http.Handler, user, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	if user != "" {
		request.Header.Set("X-Test-User", user)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestAdminRoutesAreInvisibleToNonAdmins(t *testing.T) {
	handler, game := adminTestHandler(t)
	for _, action := range []string{"add-troops", "add-mill", "disable-invitation"} {
		path := "/api/admin/games/" + string(game.ID) + "/" + action
		if got := adminCall(handler, "player", path, `{}`).Code; got != http.StatusNotFound {
			t.Errorf("%s as a player = %d, want 404", action, got)
		}
		if got := adminCall(handler, "", path, `{}`).Code; got != http.StatusUnauthorized {
			t.Errorf("%s anonymous = %d, want 401", action, got)
		}
	}
}

func TestAdminRoutesDefaultToDryRun(t *testing.T) {
	handler, game := adminTestHandler(t)
	var territory string
	for _, candidate := range game.State.Territories {
		state := game.State.TerritoryStates[candidate.ID]
		if state.Army == nil && state.Infrastructures == nil {
			territory = string(candidate.ID)
			break
		}
	}
	path := "/api/admin/games/" + string(game.ID) + "/add-troops"
	body := `{"territory":"` + territory + `","player":"` + string(game.State.Players[0].ID) + `","troops":2}`
	response := adminCall(handler, "admin", path, body)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"dryRun":true`) || !strings.Contains(response.Body.String(), `"applied":false`) {
		t.Fatalf("default call = %d %s, want a dry run", response.Code, response.Body)
	}
	applied := adminCall(handler, "admin", path, strings.Replace(body, "}", `,"dryRun":false}`, 1))
	if applied.Code != http.StatusOK || !strings.Contains(applied.Body.String(), `"applied":true`) {
		t.Fatalf("explicit apply = %d %s", applied.Code, applied.Body)
	}
	refused := adminCall(handler, "admin", path, strings.Replace(body, `"troops":2`, `"troops":0`, 1))
	if refused.Code != http.StatusBadRequest {
		t.Fatalf("zero troops = %d, want 400", refused.Code)
	}
}

func TestAdminHousesListCapitals(t *testing.T) {
	handler, game := adminTestHandler(t)
	path := "/api/admin/games/" + string(game.ID) + "/houses"
	call := func(user string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, path, nil)
		request.Header.Set("X-Test-User", user)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	if got := call("player").Code; got != http.StatusNotFound {
		t.Fatalf("player = %d, want 404", got)
	}
	response := call("admin")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"capital":"`) {
		t.Fatalf("admin = %d %s", response.Code, response.Body)
	}
}

func TestAdminGamesListsGamesInProgress(t *testing.T) {
	handler, game := adminTestHandler(t)
	call := func(user string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodGet, "/api/admin/games", nil)
		request.Header.Set("X-Test-User", user)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		return recorder
	}
	if got := call("player").Code; got != http.StatusNotFound {
		t.Fatalf("player = %d, want 404", got)
	}
	response := call("admin")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), string(game.ID)) {
		t.Fatalf("admin = %d %s", response.Code, response.Body)
	}
}
