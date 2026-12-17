package api

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// countingChronicleStore counts the chronicle reads: the cache must spare them.
type countingChronicleStore struct {
	store.GameStore
	metas, reads, snapshots int
}

func (s *countingChronicleStore) ChronicleMeta(ctx context.Context, actor store.Actor, id store.GameID) (store.ChronicleMeta, error) {
	s.metas++
	return s.GameStore.ChronicleMeta(ctx, actor, id)
}

func (s *countingChronicleStore) Chronicle(ctx context.Context, actor store.Actor, id store.GameID, meta store.ChronicleMeta) (store.ChronicleSource, error) {
	s.reads++
	return s.GameStore.Chronicle(ctx, actor, id, meta)
}

func (s *countingChronicleStore) Get(ctx context.Context, actor store.Actor, id store.GameID) (store.GameSnapshot, error) {
	s.snapshots++
	return s.GameStore.Get(ctx, actor, id)
}

func TestChronicleIsCachedPerViewerAndPerRevision(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	counting := &countingChronicleStore{GameStore: gameStore}
	handler := NewGamesHandler(counting, rules, DevActorResolver("alice"))
	game := createGameHTTP(t, handler, "alice", `{"name":"cached","players":2}`)
	path := "/api/games/" + string(game.ID) + "/chronicle"
	read := func(player string) string {
		t.Helper()
		response := requestGames(t, handler, http.MethodGet, path+"?player="+player, "")
		if response.Code != http.StatusOK {
			t.Fatalf("chronicle of %s = %d: %s", player, response.Code, response.Body.String())
		}
		return response.Body.String()
	}

	first := read("alice")
	if second := read("alice"); second != first || counting.reads != 1 {
		t.Fatalf("second read of the same viewer: %d store reads, same body %v, want 1 read", counting.reads, second == first)
	}
	// While the game runs, another viewer never gets the chronicle projected
	// for the first one.
	read("P2")
	if counting.reads != 2 {
		t.Fatalf("other viewer: %d store reads, want 2", counting.reads)
	}
	read("P2")
	if counting.reads != 2 {
		t.Fatalf("other viewer again: %d store reads, want 2", counting.reads)
	}
	// A resolved turn changes the revision: the key changes.
	for _, player := range []string{"alice", "P2"} {
		if response := requestGames(t, handler, http.MethodPost, "/api/games/"+string(game.ID)+"/orders?player="+player, `{"chains":[],"winter":[]}`); response.Code != http.StatusOK {
			t.Fatalf("%s orders = %d: %s", player, response.Code, response.Body.String())
		}
	}
	read("alice")
	if counting.reads != 3 {
		t.Fatalf("after a turn: %d store reads, want 3", counting.reads)
	}
	if counting.snapshots != 0 {
		t.Errorf("the chronicle read the whole game %d times, want 0", counting.snapshots)
	}
	// A refused reader is refused before the cache is consulted.
	if response := requestGames(t, handler, http.MethodGet, path+"?player=stranger", ""); response.Code != http.StatusForbidden {
		t.Errorf("stranger = %d, want 403", response.Code)
	}
}

func TestChronicleCacheKey(t *testing.T) {
	running := store.ChronicleMeta{Viewer: "P1", Status: store.StatusPlaying, Revision: 3}
	finished := store.ChronicleMeta{Viewer: "P1", Status: store.StatusFinished, Revision: 3}
	other := finished
	other.Viewer = models.SpectatorViewer
	if newChronicleKey("g", running) == newChronicleKey("g", store.ChronicleMeta{Viewer: "P2", Status: store.StatusPlaying, Revision: 3}) {
		t.Error("a running game's key must include the viewer")
	}
	if newChronicleKey("g", finished) != newChronicleKey("g", other) {
		t.Error("a finished game's key must not depend on the viewer")
	}
	next := running
	next.Revision++
	if newChronicleKey("g", running) == newChronicleKey("g", next) || newChronicleKey("g", running) == newChronicleKey("h", running) {
		t.Error("the key must include the game and its revision")
	}
}

func TestChronicleCacheEvictsTheOldestAndSharesBuilds(t *testing.T) {
	cache := newChronicleCache()
	builds := 0
	build := func() (chronicleView, error) { builds++; return chronicleView{}, nil }
	first := newChronicleKey("game-0", store.ChronicleMeta{Viewer: "P1", Revision: 1})
	for index := range chronicleCacheSize + 1 {
		key := newChronicleKey(store.GameID(fmt.Sprint("game-", index)), store.ChronicleMeta{Viewer: "P1", Revision: 1})
		if _, err := cache.get(key, build); err != nil {
			t.Fatal(err)
		}
	}
	if len(cache.items) != chronicleCacheSize || builds != chronicleCacheSize+1 {
		t.Fatalf("cache holds %d entries after %d builds, want %d", len(cache.items), builds, chronicleCacheSize)
	}
	builds = 0
	if _, err := cache.get(first, build); err != nil || builds != 1 {
		t.Errorf("the oldest chronicle was not evicted (builds %d, %v)", builds, err)
	}

	// Concurrent readers of one missing chronicle build it once; a failure is
	// shared but not cached.
	cache = newChronicleCache()
	key := newChronicleKey("shared", store.ChronicleMeta{Viewer: "P1", Revision: 1})
	var shared atomic.Int32
	release := make(chan struct{})
	var wait sync.WaitGroup
	for range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, _ = cache.get(key, func() (chronicleView, error) {
				shared.Add(1)
				<-release
				return chronicleView{}, nil
			})
		}()
	}
	for {
		cache.mu.Lock()
		started := len(cache.inflight) == 1
		cache.mu.Unlock()
		if started {
			break
		}
	}
	close(release)
	wait.Wait()
	if shared.Load() != 1 {
		t.Errorf("concurrent readers built the chronicle %d times, want 1", shared.Load())
	}
	failing := newChronicleKey("failing", store.ChronicleMeta{Viewer: "P1", Revision: 1})
	for range 2 {
		if _, err := cache.get(failing, func() (chronicleView, error) { return chronicleView{}, context.Canceled }); err == nil {
			t.Fatal("the failure was not reported")
		}
	}
	if _, cached := cache.items[failing]; cached {
		t.Error("a failed build was cached")
	}
}
