package engine

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// autumnElectionState is electionTestState one season earlier: resolving its
// autumn leads to the winter in which both bishoprics are open.
func autumnElectionState(t *testing.T) *models.GameState {
	t.Helper()
	state := electionTestState(t)
	state.Turn = 3
	state.Season = models.SeasonAutumn
	return state
}

// candidacyTurnState resolves the autumn of autumnElectionState: the state of
// the candidacy turn.
func candidacyTurnState(t *testing.T) *models.GameState {
	t.Helper()
	report, err := ResolveTurn(autumnElectionState(t), testBalance(), OrdersInput{})
	if err != nil {
		t.Fatalf("ResolveTurn(autumn) = %v", err)
	}
	if !(report.State.Phase() == models.TurnPhaseCandidacy) {
		t.Fatalf("state after the autumn = turn %d %s, want the candidacy turn", report.State.Turn, report.State.Season)
	}
	return report.State
}

func winterSheet(player models.PlayerID, lines string) OrdersInput {
	return OrdersInput{Winter: []WinterSubmission{{Player: player, Lines: lines}}}
}

func inputErrorCodes(t *testing.T, err error) []string {
	t.Helper()
	var inputErrors *InputErrors
	if !errors.As(err, &inputErrors) {
		t.Fatalf("error = %v, want input errors", err)
	}
	var codes []string
	for _, found := range inputErrors.Errors {
		codes = append(codes, found.Code)
	}
	return codes
}

func TestAutumnLeadsToCandidacyTurnWhenAnElectionHasEligibleNobles(t *testing.T) {
	state := candidacyTurnState(t)
	if state.Turn != 4 || state.Season != models.SeasonWinter || state.CandidacyTurns != 1 || state.Year() != 1 {
		t.Fatalf("candidacy turn = turn %d %s year %d (%d candidacy turns), want turn 4, winter of year 1", state.Turn, state.Season, state.Year(), state.CandidacyTurns)
	}
	want := []models.CalledElection{
		{Kind: models.ElectionBishop, Region: "R1"},
		{Kind: models.ElectionBishop, Region: "R2"},
	}
	if state.ElectionCall == nil || state.ElectionCall.Turn != 4 || !reflect.DeepEqual(state.ElectionCall.Elections, want) {
		t.Fatalf("election call = %+v, want %v called on turn 4", state.ElectionCall, want)
	}
	if len(state.Candidacies) != 0 {
		t.Fatalf("candidacies = %v before anyone declared", state.Candidacies)
	}
}

func TestAutumnGoesStraightToWinterWithoutAnEligibleNoble(t *testing.T) {
	state := autumnElectionState(t)
	// Nobody may stand: the only nobles are women.
	for index := range state.Nobles {
		state.Nobles[index].Sex = models.SexFemale
	}
	report, err := ResolveTurn(state, testBalance(), OrdersInput{})
	if err != nil {
		t.Fatalf("ResolveTurn() = %v", err)
	}
	if got := report.State; (got.Phase() == models.TurnPhaseCandidacy) || got.CandidacyTurns != 0 || got.ElectionCall != nil || got.Turn != 4 || got.Season != models.SeasonWinter {
		t.Fatalf("state = turn %d %s, call %+v, %d candidacy turns; want a plain winter", got.Turn, got.Season, got.ElectionCall, got.CandidacyTurns)
	}
	// Without any open election the winter follows the autumn too.
	state = autumnElectionState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N3"}}
	report, err = ResolveTurn(state, testBalance(), OrdersInput{})
	if err != nil || (report.State.Phase() == models.TurnPhaseCandidacy) || report.State.Season != models.SeasonWinter {
		t.Fatalf("ResolveTurn() = %v, candidacy turn %v, want a plain winter", err, (report.State.Phase() == models.TurnPhaseCandidacy))
	}
}

func TestOtherSeasonsNeverOpenACandidacyTurn(t *testing.T) {
	state := autumnElectionState(t)
	state.Turn, state.Season = 2, models.SeasonSummer
	report, err := ResolveTurn(state, testBalance(), OrdersInput{})
	if err != nil || report.State.Season != models.SeasonAutumn || report.State.ElectionCall != nil {
		t.Fatalf("ResolveTurn(summer) = %v, season %s, call %+v", err, report.State.Season, report.State.ElectionCall)
	}
}

func TestCandidacyTurnAcceptsCandidaciesOnly(t *testing.T) {
	state := candidacyTurnState(t)
	cases := map[string]struct {
		input OrdersInput
		codes []string
	}{
		"a chain": {
			OrdersInput{Chains: []ChainSubmission{{Player: "P1", Noble: "HUG", Text: "HUG\nAAA M AAA+"}}},
			[]string{CandidacyTurnOnly},
		},
		"a special order": {
			OrdersInput{Special: []DeckSubmission{{Player: "P1", Text: "T N"}}},
			[]string{CandidacyTurnOnly},
		},
		"a vote and a winter order": {
			winterSheet("P1", "K E HUG AAA\nV E HUG AAA\nC D AAA"),
			[]string{CandidacyTurnOnly, CandidacyTurnOnly},
		},
		"a garbled line": {
			winterSheet("P1", "nonsense"),
			[]string{CandidacyTurnOnly},
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ResolveTurn(state, testBalance(), test.input)
			if got := inputErrorCodes(t, err); !slices.Equal(got, test.codes) {
				t.Fatalf("error codes = %v, want %v", got, test.codes)
			}
		})
	}
}

func TestCandidacyTurnRejectsInvalidCandidacies(t *testing.T) {
	state := candidacyTurnState(t)
	cases := map[string]struct {
		input OrdersInput
		code  string
	}{
		"a noble of another house": {winterSheet("P1", "K E LEO AAA"), "noble_not_owned"},
		"a second candidacy":       {winterSheet("P1", "K E HUG AAA\nK E OTO AAA"), "candidacy_already_filed"},
		"an election not called":   {winterSheet("P1", "K E HUG BBB"), "election_not_open"},
		"the conclave":             {winterSheet("P1", "K P HUG"), "election_not_open"},
		"the crown":                {winterSheet("P1", "K R HUG"), "election_not_open"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := ResolveTurn(state, testBalance(), test.input)
			if got := inputErrorCodes(t, err); !slices.Equal(got, []string{test.code}) {
				t.Fatalf("error codes = %v, want [%s]", got, test.code)
			}
		})
	}
	t.Run("an ineligible noble", func(t *testing.T) {
		married := cloneGameState(state)
		for index := range married.Nobles {
			if married.Nobles[index].ID == "N4" {
				married.Nobles[index].Status = models.NobleStatusDungeon
			}
		}
		_, err := ResolveTurn(married, testBalance(), winterSheet("P1", "K E OTO AAA"))
		if got := inputErrorCodes(t, err); !slices.Equal(got, []string{"candidate_not_eligible"}) {
			t.Fatalf("error codes = %v, want candidate_not_eligible", got)
		}
	})
}

func TestCandidacyTurnRecordsPublicBindingCandidaciesAndChangesNothingElse(t *testing.T) {
	state := candidacyTurnState(t)
	before := cloneGameState(state)
	report, err := ResolveTurn(state, testBalance(), OrdersInput{Winter: []WinterSubmission{
		{Player: "P1", Lines: "# I stand\nK E HUG AAA"},
		{Player: "P2", Lines: "K E LEO AAA"},
		{Player: "P3", Lines: "K E ABE DDD"},
	}})
	if err != nil {
		t.Fatalf("ResolveTurn() = %v", err)
	}
	if !reflect.DeepEqual(state, before) {
		t.Fatal("ResolveTurn changed its input state")
	}
	want := []models.Candidacy{
		{Kind: models.ElectionBishop, Region: "R1", NobleID: "N1", PlayerID: "P1"},
		{Kind: models.ElectionBishop, Region: "R1", NobleID: "N2", PlayerID: "P2"},
		{Kind: models.ElectionBishop, Region: "R2", NobleID: "N3", PlayerID: "P3"},
	}
	after := report.State
	if !reflect.DeepEqual(after.Candidacies, want) {
		t.Fatalf("candidacies = %+v, want %+v", after.Candidacies, want)
	}
	if (after.Phase() == models.TurnPhaseCandidacy) || after.Turn != 5 || after.Season != models.SeasonWinter || after.Year() != 1 || after.CandidacyTurns != 1 {
		t.Fatalf("next state = turn %d %s, candidacy turn %v, want the winter of year 1 on turn 5", after.Turn, after.Season, (after.Phase() == models.TurnPhaseCandidacy))
	}
	// Nothing but the candidacies and the calendar changed.
	normalized := cloneGameState(after)
	normalized.Candidacies = nil
	normalized.Turn, normalized.ElectionCall = before.Turn, before.ElectionCall
	if !reflect.DeepEqual(normalized, before) {
		t.Fatal("the candidacy turn changed the state beyond the candidacies")
	}
	// The report names who stands, for every reader, and has no winter section.
	if len(report.Candidacies) != 3 || report.Candidacies[0].NobleCode != "HUG" || report.Candidacies[0].Owner != "P1" || report.Candidacies[0].Seat != "AAA" {
		t.Fatalf("report candidacies = %+v", report.Candidacies)
	}
	if report.Header.Phase != models.TurnPhaseCandidacy || report.Header.Season != models.SeasonWinter || report.Header.Year != 1 || report.Winter != nil || len(report.Elections) != 0 {
		t.Fatalf("report header = %+v, winter %v", report.Header, report.Winter)
	}
}

func TestCandidacyTurnWithEmptySheetsDeclaresNothing(t *testing.T) {
	report, err := ResolveTurn(candidacyTurnState(t), testBalance(), OrdersInput{})
	if err != nil || len(report.State.Candidacies) != 0 || len(report.Candidacies) != 0 {
		t.Fatalf("ResolveTurn() = %v, candidacies %v", err, report.State.Candidacies)
	}
}

func TestWinterRejectsCandidaciesOnTheSheet(t *testing.T) {
	state := candidacyTurnState(t)
	report, err := ResolveTurn(state, testBalance(), OrdersInput{})
	if err != nil {
		t.Fatal(err)
	}
	winter := report.State
	_, err = ResolveTurn(winter, testBalance(), winterSheet("P1", "G R AAA\nK E HUG AAA"))
	if got := inputErrorCodes(t, err); !slices.Contains(got, CandidacyOutOfTurn) {
		t.Fatalf("error codes = %v, want %s", got, CandidacyOutOfTurn)
	}
	// ResolveWinter refuses it too, when a K line reaches it.
	resolution, err := ResolveWinter(winter, testBalance(), map[models.PlayerID][]models.WinterOrder{
		"P1": {candidacy("O1", "HUG", "AAA")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if reason := electionRejections(resolution.Events)["O1"]; reason != CandidacyOutOfTurn {
		t.Fatalf("rejections = %v, want %s", electionRejections(resolution.Events), CandidacyOutOfTurn)
	}
}

// A K line on the winter sheet is reported once: a well-formed one as out of
// turn, a malformed one only by its parse error.
func TestWinterKLineIsReportedOnce(t *testing.T) {
	state := candidacyTurnState(t)
	report, err := ResolveTurn(state, testBalance(), OrdersInput{})
	if err != nil {
		t.Fatal(err)
	}
	count := func(sheet, code string) int {
		_, err := ResolveTurn(report.State, testBalance(), winterSheet("P1", sheet))
		n := 0
		for _, got := range inputErrorCodes(t, err) {
			if got == code {
				n++
			}
		}
		return n
	}
	if got := count("K E HUG AAA", CandidacyOutOfTurn); got != 1 {
		t.Fatalf("well-formed K line: %d out-of-turn errors, want 1", got)
	}
	if got := count("K E", CandidacyOutOfTurn); got != 0 {
		t.Fatalf("malformed K line: %d out-of-turn errors, want 0", got)
	}
}

// The full flow: a declared candidate who marries during the winter is
// withdrawn at the election stage; the others are counted.
func TestWinterElectionOfDeclaredCandidates(t *testing.T) {
	state := autumnElectionState(t)
	addNoble(state, "N7", "BER", "P2", "CCC")
	for index := range state.Nobles {
		if state.Nobles[index].ID == "N7" {
			state.Nobles[index].Sex = models.SexFemale
		}
	}
	call, err := ResolveTurn(state, testBalance(), OrdersInput{})
	if err != nil {
		t.Fatal(err)
	}
	declared, err := ResolveTurn(call.State, testBalance(), OrdersInput{Winter: []WinterSubmission{
		{Player: "P1", Lines: "K E HUG AAA"},
		{Player: "P2", Lines: "K E LEO AAA"},
		{Player: "P3", Lines: "K E ABE DDD"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	winter := declared.State
	// Both elections are offered, with their declared candidates only.
	open := ForecastWinterElections(winter, testBalance(), "P1")
	if len(open) != 2 || len(open[0].Eligible) != 2 || open[0].Eligible[0].Code != "HUG" || len(open[0].Candidates) != 1 || open[1].Eligible[0].Code != "ABE" {
		t.Fatalf("open elections = %+v", open)
	}
	// HUG marries BER (stage 5) before the count (stage 6).
	report, err := ResolveTurn(winter, testBalance(), OrdersInput{Winter: []WinterSubmission{
		{Player: "P1", Lines: "M N HUG BER\nV E LEO AAA"},
		{Player: "P2", Lines: "M N BER HUG"},
		{Player: "P3", Lines: "V E ABE DDD"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	after := report.State
	if after.ElectionCall != nil || len(after.Candidacies) != 0 {
		t.Fatalf("call %+v and candidacies %v must end with the winter", after.ElectionCall, after.Candidacies)
	}
	if after.Turn != 6 || after.Season != models.SeasonSpring || after.Year() != 2 || after.CandidacyTurns != 1 {
		t.Fatalf("after the winter: turn %d %s, year %d, want turn 6, spring of year 2", after.Turn, after.Season, after.Year())
	}
	if bishop, ok := after.BishopOf("R1"); !ok || bishop != "N2" {
		t.Fatalf("bishop of R1 = %q, %v, want N2 (HUG withdrawn after marrying)", bishop, ok)
	}
	if bishop, ok := after.BishopOf("R2"); !ok || bishop != "N3" {
		t.Fatalf("bishop of R2 = %q, %v, want N3", bishop, ok)
	}
}

func TestElectionWithoutDeclaredCandidateIsNotOfferedAndHasNoWinner(t *testing.T) {
	call, err := ResolveTurn(autumnElectionState(t), testBalance(), OrdersInput{})
	if err != nil {
		t.Fatal(err)
	}
	declared, err := ResolveTurn(call.State, testBalance(), winterSheet("P3", "K E ABE DDD"))
	if err != nil {
		t.Fatal(err)
	}
	winter := declared.State
	if open := ForecastWinterElections(winter, testBalance(), "P1"); len(open) != 1 || open[0].Seat != "DDD" {
		t.Fatalf("open elections = %+v, want the bishopric with a candidate only", open)
	}
	report, err := ResolveTurn(winter, testBalance(), winterSheet("P1", "V E HUG AAA"))
	if err != nil {
		t.Fatal(err)
	}
	var noCandidate bool
	for _, result := range report.Elections {
		if result.Seat == "AAA" {
			noCandidate = result.Result == ElectionNoCandidate && result.Winner == ""
		}
	}
	if !noCandidate {
		t.Fatalf("elections = %+v, want R1 ending with no candidate", report.Elections)
	}
	if _, ok := report.State.BishopOf("R1"); ok {
		t.Fatal("R1 got a bishop without any candidate")
	}
}

func TestRequiredPlayersDuringTheCandidacyTurn(t *testing.T) {
	state := candidacyTurnState(t)
	// P1, P2 and P3 own a man each.
	for _, player := range []models.PlayerID{"P1", "P2", "P3"} {
		if !RequiredPlayers(state)[player] {
			t.Errorf("%s with an eligible noble is not awaited", player)
		}
	}
	for index := range state.Nobles {
		if state.Nobles[index].OwnerID == "P2" {
			state.Nobles[index].Sex = models.SexFemale
		}
	}
	if RequiredPlayers(state)["P2"] {
		t.Error("P2 without an eligible noble is awaited")
	}
	if !RequiredPlayers(state)["P1"] {
		t.Error("P1 is no longer awaited")
	}
}

func TestCandidacyTurnDoesNotCountInTheCalendar(t *testing.T) {
	state := models.NewGameState()
	state.YearCount = 2
	for _, test := range []struct {
		turn, candidacyTurns int
		call                 bool
		season               models.Season
		year, calendarTurn   int
	}{
		{turn: 3, season: models.SeasonAutumn, year: 1, calendarTurn: 3},
		// The candidacy turn reads as the winter it precedes, and so does the winter.
		{turn: 4, candidacyTurns: 1, call: true, season: models.SeasonWinter, year: 1, calendarTurn: 4},
		{turn: 5, candidacyTurns: 1, season: models.SeasonWinter, year: 1, calendarTurn: 4},
		{turn: 6, candidacyTurns: 1, season: models.SeasonSpring, year: 2, calendarTurn: 5},
		{turn: 8, candidacyTurns: 1, season: models.SeasonAutumn, year: 2, calendarTurn: 7},
		{turn: 9, candidacyTurns: 2, call: true, season: models.SeasonWinter, year: 2, calendarTurn: 8},
		{turn: 10, candidacyTurns: 2, season: models.SeasonWinter, year: 2, calendarTurn: 8},
		{turn: 11, candidacyTurns: 2, season: models.SeasonSpring, year: 3, calendarTurn: 9},
	} {
		state.Turn, state.CandidacyTurns, state.Season = test.turn, test.candidacyTurns, test.season
		state.ElectionCall = nil
		if test.call {
			state.ElectionCall = &models.ElectionCall{Turn: test.turn}
		}
		if got := state.CalendarTurn(); got != test.calendarTurn {
			t.Errorf("turn %d (%d candidacy turns): calendar turn %d, want %d", test.turn, test.candidacyTurns, got, test.calendarTurn)
		}
		if state.Year() != test.year {
			t.Errorf("turn %d (%d candidacy turns): year %d, want %d", test.turn, test.candidacyTurns, state.Year(), test.year)
		}
		if err := state.Validate(); err != nil {
			t.Errorf("turn %d (%d candidacy turns): %v", test.turn, test.candidacyTurns, err)
		}
	}
}

func TestGameEndsAfterTheFinalWinterWhateverTheCandidacyTurns(t *testing.T) {
	state := electionTestState(t)
	state.YearCount = 1
	// The final winter of a one-year game, reached through a candidacy turn.
	state.CandidacyTurns, state.Turn, state.Season = 1, 5, models.SeasonWinter
	if GameFinished(state, testBalance()) {
		t.Fatal("the game ends before the final winter is resolved")
	}
	state.ElectionCall, state.Turn = &models.ElectionCall{Turn: 4}, 4
	if GameFinished(state, testBalance()) {
		t.Fatal("the game ends during the candidacy turn of the final winter")
	}
	state.ElectionCall, state.Turn, state.Season = nil, 6, models.SeasonSpring
	if !GameFinished(state, testBalance()) {
		t.Fatal("the game does not end after the final winter")
	}
}

func TestTitheAndTaxWindowsDoNotSpanTheCandidacyTurn(t *testing.T) {
	// A tithe or a tax played in the autumn (turn 3) covers turns 3 and 4: the
	// candidacy turn takes turn 4 and the winter turn 5, so the window closes
	// before any action season, exactly as it does when the winter follows.
	state := &models.GameState{
		Turn: 6, CandidacyTurns: 1, Season: models.SeasonSpring,
		TithedRegions: []models.TithedRegion{{RegionSeed: "AAA", Turn: 3}},
		TaxedFiefs:    []models.TaxedFief{{FiefID: "F1", Turn: 3}},
		Regions:       []models.Region{{ID: "R1", Seed: "AAA", Territories: []models.TerritoryID{"AAA"}}},
	}
	ctx := &resolutionContext{state: state}
	if ctx.fiefTaxWindowActive("F1") {
		t.Error("an autumn tax still opens revolts in the following spring")
	}
	if ctx.revoltEligibleByTithe("AAA") {
		t.Error("an autumn tithe still opens revolts in the following spring")
	}
	// Control: a tithe of the winter (turn 5) still reaches the spring.
	state.TithedRegions[0].Turn = 5
	if !ctx.revoltEligibleByTithe("AAA") {
		t.Error("a winter tithe no longer opens revolts in the following spring")
	}
	state.TithedRegions[0].Turn = 3
	if got := pruneTaxedFiefs(state.TaxedFiefs, state.Turn); len(got) != 0 {
		t.Errorf("taxed fiefs after the spring = %v, want none", got)
	}
	if got := pruneTithedRegions(state.TithedRegions, state.Turn); len(got) != 0 {
		t.Errorf("tithed regions after the spring = %v, want none", got)
	}
}

func TestCloneGameStateDeepCopiesTheCandidacyTurn(t *testing.T) {
	state := models.NewGameState()
	state.ElectionCall = &models.ElectionCall{Turn: 4, Elections: []models.CalledElection{{Kind: models.ElectionKing}}}
	state.Candidacies = []models.Candidacy{{Kind: models.ElectionKing, NobleID: "N1", PlayerID: "P1"}}
	clone := cloneGameState(state)
	clone.ElectionCall.Elections[0].Kind = models.ElectionPope
	clone.ElectionCall.Turn = 9
	clone.Candidacies[0].NobleID = "N2"
	if state.ElectionCall.Elections[0].Kind != models.ElectionKing || state.ElectionCall.Turn != 4 || state.Candidacies[0].NobleID != "N1" {
		t.Fatal("the candidacy turn records were aliased by the clone")
	}
}

func TestPreviewOfTheCandidacyTurnReadsTheCandidaciesOnly(t *testing.T) {
	state := candidacyTurnState(t)
	preview, err := PreviewOrders(state, testBalance(), "P1", winterSheet("P1", "K E HUG AAA\nK E OTO AAA\nG R AAA"))
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Winter) != 2 || !preview.Winter[0].Applied || preview.Winter[1].Applied || preview.Winter[1].Reason != "candidacy_already_filed" {
		t.Fatalf("winter lines = %+v, want the first candidacy applied and the second refused", preview.Winter)
	}
	if len(preview.Errors) != 2 || preview.WinterCost != nil {
		t.Fatalf("errors = %+v, cost %v", preview.Errors, preview.WinterCost)
	}
}

func TestCandidacyTurnReportHasNoRumors(t *testing.T) {
	state := candidacyTurnState(t)
	giveNobleCard(state, "P1", "ELE", "Eleonore", models.SexFemale)
	giveNobleCard(state, "P2", "GUI", "Guy", models.SexMale)
	if state.SpecialDeck == nil {
		state.SpecialDeck = &models.SpecialDeck{Hands: map[models.PlayerID][]models.SpecialCardID{}}
	}
	if len(currentHandRumorEvents(state, 4)) == 0 {
		t.Fatal("setup: the hands must give rumors outside the candidacy turn")
	}
	if report := BuildTurnReport(state, state, nil, nil); len(report.Rumors) != 0 {
		t.Errorf("candidacy turn rumors = %v, want none", report.Rumors)
	}
	regular := cloneGameState(state)
	regular.Season, regular.CandidacyTurns, regular.ElectionCall = models.SeasonAutumn, 0, nil
	if report := BuildTurnReport(regular, regular, nil, nil); len(report.Rumors) == 0 {
		t.Error("setup: a regular turn with the same hands must report rumors")
	}
}
