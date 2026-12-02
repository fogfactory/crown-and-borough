package store

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

var adminActor = Actor{ID: "root", Admin: true}

func newAdminGame(t *testing.T) (*MemoryStore, GameSnapshot) {
	t.Helper()
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "admin-repair",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return gameStore, created
}

func stateJSON(t *testing.T, snapshot GameSnapshot) string {
	t.Helper()
	data, err := json.Marshal(snapshot.State)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func freeTerritory(t *testing.T, state *models.GameState) models.TerritoryID {
	t.Helper()
	for _, territory := range state.Territories {
		territoryState := state.TerritoryStates[territory.ID]
		if territoryState.Army == nil && territoryState.Infrastructures == nil {
			return territory.ID
		}
	}
	t.Fatal("no free territory")
	return ""
}

func TestAdminRequiresAdminActor(t *testing.T) {
	gameStore, game := newAdminGame(t)
	for _, actor := range []Actor{{ID: "P1"}, {ID: "root"}, {}} {
		_, err := gameStore.Admin(context.Background(), actor, game.ID, AdminRequest{Action: AdminAddMill, Territory: "AAA"})
		if !errors.Is(err, ErrNotAdmin) {
			t.Fatalf("actor %+v: err = %v, want ErrNotAdmin", actor, err)
		}
	}
}

func TestAdminAddTroopsCreatesAndGrowsAnArmy(t *testing.T) {
	gameStore, game := newAdminGame(t)
	ctx := context.Background()
	territory := freeTerritory(t, game.State)
	player := game.State.Players[0].ID
	before := stateJSON(t, game)

	dry, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddTroops, Territory: territory, Player: player, Troops: 3, DryRun: true})
	if err != nil || dry.Applied || len(dry.Changes) == 0 {
		t.Fatalf("dry run = %+v, %v", dry, err)
	}
	unchanged, _ := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	if stateJSON(t, unchanged) != before || unchanged.Revision != game.Revision {
		t.Fatal("a dry run changed the game")
	}

	applied, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddTroops, Territory: territory, Player: player, Troops: 3})
	if err != nil || !applied.Applied || applied.Revision != game.Revision+1 {
		t.Fatalf("apply = %+v, %v", applied, err)
	}
	updated, _ := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	if err := updated.State.Validate(); err != nil {
		t.Fatalf("state invalid: %v", err)
	}
	armyID := updated.State.TerritoryStates[territory].Army
	if armyID == nil || updated.State.NextArmyID != game.State.NextArmyID+1 {
		t.Fatalf("army not created: %+v", updated.State.TerritoryStates[territory])
	}
	for _, army := range updated.State.Armies {
		if army.ID == *armyID && (army.OwnerID != player || army.Size != 3 || army.ChainID != nil) {
			t.Fatalf("army = %+v", army)
		}
	}

	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddTroops, Territory: territory, Player: player, Troops: 2}); err != nil {
		t.Fatalf("grow: %v", err)
	}
	grown, _ := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	for _, army := range grown.State.Armies {
		if army.ID == *armyID && army.Size != 5 {
			t.Fatalf("size = %d, want 5", army.Size)
		}
	}
	log, _ := gameStore.AdminLog(game.ID)
	if len(log) != 2 || log[0].ActorID != "root" || log[0].Action != AdminAddTroops {
		t.Fatalf("audit log = %+v", log)
	}
}

func TestAdminAddTroopsRefusals(t *testing.T) {
	gameStore, game := newAdminGame(t)
	ctx := context.Background()
	one, two := game.State.Players[0].ID, game.State.Players[1].ID
	var occupied models.TerritoryID
	for _, army := range game.State.Armies {
		if army.OwnerID == one {
			occupied = army.TerritoryID
		}
	}
	before := stateJSON(t, game)
	cases := []struct {
		name    string
		request AdminRequest
		want    error
	}{
		{"zero troops", AdminRequest{Action: AdminAddTroops, Territory: occupied, Player: one, Troops: 0}, ErrInvalidAdminRequest},
		{"unknown territory", AdminRequest{Action: AdminAddTroops, Territory: "ZZZZ", Player: one, Troops: 1}, ErrAdminUnknownTerritory},
		{"unknown house", AdminRequest{Action: AdminAddTroops, Territory: occupied, Player: "nobody", Troops: 1}, ErrAdminUnknownPlayer},
		{"other house's army", AdminRequest{Action: AdminAddTroops, Territory: occupied, Player: two, Troops: 1}, ErrAdminTerritoryOccupied},
		{"unknown action", AdminRequest{Action: "wipe"}, ErrInvalidAdminRequest},
	}
	for _, tc := range cases {
		if _, err := gameStore.Admin(ctx, adminActor, game.ID, tc.request); !errors.Is(err, tc.want) {
			t.Errorf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
	after, _ := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	if stateJSON(t, after) != before || after.Revision != game.Revision {
		t.Fatal("a refused repair changed the game")
	}
}

func TestAdminAddMill(t *testing.T) {
	gameStore, game := newAdminGame(t)
	ctx := context.Background()
	var controlled models.TerritoryID
	for _, army := range game.State.Armies {
		territoryState := game.State.TerritoryStates[army.TerritoryID]
		if territoryState.Infrastructures == nil {
			controlled = army.TerritoryID
		}
	}
	free := freeTerritory(t, game.State)
	var withInfra models.TerritoryID
	for id, territoryState := range game.State.TerritoryStates {
		if territoryState.Infrastructures != nil {
			withInfra = id
		}
	}
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddMill, Territory: withInfra}); !errors.Is(err, ErrAdminInfrastructurePresent) {
		t.Fatalf("infrastructure present: %v", err)
	}
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddMill, Territory: free}); !errors.Is(err, ErrAdminTerritoryUncontrolled) {
		t.Fatalf("uncontrolled: %v", err)
	}
	if controlled == "" {
		t.Skip("every controlled territory already holds an infrastructure")
	}
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddMill, Territory: controlled, DryRun: true}); err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddMill, Territory: controlled}); err != nil {
		t.Fatalf("apply: %v", err)
	}
	updated, _ := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	if err := updated.State.Validate(); err != nil {
		t.Fatalf("state invalid: %v", err)
	}
	infraID := updated.State.TerritoryStates[controlled].Infrastructures
	if infraID == nil {
		t.Fatal("no infrastructure recorded on the territory")
	}
	for _, infrastructure := range updated.State.Infrastructures {
		if infrastructure.ID == *infraID && (infrastructure.Type != models.InfraTypeMill || infrastructure.Level != models.InfraTypeMill.MinLevel()) {
			t.Fatalf("infrastructure = %+v", infrastructure)
		}
	}
}

func TestAdminRepairedGameStillResolves(t *testing.T) {
	gameStore, game := newAdminGame(t)
	ctx := context.Background()
	territory := freeTerritory(t, game.State)
	player := game.State.Players[0].ID
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddTroops, Territory: territory, Player: player, Troops: 2}); err != nil {
		t.Fatal(err)
	}
	for _, slot := range game.Players {
		if _, err := gameStore.Submit(ctx, Actor{ID: string(slot.ID)}, game.ID, SubmitRequest{}); err != nil {
			t.Fatalf("submit %s: %v", slot.ID, err)
		}
	}
	after, err := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	if err != nil || after.State.Turn != game.State.Turn+1 {
		t.Fatalf("turn = %d, %v; the repaired game did not resolve", after.State.Turn, err)
	}
}

func TestAdminDisableInvitation(t *testing.T) {
	gameStore := newTestStore(t)
	ctx := context.Background()
	created, err := gameStore.CreateWithInvitation(ctx, Actor{ID: "alice"}, CreateRequest{
		Players: []engine.PlayerInit{{}, {}, {}}, StrictMembership: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	code := created.Invitation.Code
	dry, err := gameStore.AdminDisableInvitations(ctx, adminActor, created.Snapshot.ID, true)
	if err != nil || dry.Applied || dry.Changes[0].Before != "1" {
		t.Fatalf("dry run = %+v, %v", dry, err)
	}
	if _, err := gameStore.invitations.LookupInvitation(ctx, code); err != nil {
		t.Fatalf("dry run disabled the code: %v", err)
	}
	if _, err := gameStore.AdminDisableInvitations(ctx, adminActor, created.Snapshot.ID, false); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if _, err := gameStore.invitations.LookupInvitation(ctx, code); !errors.Is(err, ErrInvitationInactive) {
		t.Fatalf("lookup after disable = %v, want inactive", err)
	}
	if _, err := gameStore.Join(ctx, Actor{ID: "bob"}, created.Snapshot.ID, code, JoinOptions{}); err == nil {
		t.Fatal("a disabled code still admits a player")
	}
}

func TestAdminAddResources(t *testing.T) {
	gameStore, game := newAdminGame(t)
	ctx := context.Background()
	territory := game.State.Armies[0].TerritoryID
	before := game.State.TerritoryStates[territory].Resources
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddResources, Territory: territory, Resources: 0}); !errors.Is(err, ErrInvalidAdminRequest) {
		t.Fatalf("zero: %v", err)
	}
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddResources, Territory: freeTerritory(t, game.State), Resources: 2}); !errors.Is(err, ErrAdminTerritoryUncontrolled) {
		t.Fatalf("uncontrolled: %v", err)
	}
	dry, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddResources, Territory: territory, Resources: 5, DryRun: true})
	if err != nil || dry.Applied {
		t.Fatalf("dry run = %+v, %v", dry, err)
	}
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddResources, Territory: territory, Resources: 5}); err != nil {
		t.Fatal(err)
	}
	updated, _ := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	if got := updated.State.TerritoryStates[territory].Resources; got != before+5 {
		t.Fatalf("resources = %d, want %d", got, before+5)
	}
}

func TestAdminAddNeutralTroops(t *testing.T) {
	gameStore, game := newAdminGame(t)
	ctx := context.Background()
	territory := freeTerritory(t, game.State)
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddTroops, Territory: territory, Player: models.NeutralPlayerID, Troops: 4}); err != nil {
		t.Fatalf("neutral troops: %v", err)
	}
	updated, _ := gameStore.Get(ctx, Actor{ID: "P1"}, game.ID)
	if err := updated.State.Validate(); err != nil {
		t.Fatal(err)
	}
	id := updated.State.TerritoryStates[territory].Army
	for _, army := range updated.State.Armies {
		if id != nil && army.ID == *id && (army.OwnerID != models.NeutralPlayerID || army.Size != 4) {
			t.Fatalf("army = %+v", army)
		}
	}
	// A house cannot pile troops onto a neutral army.
	if _, err := gameStore.Admin(ctx, adminActor, game.ID, AdminRequest{Action: AdminAddTroops, Territory: territory, Player: game.State.Players[0].ID, Troops: 1}); !errors.Is(err, ErrAdminTerritoryOccupied) {
		t.Fatalf("house on neutral army: %v", err)
	}
}

func TestAdminRefusesAnActionThatDoesNotRepairTheState(t *testing.T) {
	gameStore, game := newAdminGame(t)
	if _, err := gameStore.Admin(context.Background(), adminActor, game.ID, AdminRequest{Action: AdminDisableInvitation}); !errors.Is(err, ErrInvalidAdminRequest) {
		t.Fatalf("err = %v, want ErrInvalidAdminRequest", err)
	}
	if _, err := gameStore.AdminDisableInvitations(context.Background(), Actor{ID: "P1"}, game.ID, true); !errors.Is(err, ErrNotAdmin) {
		t.Fatalf("non-admin err = %v, want ErrNotAdmin", err)
	}
}
