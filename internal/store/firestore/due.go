package firestorestore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"google.golang.org/api/iterator"

	"github.com/fogfactory/crown-and-borough/internal/store"
)

var _ store.DueResolver = (*FirestoreStore)(nil)

// ResolveDue resolves the turns whose deadline has passed at now, through the
// path of the host's resolution (see resolve) with no actor. A single-field
// range query finds the candidates, so it needs no composite index; the status
// is filtered here. Each game is then claimed in a transaction that checks
// again, on the document it reads, that the deadline has passed and that the
// revision is the one the query saw: when another instance (or a player's
// write) got there first, the game is skipped without error.
func (s *FirestoreStore) ResolveDue(ctx context.Context, now time.Time) ([]store.SubmitResult, error) {
	if err := s.requireClient(); err != nil {
		return nil, err
	}
	now = now.UTC()
	queryContext, cancel := s.operationContext(ctx)
	defer cancel()
	documents := s.client.Collection("games").Where("deadlineAt", "<=", now).Documents(queryContext)
	defer documents.Stop()
	var (
		candidates []gameDocument
		errs       []error
	)
	for {
		document, err := documents.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, wrapOperation("list due games", err)
		}
		s.recordReads(1)
		game, err := decodeGameDocument(document)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if game.Phase == store.PhaseLobby || game.Status == store.StatusFinished || game.DeadlineAt == nil {
			continue
		}
		candidates = append(candidates, game)
	}
	var results []store.SubmitResult
	for _, game := range candidates {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		result, err := s.resolve(ctx, store.Actor{}, game.ID, store.Revision(game.Revision), true, &now)
		switch {
		case err == nil:
			results = append(results, result)
		case errors.Is(err, errNotDue), errors.Is(err, store.ErrRevisionConflict),
			errors.Is(err, store.ErrGameFinished), errors.Is(err, store.ErrGameNotStarted), errors.Is(err, store.ErrUnknownGame):
			// Someone else resolved it, or it is busy: the next sweep decides.
		default:
			errs = append(errs, fmt.Errorf("resolve due game %s: %w", game.ID, err))
		}
	}
	return results, errors.Join(errs...)
}
