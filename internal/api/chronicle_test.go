package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// chronicleRoster lists the nobles each report of the fixture shows: id, code,
// owner, and the first and last report index they appear in.
var chronicleRoster = []struct {
	id, code string
	owner    models.PlayerID
	from, to int
}{
	{"N1", "ALA", "P1", 0, 3}, {"N2", "BOB", "P1", 0, 3},
	{"N3", "CAL", "P2", 0, 3}, {"N4", "DAN", "P2", 0, 3}, {"N6", "FAY", "P2", 0, 3},
	{"N7", "HAL", "P3", 0, 1}, {"N8", "IAN", "P3", 0, 0},
	{"N5", "EVE", "P1", 1, 3}, {"N9", "GUS", "P3", 2, 3},
}

func chronicleNobles(owner models.PlayerID, index int) []engine.NobleReport {
	nobles := []engine.NobleReport{}
	for _, entry := range chronicleRoster {
		if entry.owner == owner && index >= entry.from && index <= entry.to {
			nobles = append(nobles, engine.NobleReport{Noble: models.NobleID(entry.id), Code: models.NobleCode(entry.code), Name: entry.code + " name", Owner: owner})
		}
	}
	return nobles
}

// chronicleFixtureSnapshot is a finished game of four reports that gives every
// award a laureate.
func chronicleFixtureSnapshot() store.GameSnapshot {
	scores := map[models.PlayerID][]int{"P1": {5, 2, 3, 9}, "P2": {4, 8, 6, 2}, "P3": {3, 3, 3, 3}}
	reports := make([]store.ReportRecord, 4)
	for index := range reports {
		report := engine.TurnReport{Header: models.CalendarPosition{Turn: index, CalendarTurn: index + 1, Year: 1, Season: models.SeasonSpring}}
		for _, player := range []models.PlayerID{"P1", "P2", "P3"} {
			report.Players = append(report.Players, engine.PlayerReport{
				ID: player, ScoreAfter: engine.ScoreBreakdown{Total: scores[player][index], Titles: scores[player][index] - 1, Alliance: 1},
				ControlledAfter: 2 + index, ResourcesAfter: 10 * index,
				Armies: []engine.ArmyReport{{ID: "A", Owner: player, Size: 3}, {ID: "B", Owner: player, Size: index}},
				Nobles: chronicleNobles(player, index),
			})
		}
		reports[index] = store.ReportRecord{Report: report}
	}
	fight := func(territory models.TerritoryID, attacker, defender models.ArmyID, winner models.ArmyID, attackerOwner, defenderOwner models.PlayerID) engine.CombatReport {
		return engine.CombatReport{
			Territory: territory, Winner: winner, Reason: "attack_wins",
			Contenders: []engine.CombatContender{
				{ArmyID: attacker, OwnerID: attackerOwner, Force: 4},
				{ArmyID: defender, OwnerID: defenderOwner, Force: 3, Defender: true},
			},
		}
	}
	// Combats and the nobles leading the winning armies.
	reports[0].Report.Combats = []engine.CombatReport{fight("AAA", "A1", "B1", "A1", "P1", "P2")}
	reports[0].Report.Orders = []engine.OrderReport{{Army: "A1", Noble: "ALA", Owner: "P1"}}
	reports[1].Report.Combats = []engine.CombatReport{fight("AAA", "A1", "B1", "A1", "P1", "P2")}
	reports[1].Report.Orders = []engine.OrderReport{{Army: "A1", Noble: "ALA", Owner: "P1"}}
	reports[2].Report.Combats = []engine.CombatReport{fight("AAA", "A1", "B1", "B1", "P1", "P2")}
	reports[2].Report.Orders = []engine.OrderReport{{Army: "B1", Noble: "CAL", Owner: "P2"}}
	reports[3].Report.Combats = []engine.CombatReport{fight("BBB", "C9", "D1", "C9", "P3", "P1"), fight("AAA", "A1", "B1", "B1", "P1", "P2")}
	reports[3].Report.Orders = []engine.OrderReport{{Army: "C9", Noble: "GUS", Owner: "P3"}, {Army: "D1", Noble: "BOB", Owner: "P1"}}
	// Marriages: ALA marries CAL, is dissolved from her, then marries DAN.
	reports[1].Report.Marriages = []engine.MarriageReport{{Outcome: engine.OutcomeSuccess, Noble: "N1", NobleCode: "ALA", NobleName: "ALA name", Owner: "P1", Spouse: "N3", SpouseCode: "CAL", SpouseName: "CAL name", SpouseOwner: "P2"}}
	reports[2].Report.Marriages = []engine.MarriageReport{{Outcome: engine.OutcomeDissolved, Noble: "N1", NobleCode: "ALA", Owner: "P1", Spouse: "N3", SpouseCode: "CAL", SpouseOwner: "P2"}}
	reports[3].Report.Marriages = []engine.MarriageReport{{Outcome: engine.OutcomeSuccess, Noble: "N1", NobleCode: "ALA", Owner: "P1", Spouse: "N4", SpouseCode: "DAN", SpouseOwner: "P2"}}
	// The head alliances the engine records after each turn.
	for _, index := range []int{1, 3} {
		reports[index].Report.HeadAlliances = []engine.HeadAlliance{{Players: [2]models.PlayerID{"P1", "P2"}, Marriages: 1}}
	}
	// Rent paid by two fiefs.
	reports[0].Report.Income = []engine.IncomeReport{
		{Owner: "P1", Fief: "FFF", Title: models.FiefTitleBarony, Kind: engine.IncomeKindRent, Credited: 5, FiefTerritories: []models.TerritoryID{"FFF", "FGF"}},
		{Owner: "P2", Fief: "GGG", Title: models.FiefTitleBarony, Kind: engine.IncomeKindRent, Credited: 3},
		{Owner: "P2", Kind: engine.IncomeKindOccupation, Credited: 9},
	}
	reports[1].Report.Income = []engine.IncomeReport{{Owner: "P1", Fief: "FFF", Title: models.FiefTitleBarony, Kind: engine.IncomeKindRent, Credited: 5, FiefTerritories: []models.TerritoryID{"FFF", "FGF"}}}
	// A territory that changed hands twice.
	hand := engine.MoveReport{Kind: engine.EventTypeControlChanged, Territory: "CCC", PreviousOwner: "P1", Owner: "P2"}
	reports[1].Report.Moves = []engine.MoveReport{hand}
	reports[2].Report.Moves = []engine.MoveReport{hand}
	// Ills of the fief FFF: a plague on its region, a conquest, two turns occupied.
	reports[1].Report.SeasonEffects = []engine.SeasonEffectReport{
		{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindPlague, Region: "RRR"},
		{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindPlague, Region: "RRR", Army: "A2", Owner: "P2", SizeBefore: 5, SizeAfter: 3},
		{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindBadWeather, Region: "SSS", Owner: "P3"},
		{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindFamine, Region: "TTT", Owner: "P1"},
	}
	// HAL is assassinated at AAA by a card of P1 (the lineage names the author).
	reports[2].Report.SeasonEffects = []engine.SeasonEffectReport{
		{Kind: engine.EventTypeAssassination, Owner: "P1", Noble: "HAL", Territory: "AAA", VictimOwner: "P3"},
		// A lord taxes his fief and a house collects the tithe of a bishopric.
		{Kind: engine.EventTypeBonusEffect, CardKind: models.CardKindSeigneurialTax, Owner: "P1", Territory: "FFF", Fief: models.FiefTitleBarony},
		{Kind: engine.EventTypeBonusEffect, CardKind: models.CardKindSeigneurialTax, Owner: "P3", Territory: "RRR", Reason: "tithe"},
	}
	reports[2].Report.Fiefs = []engine.FiefReport{
		{Kind: engine.EventTypeFiefConquered, Owner: "P2", PreviousOwner: "P1", Capital: "FFF", Title: models.FiefTitleBarony, Territories: []models.TerritoryID{"FFF", "FGF"}, Reason: "conquest"},
		{Kind: engine.EventTypeFiefMemberOccupied, Capital: "FFF", Territory: "FGF", Owner: "P1", Occupant: "P2"},
	}
	reports[3].Report.Fiefs = []engine.FiefReport{{Kind: engine.EventTypeFiefMemberOccupied, Capital: "FFF", Territory: "FGF", Owner: "P1", Occupant: "P2"}}
	// FAY receives a hidden dignity and is never unmasked; EVE gets a fief.
	reports[1].Report.Winter = &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Kind: engine.EventTypeDignity, Player: "P2", Outcome: engine.OutcomeSuccess, NobleCode: "FAY", NobleName: "FAY name", Dignity: models.DignityWitch},
		{Kind: engine.EventTypeFiefFounded, Player: "P1", Outcome: engine.OutcomeSuccess, NobleCode: "BOB", NobleName: "BOB name", Territory: "FFF", Title: models.FiefTitleBarony},
		{Kind: engine.EventTypeFiefAnnexed, Player: "P1", Outcome: engine.OutcomeSuccess, NobleCode: "BOB", NobleName: "BOB name", Territory: "FGF", Title: models.FiefTitleBarony},
		{Kind: engine.EventTypeClaim, Player: "P2", Outcome: engine.OutcomeSuccess, NobleCode: "DAN", NobleName: "DAN name", ClaimTarget: "ALA", ClaimTargetName: "ALA name"},
		{Kind: engine.EventTypeDignity, Player: "P3", Outcome: engine.OutcomeSuccess, NobleCode: "HAL", NobleName: "HAL name", Dignity: models.DignityBastard},
		{Kind: engine.EventTypeProsperityFounded, Player: "P1", Outcome: engine.OutcomeSuccess, Source: "FFF", Target: "FGF", Reason: "prosperity_fief"},
	}}
	// A hostage taken, troops lost to a sacrifice and to a slaughter.
	reports[1].Report.Nobles = []engine.NobleReport{{
		Kind: engine.EventTypeCapture, Noble: "N7", Code: "HAL", Name: "HAL name", Owner: "P3", Captor: "P1", Territory: "AAA",
		PreviousStatus: models.NobleStatusFree, Status: models.NobleStatusHostage,
	}}
	reports[1].Report.SeasonEffects = append(reports[1].Report.SeasonEffects,
		engine.SeasonEffectReport{Kind: engine.EventTypeSacrifice, Owner: "P1", Territory: "AAA", Troops: 2},
		engine.SeasonEffectReport{Kind: engine.EventTypeSlaughter, Owner: "P2", VictimOwner: "P3", Territory: "AAA", Troops: 3, Cards: 2},
	)
	reports[2].Report.Winter = &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Kind: engine.EventTypeFiefAssigned, Player: "P1", NobleCode: "EVE", Noble: "N5", Territory: "FFF", Title: models.FiefTitleBarony},
	}}
	// Two royal elections: P2 and P3 back the winner of the second, P2 the first.
	reports[2].Report.Elections = []engine.ElectionResult{{
		Kind: models.ElectionKing, Result: engine.ElectionElected, Winner: "N1", Cast: 6,
		Candidates: []engine.ElectionCandidate{{Noble: "N1", NobleCode: "ALA", NobleName: "ALA name", Owner: "P1", Votes: 5}},
		Ballots:    []engine.ElectionBallot{{Player: "P1", Noble: "N1", Voices: 3}, {Player: "P2", Noble: "N1", Voices: 2}, {Player: "P3", Voices: 1}},
	}}
	reports[3].Report.Elections = []engine.ElectionResult{{
		Kind: models.ElectionKing, Result: engine.ElectionElected, Winner: "N5", Cast: 6,
		Candidates: []engine.ElectionCandidate{{Noble: "N5", NobleCode: "EVE", NobleName: "EVE name", Owner: "P1", Votes: 6}},
		Ballots:    []engine.ElectionBallot{{Player: "P1", Noble: "N5", Voices: 3}, {Player: "P2", Noble: "N5", Voices: 2}, {Player: "P3", Noble: "N5", Voices: 1}},
	}}

	state := &models.GameState{
		Regions: []models.Region{{ID: "R1", Seed: "RRR", Territories: []models.TerritoryID{"FGF", "ZZZ"}}},
		Nobles: []models.Noble{
			{Code: "ALA", Sex: models.SexFemale}, {Code: "BOB", Sex: models.SexMale}, {Code: "CAL", Sex: models.SexFemale},
			{Code: "DAN", Sex: models.SexMale}, {Code: "EVE", Sex: models.SexFemale}, {Code: "FAY", Sex: models.SexMale, SecretSex: models.SexFemale},
			{Code: "GUS", Sex: models.SexMale},
		},
		RemovedNobles: []models.RemovedNoble{
			{ID: "N7", Code: "HAL", Sex: models.SexMale, OwnerID: "P3", Cause: models.DeathCauseAssassination, Turn: 2, Author: "P1"},
			{ID: "N8", Code: "IAN", Sex: models.SexMale, OwnerID: "P3", Cause: models.DeathCauseFamine, Turn: 1},
		},
	}
	return store.GameSnapshot{ID: "game-1", Status: store.StatusFinished, Reports: reports, State: state}
}

// buildChronicleOf builds the chronicle of a fixture snapshot.
func buildChronicleOf(snapshot store.GameSnapshot, viewer models.PlayerID) chronicleView {
	source := store.ChronicleSource{ID: snapshot.ID, Status: snapshot.Status, Reports: snapshot.Reports}
	if snapshot.State != nil {
		source.State = store.ChronicleStateOf(snapshot.State)
	}
	return buildChronicle(source, viewer)
}

// Once the game is finished the chronicle is built from the full reports, so
// every house and the observer read the same one: it is what lets the cache
// leave the viewer out of the key of a finished game.
func TestFinishedChronicleDoesNotDependOnTheViewer(t *testing.T) {
	snapshot := chronicleFixtureSnapshot()
	var want []byte
	for _, viewer := range []models.PlayerID{"P1", "P2", "P3", models.SpectatorViewer} {
		encoded, err := json.Marshal(buildChronicleOf(snapshot, viewer))
		if err != nil {
			t.Fatal(err)
		}
		if want == nil {
			want = encoded
			continue
		}
		if string(encoded) != string(want) {
			t.Errorf("the finished chronicle read by %s differs from the first reader's", viewer)
		}
	}
}

func awardOf(t *testing.T, view chronicleView, kind string) chronicleAward {
	t.Helper()
	for _, award := range view.Awards {
		if award.Kind == kind {
			return award
		}
	}
	t.Fatalf("no %s award in %+v", kind, view.Awards)
	return chronicleAward{}
}

func hasAward(view chronicleView, kind string) bool {
	for _, award := range view.Awards {
		if award.Kind == kind {
			return true
		}
	}
	return false
}

func TestChronicleSeriesMatchPlayerReports(t *testing.T) {
	snapshot := chronicleFixtureSnapshot()
	view := buildChronicleOf(snapshot, "P1")
	if len(view.Turns) != len(snapshot.Reports) {
		t.Fatalf("turns = %d, want %d", len(view.Turns), len(snapshot.Reports))
	}
	for index, turn := range view.Turns {
		if turn.Index != index || turn.Header != snapshot.Reports[index].Report.Header {
			t.Errorf("turn %d = %d %+v", index, turn.Index, turn.Header)
		}
		for position, point := range turn.Players {
			report := snapshot.Reports[index].Report.Players[position]
			troops := 0
			for _, army := range report.Armies {
				troops += army.Size
			}
			want := chroniclePoint{
				Player: report.ID, Score: report.ScoreAfter.Total, Titles: report.ScoreAfter.Titles, Alliance: report.ScoreAfter.Alliance,
				Territories: report.ControlledAfter, Troops: troops, Resources: report.ResourcesAfter,
				Nobles: len(report.Nobles), Marriages: point.Marriages,
			}
			if point != want {
				t.Errorf("turn %d %s = %+v, want %+v", index, report.ID, point, want)
			}
		}
	}
}

func TestChronicleFollowsActiveMarriagesAndAlliances(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P1")
	marriages := func(turn int, player models.PlayerID) int {
		for _, point := range view.Turns[turn].Players {
			if point.Player == player {
				return point.Marriages
			}
		}
		return -1
	}
	// ALA marries CAL (turn 1), the pope dissolves it (turn 2), ALA marries DAN (turn 3).
	for turn, want := range []int{0, 1, 0, 1} {
		if marriages(turn, "P1") != want || marriages(turn, "P2") != want || marriages(turn, "P3") != 0 {
			t.Errorf("turn %d marriages = P1 %d P2 %d P3 %d, want %d, %d, 0", turn, marriages(turn, "P1"), marriages(turn, "P2"), marriages(turn, "P3"), want, want)
		}
		wantAlliances := []chronicleAlliance{}
		if want == 1 {
			wantAlliances = []chronicleAlliance{{Players: [2]models.PlayerID{"P1", "P2"}, Marriages: 1}}
		}
		if !reflect.DeepEqual(view.Turns[turn].Alliances, wantAlliances) {
			t.Errorf("turn %d alliances = %+v, want %+v", turn, view.Turns[turn].Alliances, wantAlliances)
		}
	}
}

func TestChronicleDeathEndsAMarriageWithoutAReport(t *testing.T) {
	snapshot := chronicleFixtureSnapshot()
	// HAL (P3) marries FAY (P2) at turn 0, then dies: he leaves the noble lists at turn 2.
	snapshot.Reports[0].Report.Marriages = []engine.MarriageReport{{Outcome: engine.OutcomeSuccess, Noble: "N7", NobleCode: "HAL", Owner: "P3", Spouse: "N6", SpouseCode: "FAY", SpouseOwner: "P2"}}
	view := buildChronicleOf(snapshot, "P1")
	for turn, want := range []int{1, 1, 0, 0} {
		for _, point := range view.Turns[turn].Players {
			if point.Player == "P3" && point.Marriages != want {
				t.Errorf("turn %d P3 marriages = %d, want %d", turn, point.Marriages, want)
			}
		}
	}
}

func TestChronicleAwardsOfAFinishedGame(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P2")
	if !view.Finished {
		t.Fatal("finished = false")
	}
	check := func(kind, category string, laureate chronicleLaureate, value float64, turn int) chronicleAward {
		t.Helper()
		award := awardOf(t, view, kind)
		if award.Category != category || award.Laureate != laureate || award.Value != value || award.Turn != turn {
			t.Errorf("%s = %s %+v value %v turn %d, want %s %+v value %v turn %d", kind, award.Category, award.Laureate, award.Value, award.Turn, category, laureate, value, turn)
		}
		return award
	}
	sexes := map[string]models.Sex{"ALA": models.SexFemale, "EVE": models.SexFemale, "HAL": models.SexMale, "FAY": models.SexFemale}
	noble := func(code, owner string) chronicleLaureate {
		return chronicleLaureate{Noble: models.NobleCode(code), NobleName: code + " name", Player: models.PlayerID(owner), Sex: sexes[code]}
	}

	sword := check(AwardSwordOfHonor, AwardCategoryPersonage, noble("ALA", "P1"), 2, 1)
	if len(sword.RunnersUp) != 2 || sword.RunnersUp[0].Laureate.Noble != "CAL" || sword.RunnersUp[1].Laureate.Noble != "GUS" {
		t.Errorf("sword runners-up = %+v", sword.RunnersUp)
	}
	rising := check(AwardRisingStar, AwardCategoryPersonage, noble("EVE", "P1"), 1, 2)
	if len(rising.RunnersUp) != 1 || rising.RunnersUp[0].Laureate.Noble != "GUS" {
		t.Errorf("rising star runners-up = %+v", rising.RunnersUp)
	}
	last := check(AwardLastBreath, AwardCategoryPersonage, noble("HAL", "P3"), 2, 2)
	if last.Data["cause"] != models.DeathCauseAssassination || len(last.RunnersUp) != 1 || last.RunnersUp[0].Laureate.Noble != "IAN" {
		t.Errorf("last breath = %+v", last)
	}
	check(AwardGallant, AwardCategoryPersonage, noble("ALA", "P1"), 2, 3)
	masked := check(AwardMaskedLady, AwardCategoryPersonage, noble("FAY", "P2"), 2, 1)
	if !reflect.DeepEqual(masked.Data["dignities"], []models.Dignity{models.DignityWitch}) || masked.Data["end"] != MaskEndOfGame || masked.Data["until"] != 3 {
		t.Errorf("masked lady data = %+v", masked.Data)
	}

	check(AwardFieldOfMars, AwardCategoryTerritory, chronicleLaureate{Territory: "AAA"}, 4, 3)
	check(AwardUnbreachedRampart, AwardCategoryTerritory, chronicleLaureate{Territory: "AAA"}, 2, 3)
	check(AwardWanderingBanner, AwardCategoryTerritory, chronicleLaureate{Territory: "CCC", Player: "P2"}, 2, 2)
	plenty := check(AwardLandOfPlenty, AwardCategoryTerritory, chronicleLaureate{Territory: "FFF", Player: "P1"}, 10, 1)
	if len(plenty.RunnersUp) != 0 {
		t.Errorf("a territory award has runners-up: %+v", plenty.RunnersUp)
	}
	cursed := check(AwardCursedFief, AwardCategoryTerritory, chronicleLaureate{Territory: "FFF", Player: "P1"}, 3, 3)
	if cursed.Data["calamities"] != 1 || cursed.Data["handovers"] != 1 || cursed.Data["turnsOccupied"] != 2 {
		t.Errorf("cursed fief breakdown = %+v", cursed.Data)
	}

	check(AwardPhoenix, AwardCategoryHouse, chronicleLaureate{Player: "P1"}, 7, 1)
	check(AwardWheelOfFortune, AwardCategoryHouse, chronicleLaureate{Player: "P2"}, 6, 1)
	check(AwardKingmaker, AwardCategoryHouse, chronicleLaureate{Player: "P2"}, 2, 3)
}

func TestChronicleAwardsAreDroppedWithoutAClearLaureate(t *testing.T) {
	snapshot := chronicleFixtureSnapshot()
	// Kingmaker: P2 and P3 back the same winner once, the same turn.
	snapshot.Reports[2].Report.Elections = nil
	// Gallant: the lone noble with two marriages no longer has them.
	snapshot.Reports[3].Report.Marriages = nil
	// No death of note and no hidden dignity.
	snapshot.State.RemovedNobles = []models.RemovedNoble{{ID: "N7", Code: "HAL", OwnerID: "P3", Cause: models.DeathCauseNatural, Turn: 2}}
	snapshot.Reports[1].Report.Winter = nil
	view := buildChronicleOf(snapshot, "P1")
	for _, kind := range []string{AwardKingmaker, AwardGallant, AwardLastBreath, AwardMaskedLady} {
		if hasAward(view, kind) {
			t.Errorf("award %s given without a clear laureate: %+v", kind, awardOf(t, view, kind))
		}
	}
	// Phoenix and wheel of fortune: a house that never fell or recovered.
	for _, report := range snapshot.Reports {
		for index := range report.Report.Players {
			report.Report.Players[index].ScoreAfter = engine.ScoreBreakdown{Titles: 4, Total: 4}
		}
	}
	view = buildChronicleOf(snapshot, "P1")
	if hasAward(view, AwardPhoenix) || hasAward(view, AwardWheelOfFortune) {
		t.Errorf("flat scores gave awards: %+v", view.Awards)
	}
	// Territories under their threshold: a single combat, no change of hands.
	snapshot.Reports[1].Report.Combats, snapshot.Reports[2].Report.Combats = nil, nil
	snapshot.Reports[3].Report.Combats = snapshot.Reports[3].Report.Combats[:1]
	snapshot.Reports[1].Report.Moves, snapshot.Reports[2].Report.Moves = nil, nil
	view = buildChronicleOf(snapshot, "P1")
	for _, kind := range []string{AwardFieldOfMars, AwardUnbreachedRampart, AwardWanderingBanner} {
		if hasAward(view, kind) {
			t.Errorf("award %s given under its threshold", kind)
		}
	}
	// Sword of honor: a tie on value and turn.
	snapshot.Reports[0].Report.Combats = nil
	snapshot.Reports[3].Report.Combats = []engine.CombatReport{
		{Territory: "BBB", Winner: "C9", Contenders: []engine.CombatContender{{ArmyID: "C9", OwnerID: "P3"}, {ArmyID: "D1", OwnerID: "P1", Defender: true}}},
		{Territory: "DDD", Winner: "D2", Contenders: []engine.CombatContender{{ArmyID: "D2", OwnerID: "P1"}, {ArmyID: "C8", OwnerID: "P3", Defender: true}}},
	}
	snapshot.Reports[3].Report.Orders = []engine.OrderReport{{Army: "C9", Noble: "GUS"}, {Army: "D2", Noble: "BOB"}}
	view = buildChronicleOf(snapshot, "P1")
	if hasAward(view, AwardSwordOfHonor) {
		t.Errorf("a tie gave the sword of honor to %+v", awardOf(t, view, AwardSwordOfHonor).Laureate)
	}
}

func TestChronicleHasNoAwardUntilTheGameIsFinished(t *testing.T) {
	snapshot := chronicleFixtureSnapshot()
	snapshot.Status = store.StatusPlaying
	view := buildChronicleOf(snapshot, "P1")
	if view.Finished || len(view.Awards) != 0 {
		t.Errorf("running game: finished %v awards %+v", view.Finished, view.Awards)
	}
	encoded, err := json.Marshal(view)
	if err != nil || !strings.Contains(string(encoded), `"awards":[]`) {
		t.Errorf("awards must be an empty array: %s (%v)", encoded, err)
	}
}

func TestChronicleHighlights(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P1")
	kinds := map[string][]chronicleHighlight{}
	for _, highlight := range view.Highlights {
		kinds[highlight.Kind] = append(kinds[highlight.Kind], highlight)
	}
	if got := len(kinds[HighlightMarriage]); got != 2 {
		t.Errorf("marriages = %d", got)
	}
	if got := kinds[HighlightMarriageDissolved]; len(got) != 1 || got[0].Turn != 2 || !reflect.DeepEqual(got[0].Players, []models.PlayerID{"P1", "P2"}) {
		t.Errorf("dissolved marriage = %+v", got)
	}
	if got := kinds[HighlightElection]; len(got) != 2 || !reflect.DeepEqual(got[1].Nobles, []models.NobleCode{"EVE"}) || !reflect.DeepEqual(got[1].Players, []models.PlayerID{"P1"}) {
		t.Errorf("elections = %+v", got)
	}
	if got := kinds[HighlightFiefConquered]; len(got) != 1 || got[0].Territory != "FFF" || !reflect.DeepEqual(got[0].Players, []models.PlayerID{"P1", "P2"}) {
		t.Errorf("fief conquered = %+v", got)
	}
	if got := kinds[HighlightCalamity]; len(got) != 3 || got[0].Territory != "RRR" || got[0].Data["cardKind"] != models.CardKindPlague ||
		got[1].Data["cardKind"] != models.CardKindBadWeather || got[2].Data["cardKind"] != models.CardKindFamine {
		t.Errorf("calamities (one per region and kind) = %+v", got)
	}
	if got := len(kinds[HighlightBattle]); got != 5 {
		t.Errorf("battles = %d", got)
	}
	deaths := kinds[HighlightDeath]
	if len(deaths) != 2 || deaths[0].Nobles[0] != "IAN" || deaths[0].Turn != 1 || deaths[0].Data["cause"] != models.DeathCauseFamine ||
		deaths[1].Nobles[0] != "HAL" || deaths[1].Turn != 2 || deaths[1].Data["cause"] != models.DeathCauseAssassination {
		t.Errorf("deaths = %+v", deaths)
	}
}

func TestChronicleExecutionAndEliminationHighlights(t *testing.T) {
	snapshot := chronicleFixtureSnapshot()
	snapshot.Status = store.StatusPlaying
	// FAY is executed at turn 2 (she leaves the lists); P3 loses everything at turn 3.
	snapshot.Reports[2].Report.Players[1].Nobles = snapshot.Reports[2].Report.Players[1].Nobles[:2]
	snapshot.Reports[2].Report.SeasonEffects = []engine.SeasonEffectReport{{Kind: engine.EventTypeTrial, Reason: "trial_executed", Noble: "FAY"}}
	snapshot.Reports[3].Report.Players[2].ControlledAfter, snapshot.Reports[3].Report.Players[2].Armies = 0, nil
	view := buildChronicleOf(snapshot, models.SpectatorViewer)
	var executions, eliminations, faydeaths []chronicleHighlight
	for _, highlight := range view.Highlights {
		switch {
		case highlight.Kind == HighlightExecution:
			executions = append(executions, highlight)
		case highlight.Kind == HighlightElimination:
			eliminations = append(eliminations, highlight)
		case highlight.Kind == HighlightDeath && highlight.Nobles[0] == "FAY":
			faydeaths = append(faydeaths, highlight)
		}
	}
	if len(executions) != 1 || executions[0].Nobles[0] != "FAY" || executions[0].Turn != 2 || !reflect.DeepEqual(executions[0].Players, []models.PlayerID{"P2"}) {
		t.Errorf("executions = %+v", executions)
	}
	if len(faydeaths) != 0 {
		t.Errorf("an executed noble is also reported dead: %+v", faydeaths)
	}
	if len(eliminations) != 1 || eliminations[0].Turn != 3 || !reflect.DeepEqual(eliminations[0].Players, []models.PlayerID{"P3"}) {
		t.Errorf("eliminations = %+v", eliminations)
	}
}

func chronicleBattleFixture(status store.Status) store.GameSnapshot {
	combat := func(territory models.TerritoryID, a, b models.PlayerID) engine.CombatReport {
		return engine.CombatReport{
			Territory: territory, Winner: models.ArmyID(string(a) + "-army"), Reason: "attack_wins",
			Contenders: []engine.CombatContender{{ArmyID: models.ArmyID(string(a) + "-army"), OwnerID: a, Force: 7}, {ArmyID: models.ArmyID(string(b) + "-army"), OwnerID: b, Force: 2, Defender: true}},
		}
	}
	report := engine.TurnReport{
		Players: []engine.PlayerReport{{ID: "P1"}, {ID: "P2"}, {ID: "P3"}},
		Combats: []engine.CombatReport{
			combat("AAA", "P1", "P2"),
			combat("BBB", "P2", "P3"),
			{Territory: "CCC", Contenders: []engine.CombatContender{{ArmyID: "P3-army", OwnerID: "P3", Force: 1}}}, // unopposed move
		},
	}
	privacy := &models.PrivacyMeta{CombatParticipation: map[models.PlayerID]map[string]bool{"P1": {combatParticipationID("AAA"): true}}}
	return store.GameSnapshot{ID: "game-1", Status: status, Reports: []store.ReportRecord{{Report: report, Privacy: privacy}}}
}

func battlesOf(view chronicleView) map[models.TerritoryID]chronicleHighlight {
	battles := map[models.TerritoryID]chronicleHighlight{}
	for _, highlight := range view.Highlights {
		if highlight.Kind == HighlightBattle {
			battles[highlight.Territory] = highlight
		}
	}
	return battles
}

func TestChronicleRunningGameHidesTheBattlesTheViewerMissed(t *testing.T) {
	view := buildChronicleOf(chronicleBattleFixture(store.StatusPlaying), "P1")
	battles := battlesOf(view)
	if len(battles) != 2 {
		t.Fatalf("battles = %+v, want AAA and BBB only (the unopposed move is no battle)", battles)
	}
	own := battles["AAA"]
	if own.Data["visibility"] != "exact" || !reflect.DeepEqual(own.Players, []models.PlayerID{"P1", "P2"}) || own.Data["winner"] != models.PlayerID("P1") {
		t.Errorf("own battle = %+v", own)
	}
	other := battles["BBB"]
	if other.Data["visibility"] != "general" || len(other.Players) != 0 || len(other.Data) != 2 {
		t.Errorf("battle the viewer missed = %+v", other)
	}
	encoded, _ := json.Marshal(other)
	if strings.Contains(string(encoded), "P2") || strings.Contains(string(encoded), "P3") || strings.Contains(string(encoded), "force") {
		t.Errorf("a battle the viewer missed leaks its houses or forces: %s", encoded)
	}

	stats := map[models.PlayerID]chronicleStats{}
	for _, entry := range view.Stats {
		stats[entry.Player] = entry
	}
	if stats["P1"].BattlesFought == nil || *stats["P1"].BattlesFought != 1 || *stats["P1"].BattlesWon != 1 {
		t.Errorf("own battle stats = %+v", stats["P1"])
	}
	if stats["P2"].BattlesFought != nil || stats["P2"].BattlesWon != nil || stats["P3"].BattlesFought != nil {
		t.Errorf("other houses' battle stats must be unknown: %+v %+v", stats["P2"], stats["P3"])
	}
	encoded, _ = json.Marshal(stats["P2"])
	if !strings.Contains(string(encoded), `"battlesFought":null`) {
		t.Errorf("unknown battles must be null: %s", encoded)
	}
}

func TestChronicleObserverReadsEveryBattleOfARunningGame(t *testing.T) {
	view := buildChronicleOf(chronicleBattleFixture(store.StatusPlaying), models.SpectatorViewer)
	for territory, battle := range battlesOf(view) {
		if battle.Data["visibility"] != "exact" || len(battle.Players) != 2 {
			t.Errorf("observer battle %s = %+v", territory, battle)
		}
	}
	for _, entry := range view.Stats {
		if entry.BattlesFought == nil {
			t.Errorf("observer misses the battles of %s", entry.Player)
		}
	}
}

func TestChronicleFinishedGameRevealsEveryBattleToEveryMember(t *testing.T) {
	view := buildChronicleOf(chronicleBattleFixture(store.StatusFinished), "P1")
	battles := battlesOf(view)
	other := battles["BBB"]
	if other.Data["visibility"] != "exact" || !reflect.DeepEqual(other.Players, []models.PlayerID{"P2", "P3"}) || other.Data["winner"] != models.PlayerID("P2") {
		t.Errorf("battle revealed at the end = %+v", other)
	}
	stats := map[models.PlayerID]chronicleStats{}
	for _, entry := range view.Stats {
		stats[entry.Player] = entry
	}
	if stats["P2"].BattlesFought == nil || *stats["P2"].BattlesFought != 2 || *stats["P2"].BattlesWon != 1 {
		t.Errorf("revealed battle stats of P2 = %+v", stats["P2"])
	}
}

func TestChronicleStats(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P1")
	stats := map[models.PlayerID]chronicleStats{}
	for _, entry := range view.Stats {
		stats[entry.Player] = entry
	}
	p1, p2 := stats["P1"], stats["P2"]
	if p1.FiefsLost != 1 || p2.FiefsGained != 1 || p1.Marriages != 2 || p2.Marriages != 2 || p1.ElectionsWon != 2 || p2.ElectionsWon != 0 {
		t.Errorf("P1 %+v P2 %+v", p1, p2)
	}
	if p1.PeakScore != (chroniclePeak{Value: 9, Turn: 3}) || p2.PeakScore != (chroniclePeak{Value: 8, Turn: 1}) || p1.PeakTerritories != (chroniclePeak{Value: 5, Turn: 3}) {
		t.Errorf("peaks: %+v %+v", p1, p2)
	}
}

func TestChronicleOfAGameWithoutReports(t *testing.T) {
	view := buildChronicleOf(store.GameSnapshot{ID: "game-1"}, "P1")
	encoded, err := json.Marshal(view)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"finished":false,"players":[],"turns":[],"highlights":[],"stats":[],"awards":[]}`
	if string(encoded) != want {
		t.Errorf("chronicle = %s, want %s", encoded, want)
	}
}

func TestChronicleRoute(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))
	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	path := "/api/games/" + string(created.ID) + "/chronicle"

	if response := requestGames(t, handler, http.MethodGet, path+"?player=P1", ""); response.Code != http.StatusOK {
		t.Fatalf("player = %d: %s", response.Code, response.Body.String())
	} else {
		var view chronicleView
		if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil || view.Finished || view.Awards == nil {
			t.Errorf("chronicle = %s (%v)", response.Body.String(), err)
		}
	}
	if response := requestGames(t, handler, http.MethodGet, path+"?player=host", ""); response.Code != http.StatusOK {
		t.Errorf("observer = %d: %s", response.Code, response.Body.String())
	}
	if response := requestGames(t, handler, http.MethodGet, path+"?player=stranger", ""); response.Code != http.StatusForbidden || !strings.Contains(response.Body.String(), "not_member") {
		t.Errorf("non-member = %d: %s", response.Code, response.Body.String())
	}
	if response := requestGames(t, handler, http.MethodGet, "/api/games/unknown/chronicle?player=host", ""); response.Code != http.StatusNotFound {
		t.Errorf("unknown game = %d: %s", response.Code, response.Body.String())
	}
	if response := requestGames(t, handler, http.MethodPost, path+"?player=P1", ""); response.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d, want read-only", response.Code)
	}
}

func TestChronicleViewAsReadsAsTheHouse(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewGamesHandler(gameStore, rules, DevActorResolver("host"))
	created := createGameHTTP(t, handler, "host", `{"name":"Observed game","players":["Bot A","Bot B"],"spectate":true}`)
	path := "/api/games/" + string(created.ID) + "/chronicle"

	asHouse := requestGamesWithHeaders(t, handler, http.MethodGet, path+"?player=host", "", viewAsHeaders("P2", ""))
	player := requestGames(t, handler, http.MethodGet, path+"?player=P2", "")
	if asHouse.Code != http.StatusOK || asHouse.Body.String() != player.Body.String() {
		t.Fatalf("view as = %d %s, player = %d %s", asHouse.Code, asHouse.Body.String(), player.Code, player.Body.String())
	}
	if !viewAsRoutesReadOnly("GET /api/games/{id}/chronicle") {
		t.Error("the chronicle must be a read route of the view-as mode")
	}
}

func viewAsRoutesReadOnly(pattern string) bool {
	needsWrite, allowed := viewAsRoutes[pattern]
	return allowed && !needsWrite
}

// TestChronicleFixtureMatchesTheContract keeps specs/fixtures/chronicle.json,
// read by the web contract test, equal to what the server answers.
func TestChronicleFixtureMatchesTheContract(t *testing.T) {
	encoded, err := json.Marshal(buildChronicleOf(chronicleFixtureSnapshot(), "P1"))
	if err != nil {
		t.Fatal(err)
	}
	var got any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_CHRONICLE_FIXTURE") != "" {
		pretty, _ := json.MarshalIndent(got, "", "  ")
		path := filepath.Join("..", "..", "specs", "fixtures", "chronicle.json")
		if err := os.WriteFile(path, append(pretty, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var want any
	if err := json.Unmarshal(readProjectFile(t, "specs/fixtures/chronicle.json"), &want); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Error("specs/fixtures/chronicle.json differs from the chronicle of the fixture game; regenerate it with UPDATE_CHRONICLE_FIXTURE=1")
	}
}

// The chronicle reads the head alliances the report records, whatever the
// marriages say: here the recorded pair is P2-P3 where the marriages join P1-P2.
func TestChronicleReadsTheHeadAlliancesTheEngineRecorded(t *testing.T) {
	snapshot := chronicleFixtureSnapshot()
	for index := range snapshot.Reports {
		snapshot.Reports[index].Report.HeadAlliances = []engine.HeadAlliance{}
	}
	snapshot.Reports[1].Report.HeadAlliances = []engine.HeadAlliance{{Players: [2]models.PlayerID{"P2", "P3"}, Marriages: 2}}
	for _, viewer := range []models.PlayerID{"P1", models.SpectatorViewer} {
		for _, status := range []store.Status{store.StatusFinished, store.StatusPlaying} {
			snapshot.Status = status
			view := buildChronicleOf(snapshot, viewer)
			for turn, point := range view.Turns {
				want := []chronicleAlliance{}
				if turn == 1 {
					want = []chronicleAlliance{{Players: [2]models.PlayerID{"P2", "P3"}, Marriages: 2}}
				}
				if !reflect.DeepEqual(point.Alliances, want) {
					t.Errorf("viewer %s status %s turn %d alliances = %+v, want %+v", viewer, status, turn, point.Alliances, want)
				}
			}
		}
	}
}
