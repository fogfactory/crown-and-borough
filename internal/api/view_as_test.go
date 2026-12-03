package api

import (
	"net/http"
	"strings"
	"testing"
)

func viewAsHeaders(house, mode string) map[string]string {
	headers := map[string]string{ViewAsHeader: house}
	if mode != "" {
		headers[ViewAsModeHeader] = mode
	}
	return headers
}

func TestObserverViewsTheGameAsAHouse(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))
	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	base := "/api/games/" + string(created.ID)

	asHouse := requestGamesWithHeaders(t, handler, http.MethodGet, base+"/state?player=host", "", viewAsHeaders("P2", ""))
	player := requestGames(t, handler, http.MethodGet, base+"/state?player=P2", "")
	if asHouse.Code != http.StatusOK || player.Code != http.StatusOK {
		t.Fatalf("view as = %d / player = %d: %s", asHouse.Code, player.Code, asHouse.Body.String())
	}
	if asHouse.Body.String() != player.Body.String() {
		t.Fatal("the observer viewing as P2 does not get the P2 projection")
	}
}

func TestViewAsIsReadOnlyByDefault(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))
	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	base := "/api/games/" + string(created.ID)
	body := `{"chains":[],"winter":[]}`

	for _, mode := range []string{"", "read"} {
		response := requestGamesWithHeaders(t, handler, http.MethodPost, base+"/orders?player=host", body, viewAsHeaders("P2", mode))
		if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), `"view_as_read_only"`) {
			t.Fatalf("read mode %q orders = %d: %s", mode, response.Code, response.Body.String())
		}
	}
	for _, route := range []string{"/messages", "/messages/read", "/messages/acknowledge"} {
		response := requestGamesWithHeaders(t, handler, http.MethodPost, base+route+"?player=host", `{"channel":"public","body":"hi"}`, viewAsHeaders("P2", "read"))
		if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), `"view_as_read_only"`) {
			t.Fatalf("read mode %s = %d: %s", route, response.Code, response.Body.String())
		}
	}
	preview := requestGamesWithHeaders(t, handler, http.MethodPost, base+"/orders/preview?player=host", body, viewAsHeaders("P2", "read"))
	if preview.Code == http.StatusForbidden && strings.Contains(preview.Body.String(), `"view_as_`) {
		t.Fatalf("preview refused in read mode: %s", preview.Body.String())
	}
}

func TestViewAsWriteModeActsAsTheHouse(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))
	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	base := "/api/games/" + string(created.ID)

	response := requestGamesWithHeaders(t, handler, http.MethodPost, base+"/orders?player=host", `{"chains":[],"winter":[]}`, viewAsHeaders("P2", "write"))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"player":"P2"`) {
		t.Fatalf("write mode orders = %d: %s", response.Code, response.Body.String())
	}
}

func TestViewAsRefusals(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))
	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	base := "/api/games/" + string(created.ID)

	cases := []struct {
		name    string
		method  string
		path    string
		headers map[string]string
		status  int
		code    string
	}{
		{"a player is not the observer", http.MethodGet, base + "/state?player=P1", viewAsHeaders("P2", "read"), http.StatusForbidden, "view_as_forbidden"},
		{"unknown house", http.MethodGet, base + "/state?player=host", viewAsHeaders("P9", "read"), http.StatusConflict, "view_as_unavailable"},
		{"invalid mode", http.MethodGet, base + "/state?player=host", viewAsHeaders("P2", "admin"), http.StatusBadRequest, "invalid_view_as"},
		{"host route", http.MethodPost, base + "/resolve?player=host", viewAsHeaders("P2", "write"), http.StatusForbidden, "view_as_unavailable"},
		{"invitation", http.MethodGet, base + "/invite?player=host", viewAsHeaders("P2", "write"), http.StatusForbidden, "view_as_unavailable"},
	}
	for _, tc := range cases {
		response := requestGamesWithHeaders(t, handler, tc.method, tc.path, "", tc.headers)
		if response.Code != tc.status || !strings.Contains(response.Body.String(), `"`+tc.code+`"`) {
			t.Errorf("%s = %d: %s", tc.name, response.Code, response.Body.String())
		}
	}
}
