package api

import (
	"errors"
	"sync"

	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// chronicleCacheSize bounds the cached chronicles; the oldest one is evicted
// when full. A chronicle never goes stale (its key changes with the revision of
// the game), so only memory bounds the cache.
const chronicleCacheSize = 64

// chronicleKey identifies a chronicle: the game at a revision, read by a
// viewer. A running game's chronicle is projected for its viewer; a finished
// game's is built from the full reports and is the same for everyone (see
// TestFinishedChronicleDoesNotDependOnTheViewer), so its viewer is left out.
type chronicleKey struct {
	game     store.GameID
	viewer   models.PlayerID
	revision store.Revision
}

func newChronicleKey(game store.GameID, meta store.ChronicleMeta) chronicleKey {
	viewer := meta.Viewer
	if meta.Status == store.StatusFinished {
		viewer = ""
	}
	return chronicleKey{game: game, viewer: viewer, revision: meta.Revision}
}

// chronicleCache keeps the built chronicles, and makes concurrent requests for
// the same missing one share one build. Views are shared, never modified.
type chronicleCache struct {
	mu       sync.Mutex
	items    map[chronicleKey]chronicleView
	order    []chronicleKey // keys of items, oldest first
	inflight map[chronicleKey]*chronicleCall
}

// chronicleCall is a build in progress; done is closed once view and err are
// set.
type chronicleCall struct {
	done chan struct{}
	view chronicleView
	err  error
}

func newChronicleCache() *chronicleCache {
	return &chronicleCache{
		items:    make(map[chronicleKey]chronicleView),
		inflight: make(map[chronicleKey]*chronicleCall),
	}
}

// get returns the chronicle of key, building it with build when it is neither
// cached nor being built. A failed build is not cached.
func (c *chronicleCache) get(key chronicleKey, build func() (chronicleView, error)) (chronicleView, error) {
	c.mu.Lock()
	if view, ok := c.items[key]; ok {
		c.mu.Unlock()
		return view, nil
	}
	if call, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		<-call.done
		return call.view, call.err
	}
	call := &chronicleCall{done: make(chan struct{})}
	c.inflight[key] = call
	c.mu.Unlock()

	// Settle the call even if the build panics, so waiters never hang.
	call.err = errors.New("chronicle build did not complete")
	defer func() {
		c.mu.Lock()
		delete(c.inflight, key)
		if call.err == nil {
			c.putLocked(key, call.view)
		}
		c.mu.Unlock()
		close(call.done)
	}()
	call.view, call.err = build()
	return call.view, call.err
}

func (c *chronicleCache) putLocked(key chronicleKey, view chronicleView) {
	if len(c.order) >= chronicleCacheSize {
		delete(c.items, c.order[0])
		c.order = c.order[1:]
	}
	c.items[key] = view
	c.order = append(c.order, key)
}
