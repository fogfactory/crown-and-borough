package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

type rhythmClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *rhythmClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *rhythmClock) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

type dueTurnNotifier struct {
	mu    sync.Mutex
	turns []int
}

func (n *dueTurnNotifier) TurnStarted(_ context.Context, snapshot store.GameSnapshot) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.turns = append(n.turns, snapshot.State.Turn)
}

func (n *dueTurnNotifier) MessagePosted(context.Context, store.ChatPostResult) {}

func (n *dueTurnNotifier) count() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.turns)
}

type rhythmGame struct {
	handler  *GamesHandler
	clock    *rhythmClock
	notifier *dueTurnNotifier
	start    time.Time
}

func newRhythmHandler(t *testing.T) rhythmGame {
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
	start := time.Date(2030, 3, 10, 9, 0, 0, 0, time.UTC)
	clock := &rhythmClock{now: start}
	gameStore := store.NewMemoryStoreWithOptions(balance, assets, store.MemoryStoreOptions{PrivacyTracker: TrackTurnPrivacy, Now: clock.Now})
	notifier := &dueTurnNotifier{}
	handler := NewGamesHandlerWithOptions(gameStore, rules, GamesHandlerOptions{Actor: DevActorResolver("P1"), Balance: balance, Notifier: notifier})
	handler.sweeper.now = clock.Now
	return rhythmGame{handler: handler, clock: clock, notifier: notifier, start: start}
}

const slidingBody = `{"name":"Rhythm game","seed":"rhythm","players":["Alice","P2"],"rhythm":{"mode":"sliding","maxHours":24}}`

func TestCreateGameWithRhythmExposesItWithTheDeadline(t *testing.T) {
	g := newRhythmHandler(t)
	response := requestGames(t, g.handler, http.MethodPost, "/api/games?player=alice", slidingBody)
	if response.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", response.Code, response.Body.String())
	}
	deadline := g.start.Add(24 * time.Hour).Format(time.RFC3339)
	for _, want := range []string{`"rhythm":{"mode":"sliding","maxHours":24}`, `"turnDeadline":"` + deadline + `"`} {
		if !strings.Contains(response.Body.String(), want) {
			t.Fatalf("create response lacks %s: %s", want, response.Body.String())
		}
	}
	var game gameDetailView
	if err := json.Unmarshal(response.Body.Bytes(), &game); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{"", "/state"} {
		got := requestGames(t, g.handler, http.MethodGet, "/api/games/"+string(game.ID)+path+"?player=alice", "")
		if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"turnDeadline":"`+deadline+`"`) || !strings.Contains(got.Body.String(), `"rhythm":{`) {
			t.Fatalf("GET %q = %d: %s", path, got.Code, got.Body.String())
		}
	}
	list := requestGames(t, g.handler, http.MethodGet, "/api/games?player=alice", "")
	if !strings.Contains(list.Body.String(), `"turnDeadline":"`+deadline+`"`) {
		t.Fatalf("list lacks the deadline: %s", list.Body.String())
	}
}

func TestCreateGameWithoutRhythmHasNoRhythmFields(t *testing.T) {
	g := newRhythmHandler(t)
	response := requestGames(t, g.handler, http.MethodPost, "/api/games?player=alice", `{"name":"Plain game","players":["Alice","P2"]}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("create = %d: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), "rhythm") || strings.Contains(response.Body.String(), "turnDeadline") {
		t.Fatalf("a game without rhythm exposes rhythm fields: %s", response.Body.String())
	}
}

func TestCreateGameRejectsAnInvalidRhythm(t *testing.T) {
	g := newRhythmHandler(t)
	players := `"players":["Alice","P2"]`
	for name, rhythm := range map[string]string{
		"unknown mode":    `{"mode":"weekly"}`,
		"daily no zone":   `{"mode":"daily","everyDays":1,"timeOfDay":"20:00"}`,
		"daily bad zone":  `{"mode":"daily","everyDays":1,"timeOfDay":"20:00","timezone":"Mars/Olympus"}`,
		"daily bad time":  `{"mode":"daily","everyDays":1,"timeOfDay":"25:00","timezone":"UTC"}`,
		"daily bad days":  `{"mode":"daily","everyDays":8,"timeOfDay":"20:00","timezone":"UTC"}`,
		"sliding too big": `{"mode":"sliding","maxHours":721}`,
		"sliding zero":    `{"mode":"sliding"}`,
	} {
		response := requestGames(t, g.handler, http.MethodPost, "/api/games?player=alice", `{`+players+`,"rhythm":`+rhythm+`}`)
		if response.Code != http.StatusBadRequest || !strings.Contains(response.Body.String(), `"error":"invalid_rhythm"`) {
			t.Errorf("%s = %d: %s", name, response.Code, response.Body.String())
		}
	}
	unknown := requestGames(t, g.handler, http.MethodPost, "/api/games?player=alice", `{`+players+`,"rhythm":{"mode":"sliding","maxHours":5,"hours":2}}`)
	if unknown.Code != http.StatusBadRequest {
		t.Errorf("unknown rhythm field = %d, want 400", unknown.Code)
	}
	valid := requestGames(t, g.handler, http.MethodPost, "/api/games?player=alice", `{`+players+`,"rhythm":{"mode":"daily","everyDays":2,"timeOfDay":"20:30","timezone":"Europe/Paris"}}`)
	if valid.Code != http.StatusCreated {
		t.Errorf("valid daily rhythm = %d: %s", valid.Code, valid.Body.String())
	}
}

func TestOrdersAreRefusedWithResolutionEngagedAfterTheDeadline(t *testing.T) {
	g := newRhythmHandler(t)
	game := createGameHTTP(t, g.handler, "alice", slidingBody)
	path := "/api/games/" + string(game.ID) + "/orders?player=alice"

	if response := requestGames(t, g.handler, http.MethodPost, path, `{"status":"draft","chains":[],"winter":[]}`); response.Code != http.StatusOK {
		t.Fatalf("draft before the deadline = %d: %s", response.Code, response.Body.String())
	}
	g.clock.Set(g.start.Add(24 * time.Hour))
	for name, body := range map[string]string{
		"draft": `{"status":"draft","chains":[],"winter":[]}`,
		"seal":  `{"chains":[],"winter":[]}`,
	} {
		response := requestGames(t, g.handler, http.MethodPost, path, body)
		if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), `"error":"resolution_engaged"`) {
			t.Errorf("%s at the deadline = %d: %s", name, response.Code, response.Body.String())
		}
	}
}

func TestSweeperResolvesDueTurnsAndNotifies(t *testing.T) {
	g := newRhythmHandler(t)
	game := createGameHTTP(t, g.handler, "alice", slidingBody)

	if resolved := g.handler.sweeper.Sweep(context.Background()); resolved != 0 || g.notifier.count() != 0 {
		t.Fatalf("sweep before the deadline resolved %d", resolved)
	}
	g.clock.Set(g.start.Add(24*time.Hour + time.Second))
	if resolved := g.handler.sweeper.Sweep(context.Background()); resolved != 1 || g.notifier.count() != 1 {
		t.Fatalf("sweep at the deadline resolved %d, notified %d", resolved, g.notifier.count())
	}
	if resolved := g.handler.sweeper.Sweep(context.Background()); resolved != 0 || g.notifier.count() != 1 {
		t.Fatalf("second sweep resolved %d, notified %d", resolved, g.notifier.count())
	}
	state := requestGames(t, g.handler, http.MethodGet, "/api/games/"+string(game.ID)+"/state?player=alice", "")
	if !strings.Contains(state.Body.String(), `"turn":2`) {
		t.Fatalf("state after the sweep: %s", state.Body.String())
	}
}

func TestReadRequestsSweepAtMostOnceEveryInterval(t *testing.T) {
	g := newRhythmHandler(t)
	first := createGameHTTP(t, g.handler, "alice", slidingBody)
	g.clock.Set(g.start.Add(10 * time.Second))
	createGameHTTP(t, g.handler, "bob", slidingBody)
	path := "/api/games/" + string(first.ID) + "/state?player=alice"

	g.clock.Set(g.start.Add(24 * time.Hour))
	// The first read sweeps and finds the first game due.
	requestGames(t, g.handler, http.MethodGet, path, "")
	if g.notifier.count() != 1 {
		t.Fatalf("the read did not resolve the due turn (notified %d)", g.notifier.count())
	}
	// The second game is due 10 seconds later, but a sweep just ran.
	g.clock.Set(g.start.Add(24*time.Hour + 10*time.Second))
	requestGames(t, g.handler, http.MethodGet, path, "")
	if g.notifier.count() != 1 {
		t.Fatalf("a read swept again within the interval (notified %d)", g.notifier.count())
	}
	g.clock.Set(g.start.Add(24*time.Hour + DueSweepInterval))
	requestGames(t, g.handler, http.MethodGet, path, "")
	if g.notifier.count() != 2 {
		t.Fatalf("a read after the interval did not sweep (notified %d)", g.notifier.count())
	}
}

func TestWritesDoNotSweep(t *testing.T) {
	g := newRhythmHandler(t)
	game := createGameHTTP(t, g.handler, "alice", slidingBody)
	g.clock.Set(g.start.Add(25 * time.Hour))
	response := requestGames(t, g.handler, http.MethodPost, "/api/games/"+string(game.ID)+"/orders?player=alice", `{"status":"draft","chains":[],"winter":[]}`)
	if response.Code != http.StatusConflict || g.notifier.count() != 0 {
		t.Fatalf("write after the deadline = %d (notified %d): %s", response.Code, g.notifier.count(), response.Body.String())
	}
}
