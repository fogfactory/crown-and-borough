//go:build integration

package firestorestore

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/rhythm"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// startRhythmGame starts a two-house game with a 24 hour sliding rhythm on a
// store whose clock is clock.
func startRhythmGame(t *testing.T, clock *time.Time, creatorID, guestID string) (*FirestoreStore, store.GameSnapshot) {
	t.Helper()
	ctx := context.Background()
	gameStore, client := newDraftTestStore(t)
	gameStore = NewWithClient(gameStore.balance, gameStore.assets, Options{Client: client, StrictMembership: true, Now: func() time.Time { return *clock }})
	creator := store.Actor{ID: creatorID}
	created, err := gameStore.CreateWithInvitation(ctx, creator, store.CreateRequest{
		Name:    "Rhythm " + creatorID,
		Seed:    "firestore-" + creatorID,
		Players: []engine.PlayerInit{{Name: "Alice"}, {Name: "Bob"}},
		Rhythm:  &rhythm.Rhythm{Mode: rhythm.ModeSliding, MaxHours: 24},
	})
	if err != nil {
		t.Fatalf("create game: %v", err)
	}
	if created.Snapshot.Rhythm == nil || created.Snapshot.TurnDeadline != nil {
		t.Fatalf("lobby rhythm/deadline = %v / %v", created.Snapshot.Rhythm, created.Snapshot.TurnDeadline)
	}
	if _, err := gameStore.ConfirmLobby(ctx, creator, created.Snapshot.ID); err != nil {
		t.Fatalf("confirm creator: %v", err)
	}
	joined, err := gameStore.Join(ctx, store.Actor{ID: guestID}, created.Snapshot.ID, created.Invitation.Code, store.JoinOptions{})
	if err != nil || !joined.Started {
		t.Fatalf("join game: %#v, %v", joined, err)
	}
	return gameStore, joined.Snapshot
}

func TestFirestoreStoreResolveDue(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2030, 3, 10, 9, 0, 0, 0, time.UTC)
	clock := start
	gameStore, snapshot := startRhythmGame(t, &clock, "due-alice", "due-bob")
	id := snapshot.ID
	alice := store.Actor{ID: "due-alice"}
	if snapshot.TurnDeadline == nil || !snapshot.TurnDeadline.Equal(start.Add(24*time.Hour)) {
		t.Fatalf("first deadline = %v, want %v", snapshot.TurnDeadline, start.Add(24*time.Hour))
	}
	// The deadline is on the document the front listens to.
	document, err := gameRef(gameStore.client, id).Get(ctx)
	if err != nil {
		t.Fatalf("read game document: %v", err)
	}
	if value, err := document.DataAt("deadlineAt"); err != nil || value == nil {
		t.Fatalf("deadlineAt = %v, %v", value, err)
	}
	if _, err := gameStore.Submit(ctx, alice, id, store.SubmitRequest{Status: store.OrdersDraft}); err != nil {
		t.Fatalf("draft: %v", err)
	}

	clock = start.Add(24*time.Hour - time.Second)
	if results, err := gameStore.ResolveDue(ctx, clock); err != nil {
		t.Fatalf("before the deadline: %v", err)
	} else {
		for _, candidate := range results {
			if candidate.Snapshot.ID == id {
				t.Fatal("the game was resolved before its deadline")
			}
		}
	}
	if _, err := gameStore.Submit(ctx, alice, id, store.SubmitRequest{Status: store.OrdersDraft}); err != nil {
		t.Fatalf("draft before the deadline: %v", err)
	}

	clock = start.Add(24*time.Hour + 2*time.Second)
	if _, err := gameStore.Submit(ctx, alice, id, store.SubmitRequest{Status: store.OrdersDraft}); !errors.Is(err, store.ErrResolutionEngaged) {
		t.Fatalf("draft past the deadline = %v, want ErrResolutionEngaged", err)
	}
	// The emulator may hold games of other tests: look at this game's result.
	results, err := gameStore.ResolveDue(ctx, clock)
	if err != nil {
		t.Fatalf("at the deadline: %v", err)
	}
	var result store.SubmitResult
	found := 0
	for _, candidate := range results {
		if candidate.Snapshot.ID == id {
			result = candidate
			found++
		}
	}
	if found != 1 {
		t.Fatalf("at the deadline the game was resolved %d times", found)
	}
	if !result.Resolved || !result.Auto || result.Snapshot.State.Turn != 2 || len(result.Snapshot.Drafted) != 0 {
		t.Fatalf("result = %#v", result)
	}
	if got := result.Snapshot.TurnDeadline; got == nil || !got.Equal(clock.Add(24*time.Hour)) {
		t.Fatalf("next deadline = %v, want %v", got, clock.Add(24*time.Hour))
	}
	again, err := gameStore.ResolveDue(ctx, clock)
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	for _, candidate := range again {
		if candidate.Snapshot.ID == id {
			t.Fatal("the second call resolved the game again")
		}
	}
}
