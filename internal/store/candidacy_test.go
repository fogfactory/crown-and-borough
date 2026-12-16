package store

import (
	"context"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// A house with no noble who may stand is not awaited during the candidacy
// turn: the house that may stand seals alone and the turn resolves to the winter.
func TestMemoryStoreCandidacyTurnWaitsOnlyForTheHousesThatMayStand(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "seal-drafts",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	game, err := gameStore.game(created.ID)
	if err != nil {
		t.Fatalf("lookup game: %v", err)
	}
	// The conclave is called: P1 owns a cardinal who may stand, P2 one in a dungeon.
	game.mu.Lock()
	state := game.state
	var code models.NobleCode
	for index, owner := range []models.PlayerID{"P1", "P2"} {
		for i := range state.Nobles {
			noble := &state.Nobles[i]
			if noble.OwnerID != owner || !noble.Sex.CanHoldReligiousOrRoyalTitle() {
				continue
			}
			if index == 0 {
				code = models.NobleCode(noble.Code)
			} else {
				noble.Status = models.NobleStatusDungeon
			}
			state.Cardinals = append(state.Cardinals, noble.ID)
			state.Bishops = append(state.Bishops, models.Bishop{Region: state.Regions[index].ID, Noble: noble.ID})
			break
		}
	}
	state.Turn, state.Season, state.CandidacyTurns = 4, models.SeasonWinter, 1
	state.ElectionCall = &models.ElectionCall{Turn: 4, Elections: engine.OpenElectionKeys(state)}
	game.mu.Unlock()
	if err := state.Validate(); err != nil || code == "" {
		t.Fatalf("candidacy turn state: %v (candidate %q)", err, code)
	}

	result, err := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{
		Winter: []engine.WinterSubmission{{Lines: "K P " + string(code)}},
	})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if !result.Resolved || result.Report == nil {
		t.Fatalf("result = %#v, want the turn resolved by the house that may stand alone", result)
	}
	report := result.Report.Report
	if report.Header.Phase != models.TurnPhaseCandidacy || len(report.Candidacies) != 1 || report.Candidacies[0].NobleCode != code || len(report.NoOrders) != 0 {
		t.Fatalf("report = header %+v, candidacies %+v, noOrders %v", report.Header, report.Candidacies, report.NoOrders)
	}
	after := result.Snapshot.State
	if after.Turn != 5 || after.Season != models.SeasonWinter || (after.Phase() == models.TurnPhaseCandidacy) || len(after.Candidacies) != 1 || after.Year() != 1 {
		t.Fatalf("state = turn %d %s, candidacies %v; want the winter of year 1", after.Turn, after.Season, after.Candidacies)
	}
}
