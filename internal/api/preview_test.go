package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

func newPreviewTestHandler(t *testing.T) (http.Handler, store.GameStore) {
	t.Helper()
	gameStore, rules := newGamesTestStore(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	return NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{
		Actor:   DevActorResolver("P1"),
		Balance: balance,
	}), gameStore
}

func TestOrdersPreviewReturnsParsedChainsAndLocalizedErrors(t *testing.T) {
	handler, gameStore := newPreviewTestHandler(t)
	game := createGameHTTP(t, handler, "P1", `{"name":"Preview","seed":"preview-api","players":["One","Two"]}`)
	snapshot, err := gameStore.State(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	noble := snapshot.State.Nobles[0]
	text := strings.ReplaceAll(noble.Code+"\n"+string(noble.LocationID)+" M "+string(noble.LocationID)+"+"+"\nNOT AN ORDER", "\n", `\n`)
	path := "/api/games/" + string(game.ID) + "/orders/preview?player=P1&lang=fr"

	response := requestGames(t, handler, http.MethodPost, path, `{"chains":[{"noble":"`+noble.Code+`","text":"`+text+`"}],"winter":[]}`)
	if response.Code != http.StatusOK {
		t.Fatalf("preview = %d: %s", response.Code, response.Body.String())
	}
	var preview OrdersPreviewView
	if err := json.Unmarshal(response.Body.Bytes(), &preview); err != nil {
		t.Fatalf("decode preview: %v", err)
	}
	if len(preview.Chains) != 1 || len(preview.Chains[0].Orders) != 1 || preview.Chains[0].Orders[0].Type != "maneuver" {
		t.Fatalf("chains = %#v, want the maneuver line", preview.Chains)
	}
	if len(preview.Errors) != 1 || preview.Errors[0].Line != 3 || preview.Errors[0].Message == "" {
		t.Fatalf("errors = %#v, want one localized error on line 3", preview.Errors)
	}
	if preview.Warnings == nil || len(preview.Warnings) != 0 {
		t.Errorf("warnings = %#v, want an empty, non-null list", preview.Warnings)
	}
	if !strings.Contains(response.Body.String(), `"warnings":[]`) {
		t.Errorf("body = %s, want an empty warnings array", response.Body.String())
	}
	if preview.Errors[0].Source != "chain" {
		t.Errorf("preview error source = %q, want chain", preview.Errors[0].Source)
	}
	english := requestGames(t, handler, http.MethodPost, strings.Replace(path, "lang=fr", "lang=en", 1), `{"chains":[{"noble":"`+noble.Code+`","text":"`+text+`"}],"winter":[]}`)
	var englishPreview OrdersPreviewView
	if err := json.Unmarshal(english.Body.Bytes(), &englishPreview); err != nil || len(englishPreview.Errors) != 1 {
		t.Fatalf("english preview = %s (%v)", english.Body.String(), err)
	}
	if englishPreview.Errors[0].Message == preview.Errors[0].Message {
		t.Errorf("preview error %q is not localized", preview.Errors[0].Message)
	}
}

func TestOrdersPreviewNeverChangesTheGame(t *testing.T) {
	handler, gameStore := newPreviewTestHandler(t)
	game := createGameHTTP(t, handler, "P1", `{"name":"Preview","seed":"preview-pure","players":["One","Two"]}`)
	before, err := gameStore.Get(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("load game: %v", err)
	}
	response := requestGames(t, handler, http.MethodPost, "/api/games/"+string(game.ID)+"/orders/preview?player=P1", `{"chains":[],"winter":[]}`)
	if response.Code != http.StatusOK {
		t.Fatalf("preview = %d: %s", response.Code, response.Body.String())
	}
	after, err := gameStore.Get(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("reload game: %v", err)
	}
	if after.Revision != before.Revision || len(after.Submissions) != 0 {
		t.Fatalf("preview changed the game: revision %d -> %d, submissions %v", before.Revision, after.Revision, after.Submissions)
	}
}

func TestOrdersPreviewRejectsNonPlayersAndOtherMethods(t *testing.T) {
	handler, _ := newPreviewTestHandler(t)
	game := createGameHTTP(t, handler, "host", `{"name":"Preview","seed":"preview-access","players":2,"spectate":true}`)
	path := "/api/games/" + string(game.ID) + "/orders/preview"

	if response := requestGames(t, handler, http.MethodPost, path+"?player=host", `{"chains":[]}`); response.Code != http.StatusForbidden {
		t.Errorf("spectator preview = %d, want 403: %s", response.Code, response.Body.String())
	}
	if response := requestGames(t, handler, http.MethodGet, path+"?player=P1", ""); response.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET preview = %d, want 405", response.Code)
	}
	if response := requestGames(t, handler, http.MethodPost, "/api/games/"+string(game.ID)+"/orders/other?player=P1", `{}`); response.Code != http.StatusNotFound {
		t.Errorf("unknown orders subresource = %d, want 404", response.Code)
	}
}

func TestSubmittedOrdersIncludeTheServerPreview(t *testing.T) {
	handler, gameStore := newPreviewTestHandler(t)
	game := createGameHTTP(t, handler, "host", `{"name":"Preview","seed":"preview-spectator","players":2,"spectate":true}`)
	snapshot, err := gameStore.State(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	noble := snapshot.State.Nobles[0]
	text := strings.ReplaceAll(noble.Code+"\n"+string(noble.LocationID)+" M "+string(noble.LocationID)+"+", "\n", `\n`)
	if submit := requestGames(t, handler, http.MethodPost, "/api/games/"+string(game.ID)+"/orders?player=P1", `{"chains":[{"noble":"`+noble.Code+`","text":"`+text+`"}],"winter":[]}`); submit.Code != http.StatusOK {
		t.Fatalf("submit = %d: %s", submit.Code, submit.Body.String())
	}

	response := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/submitted-orders?player=host", "")
	if response.Code != http.StatusOK {
		t.Fatalf("submitted orders = %d: %s", response.Code, response.Body.String())
	}
	var submitted submittedOrdersView
	if err := json.Unmarshal(response.Body.Bytes(), &submitted); err != nil {
		t.Fatalf("decode submitted orders: %v", err)
	}
	if len(submitted.Submissions) != 1 {
		t.Fatalf("submissions = %#v, want P1 only", submitted.Submissions)
	}
	chains := submitted.Submissions[0].Preview.Chains
	if len(chains) != 1 || len(chains[0].Orders) != 1 || chains[0].Orders[0].Type != "maneuver" {
		t.Fatalf("P1 preview chains = %#v, want the submitted maneuver", chains)
	}
}

func TestWinterCostViewServesTheGridsAndTheirIndexes(t *testing.T) {
	first := 0
	view := winterCostView(engine.WinterCostPreview{
		Spent: 5, Available: 20,
		Stocks: []engine.WinterStockPreview{{Territory: "LAX", Grid: &first}, {Territory: "NNN"}},
		Grids: []engine.WinterGridCost{
			{Nodes: []models.TerritoryID{"LAX"}, Capital: true, Spent: 5, Available: 12, Lines: []engine.WinterGridLine{{Line: 3, Spent: 5}}},
			{Nodes: []models.TerritoryID{"LHX"}, Available: 8},
		},
	})
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got struct {
		Stocks []struct {
			Territory string `json:"territory"`
			Grid      *int   `json:"grid"`
		} `json:"stocks"`
		Grids []struct {
			Capital bool             `json:"capital"`
			Lines   []map[string]any `json:"lines"`
			Nodes   []string         `json:"nodes"`
		} `json:"grids"`
	}
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(got.Stocks) != 2 || got.Stocks[0].Grid == nil || *got.Stocks[0].Grid != first || got.Stocks[1].Grid != nil {
		t.Errorf("stocks = %+v, want the grid index of LAX only", got.Stocks)
	}
	if len(got.Grids) != 2 || !got.Grids[0].Capital || got.Grids[1].Capital || len(got.Grids[0].Lines) != 1 {
		t.Errorf("grids = %+v, want the capital grid first with its line", got.Grids)
	}
}

func TestOrdersPreviewViewExplainsTheTroopCapInWinter(t *testing.T) {
	handler, gameStore := newPreviewTestHandler(t)
	game := createGameHTTP(t, handler, "P1", `{"name":"Cap","seed":"preview-cap-api","players":["One","Two"]}`)
	snapshot, err := gameStore.State(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	state := snapshot.State
	state.Turn = 4
	state.Season = models.SeasonForTurn(state.Turn)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	view, err := previewView(state, balance, "P1", engine.OrdersInput{Winter: []engine.WinterSubmission{{Player: "P1"}}}, i18n.French)
	if err != nil {
		t.Fatalf("previewView: %v", err)
	}
	if view.TroopCap == nil || view.TroopCap.Breakdown.Total != view.TroopCap.Cap || len(view.TroopCap.Breakdown.Nobles) == 0 {
		t.Fatalf("troop cap = %+v, want a breakdown that sums to the cap", view.TroopCap)
	}
	body, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(body), `"breakdown":{"nobles":[`) || !strings.Contains(string(body), `"armies":[`) {
		t.Errorf("body = %s, want the breakdown and a non-null armies list", body)
	}
}
