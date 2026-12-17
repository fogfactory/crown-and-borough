package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

func TestGamesHandlerCreatesListsAndResolvesIndependentGames(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("P1"))

	first := createGameHTTP(t, handler, "alice", `{"name":"Alice game","seed":"shared","players":["Alice","P2"]}`)
	second := createGameHTTP(t, handler, "bob", `{"name":"Bob game","seed":"shared","players":["Bob","P3"]}`)
	if first.ID == second.ID {
		t.Fatal("two game creations returned the same id")
	}

	aliceList := requestGames(t, handler, http.MethodGet, "/api/games?player=alice", "")
	if aliceList.Code != http.StatusOK {
		t.Fatalf("Alice list = %d: %s", aliceList.Code, aliceList.Body.String())
	}
	var aliceGames []gameListView
	if err := json.Unmarshal(aliceList.Body.Bytes(), &aliceGames); err != nil {
		t.Fatalf("decode Alice list: %v", err)
	}
	if len(aliceGames) != 1 || aliceGames[0].ID != first.ID {
		t.Fatalf("Alice games = %#v, want only %s", aliceGames, first.ID)
	}

	bobList := requestGames(t, handler, http.MethodGet, "/api/games?player=bob", "")
	if bobList.Code != http.StatusOK {
		t.Fatalf("Bob list = %d: %s", bobList.Code, bobList.Body.String())
	}
	var bobGames []gameListView
	if err := json.Unmarshal(bobList.Body.Bytes(), &bobGames); err != nil {
		t.Fatalf("decode Bob list: %v", err)
	}
	if len(bobGames) != 1 || bobGames[0].ID != second.ID {
		t.Fatalf("Bob games = %#v, want only %s", bobGames, second.ID)
	}

	pending := requestGames(t, handler, http.MethodPost, "/api/games/"+string(first.ID)+"/orders?player=alice", `{"chains":[],"winter":[]}`)
	if pending.Code != http.StatusOK || !strings.Contains(pending.Body.String(), `"status":"pending"`) {
		t.Fatalf("Alice pending submission = %d: %s", pending.Code, pending.Body.String())
	}
	resolved := requestGames(t, handler, http.MethodPost, "/api/games/"+string(first.ID)+"/orders?player=P2", `{"chains":[],"winter":[]}`)
	if resolved.Code != http.StatusOK || !strings.Contains(resolved.Body.String(), `"status":"resolved"`) {
		t.Fatalf("P2 resolution = %d: %s", resolved.Code, resolved.Body.String())
	}
	if strings.Contains(resolved.Body.String(), string(second.ID)) {
		t.Fatal("first game's response exposed the other game id")
	}

	secondState := requestGames(t, handler, http.MethodGet, "/api/games/"+string(second.ID)+"/state?player=bob", "")
	if secondState.Code != http.StatusOK {
		t.Fatalf("second state = %d: %s", secondState.Code, secondState.Body.String())
	}
	var state StateView
	if err := json.Unmarshal(secondState.Body.Bytes(), &state); err != nil {
		t.Fatalf("decode second state: %v", err)
	}
	if state.Turn != 1 {
		t.Fatalf("second game turn = %d, want 1", state.Turn)
	}
	if !strings.Contains(secondState.Body.String(), `"revision":1`) {
		t.Fatalf("second state omitted revision: %s", secondState.Body.String())
	}

	reports := requestGames(t, handler, http.MethodGet, "/api/games/"+string(first.ID)+"/reports?player=alice", "")
	if reports.Code != http.StatusOK || !strings.Contains(reports.Body.String(), `"index":0`) {
		t.Fatalf("reports = %d: %s", reports.Code, reports.Body.String())
	}
	report := requestGames(t, handler, http.MethodGet, "/api/games/"+string(first.ID)+"/reports/0?player=alice", "")
	if report.Code != http.StatusOK || !strings.Contains(report.Body.String(), `"turn":1`) {
		t.Fatalf("report = %d: %s", report.Code, report.Body.String())
	}
}

func TestGamesHandlerServesWinterCostsToMembers(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	handler := NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{
		Actor:   DevActorResolver("P1"),
		Balance: balance,
	})
	game := createGameHTTP(t, handler, "P1", `{"name":"costs game","players":2}`)

	response := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/balance?player=P1", "")
	if response.Code != http.StatusOK {
		t.Fatalf("member balance = %d: %s", response.Code, response.Body.String())
	}
	var got WinterCostsView
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode member balance: %v", err)
	}
	if got.Castle != balance.Costs.Castle || len(got.MillLevels) != len(balance.Costs.MillLevels) {
		t.Fatalf("member balance = %#v, want costs from balance.yaml", got)
	}

	intruder := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/balance?player=intruder", "")
	if intruder.Code != http.StatusForbidden {
		t.Fatalf("intruder balance = %d, want %d", intruder.Code, http.StatusForbidden)
	}
}

func TestGamesHandlerCreatesGameWithConfiguredYearsAndDefaults(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("P1"))

	configured := createGameHTTP(t, handler, "P1", `{"name":"Long game","players":2,"years":12}`)
	if configured.YearCount != 12 || len(configured.Scores) != 2 {
		t.Fatalf("configured game = years %d scores %#v, want 12 and two scores", configured.YearCount, configured.Scores)
	}
	defaulted := createGameHTTP(t, handler, "P1", `{"name":"Default game","players":2}`)
	if defaulted.YearCount != models.DefaultGameYears {
		t.Fatalf("default game years = %d, want %d", defaulted.YearCount, models.DefaultGameYears)
	}
}

func TestGamesHandlerSupportsAFullVisibilitySpectatorCreator(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))

	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	if !created.Spectator {
		t.Fatal("created game did not mark the creator as spectator")
	}
	for _, player := range created.Players {
		if player.Name == "host" || player.Submitted {
			t.Fatalf("spectator occupied or submitted player slot: %#v", player)
		}
	}

	state := requestGames(t, handler, http.MethodGet, "/api/games/"+string(created.ID)+"/state?player=host", "")
	if state.Code != http.StatusOK {
		t.Fatalf("spectator state = %d: %s", state.Code, state.Body.String())
	}

	orders := requestGames(t, handler, http.MethodPost, "/api/games/"+string(created.ID)+"/orders?player=host", `{"chains":[],"winter":[]}`)
	if orders.Code != http.StatusForbidden || !strings.Contains(orders.Body.String(), `"not_member"`) {
		t.Fatalf("spectator orders = %d: %s", orders.Code, orders.Body.String())
	}

	var spectatorState StateView
	if err := json.Unmarshal(state.Body.Bytes(), &spectatorState); err != nil {
		t.Fatalf("decode spectator state: %v", err)
	}
	var botNoble NobleView
	for _, noble := range spectatorState.Nobles {
		if noble.Owner == "P2" && noble.Status == models.NobleStatusFree {
			botNoble = noble
			break
		}
	}
	if botNoble.Code == "" {
		t.Fatal("P2 has no free noble for submitted-order test")
	}
	chainText := string(botNoble.Code) + "\n" + string(botNoble.Location) + " M " + string(botNoble.Location) + "+"
	botOrders := requestGames(t, handler, http.MethodPost, "/api/games/"+string(created.ID)+"/orders?player=P2", `{"chains":[{"noble":"`+string(botNoble.Code)+`","text":"`+strings.ReplaceAll(chainText, "\n", `\n`)+`"}],"winter":[]}`)
	if botOrders.Code != http.StatusOK || !strings.Contains(botOrders.Body.String(), `"status":"pending"`) {
		t.Fatalf("bot submission = %d: %s", botOrders.Code, botOrders.Body.String())
	}

	submitted := requestGames(t, handler, http.MethodGet, "/api/games/"+string(created.ID)+"/submitted-orders?player=host", "")
	if submitted.Code != http.StatusOK || !strings.Contains(submitted.Body.String(), string(botNoble.Code)) {
		t.Fatalf("spectator submitted orders = %d: %s", submitted.Code, submitted.Body.String())
	}
	playerSubmitted := requestGames(t, handler, http.MethodGet, "/api/games/"+string(created.ID)+"/submitted-orders?player=P2", "")
	if playerSubmitted.Code != http.StatusForbidden || !strings.Contains(playerSubmitted.Body.String(), `"spectator_only"`) {
		t.Fatalf("player submitted-order access = %d: %s", playerSubmitted.Code, playerSubmitted.Body.String())
	}

	join := requestGames(t, handler, http.MethodPost, "/api/games/"+string(created.ID)+"/join?player=host", `{"inviteCode":"`+created.InviteCode+`"}`)
	if join.Code != http.StatusConflict || !strings.Contains(join.Body.String(), `"spectator_only"`) {
		t.Fatalf("spectator join = %d: %s", join.Code, join.Body.String())
	}

	resolved := requestGames(t, handler, http.MethodPost, "/api/games/"+string(created.ID)+"/resolve?player=host", ``)
	if resolved.Code != http.StatusOK || !strings.Contains(resolved.Body.String(), `"status":"resolved"`) {
		t.Fatalf("spectator resolve = %d: %s", resolved.Code, resolved.Body.String())
	}
}

func TestGamesHandlerMySubmission(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("alice"))

	game := createGameHTTP(t, handler, "alice", `{"name":"Submission game","players":["Alice","Bob"]}`)

	// Initial: alice has not submitted
	aliceInit := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/my-submission?player=alice", "")
	if aliceInit.Code != http.StatusOK {
		t.Fatalf("alice initial = %d: %s", aliceInit.Code, aliceInit.Body.String())
	}
	var aliceView mySubmissionView
	if err := json.Unmarshal(aliceInit.Body.Bytes(), &aliceView); err != nil {
		t.Fatalf("decode alice view: %v", err)
	}
	if aliceView.Status != store.OrdersPending || aliceView.Turn != 1 || aliceView.Season != models.SeasonSpring {
		t.Fatalf("alice initial = %#v, want submitted:false, turn:1, spring", aliceView)
	}
	if len(aliceView.Chains) != 0 {
		t.Fatalf("alice initial chains = %#v, want empty", aliceView.Chains)
	}

	// Alice submits orders
	stateResp := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/state?player=alice", "")
	var state StateView
	if err := json.Unmarshal(stateResp.Body.Bytes(), &state); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	noble := state.Nobles[0]
	chainText := string(noble.Code) + "\n" + string(noble.Location) + " M " + string(noble.Location) + "+"
	reqBody, err := json.Marshal(map[string]any{
		"chains": []map[string]any{
			{"noble": noble.Code, "text": chainText},
		},
		"winter": []any{},
	})
	if err != nil {
		t.Fatalf("marshal orders: %v", err)
	}
	pending := requestGames(t, handler, http.MethodPost, "/api/games/"+string(game.ID)+"/orders?player=alice", string(reqBody))
	if pending.Code != http.StatusOK {
		t.Fatalf("alice submit = %d: %s", pending.Code, pending.Body.String())
	}

	// Alice requests /my-submission and sees her submission
	aliceSub := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/my-submission?player=alice", "")
	if aliceSub.Code != http.StatusOK {
		t.Fatalf("alice sub = %d: %s", aliceSub.Code, aliceSub.Body.String())
	}
	if err := json.Unmarshal(aliceSub.Body.Bytes(), &aliceView); err != nil {
		t.Fatalf("decode alice submitted view: %v", err)
	}
	if aliceView.Status != store.OrdersSubmitted || aliceView.Turn != 1 || len(aliceView.Chains) != 1 {
		t.Fatalf("alice submitted view = %#v, want submitted:true with 1 chain", aliceView)
	}
	if aliceView.Chains[0].Noble != noble.Code || aliceView.Chains[0].Text != chainText {
		t.Fatalf("alice chain = %#v, want %s / %s", aliceView.Chains[0], noble.Code, chainText)
	}

	// P2 (second player) requests /my-submission and sees submitted:false (no leak!)
	p2Sub := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/my-submission?player=P2", "")
	if p2Sub.Code != http.StatusOK {
		t.Fatalf("p2 sub = %d: %s", p2Sub.Code, p2Sub.Body.String())
	}
	var p2View mySubmissionView
	if err := json.Unmarshal(p2Sub.Body.Bytes(), &p2View); err != nil {
		t.Fatalf("decode p2 view: %v", err)
	}
	if p2View.Status != store.OrdersPending || len(p2View.Chains) != 0 {
		t.Fatalf("p2 sub = %#v, want submitted:false and empty chains", p2View)
	}

	// Non-member intruder receives 403 not_member
	intruder := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/my-submission?player=intruder", "")
	if intruder.Code != http.StatusForbidden {
		t.Fatalf("intruder code = %d, want 403", intruder.Code)
	}

	// Unknown game returns 404
	unknown := requestGames(t, handler, http.MethodGet, "/api/games/non-existent/my-submission?player=alice", "")
	if unknown.Code != http.StatusNotFound {
		t.Fatalf("unknown game code = %d, want 404", unknown.Code)
	}

	// POST /my-submission returns 405 Method Not Allowed
	postReq := requestGames(t, handler, http.MethodPost, "/api/games/"+string(game.ID)+"/my-submission?player=alice", "")
	if postReq.Code != http.StatusMethodNotAllowed {
		t.Fatalf("post code = %d, want 405", postReq.Code)
	}
}

func TestGamesHandlerRejectsInvalidYearCount(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("P1"))
	for _, years := range []int{-1, 51} {
		response := requestGames(t, handler, http.MethodPost, "/api/games?player=P1", `{"name":"Invalid","players":2,"years":`+strconv.Itoa(years)+`}`)
		if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), `"invalid_years"`) {
			t.Fatalf("years %d response = %d: %s", years, response.Code, response.Body.String())
		}
	}
}

func TestGamesHandlerUsesServerActorAndPrivateStateProjection(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("P1"))
	created := createGameHTTP(t, handler, "P1", `{"name":"Private game","seed":"private","players":["One","Two"]}`)

	stateResponse := requestGames(t, handler, http.MethodGet, "/api/games/"+string(created.ID)+"/state?player=P1", "")
	if stateResponse.Code != http.StatusOK {
		t.Fatalf("initial state = %d: %s", stateResponse.Code, stateResponse.Body.String())
	}
	var initial StateView
	if err := json.Unmarshal(stateResponse.Body.Bytes(), &initial); err != nil {
		t.Fatalf("decode initial state: %v", err)
	}
	var noble NobleView
	for _, candidate := range initial.Nobles {
		if candidate.Owner == "P1" && candidate.Status == models.NobleStatusFree {
			noble = candidate
			break
		}
	}
	if noble.Code == "" {
		t.Fatal("P1 has no free noble")
	}
	chainText := string(noble.Code) + "\n" + string(noble.Location) + " M " + string(noble.Location) + "+" + "\n" + string(noble.Location) + " M " + string(noble.Location) + "+"
	encodedChain := strings.ReplaceAll(chainText, "\n", `\n`)
	first := requestGames(t, handler, http.MethodPost, "/api/games/"+string(created.ID)+"/orders?player=P1", `{"chains":[{"noble":"`+string(noble.Code)+`","text":"`+encodedChain+`"}],"winter":[]}`)
	if first.Code != http.StatusOK || !strings.Contains(first.Body.String(), `"status":"pending"`) {
		t.Fatalf("P1 chain submission = %d: %s", first.Code, first.Body.String())
	}
	second := requestGames(t, handler, http.MethodPost, "/api/games/"+string(created.ID)+"/orders?player=P2", `{"chains":[],"winter":[]}`)
	if second.Code != http.StatusOK || !strings.Contains(second.Body.String(), `"status":"resolved"`) {
		t.Fatalf("P2 submission = %d: %s", second.Code, second.Body.String())
	}

	p2State := requestGames(t, handler, http.MethodGet, "/api/games/"+string(created.ID)+"/state?player=P2", "")
	if p2State.Code != http.StatusOK {
		t.Fatalf("P2 private state = %d: %s", p2State.Code, p2State.Body.String())
	}
	if !strings.Contains(p2State.Body.String(), `"visibility":"hidden"`) {
		t.Fatalf("P2 state did not hide P1's chain: %s", p2State.Body.String())
	}
	p1State := requestGames(t, handler, http.MethodGet, "/api/games/"+string(created.ID)+"/state?player=P1", "")
	if p1State.Code != http.StatusOK || !strings.Contains(p1State.Body.String(), `"visibility":"known"`) {
		t.Fatalf("P1 state did not expose its known chain: %d: %s", p1State.Code, p1State.Body.String())
	}
}

func TestGamesHandlerRejectsUntrustedIdentityInBearerMode(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, BearerActorResolver(func(string) (store.Actor, error) {
		return store.Actor{ID: "verified-user"}, nil
	}))

	withoutToken := requestGames(t, handler, http.MethodPost, "/api/games?player=P1", `{"name":"Nope","players":["One","Two"]}`)
	if withoutToken.Code != http.StatusUnauthorized {
		t.Fatalf("without token = %d: %s", withoutToken.Code, withoutToken.Body.String())
	}
	withToken := requestGamesWithHeaders(t, handler, http.MethodPost, "/api/games?player=P1", `{"name":"Verified","players":["One","Two"]}`, map[string]string{"Authorization": "Bearer test-token"})
	if withToken.Code != http.StatusCreated {
		t.Fatalf("with token = %d: %s", withToken.Code, withToken.Body.String())
	}
}

func TestGamesHandlerCreatorGateAllowsOnlyAuthorizedAccounts(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	actors := map[string]store.Actor{
		"allowed-token": {ID: "allowed-uid", Email: "admin@mail.com"},
		"blocked-token": {ID: "blocked-uid", Email: "blocked@example.com"},
	}
	resolve := BearerActorResolver(func(token string) (store.Actor, error) {
		actor, ok := actors[token]
		if !ok {
			return store.Actor{}, ErrUnauthorized
		}
		return actor, nil
	})
	handler := NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{
		Actor:       resolve,
		CreatorGate: NewAnyCreatorGate(FirebaseCreatorGate{}, NewEmailCreatorGate("admin@mail.com")),
	})

	allowed := requestGamesWithHeaders(t, handler, http.MethodPost, "/api/games", `{"name":"Allowed","players":2}`, map[string]string{
		"Authorization": "Bearer allowed-token",
	})
	if allowed.Code != http.StatusCreated {
		t.Fatalf("allowlisted create = %d: %s", allowed.Code, allowed.Body.String())
	}

	blocked := requestGamesWithHeaders(t, handler, http.MethodPost, "/api/games", `{"name":"Blocked","players":2}`, map[string]string{
		"Authorization": "Bearer blocked-token",
	})
	if blocked.Code != http.StatusForbidden || !strings.Contains(blocked.Body.String(), `"creator_not_allowed"`) {
		t.Fatalf("blocked create = %d: %s", blocked.Code, blocked.Body.String())
	}
}

func TestGamesHandlerRevokedCreatorClaimDeniedAfterTokenRefresh(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	// Firebase ID tokens carry the claims present when they were minted: the
	// token issued before the revocation keeps the claim until it is refreshed.
	actors := map[string]store.Actor{
		"token-before-revocation": {ID: "creator-uid", Email: "creator@example.com", GameCreator: true},
	}
	handler := NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{
		Actor: BearerActorResolver(func(token string) (store.Actor, error) {
			actor, ok := actors[token]
			if !ok {
				return store.Actor{}, ErrUnauthorized
			}
			return actor, nil
		}),
		CreatorGate: NewAnyCreatorGate(FirebaseCreatorGate{}),
	})
	create := func(token string) *httptest.ResponseRecorder {
		return requestGamesWithHeaders(t, handler, http.MethodPost, "/api/games", `{"name":"Claimed","players":2}`, map[string]string{
			"Authorization": "Bearer " + token,
		})
	}

	if granted := create("token-before-revocation"); granted.Code != http.StatusCreated {
		t.Fatalf("create with claim = %d: %s", granted.Code, granted.Body.String())
	}

	// The claim is revoked and the browser refreshes its ID token.
	actors["token-after-refresh"] = store.Actor{ID: "creator-uid", Email: "creator@example.com"}
	denied := create("token-after-refresh")
	if denied.Code != http.StatusForbidden || !strings.Contains(denied.Body.String(), `"creator_not_allowed"`) {
		t.Fatalf("create after revocation = %d: %s", denied.Code, denied.Body.String())
	}
}

func TestDevelopmentResolverKeepsLegacySlotAccessWhenStrictSlotsAreEnabled(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{
		Actor:            DevActorResolver("P1"),
		StrictMembership: true,
	})
	created := createGameHTTP(t, handler, "P1", `{"name":"dev game","players":2}`)
	response := requestGames(t, handler, http.MethodGet, "/api/games/"+string(created.ID)+"?player=P2", "")
	if response.Code != http.StatusOK {
		t.Fatalf("development P2 game = %d: %s", response.Code, response.Body.String())
	}
}

func newGamesTestStore(t *testing.T) (store.GameStore, assetgen.Rules) {
	t.Helper()
	assets, err := assetgen.Load("../../assets")
	if err != nil {
		t.Fatalf("load assets: %v", err)
	}
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	rules, err := assetgen.LoadRules("../../assets", balance)
	if err != nil {
		t.Fatalf("load rules: %v", err)
	}
	return store.NewMemoryStoreWithOptions(balance, assets, store.MemoryStoreOptions{PrivacyTracker: TrackTurnPrivacy}), rules
}

func createGameHTTP(t *testing.T, handler http.Handler, actor, body string) gameDetailView {
	t.Helper()
	recorder := requestGames(t, handler, http.MethodPost, "/api/games?player="+actor, body)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create game for %s = %d: %s", actor, recorder.Code, recorder.Body.String())
	}
	var game gameDetailView
	if err := json.Unmarshal(recorder.Body.Bytes(), &game); err != nil {
		t.Fatalf("decode created game: %v", err)
	}
	if game.ID == "" {
		t.Fatal("created game has no id")
	}
	return game
}

func TestPlayerSlotViewMarksPlayersWithNothingToSubmitAsNotRequired(t *testing.T) {
	state := &models.GameState{
		Season:  models.SeasonSpring,
		Players: []models.Player{{ID: "P1"}, {ID: "P2"}},
		Armies: []models.Army{
			{ID: "A1", OwnerID: "P1", Size: 1},
			{ID: "A2", OwnerID: "P2", Size: 1},
		},
		Nobles: []models.Noble{
			{ID: "N1", Sex: models.SexMale, OwnerID: "P1", Status: models.NobleStatusFree},
			{ID: "N2", Sex: models.SexMale, OwnerID: "P2", Status: models.NobleStatusDungeon},
		},
	}
	snapshot := store.GameSnapshot{
		Phase: store.PhaseStarted,
		State: state,
		Players: []store.PlayerSlot{
			{ID: "P1", Name: "One"},
			{ID: "P2", Name: "Two"},
		},
	}
	views := makePlayerSlotViews(snapshot)
	if len(views) != 2 || !views[0].Required || views[1].Required {
		t.Fatalf("views = %#v, want P1 required and P2 not (dungeoned noble, nothing else to submit)", views)
	}
}

func requestGames(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	return requestGamesWithHeaders(t, handler, method, path, body, nil)
}

func requestGamesWithHeaders(t *testing.T, handler http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestGamesHandlerPlayerStateLabelsTheView(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{Actor: DevActorResolver("P1")})
	game := createGameHTTP(t, handler, "P1", `{"name":"labelled game","players":6}`)

	view, err := handler.PlayerState(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("player state: %v", err)
	}
	if view.GameName != "labelled game" || view.PlayerID == "" || view.PlayerName == "" || view.Turn < 1 {
		t.Fatalf("labels = %+v", view)
	}
	raw, err := json.Marshal(view.View)
	if err != nil {
		t.Fatalf("encode view: %v", err)
	}
	if len(raw) > bugGameViewMaxBytes {
		t.Fatalf("a fresh 6-player view is %d bytes, over the stored limit", len(raw))
	}
	if _, err := handler.PlayerState(context.Background(), store.Actor{ID: "intruder", Development: true}, game.ID); !errors.Is(err, store.ErrNotMember) {
		t.Fatalf("outsider = %v, want ErrNotMember", err)
	}
	response := requestGames(t, handler, http.MethodGet, "/api/games/"+string(game.ID)+"/state?player=intruder", "")
	if response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), `"actor is not a member of this game"`) {
		t.Fatalf("outsider state = %d %s", response.Code, response.Body.String())
	}
}

// countingReportStore counts the reads of the whole game, which carry every
// report of its history.
type countingReportStore struct {
	store.GameStore
	snapshots int
}

func (s *countingReportStore) Get(ctx context.Context, actor store.Actor, id store.GameID) (store.GameSnapshot, error) {
	s.snapshots++
	return s.GameStore.Get(ctx, actor, id)
}

func (s *countingReportStore) State(ctx context.Context, actor store.Actor, id store.GameID) (store.GameSnapshot, error) {
	s.snapshots++
	return s.GameStore.State(ctx, actor, id)
}

func TestGamesHandlerReportsReadNoFullHistory(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	counting := &countingReportStore{GameStore: gameStore}
	handler := NewGamesHandler(counting, rules, DevActorResolver("alice"))
	game := createGameHTTP(t, handler, "alice", `{"name":"reads","players":2}`)
	for _, player := range []string{"alice", "P2"} {
		response := requestGames(t, handler, http.MethodPost, "/api/games/"+string(game.ID)+"/orders?player="+player, `{"chains":[],"winter":[]}`)
		if response.Code != http.StatusOK {
			t.Fatalf("%s orders = %d: %s", player, response.Code, response.Body.String())
		}
	}
	counting.snapshots = 0
	base := "/api/games/" + string(game.ID) + "/reports"

	list := requestGames(t, handler, http.MethodGet, base+"?player=alice", "")
	if list.Code != http.StatusOK || !strings.Contains(list.Body.String(), `"index":0`) || strings.Contains(list.Body.String(), `"players"`) {
		t.Fatalf("reports = %d: %s", list.Code, list.Body.String())
	}
	report := requestGames(t, handler, http.MethodGet, base+"/0?player=alice", "")
	if report.Code != http.StatusOK || !strings.Contains(report.Body.String(), `"turn":1`) {
		t.Fatalf("report 0 = %d: %s", report.Code, report.Body.String())
	}
	for _, path := range []string{"/1", "/99", "/-1", "/x"} {
		if response := requestGames(t, handler, http.MethodGet, base+path+"?player=alice", ""); response.Code != http.StatusNotFound {
			t.Errorf("report %s = %d, want 404", path, response.Code)
		}
	}
	if response := requestGames(t, handler, http.MethodGet, base+"/0?player=intruder", ""); response.Code != http.StatusForbidden {
		t.Errorf("outsider report = %d, want 403", response.Code)
	}
	if counting.snapshots != 0 {
		t.Errorf("report routes read the whole game %d times, want 0", counting.snapshots)
	}
}

// savedSubmissionStore answers my-submission with a canned submission.
type savedSubmissionStore struct {
	store.GameStore
	submission store.PlayerSubmission
}

func (s savedSubmissionStore) MySubmission(context.Context, store.Actor, store.GameID) (store.PlayerSubmission, error) {
	return s.submission, nil
}

func TestGamesHandlerMySubmissionReturnsTheSpecialSheet(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(savedSubmissionStore{
		GameStore: gameStore,
		submission: store.PlayerSubmission{
			Turn:   2,
			Season: models.SeasonSummer,
			Status: store.OrdersSubmitted,
			Orders: engine.OrdersInput{
				Special: []engine.DeckSubmission{{Player: "P1", Text: "P RA ROS"}},
			},
		},
	}, rules, DevActorResolver("alice"))

	response := requestGames(t, handler, http.MethodGet, "/api/games/G/my-submission?player=alice", "")
	if response.Code != http.StatusOK {
		t.Fatalf("my-submission = %d: %s", response.Code, response.Body.String())
	}
	var view mySubmissionView
	if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
		t.Fatalf("decode view: %v", err)
	}
	if len(view.Special) != 1 || view.Special[0].Text != "P RA ROS" {
		t.Fatalf("special = %#v, want the saved sheet", view.Special)
	}
}
