//go:build integration

package firestorestore

import (
	"context"
	"errors"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
	"google.golang.org/api/iterator"
)

func adminActor() store.Actor {
	return store.Actor{ID: "admin-root", Email: "root@example.com", Admin: true}
}

func adminLogCount(t *testing.T, gameStore *FirestoreStore, id store.GameID) int {
	t.Helper()
	documents := adminLogCollection(gameStore.client, id).Documents(context.Background())
	defer documents.Stop()
	count := 0
	for {
		if _, err := documents.Next(); err == iterator.Done {
			return count
		} else if err != nil {
			t.Fatal(err)
		}
		count++
	}
}

func TestFirestoreStoreAdminRepairs(t *testing.T) {
	ctx := context.Background()
	gameStore, _ := newDraftTestStore(t)
	snapshot := startDraftGame(t, gameStore, "Admin", "admin-alice", "admin-bob")
	id := snapshot.ID
	alice := store.Actor{ID: "admin-alice"}
	player := snapshot.State.Players[0].ID

	if _, err := gameStore.Admin(ctx, alice, id, store.AdminRequest{Action: store.AdminAddMill, Territory: "AAA"}); !errors.Is(err, store.ErrNotAdmin) {
		t.Fatalf("non-admin: %v", err)
	}

	var free models.TerritoryID
	for _, territory := range snapshot.State.Territories {
		territoryState := snapshot.State.TerritoryStates[territory.ID]
		if territoryState.Army == nil && territoryState.Infrastructures == nil {
			free = territory.ID
			break
		}
	}
	// Dry run writes nothing.
	dry, err := gameStore.Admin(ctx, adminActor(), id, store.AdminRequest{Action: store.AdminAddTroops, Territory: free, Player: player, Troops: 4, DryRun: true})
	if err != nil || dry.Applied || len(dry.Changes) == 0 {
		t.Fatalf("dry run = %+v, %v", dry, err)
	}
	same, _ := gameStore.Get(ctx, alice, id)
	if same.Revision != snapshot.Revision || adminLogCount(t, gameStore, id) != 0 {
		t.Fatal("a dry run wrote something")
	}

	// A refusal leaves the game intact.
	var occupied models.TerritoryID
	for _, army := range snapshot.State.Armies {
		if army.OwnerID != player {
			occupied = army.TerritoryID
		}
	}
	if _, err := gameStore.Admin(ctx, adminActor(), id, store.AdminRequest{Action: store.AdminAddTroops, Territory: occupied, Player: player, Troops: 1}); !errors.Is(err, store.ErrAdminTerritoryOccupied) {
		t.Fatalf("occupied: %v", err)
	}
	if again, _ := gameStore.Get(ctx, alice, id); again.Revision != snapshot.Revision {
		t.Fatal("a refusal changed the revision")
	}

	applied, err := gameStore.Admin(ctx, adminActor(), id, store.AdminRequest{Action: store.AdminAddTroops, Territory: free, Player: player, Troops: 4})
	if err != nil || !applied.Applied || applied.Revision != snapshot.Revision+1 {
		t.Fatalf("apply = %+v, %v", applied, err)
	}
	updated, err := gameStore.Get(ctx, alice, id)
	if err != nil {
		t.Fatalf("reload after repair: %v", err)
	}
	if err := updated.State.Validate(); err != nil {
		t.Fatalf("state invalid: %v", err)
	}
	if updated.Revision != snapshot.Revision+1 || adminLogCount(t, gameStore, id) != 1 {
		t.Fatalf("revision = %d, log = %d", updated.Revision, adminLogCount(t, gameStore, id))
	}
	// Every house's view carries the repair.
	for _, uid := range []string{"admin-alice", "admin-bob"} {
		view, err := gameStore.State(ctx, store.Actor{ID: uid}, id)
		if err != nil || view.State.TerritoryStates[free].Army == nil && uid == "admin-alice" {
			t.Fatalf("view of %s = %v", uid, err)
		}
	}

	// The repaired game is playable and resolves.
	for _, uid := range []string{"admin-alice", "admin-bob"} {
		if _, err := gameStore.Submit(ctx, store.Actor{ID: uid}, id, store.SubmitRequest{}); err != nil {
			t.Fatalf("submit %s: %v", uid, err)
		}
	}
	resolved, _ := gameStore.Get(ctx, alice, id)
	if resolved.State.Turn != snapshot.State.Turn+1 {
		t.Fatalf("turn = %d, the repaired game did not resolve", resolved.State.Turn)
	}
}

func TestFirestoreStoreAdminDisablesInvitations(t *testing.T) {
	ctx := context.Background()
	gameStore, _ := newDraftTestStore(t)
	created, err := gameStore.CreateWithInvitation(ctx, store.Actor{ID: "admin-inv-alice"}, store.CreateRequest{
		Name: "Invitations", Seed: "admin-inv", Players: []engine.PlayerInit{{Name: "A"}, {Name: "B"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	id := created.Snapshot.ID
	if _, err := gameStore.AdminDisableInvitations(ctx, adminActor(), id, true); err != nil {
		t.Fatal(err)
	}
	if _, err := gameStore.LookupInvitation(ctx, created.Invitation.Code); err != nil {
		t.Fatalf("dry run disabled the code: %v", err)
	}
	if _, err := gameStore.AdminDisableInvitations(ctx, adminActor(), id, false); err != nil {
		t.Fatal(err)
	}
	if _, err := gameStore.LookupInvitation(ctx, created.Invitation.Code); !errors.Is(err, store.ErrInvitationInactive) {
		t.Fatalf("lookup = %v, want inactive", err)
	}
	if adminLogCount(t, gameStore, id) != 1 {
		t.Fatal("no audit entry")
	}
}
