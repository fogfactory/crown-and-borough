//go:build demo

package firestorestore

import (
	"context"

	cloudfirestore "cloud.google.com/go/firestore"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// Forge rewrites the state of a started game with fn, then everything that
// follows from it (calendar and required houses of the game document, the
// canonical state, every view), in one transaction. It exists only in demo
// builds (-tags demo): scripts/candidacy-demo.sh uses it to bring an online
// game to a situation that would take many turns to reach. The result must
// still validate.
func (s *FirestoreStore) Forge(ctx context.Context, id store.GameID, fn func(*models.GameState) error) error {
	if err := s.requireClient(); err != nil {
		return err
	}
	operationContext, cancel := s.operationContext(ctx)
	defer cancel()
	s.recordTransaction()
	err := s.client.RunTransaction(operationContext, func(tx context.Context, transaction *cloudfirestore.Transaction) error {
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
		canonicalSnapshot, err := transaction.Get(canonicalRef(s.client, id))
		s.recordReads(1)
		if err != nil {
			return mapReadError(err, ErrInconsistentGame)
		}
		canonical, err := decodeCanonicalDocument(canonicalSnapshot)
		if err != nil {
			return err
		}
		state := &models.GameState{}
		if err := decodeJSONMap(canonical.State, state); err != nil {
			return err
		}
		if err := fn(state); err != nil {
			return err
		}
		if err := state.Validate(); err != nil {
			return err
		}
		now := s.now().UTC()
		game.Revision++
		game.UpdatedAt = now
		game.setCalendar(state.Calendar())
		game.YearCount = state.YearCount
		game.SubmittedUIDs = []string{}
		game.DraftUIDs = nil
		game.RequiredUIDs = sortedRequiredUIDs(state, playerSlots(game.Players))
		canonical.Revision = game.Revision
		canonical.Turn = game.Turn
		canonical.SubmittedUIDs = []string{}
		canonical.UpdatedAt = now
		if canonical.State, err = jsonMap(state); err != nil {
			return err
		}
		return s.writeStartedProjections(transaction, game, canonical, state)
	})
	return wrapTransactionResult(err)
}
