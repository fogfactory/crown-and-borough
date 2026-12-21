package api

import (
	"context"
	"encoding/json"
	"net/http"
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
		if noble.OwnerID == "P2" && scene.foe.Code == "" {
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
			{Territory: scene.target, Owner: "P2", Troops: 2, Nobles: hypothesisNoblesRequest{Add: []models.NobleCode{models.NobleCode(scene.foe.Code)}}},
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

	// The second request assumes cards and orders for the opposing house too:
	// what it holds in the canonical states must not matter either.
	foeAttack := scene.request()
	foeAttack.Chains = append(foeAttack.Chains, combatChainRequest{Player: "P2", Noble: models.NobleCode(scene.foe.Code), Text: scene.foe.Code + "\n" + string(scene.target) + " A " + string(scene.origin)})
	foeAttack.Cards = []cardHypothesisRequest{{Player: "P2", Kind: models.CardKindSlaughter, Count: 1}, {Kind: models.CardKindTunnel, Count: 1}}
	foeAttack.Special = []combatSpecialRequest{{Player: "P2", Text: "P BO " + string(scene.target) + " " + string(scene.origin)}, {Text: "P BO " + string(scene.origin) + " " + string(scene.target)}}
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
	for index, request := range requests {
		if run(scene.state, request) != run(&withSecrets, request) {
			t.Fatalf("request %d: the simulation answer depends on a hand or a dignity the viewer cannot see", index)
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

func TestCombatSimulationHypotheticalCards(t *testing.T) {
	scene := newCombatScene(t)
	attack := string(scene.origin) + " " + string(scene.target)
	post := func(request combatSimulationRequest) (int, CombatSimulationView) {
		encoded, err := json.Marshal(request)
		if err != nil {
			t.Fatal(err)
		}
		response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1&lang=en"), string(encoded))
		return response.Code, decodeSimulation(t, response.Body.Bytes())
	}
	withSpecial := func(special []combatSpecialRequest, cards []cardHypothesisRequest) combatSimulationRequest {
		request := scene.request()
		request.Special, request.Cards = special, cards
		return request
	}

	t.Run("a card line without the card is an error of the viewer", func(t *testing.T) {
		code, view := post(withSpecial([]combatSpecialRequest{{Text: "P BO " + attack}}, nil))
		if code != http.StatusOK || len(view.Errors) != 1 || view.Errors[0].Source != "special" || view.Errors[0].Player != "P1" || view.Errors[0].Line != 1 || view.Errors[0].Code != "card_missing" {
			t.Fatalf("simulate = %d, errors %+v, want one special error of P1", code, view.Errors)
		}
		if view.Report == nil {
			t.Fatal("the other orders did not run")
		}
	})
	t.Run("the viewer's assumed card runs, the player defaulting to the viewer", func(t *testing.T) {
		code, view := post(withSpecial([]combatSpecialRequest{{Text: "P BO " + attack}}, []cardHypothesisRequest{{Kind: models.CardKindSlaughter, Count: 1}}))
		if code != http.StatusOK || len(view.Errors) != 0 {
			t.Fatalf("simulate = %d, errors %+v", code, view.Errors)
		}
	})
	t.Run("a line typed for another house needs that house's card", func(t *testing.T) {
		foe := string(scene.target) + " " + string(scene.origin)
		request := withSpecial([]combatSpecialRequest{{Player: "P2", Text: "P BO " + foe}}, nil)
		request.Chains = append(request.Chains, combatChainRequest{Player: "P2", Noble: models.NobleCode(scene.foe.Code), Text: scene.foe.Code + "\n" + string(scene.target) + " A " + string(scene.origin)})
		if code, view := post(request); code != http.StatusOK || len(view.Errors) != 1 || view.Errors[0].Player != "P2" || view.Errors[0].Code != "card_missing" {
			t.Fatalf("without the card: %d, errors %+v", code, view.Errors)
		}
		request.Cards = []cardHypothesisRequest{{Player: "P2", Kind: models.CardKindSlaughter, Count: 1}}
		if code, view := post(request); code != http.StatusOK || len(view.Errors) != 0 {
			t.Fatalf("with the card: %d, errors %+v", code, view.Errors)
		}
	})
	t.Run("justice and the calamities cannot be assumed", func(t *testing.T) {
		for _, kind := range []models.CardKind{models.CardKindJustice, models.CardKindPlague, models.CardKindFamine, models.CardKindBadWeather, "nonsense"} {
			encoded, _ := json.Marshal(withSpecial(nil, []cardHypothesisRequest{{Kind: kind, Count: 1}}))
			response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), string(encoded))
			if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), `"invalid_hypothesis"`) {
				t.Errorf("%s: %d: %s", kind, response.Code, response.Body.String())
			}
		}
	})
	t.Run("the legacy special shape stays valid", func(t *testing.T) {
		body := `{"chains":[],"special":[{"text":""}],"hypotheses":[]}`
		if response := requestGames(t, scene.handler, http.MethodPost, scene.path("?player=P1"), body); response.Code != http.StatusOK && response.Code != http.StatusUnprocessableEntity {
			t.Errorf("legacy body = %d: %s", response.Code, response.Body.String())
		}
	})
}

func TestCombatSimulationCardAndSpecialLimits(t *testing.T) {
	scene := newCombatScene(t)
	cards := strings.Repeat(`{"kind":"ambush","count":1},`, maxSimulationCards+1)
	cases := map[string]string{
		"card entries":  `{"cards":[` + strings.TrimSuffix(cards, ",") + `]}`,
		"card count":    `{"cards":[{"kind":"ambush","count":` + "9" + `},{"kind":"tunnel","count":8}]}`,
		"special texts": `{"special":[` + strings.TrimSuffix(strings.Repeat(`{"text":"x"},`, maxSimulationSpecial+1), ",") + `]}`,
		"special lines": `{"special":[{"text":"` + strings.Repeat(`x\n`, maxSimulationSpecialLines) + `"}]}`,
		"unknown field": `{"cards":[{"kind":"ambush","count":1,"hand":"P2"}]}`,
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
		Announcements: []engine.AnnouncementReport{{}},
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
		len(report.Transfers)+len(report.Rumors)+len(report.Announcements)+len(report.Fiefs)+len(report.Marriages)+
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
		len(report.Receptions)+len(report.Announcements)+len(report.Fiefs)+len(report.Transfers)+len(report.NoOrders) != 0 || report.Winter != nil {
		t.Errorf("the simulated report holds non-combat parts: %+v", report)
	}
}
