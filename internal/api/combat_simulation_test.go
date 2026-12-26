package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// combatScene is a started two-house game with the facts a simulation needs: a
// P1 army with its noble on origin, a free neighbouring cell, and a P2 noble.
type combatScene struct {
	handler http.Handler
	store   store.GameStore
	rules   assetgen.Rules
	game    store.GameID
	state   *models.GameState
	origin  models.TerritoryID
	target  models.TerritoryID
	own     models.Noble
	foe     models.Noble
}

func newCombatScene(t *testing.T) combatScene {
	t.Helper()
	handler, gameStore := newPreviewTestHandler(t)
	_, rules := newGamesTestStore(t)
	game := createGameHTTP(t, handler, "P1", `{"name":"Combat","seed":"combat-sim","players":["One","Two"]}`)
	snapshot, err := gameStore.State(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("load state: %v", err)
	}
	scene := combatScene{handler: handler, store: gameStore, rules: rules, game: game.ID, state: snapshot.State}
	for _, noble := range snapshot.State.Nobles {
		army := armyOn(snapshot.State, noble.LocationID)
		if noble.OwnerID == "P1" && army != nil && army.OwnerID == "P1" && scene.own.Code == "" {
			scene.own = noble
		}
		// The hypothesis brings the first noble of P2 by code.
		if noble.OwnerID == "P2" && (scene.foe.Code == "" || noble.Code < scene.foe.Code) {
			scene.foe = noble
		}
	}
	if scene.own.Code == "" || scene.foe.Code == "" {
		t.Fatal("the game has no P1 noble with an army or no P2 noble")
	}
	scene.origin = scene.own.LocationID
	var neighbours []models.TerritoryID
	for _, territory := range snapshot.State.Territories {
		if territory.ID != scene.origin {
			continue
		}
		for _, border := range territory.Borders {
			if border.Kind == models.BorderNone && armyOn(snapshot.State, border.ID) == nil {
				neighbours = append(neighbours, border.ID)
			}
		}
	}
	sort.Slice(neighbours, func(i, j int) bool { return neighbours[i] < neighbours[j] })
	if len(neighbours) == 0 {
		t.Fatal("the P1 army has no free neighbour")
	}
	scene.target = neighbours[0]
	return scene
}

func armyOn(state *models.GameState, territory models.TerritoryID) *models.Army {
	for index := range state.Armies {
		if state.Armies[index].TerritoryID == territory {
			return &state.Armies[index]
		}
	}
	return nil
}

// request attacks target from origin against a P2 army the hypotheses create
// there, with the P2 noble standing by it.
func (scene combatScene) request() combatSimulationRequest {
	return combatSimulationRequest{
		Chains: []combatChainRequest{{Player: "P1", Noble: models.NobleCode(scene.own.Code), Text: scene.own.Code + "\n" + string(scene.origin) + " A " + string(scene.target)}},
		Hypotheses: []armyHypothesisRequest{
			{Territory: scene.target, Owner: "P2", Troops: 2, Nobles: 1},
			{Territory: scene.origin, Troops: 6},
		},
	}
}

func (scene combatScene) body(t *testing.T) string {
	t.Helper()
	encoded, err := json.Marshal(scene.request())
	if err != nil {
		t.Fatalf("encode request: %v", err)
	}
	return string(encoded)
}

func (scene combatScene) path(suffix string) string {
	return "/api/games/" + string(scene.game) + "/combat/simulate" + suffix
}

func decodeSimulation(t *testing.T, body []byte) CombatSimulationView {
	t.Helper()
	var view CombatSimulationView
	if err := json.Unmarshal(body, &view); err != nil {
		t.Fatalf("decode simulation: %v: %s", err, body)
	}
	return view
}

func TestCombatSimulationResolvesAndNeverChangesTheGame(t *testing.T) {
	scene := newCombatScene(t)
	before, err := scene.store.Get(context.Background(), store.Actor{ID: "P1", Development: true}, scene.game)
	if err != nil {
		t.Fatalf("load game: %v", err)
	}
	response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), scene.body(t))
	if response.Code != http.StatusOK {
		t.Fatalf("simulate = %d: %s", response.Code, response.Body.String())
	}
	view := decodeSimulation(t, response.Body.Bytes())
	if view.Report == nil || view.State == nil {
		t.Fatalf("report or state missing: %s", response.Body.String())
	}
	if len(view.Report.Combats) != 1 {
		t.Fatalf("combats = %d, want the simulated attack", len(view.Report.Combats))
	}
	moved := false
	for _, territory := range view.State.Territories {
		if territory.ID == scene.target && territory.Army != nil && territory.Army.Owner == "P1" {
			moved = true
		}
	}
	if !moved {
		t.Errorf("the six-troop attack did not take %s in the resolved state", scene.target)
	}
	if len(view.Chains) != 1 || view.Chains[0].Player != "P1" || view.Chains[0].Noble != models.NobleCode(scene.own.Code) ||
		len(view.Chains[0].Orders) != 1 || view.Chains[0].Orders[0].Type != "attack" || view.Chains[0].Orders[0].Position != scene.origin {
		t.Errorf("chains = %+v, want the typed P1 attack", view.Chains)
	}
	last := view.Warnings[len(view.Warnings)-1]
	if last.Code != engine.SimulationApproximateCode || last.Message == "" || strings.Contains(last.Message, "warning.") {
		t.Errorf("last warning = %+v, want the localized approximation note", last)
	}
	after, err := scene.store.Get(context.Background(), store.Actor{ID: "P1", Development: true}, scene.game)
	if err != nil {
		t.Fatalf("reload game: %v", err)
	}
	if after.Revision != before.Revision || len(after.Submissions) != 0 || len(after.State.Armies) != len(before.State.Armies) {
		t.Fatalf("simulation changed the game: revision %d -> %d", before.Revision, after.Revision)
	}
	if armyOn(after.State, scene.target) != nil {
		t.Fatal("the hypothetical army was stored")
	}
}

func TestCombatSimulationReportsInvalidOrdersAndRunsTheOthers(t *testing.T) {
	scene := newCombatScene(t)
	request := scene.request()
	request.Chains = append(request.Chains, combatChainRequest{Player: "P2", Noble: models.NobleCode(scene.foe.Code), Text: scene.foe.Code + "\nNOT AN ORDER"})
	encoded, _ := json.Marshal(request)

	response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1&lang=en"), string(encoded))
	if response.Code != http.StatusOK {
		t.Fatalf("simulate = %d: %s", response.Code, response.Body.String())
	}
	view := decodeSimulation(t, response.Body.Bytes())
	if len(view.Errors) != 1 || view.Errors[0].Line != 2 || view.Errors[0].Noble != models.NobleCode(scene.foe.Code) || view.Errors[0].Source != "chain" || view.Errors[0].Message == "" {
		t.Fatalf("errors = %+v, want one error on line 2 of the P2 chain", view.Errors)
	}
	if view.Report == nil || len(view.Report.Combats) != 1 {
		t.Fatalf("the valid attack did not run: %s", response.Body.String())
	}
	if len(view.Chains) != 1 || view.Chains[0].Player != "P1" {
		t.Errorf("chains = %+v, want only the chain that ran", view.Chains)
	}
	if !strings.Contains(response.Body.String(), `"errors":[{`) || !strings.Contains(response.Body.String(), `"warnings":[`) {
		t.Errorf("body = %s, want errors and warnings arrays", response.Body.String())
	}
}

func TestCombatSimulationPreviewListsTheChainsOfEveryHouseWithoutAReport(t *testing.T) {
	scene := newCombatScene(t)
	request := scene.request()
	request.Preview = true
	// The P2 noble does not stand with the P1 viewer: the chain is read from the
	// typed text, whoever the viewer is.
	request.Chains = append(request.Chains, combatChainRequest{Player: "P2", Text: string(scene.target) + " A " + string(scene.origin)})
	encoded, _ := json.Marshal(request)
	response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1&lang=en"), string(encoded))
	if response.Code != http.StatusOK {
		t.Fatalf("preview = %d: %s", response.Code, response.Body.String())
	}
	view := decodeSimulation(t, response.Body.Bytes())
	if view.Report != nil || view.State == nil {
		t.Errorf("a preview carries a state and no report: %s", response.Body.String())
	}
	if view.State != nil {
		// The state is the one the orders run on, hypotheses included and
		// nothing resolved: the P1 army is still on its origin.
		if army := stateArmy(view.State, scene.origin); army == nil || army.Owner != "P1" || army.Size < 6 {
			t.Errorf("origin army = %+v, want the P1 army with the hypothetical troops", army)
		}
		if army := stateArmy(view.State, scene.target); army == nil || army.Owner != "P2" || army.Size != 2 {
			t.Errorf("target army = %+v, want the hypothetical P2 army of two troops", army)
		}
	}
	players := map[models.PlayerID]bool{}
	for _, chain := range view.Chains {
		players[chain.Player] = true
	}
	if len(view.Chains) != 2 || !players["P1"] || !players["P2"] {
		t.Errorf("chains = %+v, want the chains of both houses", view.Chains)
	}
	if len(view.Warnings) == 0 || view.Warnings[len(view.Warnings)-1].Code != engine.SimulationApproximateCode {
		t.Errorf("warnings = %+v, want the approximation note", view.Warnings)
	}
}

func stateArmy(state *StateView, territory models.TerritoryID) *ArmyView {
	for _, item := range state.Territories {
		if item.ID == territory {
			return item.Army
		}
	}
	return nil
}

func TestCombatSimulationPreviewWithOnlyHypothesesShowsThem(t *testing.T) {
	scene := newCombatScene(t)
	request := combatSimulationRequest{
		Preview:    true,
		Hypotheses: []armyHypothesisRequest{{Territory: scene.target, Owner: "P2", Troops: 3}},
	}
	encoded, _ := json.Marshal(request)
	response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1&lang=en"), string(encoded))
	if response.Code != http.StatusOK {
		t.Fatalf("preview = %d: %s", response.Code, response.Body.String())
	}
	view := decodeSimulation(t, response.Body.Bytes())
	if view.Report != nil || view.State == nil || len(view.Chains) != 0 {
		t.Fatalf("view = %s, want a state alone", response.Body.String())
	}
	if army := stateArmy(view.State, scene.target); army == nil || army.Owner != "P2" || army.Size != 3 {
		t.Errorf("target army = %+v, want the hypothetical P2 army of three troops", army)
	}
	// The real state is untouched.
	if armyOn(scene.state, scene.target) != nil {
		t.Error("the canonical state holds the hypothetical army")
	}
}

func TestCombatSimulationPreviewOfFailingOrdersIs200WithTheErrors(t *testing.T) {
	scene := newCombatScene(t)
	request := scene.request()
	request.Preview = true
	request.Chains = []combatChainRequest{{Player: "P1", Text: "NOT AN ORDER"}}
	encoded, _ := json.Marshal(request)
	response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1&lang=en"), string(encoded))
	if response.Code != http.StatusOK {
		t.Fatalf("preview = %d: %s", response.Code, response.Body.String())
	}
	view := decodeSimulation(t, response.Body.Bytes())
	if len(view.Errors) == 0 || len(view.Chains) != 0 || view.Report != nil || view.State == nil {
		t.Errorf("view = %s, want the errors and the state alone", response.Body.String())
	}
}

func TestCombatSimulationUnresolvableInputIs422(t *testing.T) {
	scene := newCombatScene(t)
	hypothesis := `{"chains":[],"hypotheses":[{"territory":"` + string(scene.origin) + `","troops":-99}]}`
	response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), hypothesis)
	if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), `"invalid_hypothesis"`) {
		t.Fatalf("impossible hypothesis = %d: %s", response.Code, response.Body.String())
	}
}

func TestCombatSimulationRequestLimits(t *testing.T) {
	scene := newCombatScene(t)
	chains := strings.Repeat(`{"noble":"AAA","text":"x"},`, maxSimulationChains+1)
	cases := map[string]string{
		"chains":     `{"chains":[` + strings.TrimSuffix(chains, ",") + `]}`,
		"delta":      `{"hypotheses":[{"territory":"` + string(scene.origin) + `","troops":1000}]}`,
		"unknown":    `{"unknown":1}`,
		"text":       `{"chains":[{"noble":"AAA","text":"` + strings.Repeat("a", maxSimulationText+1) + `"}]}`,
		"body bytes": `{"chains":[{"noble":"AAA","text":"` + strings.Repeat("a", maxSimulationBody) + `"}]}`,
	}
	for name, body := range cases {
		if response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), body); response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400: %s", name, response.Code, response.Body.String())
		}
	}
}

func TestCombatSimulationAccess(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))
	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	path := "/api/games/" + string(created.ID) + "/combat/simulate"

	// An observer without a house, and a stranger, are refused.
	if response := requestGames(t, handler, http.MethodPost, path+"?player=host", `{}`); response.Code != http.StatusForbidden {
		t.Errorf("observer simulation = %d, want 403: %s", response.Code, response.Body.String())
	}
	if response := requestGames(t, handler, http.MethodPost, path+"?player=stranger", `{}`); response.Code != http.StatusForbidden && response.Code != http.StatusNotFound {
		t.Errorf("stranger simulation = %d, want 403: %s", response.Code, response.Body.String())
	}
	// Viewing as a house, in the default read mode, works as for the preview.
	response := requestGamesWithHeaders(t, handler, http.MethodPost, path+"?player=host", `{}`, viewAsHeaders("P2", "read"))
	if response.Code != http.StatusOK {
		t.Errorf("observer viewing as P2 = %d, want 200: %s", response.Code, response.Body.String())
	}
	if response := requestGames(t, handler, http.MethodGet, path+"?player=P1", ""); response.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET simulation = %d, want 405", response.Code)
	}
}

// finishedStore serves a game whose duration is over.
type finishedStore struct{ store.GameStore }

func (s finishedStore) State(ctx context.Context, actor store.Actor, id store.GameID) (store.GameSnapshot, error) {
	snapshot, err := s.GameStore.State(ctx, actor, id)
	if err != nil {
		return snapshot, err
	}
	snapshot.State.YearCount = 1
	snapshot.State.Turn = 10
	return snapshot, nil
}

func TestCombatSimulationOfAFinishedGameIs409(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	handler := NewGamesHandlerWithOptions(finishedStore{gameStore}, rules, GamesHandlerOptions{Actor: DevActorResolver("P1"), Balance: balance})
	created := createGameHTTP(t, handler, "P1", `{"name":"Done","seed":"combat-done","players":["One","Two"]}`)
	response := requestGames(t, handler, http.MethodPost, "/api/games/"+string(created.ID)+"/combat/simulate?player=P1", `{}`)
	if response.Code != http.StatusConflict {
		t.Fatalf("finished game simulation = %d, want 409: %s", response.Code, response.Body.String())
	}
}

func TestCombatSimulationInWinterIsRefused(t *testing.T) {
	scene := newCombatScene(t)
	winter := redactedClone(t, scene.state)
	winter.Turn, winter.Season = 4, models.SeasonWinter
	balance, _ := assetgen.LoadBalance("../../assets")
	if _, _, err := simulateCombatView(winter, balance, "P1", combatSimulationRequest{}, i18n.English); err != engine.ErrSimulationPhase {
		t.Fatalf("winter simulation error = %v, want ErrSimulationPhase", err)
	}
}

func redactedClone(t *testing.T, state *models.GameState) *models.GameState {
	t.Helper()
	clone, err := redactStateForViewer(state, "P1")
	if err != nil {
		t.Fatalf("clone state: %v", err)
	}
	return clone
}

// TestCombatSimulationDoesNotLeakHiddenState runs the same request on two
// canonical states that differ only in what P1 cannot see: the hand of P2 and a
// hidden dignity of its noble. The answers must be identical, byte for byte.
func TestCombatSimulationDoesNotLeakHiddenState(t *testing.T) {
	scene := newCombatScene(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	plain, err := json.Marshal(scene.state)
	if err != nil {
		t.Fatal(err)
	}
	var withSecrets models.GameState
	if err := json.Unmarshal(plain, &withSecrets); err != nil {
		t.Fatal(err)
	}

	// P2 holds bonus cards taken from the draw pile, and its noble hides a
	// dignity (the Poisoner, which the female cards carry).
	deck := withSecrets.SpecialDeck
	if deck == nil || len(deck.DrawPile) == 0 {
		t.Fatal("the game has no special deck to take a hand from")
	}
	taken := 0
	rest := deck.DrawPile[:0:0]
	for _, id := range deck.DrawPile {
		kind := models.CardKind("")
		for _, card := range deck.Cards {
			if card.ID == id {
				kind = card.Kind
			}
		}
		if taken < 2 && kind.IsBonus() {
			deck.Hands["P2"] = append(deck.Hands["P2"], id)
			taken++
			continue
		}
		rest = append(rest, id)
	}
	deck.DrawPile = rest
	if taken == 0 {
		t.Fatal("no bonus card in the draw pile")
	}
	// The noble is a woman in both states: only the dignity differs.
	for index := range scene.state.Nobles {
		if scene.state.Nobles[index].Code == scene.foe.Code {
			scene.state.Nobles[index].Sex = models.SexFemale
		}
	}
	for index := range withSecrets.Nobles {
		if withSecrets.Nobles[index].Code == scene.foe.Code {
			withSecrets.Nobles[index].Dignities = append(withSecrets.Nobles[index].Dignities, models.DignityPoisoner)
			withSecrets.Nobles[index].Sex = models.SexFemale
		}
	}
	if err := withSecrets.Validate(); err != nil {
		t.Fatalf("forged state invalid: %v", err)
	}

	// The second request types orders for the opposing house too:
	// what it holds in the canonical states must not matter either.
	foeAttack := scene.request()
	foeAttack.Chains = append(foeAttack.Chains, combatChainRequest{Player: "P2", Noble: models.NobleCode(scene.foe.Code), Text: scene.foe.Code + "\n" + string(scene.target) + " A " + string(scene.origin)})
	foeAttack.Special = "P BO " + string(scene.target) + " " + string(scene.origin) + "\nP BO " + string(scene.origin) + " " + string(scene.target)
	requests := []combatSimulationRequest{scene.request(), foeAttack}
	run := func(state *models.GameState, request combatSimulationRequest) string {
		status, view, err := simulateCombatView(state, balance, "P1", request, i18n.English)
		if err != nil || status != http.StatusOK {
			t.Fatalf("simulate = %d, %v", status, err)
		}
		encoded, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		return string(encoded)
	}
	// The preview answer holds a state too: it must not leak either.
	for _, preview := range []bool{false, true} {
		for index, request := range requests {
			request.Preview = preview
			if run(scene.state, request) != run(&withSecrets, request) {
				t.Fatalf("request %d (preview %v): the simulation answer depends on a hand or a dignity the viewer cannot see", index, preview)
			}
		}
	}
	// The redaction itself empties what it must.
	redacted, err := redactStateForViewer(&withSecrets, "P1")
	if err != nil {
		t.Fatalf("redact: %v", err)
	}
	if len(redacted.SpecialDeck.Hands["P2"]) != 0 || len(redacted.SpecialDeck.DrawPile) != 0 {
		t.Error("the redacted state keeps another house's hand or the draw pile")
	}
	for _, noble := range redacted.Nobles {
		if noble.Code == scene.foe.Code && noble.Has(models.DignityPoisoner) {
			t.Error("the redacted state keeps a hidden dignity")
		}
	}
	if len(withSecrets.SpecialDeck.Hands["P2"]) == 0 {
		t.Error("the redaction changed the canonical state")
	}
}

func TestCombatSimulationSpecialOrders(t *testing.T) {
	scene := newCombatScene(t)
	attack := string(scene.origin) + " " + string(scene.target)
	foe := string(scene.target) + " " + string(scene.origin)
	post := func(request combatSimulationRequest) (int, CombatSimulationView) {
		encoded, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1&lang=en"), string(encoded))
		return response.Code, decodeSimulation(t, response.Body.Bytes())
	}
	withSpecial := func(special string) combatSimulationRequest {
		request := scene.request()
		request.Special = special
		return request
	}

	t.Run("an attack card is supplied, the house found from the army", func(t *testing.T) {
		code, view := post(withSpecial("P BO " + attack))
		if code != http.StatusOK || len(view.Errors) != 0 || view.Report == nil {
			t.Fatalf("simulate = %d, errors %+v", code, view.Errors)
		}
	})
	t.Run("the card of another house too, without naming it", func(t *testing.T) {
		request := withSpecial("P BO " + foe)
		request.Chains = append(request.Chains, combatChainRequest{Player: "P2", Noble: models.NobleCode(scene.foe.Code), Text: scene.foe.Code + "\n" + string(scene.target) + " A " + string(scene.origin)})
		if code, view := post(request); code != http.StatusOK || len(view.Errors) != 0 {
			t.Fatalf("simulate = %d, errors %+v", code, view.Errors)
		}
	})
	t.Run("an error names the typed line and the derived house", func(t *testing.T) {
		code, view := post(withSpecial("P BO " + attack + "\nP JU " + scene.own.Code))
		if code != http.StatusOK || len(view.Errors) == 0 {
			t.Fatalf("simulate = %d, errors %+v, want the justice refused", code, view.Errors)
		}
		for _, inputError := range view.Errors {
			if inputError.Source != "special" || inputError.Line != 2 {
				t.Errorf("error %+v, want line 2 of the typed text", inputError)
			}
		}
	})
	t.Run("the special field is a plain string", func(t *testing.T) {
		body := `{"chains":[],"special":[{"text":""}],"hypotheses":[]}`
		if response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), body); response.Code != http.StatusBadRequest {
			t.Errorf("array special = %d, want 400: %s", response.Code, response.Body.String())
		}
		body = `{"chains":[],"special":"","hypotheses":[{"territory":"` + string(scene.origin) + `","nobles":0,"troops":1}]}`
		if response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), body); response.Code != http.StatusOK && response.Code != http.StatusUnprocessableEntity {
			t.Errorf("body = %d: %s", response.Code, response.Body.String())
		}
	})
}

func TestCombatSimulationNoblesHypothesis(t *testing.T) {
	scene := newCombatScene(t)
	post := func(hypothesis string) *httptest.ResponseRecorder {
		body := `{"chains":[],"special":"","hypotheses":[` + hypothesis + `]}`
		return requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), body)
	}
	t.Run("too many nobles", func(t *testing.T) {
		for _, nobles := range []string{"9", "-9"} {
			if response := post(`{"territory":"` + string(scene.origin) + `","nobles":` + nobles + `}`); response.Code != http.StatusBadRequest {
				t.Errorf("nobles %s = %d, want 400: %s", nobles, response.Code, response.Body.String())
			}
		}
	})
	t.Run("the old object shape is refused", func(t *testing.T) {
		if response := post(`{"territory":"` + string(scene.origin) + `","nobles":{"add":["X"]}}`); response.Code != http.StatusBadRequest {
			t.Errorf("object nobles = %d, want 400: %s", response.Code, response.Body.String())
		}
	})
	t.Run("not enough nobles stand there", func(t *testing.T) {
		response := post(`{"territory":"` + string(scene.target) + `","nobles":-1}`)
		if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), `"invalid_hypothesis"`) {
			t.Errorf("remove = %d: %s", response.Code, response.Body.String())
		}
	})
	t.Run("a noble is brought and removed", func(t *testing.T) {
		if response := post(`{"territory":"` + string(scene.target) + `","owner":"P2","troops":2,"nobles":1}`); response.Code != http.StatusOK && response.Code != http.StatusUnprocessableEntity || strings.Contains(response.Body.String(), "invalid_hypothesis") {
			t.Errorf("add = %d: %s", response.Code, response.Body.String())
		}
		if response := post(`{"territory":"` + string(scene.origin) + `","nobles":-1}`); strings.Contains(response.Body.String(), "invalid_hypothesis") || response.Code >= 500 {
			t.Errorf("remove = %d: %s", response.Code, response.Body.String())
		}
	})
}

func TestCombatSimulationSpecialLimits(t *testing.T) {
	scene := newCombatScene(t)
	cases := map[string]string{
		"special lines": `{"special":"` + strings.Repeat(`x\n`, maxSimulationSpecialLines) + `"}`,
		"special size":  `{"special":"` + strings.Repeat("x", maxSimulationText+1) + `"}`,
		"unknown field": `{"cards":[{"kind":"ambush","count":1}]}`,
	}
	for name, body := range cases {
		if response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), body); response.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400: %s", name, response.Code, response.Body.String())
		}
	}
}

func TestCombatOnlyReportDropsWhatIsNotCombat(t *testing.T) {
	noisy := TurnReportView{
		Header:      models.CalendarPosition{Turn: 3},
		Players:     []engine.PlayerReport{{ID: "P1"}},
		Receptions:  []engine.ReceptionReport{{Player: "P1"}},
		Production:  []engine.ProductionReport{{}},
		Income:      []engine.IncomeReport{{}},
		Consumption: []engine.ConsumptionReport{{Famine: true}},
		Combats:     []CombatView{{Visibility: "exact", Territory: "ROS"}},
		Orders: []OrderReportView{
			{Visibility: "known", Type: models.OrderTypeAttack},
			{Visibility: "known", Type: models.OrderTypeTransfer},
		},
		Transfers: []engine.TransferReport{{}},
		Movements: []MovementView{{Visibility: "exact", Kind: engine.MovementMove}},
		Moves:     []engine.MoveReport{{Kind: engine.EventTypeRetreat}},
		Nobles: []engine.NobleReport{
			{Kind: engine.EventTypeCapture}, {Kind: engine.EventTypeNobleTransfer},
		},
		SeasonEffects: []engine.SeasonEffectReport{
			{Kind: engine.EventTypeSacrifice}, {Kind: engine.EventTypeSlaughter},
			{Kind: engine.EventTypeFamineLoss}, {Kind: engine.EventTypePlagueDeath},
		},
		Rumors: []engine.RumorReport{{Key: "rumor.always.assassination.killing"}},
		Cards: []engine.CardReport{
			{EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindAmbush},
			{EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindFairWeather},
			{EventType: engine.EventTypeCalamityScheduled, Kind: models.CardKindFamine},
		},
		Winter:        &engine.WinterReport{},
		Fiefs:         []engine.FiefReport{{}},
		Marriages:     []engine.MarriageReport{{}},
		Elections:     []engine.ElectionResult{{}},
		Discards:      []engine.OrderDiscard{{}},
		NoOrders:      []models.PlayerID{"P2"},
		HeadAlliances: []engine.HeadAlliance{{}},
	}
	report := combatOnlyReport(noisy)
	if len(report.Combats) != 1 || len(report.Movements) != 1 || len(report.Moves) != 1 || len(report.Orders) != 1 || report.Orders[0].Type != models.OrderTypeAttack {
		t.Errorf("combat parts lost: %+v", report)
	}
	if len(report.Nobles) != 1 || report.Nobles[0].Kind != engine.EventTypeCapture {
		t.Errorf("nobles = %+v, want the capture only", report.Nobles)
	}
	if len(report.SeasonEffects) != 2 || len(report.Cards) != 1 || report.Cards[0].Kind != models.CardKindAmbush {
		t.Errorf("effects = %+v, cards = %+v, want the combat ones", report.SeasonEffects, report.Cards)
	}
	if report.Header.Turn != 3 {
		t.Errorf("header = %+v", report.Header)
	}
	if len(report.Players)+len(report.Receptions)+len(report.Production)+len(report.Income)+len(report.Consumption)+
		len(report.Transfers)+len(report.Rumors)+len(report.Fiefs)+len(report.Marriages)+
		len(report.Elections)+len(report.Discards)+len(report.NoOrders)+len(report.HeadAlliances) != 0 || report.Winter != nil {
		t.Errorf("non-combat parts kept: %+v", report)
	}
	encoded, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	for name, value := range fields {
		if string(value) == "null" {
			t.Errorf("list %s is null", name)
		}
	}
}

func TestCombatSimulationReportHoldsOnlyCombat(t *testing.T) {
	scene := newCombatScene(t)
	response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), scene.body(t))
	if response.Code != http.StatusOK {
		t.Fatalf("simulate = %d: %s", response.Code, response.Body.String())
	}
	report := decodeSimulation(t, response.Body.Bytes()).Report
	if report == nil || len(report.Combats) == 0 {
		t.Fatalf("report = %+v, want the combat", report)
	}
	if len(report.Rumors)+len(report.Income)+len(report.Production)+len(report.Consumption)+len(report.Players)+
		len(report.Receptions)+len(report.Fiefs)+len(report.Transfers)+len(report.NoOrders) != 0 || report.Winter != nil {
		t.Errorf("the simulated report holds non-combat parts: %+v", report)
	}
}

func TestWithoutCalamitiesEmptiesWhatTellsOfTheNextSeason(t *testing.T) {
	state := StateView{
		ActiveRegionEffects: []models.ActiveRegionEffect{{Kind: models.CardKindPlague, RegionSeed: "AAA"}},
		ForecastEffects:     []engine.ForecastEffect{{}},
		Announcements:       []engine.AnnouncementReport{{Kind: models.CardKindPlague, Region: "AAA"}},
		CalamityForecast:    []models.CardKind{models.CardKindPlague},
	}
	withoutCalamities(&state)
	if len(state.ActiveRegionEffects) != 0 || len(state.ForecastEffects) != 0 || len(state.Announcements) != 0 || len(state.CalamityForecast) != 0 {
		t.Errorf("state = %+v, want no calamity left", state)
	}
	if state.ActiveRegionEffects == nil || state.ForecastEffects == nil || state.Announcements == nil {
		t.Error("the lists must serialize as [] not null")
	}
}

func TestDropSeasonCalamitiesKeepsTheOtherSeasons(t *testing.T) {
	state := models.NewGameState()
	year := state.Year()
	state.Auguries[year] = models.YearAugury{Year: year, Calamities: []models.Calamity{
		{Kind: models.CardKindBadWeather, Year: year, Season: state.Season, RegionSeed: "AAA"},
		{Kind: models.CardKindFamine, Year: year, Season: models.SeasonWinter, RegionSeed: "BBB"},
	}}
	dropSeasonCalamities(state)
	kept := state.Auguries[year].Calamities
	if len(kept) != 1 || kept[0].Kind != models.CardKindFamine {
		t.Fatalf("calamities = %#v, want only the one of another season", kept)
	}
}
