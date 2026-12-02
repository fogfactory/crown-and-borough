package store

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// Admin applies one repair to a game of the memory store. The game lock plays
// the part of the Firestore transaction: the repair is planned on a copy of the
// state, and only a valid, applied repair replaces the state.
func (s *MemoryStore) Admin(ctx context.Context, actor Actor, id GameID, request AdminRequest) (AdminResult, error) {
	if err := ValidateAdminRequest(actor, request); err != nil {
		return AdminResult{}, err
	}
	request = request.Normalized()
	if err := contextError(ctx); err != nil {
		return AdminResult{}, err
	}
	game, err := s.game(id)
	if err != nil {
		return AdminResult{}, err
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	if err := CheckAdminRepairable(game.phase, game.status); err != nil {
		return AdminResult{}, err
	}
	next, err := cloneState(game.state)
	if err != nil {
		return AdminResult{}, err
	}
	changes, err := PlanAdminRepair(next, s.balance, request, func() (map[models.PlayerID]engine.OrdersInput, error) {
		return game.submissions, nil
	})
	if err != nil {
		return AdminResult{}, err
	}
	result := AdminResult{Action: request.Action, DryRun: request.DryRun, Changes: changes, Revision: game.revision}
	if request.DryRun {
		return result, nil
	}
	game.state = next
	game.revision++
	result.Applied = true
	result.Revision = game.revision
	game.adminLog = append(game.adminLog, adminLogEntry(actor, request, changes, game.revision-1, game.revision))
	return result, nil
}

// AdminDisableInvitations deactivates the invitation codes of a game.
func (s *MemoryStore) AdminDisableInvitations(ctx context.Context, actor Actor, id GameID, dryRun bool) (AdminResult, error) {
	if err := ValidateAdminActor(actor); err != nil {
		return AdminResult{}, err
	}
	game, err := s.game(id)
	if err != nil {
		return AdminResult{}, err
	}
	disabler, ok := s.invitations.(GameInvitationDisabler)
	if !ok {
		return AdminResult{}, ErrInvalidAdminRequest
	}
	game.mu.Lock()
	defer game.mu.Unlock()
	count, err := disabler.DisableGameInvitations(ctx, game.id, !dryRun)
	if err != nil {
		return AdminResult{}, err
	}
	result := AdminResult{Action: AdminDisableInvitation, DryRun: dryRun, Changes: []AdminChange{AdminDisabledChange(count)}, Revision: game.revision}
	if dryRun {
		return result, nil
	}
	result.Applied = true
	game.adminLog = append(game.adminLog, adminLogEntry(actor, AdminRequest{Action: AdminDisableInvitation}, result.Changes, game.revision, game.revision))
	return result, nil
}

func adminLogEntry(actor Actor, request AdminRequest, changes []AdminChange, before, after Revision) AdminLogEntry {
	return AdminLogEntry{
		At:             time.Now().UTC(),
		ActorID:        strings.TrimSpace(actor.ID),
		ActorEmail:     strings.TrimSpace(actor.Email),
		Action:         request.Action,
		Territory:      request.Territory,
		Player:         request.Player,
		Troops:         request.Troops,
		Resources:      request.Resources,
		Changes:        changes,
		RevisionBefore: before,
		RevisionAfter:  after,
	}
}

// AdminLog returns the audit trail of the game, oldest first.
func (s *MemoryStore) AdminLog(id GameID) ([]AdminLogEntry, error) {
	game, err := s.game(id)
	if err != nil {
		return nil, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	return append([]AdminLogEntry(nil), game.adminLog...), nil
}

// AdminHouses lists the houses of a started game.
func (s *MemoryStore) AdminHouses(ctx context.Context, actor Actor, id GameID) ([]AdminHouse, error) {
	if err := ValidateAdminActor(actor); err != nil {
		return nil, err
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	game, err := s.game(id)
	if err != nil {
		return nil, err
	}
	game.mu.RLock()
	defer game.mu.RUnlock()
	if err := game.requireStartedLocked(); err != nil {
		return nil, err
	}
	return AdminHousesOf(game.state, game.players), nil
}

// AdminGames lists the games in progress.
func (s *MemoryStore) AdminGames(ctx context.Context, actor Actor) ([]AdminGame, error) {
	if err := ValidateAdminActor(actor); err != nil {
		return nil, err
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	s.indexMu.RLock()
	games := make([]*memoryGame, 0, len(s.games))
	for _, game := range s.games {
		games = append(games, game)
	}
	s.indexMu.RUnlock()
	result := []AdminGame{}
	for _, game := range games {
		game.mu.RLock()
		if game.started() && game.status == StatusPlaying && game.state != nil {
			result = append(result, AdminGameOf(game.id, game.name, game.state.Turn, game.state.Season, game.players, time.Time{}))
		}
		game.mu.RUnlock()
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name || result[i].Name == result[j].Name && result[i].ID < result[j].ID
	})
	return result, nil
}
