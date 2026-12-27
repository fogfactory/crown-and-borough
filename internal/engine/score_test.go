package engine

import (
	"fmt"
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// TestComputeScoresTerritoriesArmiesAndNoblesAloneScoreZero verifies that
// controlling territories, owning armies, and holding nobles no longer
// contribute to the score on their own (#251): only titles (fiefs, for now)
// count, per titres.md § Score de titres.
func TestComputeScoresTerritoriesArmiesAndNoblesAloneScoreZero(t *testing.T) {
	p1, p2 := models.PlayerID("P1"), models.PlayerID("P2")
	state := &models.GameState{
		Players: []models.Player{{ID: p1}, {ID: p2}},
		Territories: []models.Territory{
			{ID: "AAA"},
			{ID: "BBB"},
			{ID: "CCC"},
		},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{
			"AAA": {Resources: 3, Infrastructures: infraPointer("I1"), Army: armyPointer("A1")},
			"BBB": {Resources: 2, Infrastructures: infraPointer("I2"), Army: armyPointer("A3")},
			"CCC": {Resources: 1, Infrastructures: infraPointer("I3"), Army: armyPointer("A2")},
		},
		Infrastructures: []models.Infrastructure{
			{ID: "I1", Type: models.InfraTypeCastle, TerritoryID: "AAA"},
			{ID: "I2", Type: models.InfraTypeMill, TerritoryID: "BBB"},
			{ID: "I3", Type: models.InfraTypeVillage, TerritoryID: "CCC"},
		},
		Armies: []models.Army{
			{ID: "A1", OwnerID: p1, TerritoryID: "AAA", Size: 4},
			{ID: "A2", OwnerID: p2, TerritoryID: "CCC", Size: 2},
			{ID: "A3", OwnerID: p1, TerritoryID: "BBB", Size: 1},
		},
		Nobles: []models.Noble{
			{ID: "N1", Sex: models.SexMale, OwnerID: p1, LocationID: "AAA", Status: models.NobleStatusFree},
			{ID: "N2", Sex: models.SexMale, OwnerID: p2, LocationID: "AAA", Status: models.NobleStatusHostage},
			{ID: "N3", Sex: models.SexMale, OwnerID: p1, LocationID: "CCC", Status: models.NobleStatusDungeon},
			{ID: "N4", Sex: models.SexMale, OwnerID: p2, LocationID: "CCC", Status: models.NobleStatusFree},
		},
	}

	scores := ComputeScores(state, assetgen.Balance{})
	if got, want := scores[p1], (ScoreBreakdown{Total: 0}); got != want {
		t.Fatalf("P1 score = %#v, want %#v", got, want)
	}
	if got, want := scores[p2], (ScoreBreakdown{Total: 0}); got != want {
		t.Fatalf("P2 score = %#v, want %#v", got, want)
	}
}

// TestComputeScoresTitles verifies that each fief contributes exactly 1
// point to its owner, vacant or not, until it is dissolved, and that the
// title's rank (barony, county, duchy) does not matter (titres.md).
func TestComputeScoresTitles(t *testing.T) {
	p1, p2 := models.PlayerID("P1"), models.PlayerID("P2")
	state := &models.GameState{
		Players:         []models.Player{{ID: p1}, {ID: p2}},
		Territories:     []models.Territory{{ID: "AAA"}, {ID: "BBB"}, {ID: "CCC"}},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{},
		Fiefs: []models.Fief{
			{ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA", Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}, OwnerID: p1},
			{ID: "F2", Title: models.FiefTitleCounty, CapitalTerritoryID: "AAA", Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}, OwnerID: p1},
			{ID: "F3", Title: models.FiefTitleDuchy, CapitalTerritoryID: "AAA", Territories: []models.TerritoryID{"AAA", "BBB", "CCC"}, OwnerID: p1},
		},
	}
	scores := ComputeScores(state, assetgen.Balance{})
	if got, want := scores[p1], (ScoreBreakdown{Titles: 3, Total: 3}); got != want {
		t.Errorf("P1 score = %#v, want %#v (vacant still counts, rank does not matter)", got, want)
	}
	if got, want := scores[p2], (ScoreBreakdown{Titles: 0, Total: 0}); got != want {
		t.Errorf("P2 score = %#v, want %#v", got, want)
	}

	state.Fiefs = nil
	scores = ComputeScores(state, assetgen.Balance{})
	if got, want := scores[p1], (ScoreBreakdown{Titles: 0, Total: 0}); got != want {
		t.Errorf("P1 score after dissolution = %#v, want %#v", got, want)
	}
}

func TestWinnerForFinishedGameUsesScoreAtYearLimit(t *testing.T) {
	p1, p2 := models.PlayerID("P1"), models.PlayerID("P2")
	state := &models.GameState{
		Turn:      5,
		YearCount: 1,
		Players:   []models.Player{{ID: p1}, {ID: p2}},
		Territories: []models.Territory{
			{ID: "AAA"},
			{ID: "BBB"},
		},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{
			"AAA": {Resources: 1, Army: armyPointer("A1")},
			"BBB": {Army: armyPointer("A2")},
		},
		Armies: []models.Army{
			{ID: "A1", OwnerID: p1, TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: p2, TerritoryID: "BBB", Size: 1},
		},
		Fiefs: []models.Fief{
			{ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA", Territories: []models.TerritoryID{"AAA"}, OwnerID: p1},
		},
	}

	if !GameFinished(state, testBalance()) {
		t.Fatal("state should be finished at the year limit")
	}
	winner := WinnerForFinishedGame(state, testBalance())
	if winner == nil || *winner != p1 {
		t.Fatalf("winner = %v, want %s", winner, p1)
	}
}

func TestWinnerForFinishedGamePrefersSoleSurvivor(t *testing.T) {
	p1, p2 := models.PlayerID("P1"), models.PlayerID("P2")
	state := &models.GameState{
		Turn:      5,
		YearCount: 1,
		Players:   []models.Player{{ID: p1}, {ID: p2}},
		Territories: []models.Territory{
			{ID: "AAA"},
		},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{
			"AAA": {Army: armyPointer("A1")},
		},
		Armies: []models.Army{{ID: "A1", OwnerID: p1, TerritoryID: "AAA", Size: 1}},
		Nobles: []models.Noble{{ID: "N2", Sex: models.SexMale, OwnerID: p2, LocationID: "AAA", Status: models.NobleStatusFree}},
	}

	winner := WinnerForFinishedGame(state, testBalance())
	if winner == nil || *winner != p1 {
		t.Fatalf("winner = %v, want sole survivor %s", winner, p1)
	}
}

// TestWinnerForFinishedGameReturnsNoWinnerForExactTie covers the common
// transitional case of a 0-0 tie: neither player holds a title, so the
// duration limit ends with no winner (accepted until victory thresholds,
// #253/#254, land).
func TestWinnerForFinishedGameReturnsNoWinnerForExactTie(t *testing.T) {
	p1, p2 := models.PlayerID("P1"), models.PlayerID("P2")
	state := &models.GameState{
		Turn:      5,
		YearCount: 1,
		Players:   []models.Player{{ID: p1}, {ID: p2}},
		Territories: []models.Territory{
			{ID: "AAA"},
			{ID: "BBB"},
		},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{
			"AAA": {Army: armyPointer("A1")},
			"BBB": {Army: armyPointer("A2")},
		},
		Armies: []models.Army{
			{ID: "A1", OwnerID: p1, TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: p2, TerritoryID: "BBB", Size: 1},
		},
	}

	if winner := WinnerForFinishedGame(state, testBalance()); winner != nil {
		t.Fatalf("winner = %v, want no winner for exact tie", winner)
	}
}

func TestRequiredPlayers(t *testing.T) {
	state := &models.GameState{
		Season:  models.SeasonSpring,
		Players: []models.Player{{ID: "P1"}, {ID: "P2"}, {ID: "P3"}},
		Armies: []models.Army{
			{ID: "A1", OwnerID: "P1", Size: 1},
			{ID: "A2", OwnerID: "P2", Size: 1},
		},
		Nobles: []models.Noble{
			{ID: "N1", Sex: models.SexMale, OwnerID: "P1", Status: models.NobleStatusHostage},
			{ID: "N2", Sex: models.SexMale, OwnerID: "P2", Status: models.NobleStatusDungeon},
			{ID: "N3", Sex: models.SexMale, OwnerID: "P3", Status: models.NobleStatusFree},
		},
	}
	for _, test := range []struct {
		season models.Season
		player models.PlayerID
		want   bool
	}{
		{models.SeasonSpring, "P1", true},  // a hostage noble can still emit
		{models.SeasonSpring, "P2", false}, // a dungeon noble cannot emit
		{models.SeasonSpring, "P3", false}, // eliminated despite a free noble
		{models.SeasonWinter, "P2", true},  // winter orders need no noble
		{models.SeasonWinter, "P3", false},
	} {
		state.Season = test.season
		if got := RequiredPlayers(state)[test.player]; got != test.want {
			t.Errorf("RequiredPlayers(%s)[%s] = %v, want %v", test.season, test.player, got, test.want)
		}
	}
}

func TestRequiredPlayersWaitsForPlayerWithCardInHand(t *testing.T) {
	state := &models.GameState{
		Season:  models.SeasonSummer,
		Players: []models.Player{{ID: "P1"}},
		Armies:  []models.Army{{ID: "A1", OwnerID: "P1", Size: 1}},
		Nobles:  []models.Noble{{ID: "N1", Sex: models.SexMale, OwnerID: "P1", Status: models.NobleStatusDungeon}},
	}
	if RequiredPlayers(state)["P1"] {
		t.Fatal("RequiredPlayers = true without an emitting noble or a card")
	}
	state.SpecialDeck = &models.SpecialDeck{Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {"C1"}}}
	if !RequiredPlayers(state)["P1"] {
		t.Fatal("RequiredPlayers = false with a playable card in hand")
	}
}

func victoryBalance() assetgen.Balance {
	balance := testBalance()
	balance.Victory = assetgen.VictoryBalance{SoloTerritoryPercent: 50, AllianceTerritoryPercent: 66, ReferenceFiefSize: 4}
	return balance
}

func TestVictoryThresholdsFollowBoardSize(t *testing.T) {
	balance := victoryBalance()
	want := map[int][2]int{2: {2, 3}, 3: {3, 4}, 4: {4, 6}, 6: {6, 8}}
	for players, expected := range want {
		solo, alliance := VictoryThresholds(balance, players)
		if solo != expected[0] || alliance != expected[1] {
			t.Fatalf("thresholds(%d) = %d/%d, want %d/%d", players, solo, alliance, expected[0], expected[1])
		}
	}
	for players := 2; players <= 8; players++ {
		if solo, alliance := VictoryThresholds(balance, players); alliance <= solo {
			t.Fatalf("alliance(%d) = %d, want strictly above solo %d", players, alliance, solo)
		}
	}
	if solo, alliance := VictoryThresholds(testBalance(), 3); solo != 0 || alliance != 0 {
		t.Fatalf("thresholds without victory block = %d/%d, want disabled", solo, alliance)
	}
}

func thresholdState(fiefsForP1 int) *models.GameState {
	p1, p2 := models.PlayerID("P1"), models.PlayerID("P2")
	state := &models.GameState{
		Turn:        4,
		Season:      models.SeasonWinter,
		YearCount:   10,
		Players:     []models.Player{{ID: p1}, {ID: p2}},
		Territories: []models.Territory{{ID: "AAA"}, {ID: "BBB"}},
		TerritoryStates: map[models.TerritoryID]models.TerritoryState{
			"AAA": {Army: armyPointer("A1")},
			"BBB": {Army: armyPointer("A2")},
		},
		Armies: []models.Army{
			{ID: "A1", OwnerID: p1, TerritoryID: "AAA", Size: 1},
			{ID: "A2", OwnerID: p2, TerritoryID: "BBB", Size: 1},
		},
	}
	for i := 0; i < fiefsForP1; i++ {
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID: models.FiefID(fmt.Sprintf("F%d", i)), Title: models.FiefTitleBarony,
			CapitalTerritoryID: "AAA", Territories: []models.TerritoryID{"AAA"}, OwnerID: p1,
		})
	}
	return state
}

func TestGameEndsWhenSoloThresholdIsReached(t *testing.T) {
	balance := victoryBalance() // two players: solo threshold 2
	below := thresholdState(1)
	if GameFinished(below, balance) {
		t.Fatal("game finished below the solo threshold")
	}
	reached := thresholdState(2)
	if !GameFinished(reached, balance) {
		t.Fatal("game should end when the solo threshold is reached")
	}
	if winner := WinnerForFinishedGame(reached, balance); winner == nil || *winner != "P1" {
		t.Fatalf("winner = %v, want P1", winner)
	}
}

func TestThresholdIsOnlyReadOnceWinterBegins(t *testing.T) {
	balance := victoryBalance()
	state := thresholdState(2)
	for _, season := range []models.Season{models.SeasonSpring, models.SeasonSummer, models.SeasonAutumn} {
		state.Season = season
		if GameFinished(state, balance) {
			t.Fatalf("game finished in %s with the threshold reached", season)
		}
	}
	state.Season = models.SeasonWinter
	if !GameFinished(state, balance) {
		t.Fatal("game should end as soon as winter begins with the threshold reached")
	}
}

func TestComputeVictoryStatusReportsSoloGoalForEveryPlayer(t *testing.T) {
	status := ComputeVictoryStatus(thresholdState(0), victoryBalance())
	if status.SoloThreshold != 2 || status.AllianceThreshold != 3 {
		t.Fatalf("thresholds = %d/%d, want 2/3", status.SoloThreshold, status.AllianceThreshold)
	}
	for _, id := range []models.PlayerID{"P1", "P2"} {
		got := status.Players[id]
		if got.Mode != VictoryModeSolo || got.Required != 2 || got.Partner != nil {
			t.Fatalf("player %s victory = %+v, want solo requiring 2", id, got)
		}
	}
}

func marriageScoreState() *models.GameState {
	state := allianceState()
	for _, id := range []models.FiefID{"G1", "G2", "G3"} {
		state.Fiefs = append(state.Fiefs, models.Fief{ID: id, OwnerID: "P2", Title: models.FiefTitleBarony})
	}
	return state
}

func thirdHouseScoreState() *models.GameState {
	state := marriageScoreState()
	state.Players = append(state.Players, models.Player{ID: "P3"})
	n6 := models.NobleID("N6")
	state.Nobles = append(state.Nobles, models.Noble{ID: "N6", OwnerID: "P3", Sex: models.SexFemale})
	for _, id := range []models.FiefID{"H1", "H2"} {
		state.Fiefs = append(state.Fiefs, models.Fief{ID: id, OwnerID: "P3", HolderNobleID: &n6, Title: models.FiefTitleBarony})
	}
	return state
}

func TestComputeScoresInfluenceMarriageGivesSpouseTitles(t *testing.T) {
	balance := allianceBalance()
	state := thirdHouseScoreState()
	// N1-N3 is the head alliance of P1 and P2, which score as one player.
	// N2-N6 (weight 2) is an influence marriage with P3: P1 gains the two
	// titles of N6, P3 gains nothing (N2 holds no title).
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}, {NobleA: "N2", NobleB: "N6", Turn: 2}}
	if c, ok := MarriageCategory(state, balance, state.Marriages[1]); !ok || c != AllianceSecondary {
		t.Fatalf("setup: category = %q, want secondary", c)
	}
	scores := ComputeScores(state, balance)
	if got, want := scores["P1"], (ScoreBreakdown{Titles: 1, Alliance: 2, Ally: 3, Total: 6}); got != want {
		t.Errorf("P1 = %#v, want %#v", got, want)
	}
	if got, want := scores["P2"], (ScoreBreakdown{Titles: 3, Ally: 3, Total: 6}); got != want {
		t.Errorf("P2 = %#v, want %#v", got, want)
	}
}

func TestComputeScoresBastardMarriageGivesSpouseTitles(t *testing.T) {
	balance := allianceBalance()
	state := marriageScoreState()
	for i := range state.Nobles {
		if state.Nobles[i].ID == "N1" {
			state.Nobles[i].Dignities = []models.Dignity{models.DignityBastard}
		}
	}
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}}
	if c, ok := MarriageCategory(state, balance, state.Marriages[0]); !ok || c != AllianceSecondary {
		t.Fatalf("category = %q, %v; want secondary", c, ok)
	}
	scores := ComputeScores(state, balance)
	if want := nobleTitleCount(state, "N3"); scores["P1"].Alliance != want {
		t.Errorf("P1 alliance bonus = %d, want %d (titles of N3)", scores["P1"].Alliance, want)
	}
	if want := nobleTitleCount(state, "N1"); scores["P2"].Alliance != want {
		t.Errorf("P2 alliance bonus = %d, want %d (titles of N1)", scores["P2"].Alliance, want)
	}
	if scores["P1"].Ally != 0 || scores["P2"].Ally != 0 {
		t.Errorf("no head alliance expected, got ally %d/%d", scores["P1"].Ally, scores["P2"].Ally)
	}
}

func TestNobleTitleCountCountsEveryFiefAndTheCrown(t *testing.T) {
	state := marriageScoreState()
	n5 := models.NobleID("N5")
	for i := range state.Fiefs {
		if state.Fiefs[i].OwnerID == "P2" {
			state.Fiefs[i].HolderNobleID = &n5
		}
	}
	if got := nobleTitleCount(state, "N5"); got != 3 {
		t.Fatalf("three fiefs: count = %d, want 3", got)
	}
	state.King = &n5
	if got := nobleTitleCount(state, "N5"); got != 4 {
		t.Fatalf("three fiefs and the crown: count = %d, want 4", got)
	}
	if got := nobleTitleCount(state, "N4"); got != 0 {
		t.Fatalf("landless noble: count = %d, want 0", got)
	}
}

func TestComputeScoresMutualActiveHeadGivesNoIndividualBonus(t *testing.T) {
	state := marriageScoreState()
	holder := models.NobleID("N3")
	state.Fiefs = append(state.Fiefs, models.Fief{ID: "G4", OwnerID: "P2", HolderNobleID: &holder, Title: models.FiefTitleDuchy})
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3"}}
	if c, ok := MarriageCategory(state, allianceBalance(), state.Marriages[0]); !ok || c != AllianceHead {
		t.Fatalf("setup: category = %q, want head", c)
	}
	scores := ComputeScores(state, allianceBalance())
	if scores["P1"].Alliance != 0 || scores["P2"].Alliance != 0 {
		t.Errorf("mutual active head must give no bonus, got %#v / %#v", scores["P1"], scores["P2"])
	}
}

func TestComputeScoresNonActiveHeadIsInfluenceMarriage(t *testing.T) {
	balance := allianceBalance()
	state := marriageScoreState()
	holder3, holder4, holder2 := models.NobleID("N3"), models.NobleID("N4"), models.NobleID("N2")
	state.Fiefs = append(state.Fiefs,
		models.Fief{ID: "G4", OwnerID: "P2", HolderNobleID: &holder3, Title: models.FiefTitleDuchy},
		models.Fief{ID: "G5", OwnerID: "P2", HolderNobleID: &holder4, Title: models.FiefTitleDuchy},
		models.Fief{ID: "G6", OwnerID: "P1", HolderNobleID: &holder2, Title: models.FiefTitleDuchy})
	// Two marriages between the same houses: only the heavier (older on a tie)
	// is the active head; the second links the same pair.
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}, {NobleA: "N2", NobleB: "N4", Turn: 2}}
	if c, ok := MarriageCategory(state, balance, state.Marriages[0]); !ok || c != AllianceHead {
		t.Fatalf("setup: first marriage category = %q, want head", c)
	}
	if c, ok := MarriageCategory(state, balance, state.Marriages[1]); !ok || c != AllianceSecondary {
		t.Fatalf("setup: second marriage category = %q, want secondary", c)
	}
	scores := ComputeScores(state, balance)
	// The two houses score as one player: a second marriage between them
	// adds nothing.
	if scores["P1"].Alliance != 0 || scores["P2"].Alliance != 0 {
		t.Errorf("alliance bonuses = %d/%d, want 0/0", scores["P1"].Alliance, scores["P2"].Alliance)
	}
}

// victoryMarriageState is a three-player game (solo threshold 3, alliance 4)
// where P1 and P2 are joined by a head marriage (N1-N3, weight 3) and P3 by a
// weaker marriage to P2 (N5-N4, weight 2). P1 holds p1Fiefs fiefs and P2
// p2Fiefs.
func victoryMarriageState(p1Fiefs, p2Fiefs int) (*models.GameState, assetgen.Balance) {
	balance := victoryBalance()
	balance.Alliance = allianceBalance().Alliance
	state := &models.GameState{
		Turn:      4,
		Season:    models.SeasonWinter,
		YearCount: 10,
		Players:   []models.Player{{ID: "P1"}, {ID: "P2"}, {ID: "P3"}},
		Nobles: []models.Noble{
			{ID: "N1", OwnerID: "P1", Sex: models.SexMale},
			{ID: "N3", OwnerID: "P2", Sex: models.SexFemale},
			{ID: "N4", OwnerID: "P2", Sex: models.SexFemale},
			{ID: "N5", OwnerID: "P3", Sex: models.SexFemale},
		},
		Armies: []models.Army{{ID: "A3", OwnerID: "P3", TerritoryID: "AAA", Size: 1}},
		Marriages: []models.Marriage{
			{NobleA: "N1", NobleB: "N3"},
			{NobleA: "N5", NobleB: "N4"},
		},
	}
	for owner, count := range map[models.PlayerID]int{"P1": p1Fiefs, "P2": p2Fiefs} {
		for i := 0; i < count; i++ {
			state.Fiefs = append(state.Fiefs, models.Fief{
				ID: models.FiefID(fmt.Sprintf("%s-F%d", owner, i)), OwnerID: owner, Title: models.FiefTitleBarony,
			})
		}
	}
	return state, balance
}

func TestActiveHeadLocksPlayerToAllianceThreshold(t *testing.T) {
	state, balance := victoryMarriageState(3, 0)
	status := ComputeVictoryStatus(state, balance)
	if got := status.Players["P1"]; got.Mode != VictoryModeAlliance || got.Required != 4 || got.Partner == nil || *got.Partner != "P2" {
		t.Fatalf("P1 victory = %+v, want alliance requiring 4 with partner P2", got)
	}
	if got := status.Players["P3"]; got.Mode != VictoryModeSolo {
		t.Fatalf("P3 victory = %+v, want solo", got)
	}
	if GameFinished(state, balance) {
		t.Fatal("P1 reached the solo threshold but must not win alone")
	}
}

func TestJointMajorVictoryAndMinorVictoryThroughMarriageChain(t *testing.T) {
	state, balance := victoryMarriageState(3, 1)
	outcome := ResolveVictory(state, balance)
	if !slices.Equal(outcome.Major, []models.PlayerID{"P1", "P2"}) {
		t.Fatalf("major = %v, want [P1 P2]", outcome.Major)
	}
	if outcome.Minor == nil || *outcome.Minor != "P3" {
		t.Fatalf("minor = %v, want P3", outcome.Minor)
	}
	if winner := WinnerForFinishedGame(state, balance); winner != nil {
		t.Fatalf("sole winner = %v, want none for a joint victory", *winner)
	}

	state.Marriages = state.Marriages[:1]
	if outcome := ResolveVictory(state, balance); outcome.Minor != nil {
		t.Fatalf("minor = %v, want none without a chain", *outcome.Minor)
	}
}

func TestBastardMarriageIsNoLinkToMinorVictory(t *testing.T) {
	state, balance := victoryMarriageState(3, 1)
	for i := range state.Nobles {
		if state.Nobles[i].ID == "N5" {
			state.Nobles[i].Dignities = append(state.Nobles[i].Dignities, models.DignityBastard)
		}
	}
	if outcome := ResolveVictory(state, balance); outcome.Minor != nil {
		t.Fatalf("minor = %v, want none through a bastard marriage", *outcome.Minor)
	}
}

func TestVictoryTieBreaksOnTerritories(t *testing.T) {
	balance := victoryBalance()
	state := thresholdState(2)
	state.Fiefs = append(state.Fiefs, models.Fief{ID: "G", Title: models.FiefTitleBarony, OwnerID: "P2"},
		models.Fief{ID: "G2", Title: models.FiefTitleBarony, OwnerID: "P2"})
	if winner := WinnerForFinishedGame(state, balance); winner != nil {
		t.Fatalf("winner = %v, want none on equal score and territories", *winner)
	}
	state.Fiefs[0].Territories = []models.TerritoryID{"AAA"}
	state.Fiefs[1].Territories = []models.TerritoryID{"BBB"}
	state.Fiefs[2].Territories = []models.TerritoryID{"CCC"}
	state.Territories = append(state.Territories, models.Territory{ID: "CCC"})
	if winner := WinnerForFinishedGame(state, balance); winner == nil || *winner != "P1" {
		t.Fatalf("winner = %v, want P1 with more territories", winner)
	}
}

func TestSoloVictoryBeatsAllianceVictory(t *testing.T) {
	state, balance := victoryMarriageState(3, 1)
	for i := 0; i < 3; i++ {
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID: models.FiefID(fmt.Sprintf("P3-F%d", i)), OwnerID: "P3", Title: models.FiefTitleBarony,
		})
	}
	outcome := ResolveVictory(state, balance)
	if !slices.Equal(outcome.Major, []models.PlayerID{"P3"}) {
		t.Fatalf("major = %v, want [P3]: solo beats alliance", outcome.Major)
	}
}

func TestTiedUnitsShareMajorVictory(t *testing.T) {
	balance := victoryBalance()
	state := thresholdState(2)
	for i := 0; i < 2; i++ {
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID: models.FiefID(fmt.Sprintf("Q%d", i)), Title: models.FiefTitleBarony, OwnerID: "P2",
		})
	}
	outcome := ResolveVictory(state, balance)
	if !slices.Equal(outcome.Major, []models.PlayerID{"P1", "P2"}) {
		t.Fatalf("major = %v, want [P1 P2] sharing the victory", outcome.Major)
	}
	if winner := WinnerForFinishedGame(state, balance); winner != nil {
		t.Fatalf("sole winner = %v, want none when tied", *winner)
	}
}

func TestAllyShareIsPartnerOwnScoreWithoutRecursion(t *testing.T) {
	state, balance := victoryMarriageState(3, 1)
	scores := ComputeScores(state, balance)
	// P2: 1 title + 3 from the influence marriage with P3 (N5 holds 3 fiefs).
	n5, n4 := models.NobleID("N5"), models.NobleID("N4")
	state.Fiefs = append(state.Fiefs, models.Fief{ID: "P3-F0", OwnerID: "P3", HolderNobleID: &n5, Title: models.FiefTitleBarony},
		models.Fief{ID: "P3-F1", OwnerID: "P3", HolderNobleID: &n5, Title: models.FiefTitleBarony}, models.Fief{ID: "P3-F2", OwnerID: "P3", HolderNobleID: &n5, Title: models.FiefTitleBarony})
	for i := range state.Fiefs {
		if state.Fiefs[i].ID == "P2-F0" {
			state.Fiefs[i].HolderNobleID = &n4
		}
	}
	scores = ComputeScores(state, balance)
	p1, p2 := scores["P1"], scores["P2"]
	if p1.Titles != 3 || p1.Alliance != 0 || p1.Ally != 4 || p1.Total != 7 {
		t.Fatalf("P1 = %+v, want titles 3, ally 4 (P2: 1 title + 3 influence), total 7", p1)
	}
	if p2.Titles != 1 || p2.Alliance != 3 || p2.Ally != 3 || p2.Total != 7 {
		t.Fatalf("P2 = %+v, want titles 1, alliance 3, ally 3 (P1's titles only), total 7", p2)
	}
	if scores["P3"].Ally != 0 {
		t.Fatalf("P3 is solo, ally = %d, want 0", scores["P3"].Ally)
	}
}

func TestComputeScoresCrownIsOneTitleStackedWithFiefs(t *testing.T) {
	state := allianceState()
	balance := allianceBalance()
	if got := ComputeScores(state, balance)["P1"].Titles; got != 1 {
		t.Fatalf("P1 titles without a king = %d, want 1", got)
	}
	king := models.NobleID("N1")
	state.King = &king
	scores := ComputeScores(state, balance)
	if scores["P1"].Titles != 2 {
		t.Fatalf("P1 titles with the king holding a duchy = %d, want 2", scores["P1"].Titles)
	}
	if scores["P2"].Titles != 0 {
		t.Fatalf("P2 titles = %d, want 0", scores["P2"].Titles)
	}
}

func TestComputeScoresPapacyIsOneTitleStackedWithFiefs(t *testing.T) {
	state := allianceState()
	balance := allianceBalance()
	pope := models.NobleID("N1")
	state.Pope = &pope
	scores := ComputeScores(state, balance)
	if scores["P1"].Titles != 2 {
		t.Fatalf("P1 titles with the pope holding a duchy = %d, want 2", scores["P1"].Titles)
	}
	if scores["P2"].Titles != 0 {
		t.Fatalf("P2 titles = %d, want 0", scores["P2"].Titles)
	}
}

func TestComputeScoresDignitiesScoreNothing(t *testing.T) {
	state := allianceState()
	balance := allianceBalance()
	before := ComputeScores(state, balance)["P1"].Titles
	for index := range state.Nobles {
		if state.Nobles[index].ID == "N1" {
			state.Nobles[index].Dignities = append(state.Nobles[index].Dignities,
				models.DignityBastard, models.DignityCardinal)
		}
	}
	if got := ComputeScores(state, balance)["P1"].Titles; got != before {
		t.Fatalf("P1 titles with dignities = %d, want %d", got, before)
	}
}

func hostageScoreState() *models.GameState {
	state := marriageScoreState()
	n5 := models.NobleID("N5")
	for i := range state.Fiefs {
		if state.Fiefs[i].OwnerID == "P2" {
			state.Fiefs[i].HolderNobleID = &n5
		}
	}
	return state
}

func TestComputeScoresHostageGivesTitlesToHolder(t *testing.T) {
	state := hostageScoreState()
	for i := range state.Nobles {
		if state.Nobles[i].ID == "N5" {
			state.Nobles[i].Status = models.NobleStatusHostage
			state.Nobles[i].LocationID = "HOSTAGE_AT"
		}
	}
	state.Armies = append(state.Armies, models.Army{ID: "AH", OwnerID: "P1", TerritoryID: "HOSTAGE_AT", Size: 1})
	scores := ComputeScores(state, allianceBalance())
	if got := scores["P1"].Hostages; got != 3 {
		t.Fatalf("holder hostages = %d, want 3", got)
	}
	if got := scores["P2"].Titles; got != 3 || scores["P2"].Hostages != 0 {
		t.Fatalf("owner keeps its titles: %+v", scores["P2"])
	}
	if scores["P1"].Total != scores["P1"].Titles+scores["P1"].Alliance+3 {
		t.Fatalf("total %+v does not include the hostage bonus", scores["P1"])
	}
}

func TestComputeScoresHostageSpouseCountsOncePerHouse(t *testing.T) {
	state := thirdHouseScoreState()
	// N2 (P1) is married to N6 (P3) through an influence marriage, and P1
	// also holds N6 hostage: P1 counts N6 once.
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}, {NobleA: "N2", NobleB: "N6", Turn: 2}}
	for i := range state.Nobles {
		if state.Nobles[i].ID == "N6" {
			state.Nobles[i].Status = models.NobleStatusHostage
			state.Nobles[i].LocationID = "HOSTAGE_AT"
		}
	}
	state.Armies = append(state.Armies, models.Army{ID: "AH", OwnerID: "P1", TerritoryID: "HOSTAGE_AT", Size: 1})
	scores := ComputeScores(state, allianceBalance())
	if scores["P1"].Alliance != 2 || scores["P1"].Hostages != 0 {
		t.Fatalf("P1 = %+v, want the spouse counted once (alliance 2, hostages 0)", scores["P1"])
	}
}

func TestComputeScoresPartnerHoldsThirdPartyHostage(t *testing.T) {
	state := thirdHouseScoreState()
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}}
	for i := range state.Nobles {
		if state.Nobles[i].ID == "N6" {
			state.Nobles[i].Status = models.NobleStatusHostage
			state.Nobles[i].LocationID = "HOSTAGE_AT"
		}
	}
	state.Armies = append(state.Armies, models.Army{ID: "AH", OwnerID: "P2", TerritoryID: "HOSTAGE_AT", Size: 1})
	scores := ComputeScores(state, allianceBalance())
	if scores["P1"].Total != 1+3+2 || scores["P2"].Total != 1+3+2 {
		t.Fatalf("pair totals = %d/%d, want 6 each (the partner's hostage counts for the pair)", scores["P1"].Total, scores["P2"].Total)
	}
}

func TestComputeScoresHeadAllianceScoresAsOnePlayer(t *testing.T) {
	state := hostageScoreState()
	// N1-N3 is the head alliance between P1 and P2. P1 holds N5 (P2) hostage:
	// the partner's own noble adds nothing to the pair.
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}}
	for i := range state.Nobles {
		if state.Nobles[i].ID == "N5" {
			state.Nobles[i].Status = models.NobleStatusHostage
			state.Nobles[i].LocationID = "HOSTAGE_AT"
		}
	}
	state.Armies = append(state.Armies, models.Army{ID: "AH", OwnerID: "P1", TerritoryID: "HOSTAGE_AT", Size: 1})
	scores := ComputeScores(state, allianceBalance())
	if scores["P1"].Hostages != 0 {
		t.Fatalf("P1 hostages = %d, want 0 (partner's noble)", scores["P1"].Hostages)
	}
	if scores["P1"].Total != scores["P2"].Total || scores["P1"].Total != scores["P1"].Titles+scores["P2"].Titles {
		t.Fatalf("pair totals = %d/%d, want the sum of titles", scores["P1"].Total, scores["P2"].Total)
	}
}
