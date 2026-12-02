package firestorestore

import (
	"context"
	"sort"
	"time"

	cloudfirestore "cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

var _ store.AdminGameStore = (*FirestoreStore)(nil)

// adminLogDocument is one applied repair, in games/{id}/adminLog. It is an
// addition to the schema: no existing document changes, so it needs no schema
// version bump, and the security rules keep clients out of it.
type adminLogDocument struct {
	SchemaVersion  int                   `firestore:"schemaVersion"`
	At             time.Time             `firestore:"at"`
	ActorUID       string                `firestore:"actorUid"`
	ActorEmail     string                `firestore:"actorEmail,omitempty"`
	Action         store.AdminAction     `firestore:"action"`
	Territory      string                `firestore:"territory,omitempty"`
	Player         string                `firestore:"player,omitempty"`
	Troops         int                   `firestore:"troops,omitempty"`
	Resources      int                   `firestore:"resources,omitempty"`
	Changes        []adminChangeDocument `firestore:"changes"`
	RevisionBefore int64                 `firestore:"revisionBefore"`
	RevisionAfter  int64                 `firestore:"revisionAfter"`
}

type adminChangeDocument struct {
	Subject string `firestore:"subject"`
	Field   string `firestore:"field"`
	Before  string `firestore:"before"`
	After   string `firestore:"after"`
}

func adminLogCollection(client *cloudfirestore.Client, id store.GameID) *cloudfirestore.CollectionRef {
	return gameRef(client, id).Collection("adminLog")
}

func newAdminLogDocument(actor store.Actor, request store.AdminRequest, changes []store.AdminChange, before, after int64, at time.Time) adminLogDocument {
	documents := make([]adminChangeDocument, len(changes))
	for index, change := range changes {
		documents[index] = adminChangeDocument(change)
	}
	return adminLogDocument{
		SchemaVersion:  schemaVersion,
		At:             at,
		ActorUID:       actor.ID,
		ActorEmail:     actor.Email,
		Action:         request.Action,
		Territory:      string(request.Territory),
		Player:         string(request.Player),
		Troops:         request.Troops,
		Resources:      request.Resources,
		Changes:        documents,
		RevisionBefore: before,
		RevisionAfter:  after,
	}
}

// Admin applies, or with DryRun only previews, one repair in a single
// transaction: the game summary, the canonical state, every house's view, the
// observer's and the audit entry change together or not at all.
func (s *FirestoreStore) Admin(ctx context.Context, actor store.Actor, id store.GameID, request store.AdminRequest) (store.AdminResult, error) {
	if err := store.ValidateAdminRequest(actor, request); err != nil {
		return store.AdminResult{}, err
	}
	request = request.Normalized()
	if err := s.requireClient(); err != nil {
		return store.AdminResult{}, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	var result store.AdminResult
	s.recordTransaction()
	err := s.client.RunTransaction(operationContext, func(tx context.Context, transaction *cloudfirestore.Transaction) error {
		result = store.AdminResult{Action: request.Action, DryRun: request.DryRun, Changes: []store.AdminChange{}}
		gameSnapshot, err := transaction.Get(gameRef(s.client, id))
		s.recordReads(1)
		if status.Code(err) == codes.NotFound {
			return store.ErrUnknownGame
		}
		if err != nil {
			return err
		}
		game, err := decodeGameDocument(gameSnapshot)
		if err != nil {
			return err
		}
		if err := store.CheckAdminRepairable(game.Phase, game.Status); err != nil {
			return err
		}
		canonicalSnapshot, err := transaction.Get(canonicalRef(s.client, id))
		s.recordReads(1)
		if err != nil {
			return mapReadError(err, ErrInconsistentGame)
		}
		canonical, err := decodeCanonicalDocument(canonicalSnapshot)
		if err != nil {
			return err
		}
		if canonical.Revision != game.Revision || canonical.Turn != game.Turn {
			return store.ErrRevisionConflict
		}
		if canonical.Resolution != nil && s.now().Before(canonical.Resolution.LeaseUntil) {
			return store.ErrRevisionConflict
		}
		state := &models.GameState{}
		if err := decodeJSONMap(canonical.State, state); err != nil {
			return err
		}
		changes, err := store.PlanAdminRepair(state, s.balance, request, func() (map[models.PlayerID]engine.OrdersInput, error) {
			// A draft only becomes orders if it still validates when the turn
			// is resolved: only the sealed orders are checked.
			sealed, _, err := s.collectSubmissions(transaction.Documents(submissionCollection(s.client, id, game.Turn)))
			return sealed, err
		})
		if err != nil {
			return err
		}
		result.Changes = changes
		result.Revision = store.Revision(game.Revision)
		if request.DryRun {
			return nil
		}
		before := game.Revision
		now := s.now().UTC()
		game.Revision++
		game.UpdatedAt = now
		game.Scores = scoreDocuments(engine.ComputeScores(state, s.balance))
		game.RequiredUIDs = sortedRequiredUIDs(state, playerSlots(game.Players))
		canonical.Revision = game.Revision
		canonical.UpdatedAt = now
		if canonical.State, err = jsonMap(state); err != nil {
			return err
		}
		if err := s.writeStartedProjections(transaction, game, canonical, state); err != nil {
			return err
		}
		entry := newAdminLogDocument(actor, request, changes, before, game.Revision, now)
		if err := transaction.Create(adminLogCollection(s.client, id).NewDoc(), entry); err != nil {
			return err
		}
		s.recordWrites(1)
		result.Applied = true
		result.Revision = store.Revision(game.Revision)
		return nil
	})
	if err != nil {
		return store.AdminResult{}, wrapTransactionResult(err)
	}
	return result, nil
}

// AdminDisableInvitations deactivates the active invitation codes of the game,
// in one transaction with its audit entry. The game state does not change, so
// the revision does not either.
func (s *FirestoreStore) AdminDisableInvitations(ctx context.Context, actor store.Actor, id store.GameID, dryRun bool) (store.AdminResult, error) {
	if err := store.ValidateAdminActor(actor); err != nil {
		return store.AdminResult{}, err
	}
	if err := s.requireClient(); err != nil {
		return store.AdminResult{}, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	var result store.AdminResult
	s.recordTransaction()
	err := s.client.RunTransaction(operationContext, func(tx context.Context, transaction *cloudfirestore.Transaction) error {
		result = store.AdminResult{Action: store.AdminDisableInvitation, DryRun: dryRun}
		gameSnapshot, err := transaction.Get(gameRef(s.client, id))
		s.recordReads(1)
		if status.Code(err) == codes.NotFound {
			return store.ErrUnknownGame
		}
		if err != nil {
			return err
		}
		game, err := decodeGameDocument(gameSnapshot)
		if err != nil {
			return err
		}
		documents := transaction.Documents(s.client.Collection("invitations").Where("gameId", "==", string(id)))
		var active []*cloudfirestore.DocumentRef
		for {
			snapshot, err := documents.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				documents.Stop()
				return wrapOperation("read invitations", err)
			}
			s.recordReads(1)
			document, err := decodeInvitationDocument(snapshot)
			if err != nil {
				documents.Stop()
				return err
			}
			if document.Active {
				active = append(active, snapshot.Ref)
			}
		}
		documents.Stop()
		result.Changes = []store.AdminChange{store.AdminDisabledChange(len(active))}
		result.Revision = store.Revision(game.Revision)
		if dryRun {
			return nil
		}
		for _, ref := range active {
			if err := transaction.Update(ref, []cloudfirestore.Update{{Path: "active", Value: false}}); err != nil {
				return err
			}
		}
		entry := newAdminLogDocument(actor, store.AdminRequest{Action: store.AdminDisableInvitation}, result.Changes, game.Revision, game.Revision, s.now().UTC())
		if err := transaction.Create(adminLogCollection(s.client, id).NewDoc(), entry); err != nil {
			return err
		}
		s.recordWrites(len(active) + 1)
		result.Applied = true
		return nil
	})
	if err != nil {
		return store.AdminResult{}, wrapTransactionResult(err)
	}
	return result, nil
}

// AdminHouses lists the houses of a started game.
func (s *FirestoreStore) AdminHouses(ctx context.Context, actor store.Actor, id store.GameID) ([]store.AdminHouse, error) {
	if err := store.ValidateAdminActor(actor); err != nil {
		return nil, err
	}
	if err := s.requireClient(); err != nil {
		return nil, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	gameSnapshot, err := gameRef(s.client, id).Get(operationContext)
	s.recordReads(1)
	if err != nil {
		return nil, mapReadError(err, store.ErrUnknownGame)
	}
	game, err := decodeGameDocument(gameSnapshot)
	if err != nil {
		return nil, err
	}
	if game.Phase == store.PhaseLobby {
		return nil, store.ErrGameNotStarted
	}
	canonicalSnapshot, err := canonicalRef(s.client, id).Get(operationContext)
	s.recordReads(1)
	if err != nil {
		return nil, mapReadError(err, ErrInconsistentGame)
	}
	canonical, err := decodeCanonicalDocument(canonicalSnapshot)
	if err != nil {
		return nil, err
	}
	state := &models.GameState{}
	if err := decodeJSONMap(canonical.State, state); err != nil {
		return nil, err
	}
	return store.AdminHousesOf(state, playerSlots(game.Players)), nil
}

// AdminGames lists the games in progress, most recently updated first.
func (s *FirestoreStore) AdminGames(ctx context.Context, actor store.Actor) ([]store.AdminGame, error) {
	if err := store.ValidateAdminActor(actor); err != nil {
		return nil, err
	}
	if err := s.requireClient(); err != nil {
		return nil, err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	documents := s.client.Collection("games").Where("status", "==", string(store.StatusPlaying)).Documents(operationContext)
	defer documents.Stop()
	result := []store.AdminGame{}
	for {
		snapshot, err := documents.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, wrapOperation("list games", err)
		}
		s.recordReads(1)
		game, err := decodeGameDocument(snapshot)
		if err != nil {
			return nil, err
		}
		if game.Phase == store.PhaseLobby {
			continue
		}
		result = append(result, store.AdminGameOf(game.ID, game.Name, game.Turn, game.Season, playerSlots(game.Players), game.UpdatedAt))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].UpdatedAt.After(result[j].UpdatedAt) })
	return result, nil
}
