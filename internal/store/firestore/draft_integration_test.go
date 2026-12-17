//go:build integration

package firestorestore

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"

	cloudfirestore "cloud.google.com/go/firestore"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

func newDraftTestStore(t *testing.T) (*FirestoreStore, *cloudfirestore.Client) {
	t.Helper()
	if os.Getenv("FIRESTORE_EMULATOR_HOST") == "" {
		t.Skip("FIRESTORE_EMULATOR_HOST is not configured")
	}
	projectID := os.Getenv("FIREBASE_PROJECT_ID")
	if projectID == "" {
		projectID = "crown-and-borough-integration"
	}
	assets, err := assetgen.Load("../../../assets")
	if err != nil {
		t.Fatalf("load assets: %v", err)
	}
	balance, err := assetgen.LoadBalance("../../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	client, err := cloudfirestore.NewClient(context.Background(), projectID)
	if err != nil {
		t.Fatalf("create emulator client: %v", err)
	}
	t.Cleanup(func() { client.Close() })
	return NewWithClient(balance, assets, Options{Client: client, StrictMembership: true}), client
}

// startDraftGame starts a two-house game for the accounts of one test only:
// other integration tests count the games of "alice" and "bob".
func startDraftGame(t *testing.T, gameStore *FirestoreStore, name, creatorID, guestID string) store.GameSnapshot {
	t.Helper()
	ctx := context.Background()
	creator := store.Actor{ID: creatorID}
	created, err := gameStore.CreateWithInvitation(ctx, creator, store.CreateRequest{
		Name:    name,
		Seed:    "firestore-" + creatorID,
		Players: []engine.PlayerInit{{Name: "Alice"}, {Name: "Bob"}},
	})
	if err != nil {
		t.Fatalf("create game: %v", err)
	}
	if _, err := gameStore.ConfirmLobby(ctx, creator, created.Snapshot.ID); err != nil {
		t.Fatalf("confirm creator: %v", err)
	}
	joined, err := gameStore.Join(ctx, store.Actor{ID: guestID}, created.Snapshot.ID, created.Invitation.Code, store.JoinOptions{})
	if err != nil {
		t.Fatalf("join game: %v", err)
	}
	return joined.Snapshot
}

func nameLocked(snapshot store.GameSnapshot, actorID string) bool {
	for _, player := range snapshot.Players {
		if player.ActorID == actorID {
			return player.NameLocked
		}
	}
	return false
}

func TestFirestoreStoreDraftsSealAndBreakTheSeal(t *testing.T) {
	ctx := context.Background()
	gameStore, client := newDraftTestStore(t)
	alice := store.Actor{ID: "draft-alice"}
	id := startDraftGame(t, gameStore, "Drafts", "draft-alice", "draft-bob").ID

	draft, err := gameStore.Submit(ctx, alice, id, store.SubmitRequest{Status: store.OrdersDraft})
	if err != nil {
		t.Fatalf("save draft: %v", err)
	}
	if draft.Status != "draft" || len(draft.Snapshot.Submissions) != 0 || !draft.Snapshot.Drafted[draft.Player] {
		t.Fatalf("draft = status %q submissions %d drafted %v", draft.Status, len(draft.Snapshot.Submissions), draft.Snapshot.Drafted)
	}
	if got := draft.Snapshot.OrdersStatusOf(draft.Player); got != store.OrdersDraft {
		t.Fatalf("status of the drafting house = %q", got)
	}
	if nameLocked(draft.Snapshot, "draft-alice") {
		t.Fatal("a draft must not lock the house name")
	}
	mine, err := gameStore.MySubmission(ctx, alice, id)
	if err != nil || mine.Status != store.OrdersDraft {
		t.Fatalf("my submission = %#v, %v", mine, err)
	}
	// Bob never sees Alice's draft content, only her status.
	if bobs, err := gameStore.MySubmission(ctx, store.Actor{ID: "draft-bob"}, id); err != nil || bobs.Status != store.OrdersPending {
		t.Fatalf("Bob's submission = %#v, %v", bobs, err)
	}

	sealed, err := gameStore.Submit(ctx, alice, id, store.SubmitRequest{})
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	if sealed.Status != "pending" || len(sealed.Snapshot.Submissions) != 1 || sealed.Snapshot.Drafted[sealed.Player] || !nameLocked(sealed.Snapshot, "draft-alice") {
		t.Fatalf("sealed = status %q submissions %d drafted %v", sealed.Status, len(sealed.Snapshot.Submissions), sealed.Snapshot.Drafted)
	}
	// A document written before drafts existed has no status: it is sealed.
	document, err := submissionCollection(client, id, sealed.Snapshot.State.Turn).Doc("draft-alice").Get(ctx)
	if err != nil {
		t.Fatalf("read submission document: %v", err)
	}
	if status, _ := document.DataAt("status"); status != nil {
		t.Fatalf("a sealed document carries status %v, want none", status)
	}

	broken, err := gameStore.Submit(ctx, alice, id, store.SubmitRequest{Status: store.OrdersDraft, ExpectedRevision: sealed.Snapshot.Revision})
	if err != nil {
		t.Fatalf("break the seal: %v", err)
	}
	if broken.Status != "draft" || len(broken.Snapshot.Submissions) != 0 || !broken.Snapshot.Drafted[broken.Player] {
		t.Fatalf("broken = status %q submissions %d drafted %v", broken.Status, len(broken.Snapshot.Submissions), broken.Snapshot.Drafted)
	}
	if nameLocked(broken.Snapshot, "draft-alice") {
		t.Fatal("breaking the first seal must give the house name back")
	}
}

func TestFirestoreStoreHostResolveSealsDraftsAndClearsThem(t *testing.T) {
	ctx := context.Background()
	gameStore, _ := newDraftTestStore(t)
	alice := store.Actor{ID: "resolve-alice"}
	id := startDraftGame(t, gameStore, "Host resolve", "resolve-alice", "resolve-bob").ID
	for _, actor := range []store.Actor{alice, {ID: "resolve-bob"}} {
		if _, err := gameStore.Submit(ctx, actor, id, store.SubmitRequest{Status: store.OrdersDraft}); err != nil {
			t.Fatalf("draft %s: %v", actor.ID, err)
		}
	}
	resolved, err := gameStore.Resolve(ctx, alice, id)
	if err != nil {
		t.Fatalf("host resolve: %v", err)
	}
	if resolved.Status != "resolved" || resolved.Snapshot.State.Turn != 2 || len(resolved.Submitted) != 2 {
		t.Fatalf("resolved = status %q turn %d submitted %v", resolved.Status, resolved.Snapshot.State.Turn, resolved.Submitted)
	}
	if len(resolved.Snapshot.Drafted) != 0 {
		t.Fatalf("drafts survive the resolution: %v", resolved.Snapshot.Drafted)
	}
	// The resolution appends the header of its report to the game document.
	headers, err := gameStore.ReportHeaders(ctx, alice, id)
	if err != nil || len(headers) != 1 || headers[0].Turn != 1 {
		t.Fatalf("headers after the resolution = %+v, %v, want turn 1 only", headers, err)
	}
	if record, _, err := gameStore.Report(ctx, alice, id, 0); err != nil || record.Report.Header.Turn != 1 {
		t.Fatalf("report 0 = turn %d, %v", record.Report.Header.Turn, err)
	}
	for _, actor := range []string{"resolve-alice", "resolve-bob"} {
		if !nameLocked(resolved.Snapshot, actor) {
			t.Fatalf("the house of %s was sealed by the host: its name must be locked", actor)
		}
		mine, err := gameStore.MySubmission(ctx, store.Actor{ID: actor}, id)
		if err != nil || mine.Status != store.OrdersPending || mine.Turn != 2 {
			t.Fatalf("%s next turn = %#v, %v", actor, mine, err)
		}
	}
}

// seedReports writes a report document for each turn and the matching headers
// on the game document, as the resolution transaction does.
func seedReports(t *testing.T, client *cloudfirestore.Client, id store.GameID, turns []int) {
	t.Helper()
	ctx := context.Background()
	headers := make([]models.CalendarPosition, 0, len(turns))
	for _, turn := range turns {
		header := models.CalendarPosition{Turn: turn, CalendarTurn: turn, Year: 1, Season: models.SeasonSpring}
		report := map[string]interface{}{"header": map[string]interface{}{"turn": turn}}
		if _, err := reportCollection(client, id).Doc(strconv.Itoa(turn)).Set(ctx, reportDocument{
			SchemaVersion: schemaVersion, GameID: id, Turn: turn, Report: report,
		}); err != nil {
			t.Fatalf("seed report %d: %v", turn, err)
		}
		headers = append(headers, header)
	}
	if _, err := gameRef(client, id).Update(ctx, []cloudfirestore.Update{{Path: "reportHeaders", Value: headers}}); err != nil {
		t.Fatalf("seed report headers: %v", err)
	}
}

// A game keeps every report: one document per turn, none pruned. A report is
// read alone from its document, the list reads only the game document.
func TestFirestoreStoreKeepsEveryReport(t *testing.T) {
	gameStore, client := newDraftTestStore(t)
	ctx := context.Background()
	snapshot := startDraftGame(t, gameStore, "Long game", "reports-alice", "reports-bob")
	const turns = 70
	numbers := make([]int, turns)
	for index := range numbers {
		numbers[index] = index + 1
	}
	seedReports(t, client, snapshot.ID, numbers)
	actor := store.Actor{ID: "reports-alice"}
	headers, err := gameStore.ReportHeaders(ctx, actor, snapshot.ID)
	if err != nil {
		t.Fatalf("read report headers: %v", err)
	}
	if len(headers) != turns {
		t.Fatalf("headers = %d, want %d", len(headers), turns)
	}
	for index, header := range headers {
		if header.Turn != index+1 {
			t.Fatalf("header %d is turn %d, want %d", index, header.Turn, index+1)
		}
	}
	record, viewer, err := gameStore.Report(ctx, actor, snapshot.ID, turns-1)
	if err != nil || record.Report.Header.Turn != turns || viewer == "" {
		t.Fatalf("last report = %+v, %q, %v", record.Report.Header, viewer, err)
	}
	if _, _, err := gameStore.Report(ctx, actor, snapshot.ID, turns); !errors.Is(err, store.ErrInvalidReport) {
		t.Fatalf("report past the end = %v, want ErrInvalidReport", err)
	}
	if _, _, err := gameStore.Report(ctx, store.Actor{ID: "outsider"}, snapshot.ID, 0); !errors.Is(err, store.ErrNotMember) {
		t.Fatalf("outsider = %v, want ErrNotMember", err)
	}
	full, err := gameStore.Get(ctx, actor, snapshot.ID)
	if err != nil || len(full.Reports) != turns {
		t.Fatalf("snapshot reports = %d, %v, want %d", len(full.Reports), err, turns)
	}
	meta, err := gameStore.ChronicleMeta(ctx, actor, snapshot.ID)
	if err != nil || meta.Reports != turns || meta.Viewer == "" || meta.Status != store.StatusPlaying {
		t.Fatalf("chronicle meta = %+v, %v", meta, err)
	}
	chronicle, err := gameStore.Chronicle(ctx, actor, snapshot.ID, meta)
	if err != nil || len(chronicle.Reports) != turns || len(chronicle.State.Regions) != 0 {
		t.Fatalf("chronicle = %d reports, state %+v, %v", len(chronicle.Reports), chronicle.State, err)
	}
	if _, err := gameStore.ChronicleMeta(ctx, store.Actor{ID: "outsider"}, snapshot.ID); !errors.Is(err, store.ErrNotMember) {
		t.Fatalf("outsider chronicle meta = %v, want ErrNotMember", err)
	}
}

// The report of index i is the document of the turn of the i-th header, not of
// turn i+1: a history with gaps or not starting at turn 1 still reads right.
func TestFirestoreStoreReportsFollowTheStoredHeaders(t *testing.T) {
	gameStore, client := newDraftTestStore(t)
	ctx := context.Background()
	snapshot := startDraftGame(t, gameStore, "Gapped game", "gap-alice", "gap-bob")
	seedReports(t, client, snapshot.ID, []int{3, 7, 9})
	actor := store.Actor{ID: "gap-alice"}
	headers, err := gameStore.ReportHeaders(ctx, actor, snapshot.ID)
	if err != nil || len(headers) != 3 || headers[0].Turn != 3 || headers[2].Turn != 9 {
		t.Fatalf("headers = %+v, %v", headers, err)
	}
	for index, want := range []int{3, 7, 9} {
		record, _, err := gameStore.Report(ctx, actor, snapshot.ID, index)
		if err != nil || record.Report.Header.Turn != want {
			t.Fatalf("report %d = turn %d, %v, want turn %d", index, record.Report.Header.Turn, err, want)
		}
	}
	if _, _, err := gameStore.Report(ctx, actor, snapshot.ID, 3); !errors.Is(err, store.ErrInvalidReport) {
		t.Fatalf("report past the headers = %v, want ErrInvalidReport", err)
	}
}
