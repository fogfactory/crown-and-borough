package api

import (
	"context"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/store"
)

// DueSweepInterval is how often the turns whose deadline passed are looked
// for, by the ticker and, at most, by the requests.
const DueSweepInterval = 30 * time.Second

// dueSweepTimeout bounds one sweep, notifications included.
const dueSweepTimeout = 60 * time.Second

// DueSweeper resolves the turns whose deadline has passed and tells the houses
// the new turn started. Cloud Run may scale to zero and throttles the CPU
// outside requests, so it is driven three ways: once at startup, by a ticker
// while the process lives (no request to itself, so it never keeps an idle
// instance up), and opportunistically by incoming requests. Every sweep goes
// through store.DueResolver, which is idempotent and safe across instances.
type DueSweeper struct {
	resolver store.DueResolver
	notifier Notifier
	now      func() time.Time
	interval time.Duration

	running sync.Mutex
	// last is the start of the latest sweep, in Unix nanoseconds.
	last atomic.Int64
}

// NewDueSweeper builds a sweeper; notifier may be nil.
func NewDueSweeper(resolver store.DueResolver, notifier Notifier) *DueSweeper {
	return &DueSweeper{resolver: resolver, notifier: notifier, now: time.Now, interval: DueSweepInterval}
}

// Sweep resolves every due turn now and reports how many it resolved.
func (s *DueSweeper) Sweep(ctx context.Context) int {
	s.running.Lock()
	defer s.running.Unlock()
	return s.sweepLocked(ctx)
}

func (s *DueSweeper) sweepLocked(ctx context.Context) int {
	now := s.now()
	s.last.Store(now.UnixNano())
	// A sweep outlives the request that triggered it: the client may leave.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), dueSweepTimeout)
	defer cancel()
	results, err := s.resolver.ResolveDue(ctx, now)
	if err != nil {
		log.Printf("due turns: %v", err)
	}
	for _, result := range results {
		s.notify(ctx, result)
	}
	return len(results)
}

func (s *DueSweeper) notify(ctx context.Context, result store.SubmitResult) {
	if s.notifier == nil || !result.Resolved {
		return
	}
	notifyContext, cancel := context.WithTimeout(ctx, notificationTimeout)
	defer cancel()
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("notify: panic: %v", recovered)
		}
	}()
	s.notifier.TurnStarted(notifyContext, result.Snapshot)
}

// Opportunistic sweeps unless a sweep started less than an interval ago or one
// is running (its result is what the caller would get anyway).
func (s *DueSweeper) Opportunistic(ctx context.Context) {
	if s.now().Sub(time.Unix(0, s.last.Load())) < s.interval {
		return
	}
	if !s.running.TryLock() {
		return
	}
	defer s.running.Unlock()
	// Another request may have swept between the check and the lock.
	if s.now().Sub(time.Unix(0, s.last.Load())) < s.interval {
		return
	}
	s.sweepLocked(ctx)
}

// Run sweeps once, then every interval, until ctx is done.
func (s *DueSweeper) Run(ctx context.Context) {
	s.Sweep(ctx)
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.Sweep(ctx)
		}
	}
}
