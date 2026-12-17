package store

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/rhythm"
)

// testClock is a clock tests move by hand.
type testClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *testClock) Set(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = now
}

func newRhythmStore(t *testing.T, clock *testClock, strict bool) *MemoryStore {
	t.Helper()
	assets, err := assetgen.Load("../../assets")
	if err != nil {
		t.Fatalf("load assets: %v", err)
	}
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	return NewMemoryStoreWithOptions(balance, assets, MemoryStoreOptions{Now: clock.Now, StrictMembership: strict})
}

func newRhythmGame(t *testing.T, gameStore *MemoryStore, gameRhythm *rhythm.Rhythm) GameSnapshot {
	t.Helper()
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "rhythm",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
		Rhythm:  gameRhythm,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return created
}

var slidingDay = &rhythm.Rhythm{Mode: rhythm.ModeSliding, MaxHours: 24}

func hold(snapshot GameSnapshot, player models.PlayerID) []engine.ChainSubmission {
	for _, noble := range snapshot.State.Nobles {
		if noble.OwnerID == player {
			return []engine.ChainSubmission{{Noble: models.NobleCode(noble.Code), Text: noble.Code + "\n" + string(noble.LocationID) + " M " + string(noble.LocationID) + "+"}}
		}
	}
	return nil
}

func TestMemoryStoreRejectsAnInvalidRhythm(t *testing.T) {
	clock := &testClock{now: time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)}
	gameStore := newRhythmStore(t, clock, false)
	_, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
		Rhythm:  &rhythm.Rhythm{Mode: rhythm.ModeSliding, MaxHours: 0},
	})
	if !errors.Is(err, ErrInvalidRhythm) {
		t.Fatalf("create error = %v, want ErrInvalidRhythm", err)
	}
}

func TestMemoryStoreGameWithoutRhythmHasNoDeadline(t *testing.T) {
	clock := &testClock{now: time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)}
	gameStore := newRhythmStore(t, clock, false)
	created := newRhythmGame(t, gameStore, nil)
	if created.TurnDeadline != nil || created.Rhythm != nil {
		t.Fatalf("snapshot = %v / %v, want no rhythm", created.Rhythm, created.TurnDeadline)
	}
	clock.Set(clock.Now().Add(1000 * time.Hour))
	results, err := gameStore.ResolveDue(context.Background(), clock.Now())
	if err != nil || len(results) != 0 {
		t.Fatalf("ResolveDue = %v, %v, want nothing", results, err)
	}
}

func TestMemoryStoreResolveDueSealsDraftsAndIsIdempotent(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	clock := &testClock{now: start}
	gameStore := newRhythmStore(t, clock, false)
	created := newRhythmGame(t, gameStore, slidingDay)
	if created.TurnDeadline == nil || !created.TurnDeadline.Equal(start.Add(24*time.Hour)) {
		t.Fatalf("first deadline = %v, want %v", created.TurnDeadline, start.Add(24*time.Hour))
	}

	// P1 saves a valid draft, P2 an invalid one: at the deadline P1 is sealed,
	// P2 plays empty.
	if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: hold(created, "P1")}); err != nil {
		t.Fatalf("draft P1: %v", err)
	}
	bad := []engine.ChainSubmission{{Noble: "ZZZ", Text: "nonsense"}}
	if _, err := gameStore.Submit(ctx, Actor{ID: "P2"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: bad}); err != nil {
		t.Fatalf("draft P2: %v", err)
	}

	clock.Set(start.Add(24*time.Hour - time.Second))
	if results, err := gameStore.ResolveDue(ctx, clock.Now()); err != nil || len(results) != 0 {
		t.Fatalf("before the deadline: %v, %v", results, err)
	}

	clock.Set(start.Add(24*time.Hour + 5*time.Second))
	results, err := gameStore.ResolveDue(ctx, clock.Now())
	if err != nil || len(results) != 1 {
		t.Fatalf("at the deadline: %v, %v", results, err)
	}
	result := results[0]
	if !result.Resolved || !result.Auto || !result.Forced || result.Snapshot.State.Turn != 2 {
		t.Fatalf("result = %#v, want an automatic resolution to turn 2", result)
	}
	if len(result.Submitted) != 1 || result.Submitted[0] != "P1" {
		t.Fatalf("submitted = %v, want only P1", result.Submitted)
	}
	want := clock.Now().Add(24 * time.Hour)
	if result.Snapshot.TurnDeadline == nil || !result.Snapshot.TurnDeadline.Equal(want) {
		t.Fatalf("next deadline = %v, want %v", result.Snapshot.TurnDeadline, want)
	}

	if result.Report == nil || len(result.Report.Report.Discards) != 2 {
		t.Fatalf("discards = %#v, want the chain of P2 and its whole sketch", result.Report)
	}
	chain, whole := result.Report.Report.Discards[0], result.Report.Report.Discards[1]
	if chain.Player != "P2" || chain.Scope != engine.DiscardScopeLine || chain.Source != engine.InputSourceChain || chain.Code == "" || chain.Message == "" {
		t.Fatalf("chain discard = %#v", chain)
	}
	if whole.Player != "P2" || whole.Scope != engine.DiscardScopeDraft || whole.Code == "" || whole.Message == "" {
		t.Fatalf("draft discard = %#v", whole)
	}
	if got := result.Report.Report.NoOrders; len(got) != 1 || got[0] != "P2" {
		t.Fatalf("noOrders = %v, want [P2]", got)
	}
	stored, viewer, err := gameStore.Report(ctx, Actor{ID: "P1"}, created.ID, 0)
	if err != nil || viewer != "P1" || len(stored.Report.Discards) != 2 || len(stored.Report.NoOrders) != 1 {
		t.Fatalf("stored report = %#v, %v, %v, want the discards and noOrders kept", stored, viewer, err)
	}

	again, err := gameStore.ResolveDue(ctx, clock.Now())
	if err != nil || len(again) != 0 {
		t.Fatalf("second call = %v, %v, want nothing", again, err)
	}
	current, err := gameStore.Get(ctx, Actor{ID: "P1"}, created.ID)
	if err != nil || current.State.Turn != 2 {
		t.Fatalf("turn = %d, %v, want 2", current.State.Turn, err)
	}
}

func TestMemoryStoreOrdersAreRefusedOnceTheDeadlinePassed(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	clock := &testClock{now: start}
	gameStore := newRhythmStore(t, clock, false)
	created := newRhythmGame(t, gameStore, slidingDay)
	chain := hold(created, "P1")

	sealed, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Chains: chain})
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	// Breaking the seal is possible before the deadline.
	clock.Set(start.Add(24*time.Hour - time.Second))
	broken, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: chain, ExpectedRevision: sealed.Snapshot.Revision})
	if err != nil || broken.Snapshot.OrdersStatusOf("P1") != OrdersDraft {
		t.Fatalf("seal break before the deadline = %v, %v", broken.Snapshot.OrdersStatusOf("P1"), err)
	}
	if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Chains: chain}); err != nil {
		t.Fatalf("seal again: %v", err)
	}

	clock.Set(start.Add(24 * time.Hour))
	for name, request := range map[string]SubmitRequest{
		"break the seal": {Status: OrdersDraft, Chains: chain},
		"draft":          {Status: OrdersDraft},
		"seal":           {Chains: chain},
	} {
		if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, request); !errors.Is(err, ErrResolutionEngaged) {
			t.Errorf("%s at the deadline = %v, want ErrResolutionEngaged", name, err)
		}
	}
	// The sealed orders survived and are read by the automatic resolution.
	results, err := gameStore.ResolveDue(ctx, clock.Now())
	if err != nil || len(results) != 1 || len(results[0].Submitted) != 1 {
		t.Fatalf("ResolveDue = %v, %v, want P1 sealed", results, err)
	}
}

func TestMemoryStoreDailyRhythmSkipsASlotWhenTheTurnEndsEarly(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	clock := &testClock{now: start}
	gameStore := newRhythmStore(t, clock, false)
	daily := &rhythm.Rhythm{Mode: rhythm.ModeDaily, EveryDays: 1, TimeOfDay: "20:00", Timezone: "UTC"}
	created := newRhythmGame(t, gameStore, daily)

	// The first turn of a game skips a slot: not today 20:00 but tomorrow's.
	day := func(d, hour int) time.Time { return time.Date(2026, 3, d, hour, 0, 0, 0, time.UTC) }
	if created.TurnDeadline == nil || !created.TurnDeadline.Equal(day(11, 20)) {
		t.Fatalf("first deadline = %v, want %v", created.TurnDeadline, day(11, 20))
	}

	// Everyone seals at 10:00: the turn resolves at once, before its deadline,
	// so the next one skips a slot too (today 20:00 is passed over).
	clock.Set(day(10, 10))
	if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{}); err != nil {
		t.Fatalf("seal P1: %v", err)
	}
	resolved, err := gameStore.Submit(ctx, Actor{ID: "P2"}, created.ID, SubmitRequest{})
	if err != nil || !resolved.Resolved {
		t.Fatalf("seal P2 = %#v, %v, want an immediate resolution", resolved, err)
	}
	if resolved.Auto {
		t.Fatal("a resolution by the last seal is not automatic")
	}
	if got := resolved.Snapshot.TurnDeadline; got == nil || !got.Equal(day(11, 20)) {
		t.Fatalf("deadline after an early resolution = %v, want %v", got, day(11, 20))
	}

	// The automatic resolution at the deadline, even late, skips nothing.
	clock.Set(day(11, 20).Add(3 * time.Second))
	results, err := gameStore.ResolveDue(ctx, clock.Now())
	if err != nil || len(results) != 1 {
		t.Fatalf("ResolveDue = %v, %v", results, err)
	}
	if got := results[0].Snapshot.TurnDeadline; got == nil || !got.Equal(day(12, 20)) {
		t.Fatalf("deadline after a late resolution = %v, want %v", got, day(12, 20))
	}

	// The host resolving before the deadline does skip.
	clock.Set(day(12, 8))
	hostResult, err := gameStore.Resolve(ctx, Actor{ID: "P1"}, created.ID)
	if err != nil || hostResult.Auto {
		t.Fatalf("host resolve = %#v, %v", hostResult, err)
	}
	if got := hostResult.Snapshot.TurnDeadline; got == nil || !got.Equal(day(13, 20)) {
		t.Fatalf("deadline after the host's early resolution = %v, want %v", got, day(13, 20))
	}
}

func TestMemoryStoreFinishedGameClearsItsDeadline(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	clock := &testClock{now: start}
	gameStore := newRhythmStore(t, clock, false)
	created, err := gameStore.Create(ctx, Actor{ID: "P1"}, CreateRequest{
		Seed:      "rhythm-finish",
		Players:   []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
		YearCount: 1,
		Rhythm:    slidingDay,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	snapshot := created
	for turn := 0; turn < 8 && snapshot.Status != StatusFinished; turn++ {
		clock.Set(clock.Now().Add(25 * time.Hour))
		results, err := gameStore.ResolveDue(ctx, clock.Now())
		if err != nil || len(results) != 1 {
			t.Fatalf("turn %d: %v, %v", turn, results, err)
		}
		snapshot = results[0].Snapshot
	}
	if snapshot.Status != StatusFinished {
		t.Fatalf("the game did not finish: %v", snapshot.Status)
	}
	if snapshot.TurnDeadline != nil {
		t.Fatalf("finished game keeps the deadline %v", snapshot.TurnDeadline)
	}
	clock.Set(clock.Now().Add(100 * time.Hour))
	if results, err := gameStore.ResolveDue(ctx, clock.Now()); err != nil || len(results) != 0 {
		t.Fatalf("ResolveDue on a finished game = %v, %v", results, err)
	}
}

func TestMemoryStoreLobbyGetsItsDeadlineWhenTheGameStarts(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	clock := &testClock{now: start}
	gameStore := newRhythmStore(t, clock, true)
	alice := Actor{ID: "alice"}
	created, err := gameStore.Create(ctx, alice, CreateRequest{
		Players: []engine.PlayerInit{{}, {}},
		Rhythm:  slidingDay,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.TurnDeadline != nil || created.Rhythm == nil || *created.Rhythm != *slidingDay {
		t.Fatalf("lobby snapshot rhythm/deadline = %v / %v, want the rhythm and no deadline", created.Rhythm, created.TurnDeadline)
	}
	secret, err := gameStore.CreateInvitation(ctx, alice, created.ID)
	if err != nil {
		t.Fatalf("invite: %v", err)
	}
	clock.Set(start.Add(3 * time.Hour))
	if _, err := gameStore.ConfirmLobby(ctx, alice, created.ID); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	clock.Set(start.Add(5 * time.Hour))
	joined, err := gameStore.Join(ctx, Actor{ID: "bob"}, created.ID, secret.Code, JoinOptions{})
	if err != nil || !joined.Started {
		t.Fatalf("join = %#v, %v, want the game started", joined, err)
	}
	want := start.Add(5*time.Hour + 24*time.Hour)
	if got := joined.Snapshot.TurnDeadline; got == nil || !got.Equal(want) {
		t.Fatalf("deadline = %v, want %v", got, want)
	}
}

func TestMemoryStoreHostCanForceResolutionWhateverTheRhythm(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)
	for name, gameRhythm := range map[string]*rhythm.Rhythm{"no rhythm": nil, "sliding": slidingDay} {
		t.Run(name, func(t *testing.T) {
			clock := &testClock{now: start}
			gameStore := newRhythmStore(t, clock, false)
			created := newRhythmGame(t, gameStore, gameRhythm)
			if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: hold(created, "P1")}); err != nil {
				t.Fatalf("draft P1: %v", err)
			}
			// Well before any deadline, with P2 still pending.
			clock.Set(start.Add(time.Hour))
			result, err := gameStore.Resolve(ctx, Actor{ID: "P1"}, created.ID)
			if err != nil {
				t.Fatalf("host resolve: %v", err)
			}
			if !result.Resolved || !result.Forced || result.Snapshot.State.Turn != 2 {
				t.Fatalf("result = %#v, want a forced resolution to turn 2", result)
			}
		})
	}
}

func TestMemoryStoreHostResolveReportsTheDiscardsOfDrafts(t *testing.T) {
	ctx := context.Background()
	clock := &testClock{now: time.Date(2026, 3, 10, 9, 0, 0, 0, time.UTC)}
	gameStore := newRhythmStore(t, clock, false)
	created := newRhythmGame(t, gameStore, nil)
	valid := hold(created, "P1")
	if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: valid}); err != nil {
		t.Fatalf("draft P1: %v", err)
	}
	result, err := gameStore.Resolve(ctx, Actor{ID: "P1"}, created.ID)
	if err != nil || !result.Resolved {
		t.Fatalf("resolve = %#v, %v", result, err)
	}
	if result.Report == nil || result.Report.Report.Discards == nil || len(result.Report.Report.Discards) != 0 {
		t.Fatalf("discards = %#v, want an empty list for a valid draft", result.Report)
	}
}
