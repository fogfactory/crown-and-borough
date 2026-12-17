package firestorestore

import (
	"context"
	"errors"
	"fmt"
	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	cloudfirestore "cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"

	"github.com/fogfactory/crown-and-borough/internal/api"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/engine/mapgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

func (s *FirestoreStore) Create(ctx context.Context, actor store.Actor, request store.CreateRequest) (store.GameSnapshot, error) {
	if err := s.requireClient(); err != nil {
		return store.GameSnapshot{}, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()

	// Reuse the established game initialization semantics. This temporary
	// memory store never becomes the source of truth; it only constructs the
	// deterministic initial state and slot assignments before the batch write.
	initializer := store.NewMemoryStoreWithOptions(s.balance, s.assets, store.MemoryStoreOptions{
		PrivacyTracker:   s.privacyTracker,
		StrictMembership: s.strictMembership,
		Now:              s.now,
	})
	snapshot, err := initializer.Create(operationContext, actor, request)
	if err != nil {
		return store.GameSnapshot{}, err
	}
	createdAt := s.now().UTC()
	if err := s.writeInitialGame(operationContext, snapshot, createdAt); err != nil {
		return store.GameSnapshot{}, wrapOperation("create game", err)
	}
	return snapshot, nil
}

// CreateWithInvitation is used by the HTTP handler when the adapter supports
// invitations. The game is removed if invitation creation fails, avoiding a
// game that its creator cannot share.
func (s *FirestoreStore) CreateWithInvitation(ctx context.Context, actor store.Actor, request store.CreateRequest) (store.GameCreation, error) {
	snapshot, err := s.Create(ctx, actor, request)
	if err != nil {
		return store.GameCreation{}, err
	}
	invitation, err := s.CreateInvitation(ctx, actor, snapshot.ID)
	if err != nil {
		if cleanupErr := s.deleteGame(ctx, snapshot.ID); cleanupErr != nil {
			return store.GameCreation{}, errors.Join(err, fmt.Errorf("cleanup game after invitation failure: %w", cleanupErr))
		}
		return store.GameCreation{}, err
	}
	return store.GameCreation{Snapshot: snapshot, Invitation: invitation}, nil
}

func (s *FirestoreStore) writeInitialGame(ctx context.Context, snapshot store.GameSnapshot, createdAt time.Time) error {
	if !snapshot.Started() {
		// A lobby: only the game document exists until the last slot is taken.
		if _, err := gameRef(s.client, snapshot.ID).Create(ctx, gameDocumentFromSnapshot(snapshot, createdAt, createdAt)); err != nil {
			return err
		}
		s.recordWrites(1)
		return nil
	}
	state, err := jsonMap(snapshot.State)
	if err != nil {
		return err
	}
	mapData, err := jsonString(snapshot.Map)
	if err != nil {
		return err
	}
	game := gameDocumentFromSnapshot(snapshot, createdAt, createdAt)
	canonical := canonicalDocument{
		SchemaVersion: schemaVersion,
		ID:            snapshot.ID,
		Seed:          snapshot.Seed,
		Turn:          snapshot.State.Turn,
		Revision:      int64(snapshot.Revision),
		State:         state,
		MapJSON:       mapData,
		SubmittedUIDs: []string{},
		UpdatedAt:     createdAt,
	}
	batch := s.client.Batch()
	batch.Set(gameRef(s.client, snapshot.ID), game)
	batch.Set(canonicalRef(s.client, snapshot.ID), canonical)
	forecast := api.ForecastSupply(snapshot.State, s.balance)
	views, err := s.viewProjections(snapshot.ID, game.Players, snapshot.Revision, snapshot.State, forecast, createdAt)
	if err != nil {
		return err
	}
	for _, projection := range views {
		batch.Set(viewRef(s.client, snapshot.ID, projection.actorID), projection.document)
	}
	if snapshot.SpectatorUID != "" {
		observer, observerErr := s.observerDocument(
			snapshot.ID,
			snapshot.SpectatorUID,
			snapshot.Revision,
			snapshot.State,
			forecast,
			createdAt,
			0,
		)
		if observerErr != nil {
			return observerErr
		}
		batch.Set(observerRef(s.client, snapshot.ID, snapshot.SpectatorUID), observer)
	}
	_, err = batch.Commit(ctx)
	if err != nil {
		return err
	}
	observerWrites := 0
	if snapshot.SpectatorUID != "" {
		observerWrites = 1
	}
	s.recordWrites(2 + len(views) + observerWrites)
	s.recordProjectionWrites(len(views) + observerWrites)
	return nil
}

func (s *FirestoreStore) Get(ctx context.Context, actor store.Actor, id store.GameID) (store.GameSnapshot, error) {
	return s.loadSnapshot(ctx, actor, id, true)
}

// State is Get for the projections of the game: an incognito game keeps its
// placement secret until every slot is taken.
func (s *FirestoreStore) State(ctx context.Context, actor store.Actor, id store.GameID) (store.GameSnapshot, error) {
	snapshot, err := s.Get(ctx, actor, id)
	if err != nil {
		return store.GameSnapshot{}, err
	}
	if !snapshot.Started() {
		return store.GameSnapshot{}, store.ErrGameNotStarted
	}
	return snapshot, nil
}

func (s *FirestoreStore) Map(ctx context.Context, actor store.Actor, id store.GameID) (mapgen.MapData, error) {
	snapshot, err := s.State(ctx, actor, id)
	if err != nil {
		return mapgen.MapData{}, err
	}
	return snapshot.Map, nil
}

func (s *FirestoreStore) Supply(ctx context.Context, actor store.Actor, id store.GameID, territoryID models.TerritoryID, special string) (engine.SupplyLine, error) {
	snapshot, err := s.State(ctx, actor, id)
	if err != nil {
		return engine.SupplyLine{}, err
	}
	playerID, _ := snapshot.PlayerFor(actor)
	return engine.FindPlayerSupply(snapshot.State, s.balance, territoryID, playerID, special)
}

func (s *FirestoreStore) TransferSupply(ctx context.Context, actor store.Actor, id store.GameID, sourceID, targetID models.TerritoryID) (engine.TransferLine, error) {
	snapshot, err := s.State(ctx, actor, id)
	if err != nil {
		return engine.TransferLine{}, err
	}
	return engine.FindTransfer(snapshot.State, s.balance, sourceID, targetID)
}

func (s *FirestoreStore) List(ctx context.Context, actor store.Actor) ([]store.GameSnapshot, error) {
	if err := s.requireClient(); err != nil {
		return nil, err
	}
	actorID := strings.TrimSpace(actor.ID)
	if actorID == "" {
		return []store.GameSnapshot{}, nil
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	query := s.client.Collection("games").Where("memberUids", "array-contains", actorID).OrderBy("updatedAt", cloudfirestore.Desc)
	documents := query.Documents(operationContext)
	result := make([]store.GameSnapshot, 0)
	for {
		document, err := documents.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, wrapOperation("list games", err)
		}
		s.recordReads(1)
		game, err := decodeGameDocument(document)
		if err != nil {
			return nil, err
		}
		snapshot, err := s.loadSnapshotWithDocument(operationContext, actor, game, true)
		if err != nil {
			return nil, err
		}
		result = append(result, snapshot)
	}
	return result, nil
}

func (s *FirestoreStore) ListMemberships(ctx context.Context, id store.GameID) ([]store.Membership, error) {
	// This method is a backend-only membership inspection hook. Public handlers
	// use ListActorMemberships, which is constrained to one verified UID.
	if err := s.requireClient(); err != nil {
		return nil, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	document, err := gameRef(s.client, id).Get(operationContext)
	s.recordReads(1)
	if err != nil {
		return nil, mapReadError(err, store.ErrUnknownGame)
	}
	game, err := decodeGameDocument(document)
	if err != nil {
		return nil, err
	}
	result := make([]store.Membership, 0, len(game.Players))
	for _, player := range game.Players {
		if !store.IsAssignedActor(player.ActorID) {
			continue
		}
		result = append(result, store.Membership{GameID: id, UID: player.ActorID, PlayerID: player.ID})
	}
	if game.SpectatorUID != "" {
		result = append(result, store.Membership{GameID: id, UID: game.SpectatorUID, Spectator: true})
	}
	return result, nil
}

func (s *FirestoreStore) ListActorMemberships(ctx context.Context, uid string) ([]store.Membership, error) {
	if err := s.requireClient(); err != nil {
		return nil, err
	}
	uid = strings.TrimSpace(uid)
	if uid == "" {
		return []store.Membership{}, nil
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	documents := s.client.Collection("games").Where("memberUids", "array-contains", uid).Documents(operationContext)
	result := make([]store.Membership, 0)
	for {
		document, err := documents.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, wrapOperation("list memberships", err)
		}
		s.recordReads(1)
		game, err := decodeGameDocument(document)
		if err != nil {
			return nil, err
		}
		for _, player := range game.Players {
			if player.ActorID == uid {
				result = append(result, store.Membership{GameID: game.ID, UID: uid, PlayerID: player.ID})
			}
		}
		if game.SpectatorUID == uid {
			result = append(result, store.Membership{GameID: game.ID, UID: uid, Spectator: true})
		}
	}
	slices.SortFunc(result, func(left, right store.Membership) int {
		return strings.Compare(string(left.GameID), string(right.GameID))
	})
	return result, nil
}

// readGameForReports reads the game document alone (one read) and checks the
// actor takes part in it: the report routes need nothing else of the game.
func (s *FirestoreStore) readGameForReports(ctx context.Context, actor store.Actor, id store.GameID) (gameDocument, models.PlayerID, error) {
	snapshot, err := gameRef(s.client, id).Get(ctx)
	s.recordReads(1)
	if err != nil {
		return gameDocument{}, "", mapReadError(err, store.ErrUnknownGame)
	}
	game, err := decodeGameDocument(snapshot)
	if err != nil {
		return gameDocument{}, "", err
	}
	if playerID, ok := playerIDForActor(game, actor); ok {
		return game, playerID, nil
	}
	if store.IsSpectator(game.SpectatorUID, actor) {
		return game, models.SpectatorViewer, nil
	}
	return gameDocument{}, "", store.ErrNotMember
}

// inOperation runs fn on the context bounded by the operation deadline, once
// the client is known to be configured.
func (s *FirestoreStore) inOperation(ctx context.Context, fn func(context.Context) error) error {
	if err := s.requireClient(); err != nil {
		return err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	return fn(operationContext)
}

// inReportGame is inOperation for the routes that start from the game
// document (see readGameForReports): fn gets it with the actor's identity.
func (s *FirestoreStore) inReportGame(ctx context.Context, actor store.Actor, id store.GameID, fn func(context.Context, gameDocument, models.PlayerID) error) error {
	return s.inOperation(ctx, func(operationContext context.Context) error {
		game, viewer, err := s.readGameForReports(operationContext, actor, id)
		if err != nil {
			return err
		}
		return fn(operationContext, game, viewer)
	})
}

// ReportHeaders reads the game document alone: the headers of the reports are
// kept on it, so the list costs one read whatever the number of reports.
func (s *FirestoreStore) ReportHeaders(ctx context.Context, actor store.Actor, id store.GameID) ([]models.CalendarPosition, error) {
	var headers []models.CalendarPosition
	err := s.inReportGame(ctx, actor, id, func(_ context.Context, game gameDocument, _ models.PlayerID) error {
		headers = append([]models.CalendarPosition{}, game.ReportHeaders...)
		return nil
	})
	return headers, err
}

// Report reads the game document and the one report document asked for. The
// range check is made on the headers of the game document, and the document of
// the report is the one keyed by the turn of its header: the collection is
// never listed, and the turns need not be contiguous.
func (s *FirestoreStore) Report(ctx context.Context, actor store.Actor, id store.GameID, index int) (store.ReportRecord, models.PlayerID, error) {
	var record store.ReportRecord
	var viewer models.PlayerID
	err := s.inReportGame(ctx, actor, id, func(operationContext context.Context, game gameDocument, player models.PlayerID) error {
		if index < 0 || index >= len(game.ReportHeaders) {
			return store.ErrInvalidReport
		}
		snapshot, err := reportCollection(s.client, id).Doc(strconv.Itoa(game.ReportHeaders[index].Turn)).Get(operationContext)
		s.recordReads(1)
		if err != nil {
			return mapReadError(err, ErrInconsistentGame)
		}
		if record, err = decodeReportRecord(snapshot); err != nil {
			return err
		}
		viewer = player
		return nil
	})
	return record, viewer, err
}

// ChronicleMeta is read from the game document alone.
func (s *FirestoreStore) ChronicleMeta(ctx context.Context, actor store.Actor, id store.GameID) (store.ChronicleMeta, error) {
	var meta store.ChronicleMeta
	err := s.inReportGame(ctx, actor, id, func(_ context.Context, game gameDocument, viewer models.PlayerID) error {
		meta = store.ChronicleMeta{Viewer: viewer, Status: game.Status, Reports: len(game.ReportHeaders), Revision: store.Revision(game.Revision)}
		return nil
	})
	return meta, err
}

// Chronicle reads every report document, plus the canonical document once the
// game is finished (a running game's chronicle reads nothing of its state).
// The game document is not read again: meta, which admitted the actor, says
// what to read. The submissions, the views and the map are never read.
func (s *FirestoreStore) Chronicle(ctx context.Context, _ store.Actor, id store.GameID, meta store.ChronicleMeta) (store.ChronicleSource, error) {
	source := store.ChronicleSource{ID: id, Status: meta.Status, Reports: []store.ReportRecord{}}
	err := s.inOperation(ctx, func(operationContext context.Context) error {
		if meta.Reports > 0 {
			reports, err := s.readReports(operationContext, id)
			if err != nil {
				return err
			}
			source.Reports = reports
		}
		if meta.Status != store.StatusFinished {
			return nil
		}
		canonicalSnapshot, err := canonicalRef(s.client, id).Get(operationContext)
		s.recordReads(1)
		if err != nil {
			return mapReadError(err, ErrInconsistentGame)
		}
		canonical, err := decodeCanonicalDocument(canonicalSnapshot)
		if err != nil {
			return err
		}
		// Only what the chronicle reads of the state is decoded.
		if err := decodeJSONMap(canonical.State, &source.State); err != nil {
			return fmt.Errorf("decode state for %s: %w", id, err)
		}
		return nil
	})
	return source, err
}

// decodeReportRecord reads a report document in full.
func decodeReportRecord(snapshot *cloudfirestore.DocumentSnapshot) (store.ReportRecord, error) {
	document, err := decodeReportDocument(snapshot)
	if err != nil {
		return store.ReportRecord{}, err
	}
	var report engine.TurnReport
	if err := decodeJSONMap(document.Report, &report); err != nil {
		return store.ReportRecord{}, err
	}
	var privacy *models.PrivacyMeta
	if document.Privacy != nil {
		privacy = &models.PrivacyMeta{}
		if err := decodeJSONMap(document.Privacy, privacy); err != nil {
			return store.ReportRecord{}, err
		}
	}
	return store.ReportRecord{Report: report, Privacy: privacy}, nil
}

func (s *FirestoreStore) MySubmission(ctx context.Context, actor store.Actor, id store.GameID) (store.PlayerSubmission, error) {
	if err := s.requireClient(); err != nil {
		return store.PlayerSubmission{}, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	document, err := gameRef(s.client, id).Get(operationContext)
	s.recordReads(1)
	if err != nil {
		return store.PlayerSubmission{}, mapReadError(err, store.ErrUnknownGame)
	}
	game, err := decodeGameDocument(document)
	if err != nil {
		return store.PlayerSubmission{}, err
	}
	_, member := playerIDForActor(game, actor)
	if !member {
		return store.PlayerSubmission{}, store.ErrNotMember
	}
	if game.Phase == store.PhaseLobby {
		return store.PlayerSubmission{}, store.ErrGameNotStarted
	}
	actorID := strings.TrimSpace(actor.ID)
	submissionSnapshot, err := submissionCollection(s.client, id, game.Turn).Doc(actorID).Get(operationContext)
	s.recordReads(1)
	if isCode(err, codes.NotFound) {
		return store.PlayerSubmission{
			Turn:   game.Turn,
			Season: game.Season,
			Status: store.OrdersPending,
		}, nil
	}
	if err != nil {
		return store.PlayerSubmission{}, wrapOperation("read my submission", err)
	}
	subDoc, err := decodeSubmissionDocument(submissionSnapshot)
	if err != nil {
		return store.PlayerSubmission{}, err
	}
	input, err := decodeOrdersJSON(subDoc.OrdersJSON)
	if err != nil {
		return store.PlayerSubmission{}, fmt.Errorf("decode submission %s: %w", submissionSnapshot.Ref.Path, err)
	}
	status := store.OrdersSubmitted
	if subDoc.Status == store.OrdersDraft {
		status = store.OrdersDraft
	}
	return store.PlayerSubmission{
		Turn:   game.Turn,
		Season: game.Season,
		Status: status,
		Orders: input,
	}, nil
}

func (s *FirestoreStore) loadSnapshot(ctx context.Context, actor store.Actor, id store.GameID, requireMember bool) (store.GameSnapshot, error) {
	if err := s.requireClient(); err != nil {
		return store.GameSnapshot{}, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	document, err := gameRef(s.client, id).Get(operationContext)
	s.recordReads(1)
	if err != nil {
		return store.GameSnapshot{}, mapReadError(err, store.ErrUnknownGame)
	}
	game, err := decodeGameDocument(document)
	if err != nil {
		return store.GameSnapshot{}, err
	}
	return s.loadSnapshotWithDocument(operationContext, actor, game, requireMember)
}

func (s *FirestoreStore) loadSnapshotWithDocument(ctx context.Context, actor store.Actor, game gameDocument, requireMember bool) (store.GameSnapshot, error) {
	member := membershipForActor(game, actor)
	if requireMember && !member {
		return store.GameSnapshot{}, store.ErrNotMember
	}
	if game.Phase == store.PhaseLobby {
		return s.lobbySnapshot(ctx, actor, game)
	}
	canonicalSnapshot, err := canonicalRef(s.client, game.ID).Get(ctx)
	s.recordReads(1)
	if err != nil {
		return store.GameSnapshot{}, mapReadError(err, ErrInconsistentGame)
	}
	canonical, err := decodeCanonicalDocument(canonicalSnapshot)
	if err != nil {
		return store.GameSnapshot{}, err
	}
	if canonical.ID != game.ID || canonical.Revision != game.Revision || canonical.Turn != game.Turn {
		return store.GameSnapshot{}, fmt.Errorf("%w: summary and canonical revisions differ for %s", ErrInconsistentGame, game.ID)
	}
	state := &models.GameState{}
	if err := decodeJSONMap(canonical.State, state); err != nil {
		return store.GameSnapshot{}, fmt.Errorf("decode state for %s: %w", game.ID, err)
	}
	if err := state.Validate(); err != nil {
		return store.GameSnapshot{}, fmt.Errorf("%w: state for %s: %v", ErrInconsistentGame, game.ID, err)
	}
	var mapData mapgen.MapData
	if err := decodeJSONString(canonical.MapJSON, &mapData); err != nil {
		return store.GameSnapshot{}, fmt.Errorf("decode map for %s: %w", game.ID, err)
	}
	submissions, drafts, err := s.readSubmissions(ctx, game.ID, game.Turn)
	if err != nil {
		return store.GameSnapshot{}, err
	}
	reports, err := s.readReports(ctx, game.ID)
	if err != nil {
		return store.GameSnapshot{}, err
	}
	snapshot := gameSnapshot(s.balance, game, state, mapData, submissions, reports)
	// Only who holds a draft goes into the snapshot, never its content.
	snapshot.Drafted = make(map[models.PlayerID]bool, len(drafts))
	for playerID := range drafts {
		snapshot.Drafted[playerID] = true
	}
	return snapshot, nil
}

// lobbySnapshot is the snapshot of a game whose lobby is open: its slots and
// the caller's own lobby entry, without state, map or seed. The house name is on
// the game document; the vote and the arms preferences, which are private, take
// one read of the caller's own lobby document, and only for a member: a
// non-member, or the lobby documents of the other members, are never read.
func (s *FirestoreStore) lobbySnapshot(ctx context.Context, actor store.Actor, game gameDocument) (store.GameSnapshot, error) {
	var private store.LobbyEntry
	if _, member := playerIDForActor(game, actor); member {
		document, err := lobbyRef(s.client, game.ID, strings.TrimSpace(actor.ID)).Get(ctx)
		s.recordReads(1)
		if private, err = decodeLobbyEntry(document, err); err != nil {
			return store.GameSnapshot{}, err
		}
	}
	return s.buildLobbySnapshot(actor, game, private), nil
}

// buildLobbySnapshot is lobbySnapshot once the caller's private lobby entry
// (seed ranking and arms preferences) is known.
func (s *FirestoreStore) buildLobbySnapshot(actor store.Actor, game gameDocument, private store.LobbyEntry) store.GameSnapshot {
	snapshot := store.GameSnapshot{
		ID:           game.ID,
		Name:         game.Name,
		YearCount:    game.YearCount,
		Status:       game.Status,
		Phase:        store.PhaseLobby,
		Players:      playerSlots(game.Players),
		Revision:     store.Revision(game.Revision),
		CreatedBy:    game.OwnerUID,
		SpectatorUID: game.SpectatorUID,
		Incognito:    game.Incognito,
		FixedSeed:    game.FixedSeed,

		AwaitingCreator: game.AwaitingCreator,
		Rhythm:          game.Rhythm,
	}
	if _, member := playerIDForActor(game, actor); member {
		view := &store.LobbyView{
			SeedCandidates: []string{},
			SeedRanking:    append([]int{}, private.SeedRanking...),
			HouseName:      game.HouseNames[strings.TrimSpace(actor.ID)],
			Arms:           private.Arms.Normalized(),
		}
		if game.FixedSeed == "" {
			view.SeedCandidates = store.SeedCandidates(game.ID, s.balance.SeedCandidateCount(), s.assets)
		}
		snapshot.Lobby = view
	}
	return snapshot
}

// decodeLobbyEntry reads the private entry of a lobby document fetched with
// err; a missing document is an empty entry.
func decodeLobbyEntry(document *cloudfirestore.DocumentSnapshot, err error) (store.LobbyEntry, error) {
	if isCode(err, codes.NotFound) {
		return store.LobbyEntry{}, nil
	}
	if err != nil {
		return store.LobbyEntry{}, wrapOperation("read lobby entry", err)
	}
	var entry lobbyDocument
	if err := document.DataTo(&entry); err != nil {
		return store.LobbyEntry{}, fmt.Errorf("decode lobby entry: %w", err)
	}
	return entry.lobbyEntry(), nil
}

// readSubmissions reads the orders of a turn: the sealed ones and the drafts.
func (s *FirestoreStore) readSubmissions(ctx context.Context, id store.GameID, turn int) (sealed, drafts map[models.PlayerID]engine.OrdersInput, err error) {
	return s.collectSubmissions(submissionCollection(s.client, id, turn).Documents(ctx))
}

// collectSubmissions decodes the submission documents of documents (which it
// stops) and sorts them into sealed orders and drafts.
func (s *FirestoreStore) collectSubmissions(documents *cloudfirestore.DocumentIterator) (sealed, drafts map[models.PlayerID]engine.OrdersInput, err error) {
	sealed = make(map[models.PlayerID]engine.OrdersInput)
	drafts = make(map[models.PlayerID]engine.OrdersInput)
	defer documents.Stop()
	for {
		snapshot, err := documents.Next()
		if err == iterator.Done {
			return sealed, drafts, nil
		}
		if err != nil {
			return nil, nil, wrapOperation("read submissions", err)
		}
		s.recordReads(1)
		document, err := decodeSubmissionDocument(snapshot)
		if err != nil {
			return nil, nil, err
		}
		input, err := decodeOrdersJSON(document.OrdersJSON)
		if err != nil {
			return nil, nil, fmt.Errorf("decode submission %s: %w", snapshot.Ref.Path, err)
		}
		if document.Status == store.OrdersDraft {
			drafts[models.PlayerID(document.PlayerID)] = input
			continue
		}
		sealed[models.PlayerID(document.PlayerID)] = input
	}
}

func (s *FirestoreStore) readReports(ctx context.Context, id store.GameID) ([]store.ReportRecord, error) {
	documents := reportCollection(s.client, id).OrderBy("turn", cloudfirestore.Asc).Documents(ctx)
	records := make([]store.ReportRecord, 0)
	for {
		snapshot, err := documents.Next()
		if err == iterator.Done {
			return records, nil
		}
		if err != nil {
			return nil, wrapOperation("read reports", err)
		}
		s.recordReads(1)
		record, err := decodeReportRecord(snapshot)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}
}

func (s *FirestoreStore) viewDocument(id store.GameID, uid string, playerID models.PlayerID, revision store.Revision, state *models.GameState, forecast api.SupplyForecast, updatedAt time.Time) (viewDocument, error) {
	view := api.ProjectStateForPlayerWith(state, playerID, s.balance, forecast)
	stateMap, err := jsonMap(view)
	if err != nil {
		return viewDocument{}, err
	}
	return viewDocument{
		SchemaVersion: schemaVersion,
		GameID:        id,
		UID:           uid,
		Revision:      int64(revision),
		Turn:          state.Turn,
		Season:        state.Season,
		State:         stateMap,
		UpdatedAt:     updatedAt,
	}, nil
}

func (s *FirestoreStore) observerDocument(
	id store.GameID,
	uid string,
	revision store.Revision,
	state *models.GameState,
	forecast api.SupplyForecast,
	updatedAt time.Time,
	latestReportTurn int,
) (observerDocument, error) {
	view := api.ProjectStateForPlayerWith(state, models.SpectatorViewer, s.balance, forecast)
	stateMap, err := jsonMap(view)
	if err != nil {
		return observerDocument{}, err
	}
	return observerDocument{
		SchemaVersion:        schemaVersion,
		GameID:               id,
		UID:                  uid,
		Revision:             int64(revision),
		Turn:                 state.Turn,
		Season:               state.Season,
		State:                stateMap,
		LatestReportTurn:     latestReportTurn,
		LatestReportRevision: int64(revision),
		UpdatedAt:            updatedAt,
	}, nil
}

type viewProjection struct {
	actorID  string
	playerID models.PlayerID
	document viewDocument
}

// viewProjections keeps every assigned actor's private view synchronized with
// one canonical state snapshot (whose supply forecast is computed once by the
// caller and shared by every viewer) while preserving per-player chain visibility.
func (s *FirestoreStore) viewProjections(
	id store.GameID,
	players []playerDocument,
	revision store.Revision,
	state *models.GameState,
	forecast api.SupplyForecast,
	updatedAt time.Time,
) ([]viewProjection, error) {
	views := make([]viewProjection, 0, assignedDocumentPlayerCount(players))
	for _, player := range players {
		if !store.IsAssignedActor(player.ActorID) {
			continue
		}
		document, err := s.viewDocument(id, player.ActorID, player.ID, revision, state, forecast, updatedAt)
		if err != nil {
			return nil, err
		}
		views = append(views, viewProjection{
			actorID:  player.ActorID,
			playerID: player.ID,
			document: document,
		})
	}
	return views, nil
}

func gameDocumentFromSnapshot(snapshot store.GameSnapshot, createdAt, updatedAt time.Time) gameDocument {
	players := make([]playerDocument, len(snapshot.Players))
	memberUIDs := make([]string, 0, len(snapshot.Players))
	for index, player := range snapshot.Players {
		players[index] = playerDocument{ID: player.ID, Name: player.Name, Color: player.Color, ActorID: player.ActorID, AccountName: player.AccountName, NameLocked: player.NameLocked}
		if store.IsAssignedActor(player.ActorID) {
			memberUIDs = append(memberUIDs, player.ActorID)
		}
	}
	if store.IsAssignedActor(snapshot.SpectatorUID) && !slices.Contains(memberUIDs, snapshot.SpectatorUID) {
		memberUIDs = append(memberUIDs, snapshot.SpectatorUID)
	}
	winner := ""
	if snapshot.Winner != nil {
		winner = string(*snapshot.Winner)
	}
	var startedAt *time.Time
	if !snapshot.StartedAt.IsZero() {
		value := snapshot.StartedAt
		startedAt = &value
	}
	var calendar models.CalendarPosition
	submittedUIDs, requiredUIDs := []string{}, []string{}
	if snapshot.Started() {
		calendar = snapshot.State.Calendar()
		submittedUIDs = sortedSubmittedUIDs(snapshot.Submissions, snapshot.Players)
		requiredUIDs = sortedRequiredUIDs(snapshot.State, snapshot.Players)
	}
	document := gameDocument{
		SchemaVersion:   schemaVersion,
		ID:              snapshot.ID,
		Name:            snapshot.Name,
		Seed:            snapshot.Seed,
		OwnerUID:        snapshot.CreatedBy,
		MemberUIDs:      memberUIDs,
		SpectatorUID:    snapshot.SpectatorUID,
		Incognito:       snapshot.Incognito,
		Players:         players,
		Status:          snapshot.Status,
		YearCount:       snapshot.YearCount,
		Scores:          scoreDocuments(snapshot.Scores),
		WinnerUID:       winner,
		SubmittedUIDs:   submittedUIDs,
		RequiredUIDs:    requiredUIDs,
		Phase:           snapshot.Phase,
		FixedSeed:       snapshot.FixedSeed,
		AwaitingCreator: snapshot.AwaitingCreator,
		Rhythm:          snapshot.Rhythm,
		DeadlineAt:      snapshot.TurnDeadline,
		StartedAt:       startedAt,
		Revision:        int64(snapshot.Revision),
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}
	document.setCalendar(calendar)
	return document
}

func gameSnapshot(balance assetgen.Balance, document gameDocument, state *models.GameState, mapData mapgen.MapData, submissions map[models.PlayerID]engine.OrdersInput, reports []store.ReportRecord) store.GameSnapshot {
	players := playerSlots(document.Players)
	var winner *models.PlayerID
	if document.WinnerUID != "" {
		value := models.PlayerID(document.WinnerUID)
		winner = &value
	}
	return store.GameSnapshot{
		ID:        document.ID,
		Name:      document.Name,
		Seed:      document.Seed,
		YearCount: document.YearCount,
		Status:    document.Status,
		Phase:     document.Phase,
		Winner:    winner,
		// Derived from the state, never read from the stored copy, which can
		// predate later changes (e.g. titles granted since).
		Scores:       engine.ComputeScores(state, balance),
		Players:      players,
		Map:          mapData,
		State:        state,
		Submissions:  submissions,
		Reports:      reports,
		Revision:     store.Revision(document.Revision),
		CreatedBy:    document.OwnerUID,
		SpectatorUID: document.SpectatorUID,
		Incognito:    document.Incognito,
		Rhythm:       document.Rhythm,
		TurnDeadline: document.DeadlineAt,
		StartedAt:    startedAtOf(document),
	}
}

// startedAtOf is when the game started, the creation for a document written
// before the anchor was stored.
func startedAtOf(document gameDocument) time.Time {
	if document.StartedAt != nil {
		return *document.StartedAt
	}
	return document.CreatedAt
}

func scoreDocuments(scores map[models.PlayerID]engine.ScoreBreakdown) map[string]engine.ScoreBreakdown {
	result := make(map[string]engine.ScoreBreakdown, len(scores))
	for playerID, score := range scores {
		result[string(playerID)] = score
	}
	return result
}

func sortedSubmittedUIDs(submissions map[models.PlayerID]engine.OrdersInput, players []store.PlayerSlot) []string {
	result := make([]string, 0, len(submissions))
	for _, player := range players {
		if _, ok := submissions[player.ID]; ok && store.IsAssignedActor(player.ActorID) {
			result = append(result, player.ActorID)
		}
	}
	sort.Strings(result)
	return result
}

// sortedRequiredUIDs lists the actor UIDs of players the current turn is
// waiting on (see engine.RequiredPlayers), independent of whether they have
// already submitted. It is recomputed at every turn boundary (game creation,
// resolution) and stored on the game document so realtime listeners can tell
// a player with nothing to submit from one still being awaited.
func sortedRequiredUIDs(state *models.GameState, players []store.PlayerSlot) []string {
	result := make([]string, 0, len(players))
	required := engine.RequiredPlayers(state)
	for _, player := range players {
		if required[player.ID] && store.IsAssignedActor(player.ActorID) {
			result = append(result, player.ActorID)
		}
	}
	sort.Strings(result)
	return result
}

func playerSlots(documents []playerDocument) []store.PlayerSlot {
	players := make([]store.PlayerSlot, len(documents))
	for index, player := range documents {
		players[index] = store.PlayerSlot{ID: player.ID, Name: player.Name, Color: player.Color, ActorID: player.ActorID, AccountName: player.AccountName, NameLocked: player.NameLocked}
	}
	return players
}

func assignedDocumentPlayerCount(players []playerDocument) int {
	count := 0
	for _, player := range players {
		if store.IsAssignedActor(player.ActorID) {
			count++
		}
	}
	return count
}

func playerIDForActor(game gameDocument, actor store.Actor) (models.PlayerID, bool) {
	return store.PlayerForActor(playerSlots(game.Players), actor)
}

func membershipForActor(game gameDocument, actor store.Actor) bool {
	if _, ok := playerIDForActor(game, actor); ok {
		return true
	}
	return store.IsSpectator(game.SpectatorUID, actor)
}

func (s *FirestoreStore) deleteGame(ctx context.Context, id store.GameID) error {
	if err := s.requireClient(); err != nil {
		return err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	root := gameRef(s.client, id)
	snapshot, err := root.Get(operationContext)
	s.recordReads(1)
	if isCode(err, codes.NotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	game, err := decodeGameDocument(snapshot)
	if err != nil {
		return err
	}
	refs := []*cloudfirestore.DocumentRef{
		canonicalRef(s.client, id),
		root,
	}
	collect := func(documents *cloudfirestore.DocumentIterator) error {
		for {
			document, err := documents.Next()
			if err == iterator.Done {
				return nil
			}
			if err != nil {
				return err
			}
			s.recordReads(1)
			refs = append(refs, document.Ref)
		}
	}
	if err := collect(root.Collection("views").Documents(operationContext)); err != nil {
		return err
	}
	if err := collect(root.Collection("observer").Documents(operationContext)); err != nil {
		return err
	}
	if err := collect(lobbyCollection(s.client, id).Documents(operationContext)); err != nil {
		return err
	}
	if err := collect(reportCollection(s.client, id).Documents(operationContext)); err != nil {
		return err
	}
	if err := collect(submissionCollection(s.client, id, game.Turn).Documents(operationContext)); err != nil {
		return err
	}
	for _, player := range game.Players {
		if !store.IsAssignedActor(player.ActorID) {
			continue
		}
		if err := collect(gameRef(s.client, id).Collection("reports").Doc(player.ActorID).Collection("turns").Documents(operationContext)); err != nil {
			return err
		}
	}
	invitations := s.client.Collection("invitations").Where("gameId", "==", id).Documents(operationContext)
	if err := collect(invitations); err != nil {
		return err
	}
	for start := 0; start < len(refs); start += 450 {
		end := min(start+450, len(refs))
		batch := s.client.Batch()
		for _, ref := range refs[start:end] {
			batch.Delete(ref)
		}
		if _, err := batch.Commit(operationContext); err != nil {
			return err
		}
		s.recordWrites(end - start)
	}
	return nil
}
