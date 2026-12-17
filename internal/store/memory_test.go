package store

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// Games hold 2 to 12 players, whichever way they are created.
func TestMemoryStoreAcceptsTwoToTwelvePlayers(t *testing.T) {
	gameStore := newTestStore(t)
	for _, count := range []int{1, 2, 12, 13} {
		_, err := gameStore.Create(context.Background(), Actor{ID: "alice"}, CreateRequest{
			Name:    "limits",
			Seed:    "limits",
			Players: make([]engine.PlayerInit, count),
		})
		if want := count < 2 || count > 12; (err != nil) != want {
			t.Errorf("%d players: err = %v, want an error: %v", count, err, want)
		}
	}
}

func TestMemoryStoreCreatesIndependentGamesAndFiltersList(t *testing.T) {
	gameStore := newTestStore(t)
	first, err := gameStore.Create(context.Background(), Actor{ID: "alice"}, CreateRequest{
		Name:    "Alice's game",
		Seed:    "same-seed",
		Players: []engine.PlayerInit{{Name: "Alice"}, {Name: "Bob"}},
	})
	if err != nil {
		t.Fatalf("create first game: %v", err)
	}
	second, err := gameStore.Create(context.Background(), Actor{ID: "bob"}, CreateRequest{
		Name:    "Bob's game",
		Seed:    "same-seed",
		Players: []engine.PlayerInit{{Name: "Bob"}, {Name: "Carol"}},
	})
	if err != nil {
		t.Fatalf("create second game: %v", err)
	}
	if first.ID == second.ID || !isUUIDv4(string(first.ID)) || !isUUIDv4(string(second.ID)) {
		t.Fatalf("game ids = %q and %q, want distinct UUID v4 values", first.ID, second.ID)
	}
	firstMap, err := gameStore.Map(context.Background(), Actor{ID: "alice"}, first.ID)
	if err != nil {
		t.Fatalf("first map: %v", err)
	}
	secondMap, err := gameStore.Map(context.Background(), Actor{ID: "bob"}, second.ID)
	if err != nil {
		t.Fatalf("second map: %v", err)
	}
	firstJSON, _ := json.Marshal(firstMap)
	secondJSON, _ := json.Marshal(secondMap)
	if string(firstJSON) != string(secondJSON) {
		t.Fatal("same seed produced different maps")
	}

	aliceGames, err := gameStore.List(context.Background(), Actor{ID: "alice"})
	if err != nil {
		t.Fatalf("list for Alice: %v", err)
	}
	if len(aliceGames) != 1 || aliceGames[0].ID != first.ID {
		t.Fatalf("Alice games = %#v, want only %s", aliceGames, first.ID)
	}
	bobGames, err := gameStore.List(context.Background(), Actor{ID: "bob"})
	if err != nil {
		t.Fatalf("list for Bob: %v", err)
	}
	if len(bobGames) != 1 || bobGames[0].ID != second.ID {
		t.Fatalf("Bob games = %#v, want only %s", bobGames, second.ID)
	}

	firstResult, err := gameStore.Submit(context.Background(), Actor{ID: "alice"}, first.ID, SubmitRequest{})
	if err != nil {
		t.Fatalf("submit first game: %v", err)
	}
	if firstResult.Status != "pending" || firstResult.Snapshot.State.Turn != 1 {
		t.Fatalf("first submit = %#v, want pending turn 1", firstResult)
	}
	secondState, err := gameStore.State(context.Background(), Actor{ID: "bob"}, second.ID)
	if err != nil {
		t.Fatalf("second state: %v", err)
	}
	if secondState.State.Turn != 1 || len(secondState.Submissions) != 0 {
		t.Fatalf("second game changed after first submit: turn=%d submissions=%#v", secondState.State.Turn, secondState.Submissions)
	}
}

func TestMemoryStoreSubmissionReplacementAndAutomaticResolution(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "submission-test",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	first, err := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{})
	if err != nil {
		t.Fatalf("first submit: %v", err)
	}
	if first.Status != "pending" || first.Snapshot.Revision != 2 || len(first.Snapshot.Submissions) != 1 {
		t.Fatalf("first submit = %#v, want pending revision 2", first)
	}
	second, err := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{ExpectedRevision: 2})
	if err != nil {
		t.Fatalf("replacement: %v", err)
	}
	if second.Status != "pending" || second.Snapshot.Revision != 3 || len(second.Snapshot.Submissions) != 1 {
		t.Fatalf("replacement = %#v, want pending revision 3", second)
	}

	resolved, err := gameStore.Submit(context.Background(), Actor{ID: "P2"}, created.ID, SubmitRequest{ExpectedRevision: 3})
	if err != nil {
		t.Fatalf("last submit: %v", err)
	}
	if resolved.Status != "resolved" || !resolved.Resolved || resolved.Snapshot.State.Turn != 2 {
		t.Fatalf("resolved = %#v, want resolved turn 2", resolved)
	}
	if resolved.Snapshot.Revision != 4 || len(resolved.Snapshot.Reports) != 1 || len(resolved.Snapshot.Submissions) != 0 {
		t.Fatalf("resolved revision/reports/submissions = %d/%d/%d", resolved.Snapshot.Revision, len(resolved.Snapshot.Reports), len(resolved.Snapshot.Submissions))
	}

	if _, err := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{ExpectedRevision: 2}); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("stale submission error = %v, want revision conflict", err)
	}
}

func TestMemoryStoreRejectsInvalidSubmissionAtomically(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "invalid-submission",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, err = gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{
		Chains: []engine.ChainSubmission{{Text: "BAD EXTRA"}},
	})
	var inputErrors *engine.InputErrors
	if !errors.As(err, &inputErrors) {
		t.Fatalf("invalid submit error = %v, want InputErrors", err)
	}
	state, err := gameStore.State(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("state after invalid submit: %v", err)
	}
	if state.Revision != 1 || len(state.Submissions) != 0 || state.State.Turn != 1 {
		t.Fatalf("state changed after invalid submission: revision=%d submissions=%d turn=%d", state.Revision, len(state.Submissions), state.State.Turn)
	}
}

func TestMemoryStoreForcedResolutionAndSeasonCycle(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "season-test",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	forced, err := gameStore.Resolve(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("forced resolve: %v", err)
	}
	if forced.Status != "resolved" || !forced.Forced || forced.Snapshot.State.Turn != 2 {
		t.Fatalf("forced result = %#v", forced)
	}

	wantSeasons := []models.Season{models.SeasonSummer, models.SeasonAutumn, models.SeasonWinter, models.SeasonSpring}
	for index, wantSeason := range wantSeasons {
		p1, err := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{})
		if err != nil {
			t.Fatalf("turn %d P1 submit: %v", index+2, err)
		}
		if p1.Status != "pending" {
			t.Fatalf("turn %d P1 status = %q, want pending", index+2, p1.Status)
		}
		p2, err := gameStore.Submit(context.Background(), Actor{ID: "P2"}, created.ID, SubmitRequest{})
		if err != nil {
			t.Fatalf("turn %d P2 submit: %v", index+2, err)
		}
		if p2.Report == nil || p2.Report.Report.Header.Season != wantSeason {
			t.Fatalf("turn %d report = %#v, want season %s", index+2, p2.Report, wantSeason)
		}
	}
}

func TestMemoryStoreRejectsForcedSubmissionByNonCreator(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "forced-submission-owner",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if _, err := gameStore.Submit(context.Background(), Actor{ID: "P2"}, created.ID, SubmitRequest{Force: true}); !errors.Is(err, ErrNotCreator) {
		t.Fatalf("forced submission error = %v, want not creator", err)
	}
	current, err := gameStore.Get(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("read after rejected submission: %v", err)
	}
	if current.Revision != created.Revision || len(current.Submissions) != 0 {
		t.Fatalf("state changed after rejected submission: revision=%d submissions=%d", current.Revision, len(current.Submissions))
	}
}

func TestMemoryStoreConcurrentSubmissionsResolveOnce(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "concurrent-submission",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	var wait sync.WaitGroup
	results := make(chan SubmitResult, 2)
	errorsCh := make(chan error, 2)
	for _, actor := range []string{"P1", "P2"} {
		actor := actor
		wait.Add(1)
		go func() {
			defer wait.Done()
			result, submitErr := gameStore.Submit(context.Background(), Actor{ID: actor}, created.ID, SubmitRequest{})
			if submitErr != nil {
				errorsCh <- submitErr
				return
			}
			results <- result
		}()
	}
	wait.Wait()
	close(results)
	close(errorsCh)
	for err := range errorsCh {
		t.Fatalf("concurrent submit: %v", err)
	}
	count := 0
	for range results {
		count++
	}
	if count != 2 {
		t.Fatalf("successful submissions = %d, want 2", count)
	}
	final, err := gameStore.State(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("final state: %v", err)
	}
	if final.State.Turn != 2 || len(final.Reports) != 1 || final.Revision != 3 {
		t.Fatalf("final state = turn %d reports %d revision %d, want 2/1/3", final.State.Turn, len(final.Reports), final.Revision)
	}
}

func TestMemoryStoreTreatsEliminatedPlayersAsSubmittedAndSetsWinner(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "elimination-test",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	game, err := gameStore.game(created.ID)
	if err != nil {
		t.Fatalf("lookup game: %v", err)
	}
	game.mu.Lock()
	var p2Capital models.InfraID
	for index := range game.state.Players {
		if game.state.Players[index].ID != "P2" {
			continue
		}
		if game.state.Players[index].CapitalCastleID != nil {
			p2Capital = *game.state.Players[index].CapitalCastleID
		}
		game.state.Players[index].CapitalCastleID = nil
	}
	if p2Capital == "" {
		game.mu.Unlock()
		t.Fatal("P2 has no starting capital")
	}
	for territoryID, territory := range game.state.TerritoryStates {
		if territory.Army == nil {
			continue
		}
		for _, army := range game.state.Armies {
			if army.ID == *territory.Army && army.OwnerID == "P2" {
				territory.Army = nil
				game.state.TerritoryStates[territoryID] = territory
				break
			}
		}
	}
	armies := game.state.Armies[:0]
	for _, army := range game.state.Armies {
		if army.OwnerID != "P2" {
			armies = append(armies, army)
		}
	}
	game.state.Armies = armies
	if err := game.state.Validate(); err != nil {
		game.mu.Unlock()
		t.Fatalf("eliminated fixture is invalid: %v", err)
	}
	game.updateStatusLocked(assetgen.Balance{})
	status, winner := game.status, game.winner
	game.mu.Unlock()

	if status != StatusFinished || winner == nil || *winner != "P1" {
		t.Fatalf("elimination status = %q winner %v, want finished/P1", status, winner)
	}
}

func TestMemoryStoreDoesNotWaitForPlayerWithoutEmittingNoble(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "no-emitter-test",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	game, err := gameStore.game(created.ID)
	if err != nil {
		t.Fatalf("lookup game: %v", err)
	}
	game.mu.Lock()
	for index := range game.state.Nobles {
		if game.state.Nobles[index].OwnerID == "P2" {
			game.state.Nobles[index].Status = models.NobleStatusDungeon
		}
	}
	game.mu.Unlock()

	result, err := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if result.Status != "resolved" || len(result.Remaining) != 0 {
		t.Fatalf("submit = status %q remaining %v, want resolved without waiting for P2", result.Status, result.Remaining)
	}
}

func TestMemoryStoreFinishesAtConfiguredYearLimitAndExposesScores(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:      "duration-store-test",
		YearCount: 1,
		Players:   []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// A fresh game starts with no fiefs declared yet, so the title score is
	// 0 for every player until one is created.
	if created.YearCount != 1 || len(created.Scores) != 2 || created.Scores["P1"].Total != 0 {
		t.Fatalf("initial duration/scores = years %d scores %#v", created.YearCount, created.Scores)
	}

	for turn := 0; turn < 4; turn++ {
		pending, submitErr := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{})
		if submitErr != nil {
			t.Fatalf("turn %d P1 submit: %v", turn+1, submitErr)
		}
		if pending.Status != "pending" {
			t.Fatalf("turn %d P1 status = %q, want pending", turn+1, pending.Status)
		}
		resolved, submitErr := gameStore.Submit(context.Background(), Actor{ID: "P2"}, created.ID, SubmitRequest{})
		if submitErr != nil {
			t.Fatalf("turn %d P2 submit: %v", turn+1, submitErr)
		}
		if resolved.Status != "resolved" {
			t.Fatalf("turn %d P2 status = %q, want resolved", turn+1, resolved.Status)
		}
	}

	final, err := gameStore.State(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("final state: %v", err)
	}
	// Winner is seed-dependent (terrain-driven famine can break a tie between
	// two players who never issued an order); tie-breaking itself is covered
	// by dedicated engine score tests, so this test only checks that the
	// store correctly reports the game as finished at the configured limit.
	if final.Status != StatusFinished || final.State.Turn != 5 || final.YearCount != 1 {
		t.Fatalf("final snapshot = status %s turn %d years %d, want finished/5/1", final.Status, final.State.Turn, final.YearCount)
	}
	if _, err := gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{}); !errors.Is(err, ErrGameFinished) {
		t.Fatalf("post-finish submit error = %v, want game finished", err)
	}
}

func TestMemoryStoreRejectsInvalidYearCount(t *testing.T) {
	gameStore := newTestStore(t)
	for _, years := range []int{-1, 51} {
		_, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
			Seed:      "invalid-years",
			YearCount: years,
			Players:   []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
		})
		if !errors.Is(err, ErrInvalidYears) {
			t.Fatalf("year count %d error = %v, want ErrInvalidYears", years, err)
		}
	}
}

func TestMemoryStoreRevisionGuardsConcurrentForcedResolutions(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "forced-race",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	var wait sync.WaitGroup
	errorsCh := make(chan error, 2)
	for range 2 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			_, resolveErr := gameStore.ResolveAt(context.Background(), Actor{ID: "P1"}, created.ID, created.Revision)
			errorsCh <- resolveErr
		}()
	}
	wait.Wait()
	close(errorsCh)
	successes := 0
	conflicts := 0
	for resolveErr := range errorsCh {
		switch {
		case resolveErr == nil:
			successes++
		case errors.Is(resolveErr, ErrRevisionConflict):
			conflicts++
		default:
			t.Fatalf("forced resolution error = %v", resolveErr)
		}
	}
	if successes != 1 || conflicts != 1 {
		t.Fatalf("forced resolution outcomes = successes %d conflicts %d, want 1/1", successes, conflicts)
	}
	final, err := gameStore.State(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("final state: %v", err)
	}
	if final.State.Turn != 2 || len(final.Reports) != 1 {
		t.Fatalf("final forced state = turn %d reports %d, want 2/1", final.State.Turn, len(final.Reports))
	}
}

func TestMemoryStoreMySubmission(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "my-submission-test",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Before submitting: Submitted == false
	initial, err := gameStore.MySubmission(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("initial MySubmission: %v", err)
	}
	if initial.Status != OrdersPending || initial.Turn != 1 || initial.Season != models.SeasonSpring {
		t.Fatalf("initial MySubmission = %#v, want submitted:false, turn:1, spring", initial)
	}

	// Submit orders for P1
	noble := created.State.Nobles[0]
	chainText := string(noble.Code) + "\n" + string(noble.LocationID) + " M " + string(noble.LocationID) + "+"
	_, err = gameStore.Submit(context.Background(), Actor{ID: "P1"}, created.ID, SubmitRequest{
		Chains: []engine.ChainSubmission{{Noble: models.NobleCode(noble.Code), Text: chainText}},
	})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}

	// P1 MySubmission returns their submission
	p1Sub, err := gameStore.MySubmission(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("p1 MySubmission: %v", err)
	}
	if p1Sub.Status != OrdersSubmitted || p1Sub.Turn != 1 || len(p1Sub.Orders.Chains) != 1 {
		t.Fatalf("p1 MySubmission = %#v, want submitted:true with 1 chain", p1Sub)
	}
	if p1Sub.Orders.Chains[0].Noble != models.NobleCode(noble.Code) || p1Sub.Orders.Chains[0].Text != chainText {
		t.Fatalf("p1 chain = %#v, want %s / %s", p1Sub.Orders.Chains[0], noble.Code, chainText)
	}

	// P2 MySubmission returns submitted == false (no leak)
	p2Sub, err := gameStore.MySubmission(context.Background(), Actor{ID: "P2"}, created.ID)
	if err != nil {
		t.Fatalf("p2 MySubmission: %v", err)
	}
	if p2Sub.Status != OrdersPending || len(p2Sub.Orders.Chains) != 0 {
		t.Fatalf("p2 MySubmission = %#v, want submitted:false and empty chains", p2Sub)
	}

	// Non-member actor returns ErrNotMember
	if _, err := gameStore.MySubmission(context.Background(), Actor{ID: "intruder"}, created.ID); !errors.Is(err, ErrNotMember) {
		t.Fatalf("intruder MySubmission error = %v, want ErrNotMember", err)
	}

	// Unknown game returns ErrUnknownGame
	if _, err := gameStore.MySubmission(context.Background(), Actor{ID: "P1"}, GameID("unknown")); !errors.Is(err, ErrUnknownGame) {
		t.Fatalf("unknown game MySubmission error = %v, want ErrUnknownGame", err)
	}

	// Resolve the turn
	_, err = gameStore.Submit(context.Background(), Actor{ID: "P2"}, created.ID, SubmitRequest{})
	if err != nil {
		t.Fatalf("resolve submit: %v", err)
	}

	// After resolve: turn is 2, submitted is false
	nextTurnSub, err := gameStore.MySubmission(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("next turn MySubmission: %v", err)
	}
	if nextTurnSub.Status != OrdersPending || nextTurnSub.Turn != 2 || nextTurnSub.Season != models.SeasonSummer {
		t.Fatalf("next turn MySubmission = %#v, want submitted:false, turn:2, summer", nextTurnSub)
	}
}

func newTestStore(t *testing.T) *MemoryStore {
	t.Helper()
	assets, err := assetgen.Load("../../assets")
	if err != nil {
		t.Fatalf("load assets: %v", err)
	}
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	return NewMemoryStore(balance, assets)
}

func isUUIDv4(value string) bool {
	return len(value) == 36 && value[14] == '4' && (value[19] == '8' || value[19] == '9' || value[19] == 'a' || value[19] == 'b')
}

func TestMemoryStoreMySubmissionKeepsSpecialOrders(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "my-submission-special",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	game, err := gameStore.game(created.ID)
	if err != nil {
		t.Fatalf("lookup game: %v", err)
	}
	game.mu.Lock()
	game.submissions["P1"] = engine.OrdersInput{Special: []engine.DeckSubmission{{Player: "P1", Text: "P BH ROS"}}}
	game.mu.Unlock()

	submission, err := gameStore.MySubmission(context.Background(), Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("MySubmission: %v", err)
	}
	if len(submission.Orders.Special) != 1 || submission.Orders.Special[0].Text != "P BH ROS" {
		t.Fatalf("MySubmission special = %#v, want the stored special order", submission.Orders.Special)
	}
}

func TestMemoryStoreSupplyProjectsDraftedSpecialOrders(t *testing.T) {
	gameStore := newTestStore(t)
	created, err := gameStore.Create(context.Background(), Actor{ID: "P1"}, CreateRequest{
		Seed:    "supply-special-draft",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	game, err := gameStore.game(created.ID)
	if err != nil {
		t.Fatalf("lookup game: %v", err)
	}
	game.mu.Lock()
	state := game.state
	var army models.Army
	for _, candidate := range state.Armies {
		if candidate.OwnerID == "P1" {
			army = candidate
			break
		}
	}
	var regionSeed models.TerritoryID
	for _, region := range state.Regions {
		for _, territoryID := range region.Territories {
			if territoryID == army.TerritoryID {
				regionSeed = region.Seed
			}
		}
	}
	// Force the army's territory onto plain terrain: mountain has zero base
	// ration production, which would make the famine penalty invisible below
	// regardless of the map generated for this seed.
	for index, territory := range state.Territories {
		if territory.ID == army.TerritoryID {
			state.Territories[index].Terrain = models.TerrainPlain
			break
		}
	}
	year := state.Year()
	state.SpecialDeck.Cards = append(state.SpecialDeck.Cards,
		models.SpecialCard{ID: "TEST-FAMINE", Kind: models.CardKindFamine},
		models.SpecialCard{ID: "TEST-HARVEST", Kind: models.CardKindAbundantHarvest},
	)
	state.SpecialDeck.Hands["P1"] = append(state.SpecialDeck.Hands["P1"], "TEST-HARVEST")
	augury := state.Auguries[year]
	augury.Year = year
	augury.Capacities = map[models.Season]int{models.SeasonSpring: 1, models.SeasonSummer: 1, models.SeasonAutumn: 1}
	augury.Calamities = []models.Calamity{{CardID: "TEST-FAMINE", Kind: models.CardKindFamine, Season: state.Season, Year: year, RegionSeed: regionSeed}}
	state.Auguries[year] = augury
	game.mu.Unlock()

	withoutCard, err := gameStore.Supply(context.Background(), Actor{ID: "P1"}, created.ID, army.TerritoryID, "")
	if err != nil {
		t.Fatalf("Supply without draft: %v", err)
	}
	if withoutCard.FamineRations == 0 {
		t.Fatalf("supply without draft = %#v, want the famine penalty", withoutCard)
	}
	withCard, err := gameStore.Supply(context.Background(), Actor{ID: "P1"}, created.ID, army.TerritoryID, "P RA "+string(regionSeed))
	if err != nil {
		t.Fatalf("Supply with draft: %v", err)
	}
	if withCard.FamineRations != 0 || withCard.LocalProduction != withoutCard.LocalProduction+withoutCard.FamineRations {
		t.Fatalf("supply with abundant harvest = %#v, want the famine canceled (without: %#v)", withCard, withoutCard)
	}
	otherPlayer, err := gameStore.Supply(context.Background(), Actor{ID: "P2"}, created.ID, army.TerritoryID, "P RA "+string(regionSeed))
	if err != nil {
		t.Fatalf("Supply for P2: %v", err)
	}
	if otherPlayer.FamineRations == 0 {
		t.Fatalf("supply for P2 = %#v, want P1's card not playable by P2", otherPlayer)
	}
}

func TestMemoryStoreDraftsAreNotSubmissions(t *testing.T) {
	ctx := context.Background()
	gameStore := newTestStore(t)
	created, err := gameStore.Create(ctx, Actor{ID: "P1"}, CreateRequest{
		Seed:    "drafts",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	noble := created.State.Nobles[0]
	chain := []engine.ChainSubmission{{Noble: models.NobleCode(noble.Code), Text: string(noble.Code) + "\n" + string(noble.LocationID) + " M " + string(noble.LocationID) + "+"}}

	// An unparsable draft is saved as it is; it is not a submission.
	bad := []engine.ChainSubmission{{Noble: "ZZZ", Text: "nonsense"}}
	result, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: bad})
	if err != nil || result.Status != "draft" || len(result.Submitted) != 0 {
		t.Fatalf("draft = %#v, %v", result, err)
	}
	if result.Snapshot.OrdersStatusOf("P1") != OrdersDraft || len(result.Snapshot.Submissions) != 0 {
		t.Fatalf("snapshot statuses = %v / %v, want P1 draft and no submission", result.Snapshot.Drafted, result.Snapshot.Submissions)
	}
	if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Chains: bad}); err == nil {
		t.Fatal("sealing the unparsable draft succeeded")
	}
	if sub, _ := gameStore.MySubmission(ctx, Actor{ID: "P1"}, created.ID); sub.Status != OrdersDraft {
		t.Fatalf("status after refused sealing = %q, want draft", sub.Status)
	}

	// Seal, then break the seal on a stale revision, then with the right one.
	sealed, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Chains: chain})
	if err != nil || sealed.Snapshot.OrdersStatusOf("P1") != OrdersSubmitted {
		t.Fatalf("seal = %#v, %v", sealed.Snapshot.OrdersStatusOf("P1"), err)
	}
	if _, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: chain, ExpectedRevision: sealed.Snapshot.Revision - 1}); !errors.Is(err, ErrRevisionConflict) {
		t.Fatalf("stale seal break error = %v, want ErrRevisionConflict", err)
	}
	broken, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft, Chains: chain, ExpectedRevision: sealed.Snapshot.Revision})
	if err != nil || broken.Snapshot.OrdersStatusOf("P1") != OrdersDraft || len(broken.Submitted) != 0 {
		t.Fatalf("seal break = %#v, %v", broken, err)
	}
	if sub, _ := gameStore.MySubmission(ctx, Actor{ID: "P1"}, created.ID); sub.Status != OrdersDraft || len(sub.Orders.Chains) != 1 {
		t.Fatalf("my-submission = %#v, want the intact draft", sub)
	}
	if sub, _ := gameStore.MySubmission(ctx, Actor{ID: "P2"}, created.ID); sub.Status != OrdersPending || len(sub.Orders.Chains) != 0 {
		t.Fatalf("other player my-submission = %#v, want pending and empty", sub)
	}

	// The host's resolution seals the valid draft and drops it afterwards.
	resolved, err := gameStore.Resolve(ctx, Actor{ID: "P1"}, created.ID)
	if err != nil || !resolved.Resolved || len(resolved.Submitted) != 1 {
		t.Fatalf("resolve = %#v, %v", resolved, err)
	}
	if sub, _ := gameStore.MySubmission(ctx, Actor{ID: "P1"}, created.ID); sub.Status != OrdersPending {
		t.Fatalf("draft survived the turn: %#v", sub)
	}
}

func TestMemoryStoreHostResolveLocksTheNamesOfDraftHouses(t *testing.T) {
	ctx := context.Background()
	gameStore := newTestStore(t)
	created, err := gameStore.Create(ctx, Actor{ID: "P1"}, CreateRequest{
		Seed:    "draft-name-lock",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	draft, err := gameStore.Submit(ctx, Actor{ID: "P1"}, created.ID, SubmitRequest{Status: OrdersDraft})
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	for _, slot := range draft.Snapshot.Players {
		if slot.NameLocked {
			t.Fatalf("a draft locked the name of %s", slot.ID)
		}
	}
	resolved, err := gameStore.Resolve(ctx, Actor{ID: "P1"}, created.ID)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	for _, slot := range resolved.Snapshot.Players {
		if slot.ID == "P1" && !slot.NameLocked {
			t.Fatal("the house sealed by the host's resolution must have its name locked")
		}
		if slot.ID == "P2" && slot.NameLocked {
			t.Fatal("a house that sent nothing must not have its name locked")
		}
	}
}

// A report is read by index, with the identity the actor is projected as; the
// headers list the turns without their bodies.
func TestMemoryStoreReadsOneReportAndTheHeaders(t *testing.T) {
	ctx := context.Background()
	gameStore := newTestStore(t)
	created, err := gameStore.Create(ctx, Actor{ID: "P1"}, CreateRequest{
		Seed:    "report-test",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if headers, err := gameStore.ReportHeaders(ctx, Actor{ID: "P1"}, created.ID); err != nil || len(headers) != 0 {
		t.Fatalf("headers before any turn = %v, %v, want none", headers, err)
	}
	for _, actor := range []string{"P1", "P2"} {
		if _, err := gameStore.Submit(ctx, Actor{ID: actor}, created.ID, SubmitRequest{}); err != nil {
			t.Fatalf("submit %s: %v", actor, err)
		}
	}
	headers, err := gameStore.ReportHeaders(ctx, Actor{ID: "P2"}, created.ID)
	if err != nil || len(headers) != 1 || headers[0].Turn != 1 {
		t.Fatalf("headers = %v, %v, want turn 1 only", headers, err)
	}
	record, viewer, err := gameStore.Report(ctx, Actor{ID: "P2"}, created.ID, 0)
	if err != nil || viewer != "P2" || record.Report.Header.Turn != 1 {
		t.Fatalf("report = turn %d viewer %q, %v", record.Report.Header.Turn, viewer, err)
	}
	for _, index := range []int{-1, 1, 5} {
		if _, _, err := gameStore.Report(ctx, Actor{ID: "P1"}, created.ID, index); !errors.Is(err, ErrInvalidReport) {
			t.Errorf("report %d = %v, want ErrInvalidReport", index, err)
		}
	}
	if _, _, err := gameStore.Report(ctx, Actor{ID: "outsider"}, created.ID, 0); !errors.Is(err, ErrNotMember) {
		t.Errorf("outsider report = %v, want ErrNotMember", err)
	}
	if _, err := gameStore.ReportHeaders(ctx, Actor{ID: "outsider"}, created.ID); !errors.Is(err, ErrNotMember) {
		t.Errorf("outsider headers = %v, want ErrNotMember", err)
	}
	if _, _, err := gameStore.Report(ctx, Actor{ID: "P1"}, "missing", 0); !errors.Is(err, ErrUnknownGame) {
		t.Errorf("unknown game = %v, want ErrUnknownGame", err)
	}
}

// The chronicle reads the reports and the viewer, nothing else of the game.
func TestMemoryStoreChronicleIsNarrow(t *testing.T) {
	ctx := context.Background()
	gameStore := newTestStore(t)
	created, err := gameStore.Create(ctx, Actor{ID: "P1"}, CreateRequest{
		Seed:    "chronicle-test",
		Players: []engine.PlayerInit{{Name: "One"}, {Name: "Two"}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	for _, actor := range []string{"P1", "P2"} {
		if _, err := gameStore.Submit(ctx, Actor{ID: actor}, created.ID, SubmitRequest{}); err != nil {
			t.Fatalf("submit %s: %v", actor, err)
		}
	}
	meta, err := gameStore.ChronicleMeta(ctx, Actor{ID: "P2"}, created.ID)
	if err != nil || meta.Viewer != "P2" || meta.Status != StatusPlaying || meta.Reports != 1 || meta.Revision == 0 {
		t.Fatalf("meta = %+v, %v", meta, err)
	}
	source, err := gameStore.Chronicle(ctx, Actor{ID: "P2"}, created.ID, meta)
	if err != nil || len(source.Reports) != 1 || source.Status != StatusPlaying || source.ID != created.ID {
		t.Fatalf("chronicle = %d reports, status %q, %v", len(source.Reports), source.Status, err)
	}
	if len(source.State.RemovedNobles) != 0 || len(source.State.Regions) != 0 {
		t.Errorf("a running game's chronicle carries state: %+v", source.State)
	}
	if _, err := gameStore.ChronicleMeta(ctx, Actor{ID: "outsider"}, created.ID); !errors.Is(err, ErrNotMember) {
		t.Errorf("outsider meta = %v, want ErrNotMember", err)
	}
	if _, err := gameStore.Chronicle(ctx, Actor{ID: "P1"}, "missing", meta); !errors.Is(err, ErrUnknownGame) {
		t.Errorf("unknown game = %v, want ErrUnknownGame", err)
	}
}
