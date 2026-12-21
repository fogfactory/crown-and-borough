package api

import (
	"reflect"
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

func highlightsOfKind(view chronicleView, kind string) []chronicleHighlight {
	var found []chronicleHighlight
	for _, highlight := range view.Highlights {
		if highlight.Kind == kind {
			found = append(found, highlight)
		}
	}
	return found
}

// eventSnapshot is a single report of a game in the given state.
func eventSnapshot(status store.Status, report engine.TurnReport) store.GameSnapshot {
	report.Players = []engine.PlayerReport{{ID: "P1"}, {ID: "P2"}, {ID: "P3"}}
	return store.GameSnapshot{ID: "game-1", Status: status, Reports: []store.ReportRecord{{Report: report}}}
}

func TestChronicleEventHighlightsOfTheWinterOrders(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P1")

	founded := highlightsOfKind(view, HighlightFiefFounded)
	if len(founded) != 1 || founded[0].Turn != 1 || founded[0].Territory != "FFF" || !reflect.DeepEqual(founded[0].Nobles, []models.NobleCode{"BOB"}) ||
		founded[0].Data["house"] != models.PlayerID("P1") || founded[0].Data["title"] != models.FiefTitleBarony {
		t.Errorf("fief founded = %+v", founded)
	}
	annexed := highlightsOfKind(view, HighlightAnnexation)
	if len(annexed) != 1 || annexed[0].Territory != "FGF" || annexed[0].Data["house"] != models.PlayerID("P1") {
		t.Errorf("annexation = %+v", annexed)
	}
	claims := highlightsOfKind(view, HighlightClaim)
	if len(claims) != 1 || !reflect.DeepEqual(claims[0].Nobles, []models.NobleCode{"DAN", "ALA"}) || claims[0].Data["house"] != models.PlayerID("P2") ||
		!reflect.DeepEqual(claims[0].Data["names"], []string{"DAN name", "ALA name"}) {
		t.Errorf("claim = %+v", claims)
	}
	bastards := highlightsOfKind(view, HighlightBastard)
	if len(bastards) != 1 || bastards[0].Nobles[0] != "HAL" || bastards[0].Data["dignity"] != models.DignityBastard || bastards[0].Data["house"] != models.PlayerID("P3") {
		t.Errorf("bastard = %+v", bastards)
	}
	marriages := highlightsOfKind(view, HighlightMarriage)
	if len(marriages) == 0 || !reflect.DeepEqual(marriages[0].Data["names"], []string{"ALA name", "CAL name"}) {
		t.Errorf("marriage names = %+v", marriages)
	}
}

func TestChronicleHostageCaptureTakesFreeNoblesOnly(t *testing.T) {
	report := engine.TurnReport{Nobles: []engine.NobleReport{
		{Kind: engine.EventTypeCapture, Code: "AAA", Name: "Ana", Owner: "P2", Captor: "P1", Territory: "XXX", PreviousStatus: models.NobleStatusFree, Status: models.NobleStatusHostage},
		{Kind: engine.EventTypeCapture, Code: "BBB", Name: "Bea", Owner: "P2", Captor: "P1", Territory: "XXX", PreviousStatus: models.NobleStatusHostage, Status: models.NobleStatusDungeon},
		{Kind: engine.EventTypeNobleMovement, Code: "CCC", Owner: "P2"},
	}}
	captured := highlightsOfKind(buildChronicleOf(eventSnapshot(store.StatusPlaying, report), "P3"), HighlightHostageCaptured)
	if len(captured) != 1 {
		t.Fatalf("captures = %+v, want only the free noble taken", captured)
	}
	got := captured[0]
	if got.Nobles[0] != "AAA" || got.Territory != "XXX" || !reflect.DeepEqual(got.Players, []models.PlayerID{"P1", "P2"}) ||
		got.Data["house"] != models.PlayerID("P1") || got.Data["victim"] != models.PlayerID("P2") || got.Data["status"] != models.NobleStatusHostage {
		t.Errorf("capture = %+v", got)
	}
}

func TestChronicleTroopLossesNeedTroopsActuallyLost(t *testing.T) {
	report := engine.TurnReport{SeasonEffects: []engine.SeasonEffectReport{
		{Kind: engine.EventTypeSacrifice, Owner: "P1", Territory: "AAA", Troops: 2},
		{Kind: engine.EventTypeSacrifice, Owner: "P1", Territory: "AAA", Troops: 0},
		{Kind: engine.EventTypeSlaughter, Owner: "P2", VictimOwner: "P3", Territory: "BBB", Troops: 3, Cards: 2},
		{Kind: engine.EventTypeSlaughter, Owner: "P2", Territory: "BBB", Reason: engine.SlaughterVoidReason},
	}}
	losses := highlightsOfKind(buildChronicleOf(eventSnapshot(store.StatusPlaying, report), "P1"), HighlightTroopLoss)
	if len(losses) != 2 {
		t.Fatalf("troop losses = %+v, want the sacrifice and the slaughter that cost troops", losses)
	}
	if losses[0].Data["cause"] != TroopLossSacrifice || losses[0].Data["troops"] != 2 || losses[0].Data["house"] != models.PlayerID("P1") ||
		!reflect.DeepEqual(losses[0].Players, []models.PlayerID{"P1"}) {
		t.Errorf("sacrifice = %+v", losses[0])
	}
	// The slaughtered house loses the troops, not the one who played the cards.
	if losses[1].Data["cause"] != TroopLossSlaughter || losses[1].Data["house"] != models.PlayerID("P3") || losses[1].Data["cards"] != 2 ||
		!reflect.DeepEqual(losses[1].Players, []models.PlayerID{"P3"}) {
		t.Errorf("slaughter = %+v", losses[1])
	}
}

func TestChronicleLostClaimAndFailedOrdersAreNotTold(t *testing.T) {
	report := engine.TurnReport{Winter: &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Kind: engine.EventTypeClaim, Player: "P1", Outcome: engine.OutcomeSuccess, NobleCode: "AAA", ClaimTarget: "BBB", Reason: "claim_lost_married_eon"},
		{Kind: engine.EventTypeFiefFounded, Player: "P1", Outcome: engine.OutcomeFailure, NobleCode: "AAA", Territory: "XXX"},
	}}}
	view := buildChronicleOf(eventSnapshot(store.StatusFinished, report), "P1")
	if len(highlightsOfKind(view, HighlightClaim))+len(highlightsOfKind(view, HighlightFiefFounded)) != 0 {
		t.Errorf("highlights = %+v", view.Highlights)
	}
}

// hiddenDignityGame confers a witch dignity (and an Eon) at turn 0 and reveals
// the witch by an inquiry at turn 1.
func hiddenDignityGame(status store.Status) store.GameSnapshot {
	conferral := engine.TurnReport{Winter: &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Kind: engine.EventTypeDignity, Player: "P2", Outcome: engine.OutcomeSuccess, NobleCode: "WIT", NobleName: "Witta", Dignity: models.DignityWitch},
		{Kind: engine.EventTypeDignity, Player: "P2", Outcome: engine.OutcomeSuccess, NobleCode: "CAS", NobleName: "Cassia", Dignity: models.DignityCastellan},
		{Kind: engine.EventTypeEonIdentity, Player: "P2", Outcome: engine.OutcomeSuccess, NobleCode: "EON", NobleName: "Eon", SecretCode: "LAD", SecretName: "Ladya"},
	}}}
	reveal := engine.TurnReport{SeasonEffects: []engine.SeasonEffectReport{
		{Kind: engine.EventTypeDignityRevealed, Owner: "P2", Noble: "WIT", NobleName: "Witta", Dignity: models.DignityWitch},
	}}
	conferral.Players = []engine.PlayerReport{{ID: "P1"}, {ID: "P2"}}
	reveal.Players = conferral.Players
	return store.GameSnapshot{ID: "game-1", Status: status, Reports: []store.ReportRecord{{Report: conferral}, {Report: reveal}}}
}

func dignitiesOf(view chronicleView) map[string]int {
	told := map[string]int{} // dignity -> turn
	for _, highlight := range highlightsOfKind(view, HighlightDignity) {
		told[string(highlight.Data["dignity"].(models.Dignity))] = highlight.Turn
	}
	return told
}

func TestChronicleHiddenDignitiesWhileTheGameRuns(t *testing.T) {
	snapshot := hiddenDignityGame(store.StatusPlaying)
	// The owner and the observer read the same: a hidden dignity stays secret
	// until an inquiry reveals it, at the turn of the reveal.
	for _, viewer := range []models.PlayerID{"P1", "P2", models.SpectatorViewer} {
		got := dignitiesOf(buildChronicleOf(snapshot, viewer))
		want := map[string]int{string(models.DignityCastellan): 0, string(models.DignityWitch): 1}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("viewer %s: dignities = %v, want %v", viewer, got, want)
		}
	}
}

func TestChronicleFinishedGameTellsHiddenDignitiesAtTheirConferral(t *testing.T) {
	view := buildChronicleOf(hiddenDignityGame(store.StatusFinished), "P1")
	want := map[string]int{string(models.DignityCastellan): 0, string(models.DignityWitch): 0, string(models.DignityDEon): 0}
	if got := dignitiesOf(view); !reflect.DeepEqual(got, want) {
		t.Errorf("dignities = %v, want %v (once each, at the conferral)", got, want)
	}
	if got := len(highlightsOfKind(view, HighlightDignity)); got != 3 {
		t.Errorf("dignity highlights = %d, want 3 (the reveal is not told twice)", got)
	}
}

func TestChroniclePlagueTroopLossesAreSummedPerHouseAndRegion(t *testing.T) {
	plague := func(owner models.PlayerID, region models.TerritoryID, army models.ArmyID, before, after int) engine.SeasonEffectReport {
		return engine.SeasonEffectReport{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindPlague, Region: region, Owner: owner, Army: army, SizeBefore: before, SizeAfter: after}
	}
	report := engine.TurnReport{SeasonEffects: []engine.SeasonEffectReport{
		plague("P2", "RRR", "A1", 6, 4),
		plague("P2", "RRR", "A2", 3, 2),
		plague("P1", "RRR", "A3", 2, 2), // spared: no troop lost
		plague("P3", "SSS", "A4", 5, 3),
		{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindFamine, Region: "RRR", Owner: "P1", Army: "A5", SizeBefore: 4, SizeAfter: 1},
	}}
	for _, viewer := range []models.PlayerID{"P1", models.SpectatorViewer} {
		losses := highlightsOfKind(buildChronicleOf(eventSnapshot(store.StatusPlaying, report), viewer), HighlightTroopLoss)
		if len(losses) != 2 {
			t.Fatalf("viewer %s: plague losses = %+v, want one per house and region that lost troops", viewer, losses)
		}
		if losses[0].Data["cause"] != TroopLossPlague || losses[0].Data["house"] != models.PlayerID("P2") || losses[0].Data["troops"] != 3 || losses[0].Territory != "RRR" ||
			losses[1].Data["house"] != models.PlayerID("P3") || losses[1].Data["troops"] != 2 {
			t.Errorf("viewer %s: plague losses = %+v", viewer, losses)
		}
	}
}

func TestChronicleProsperityVillages(t *testing.T) {
	report := engine.TurnReport{Winter: &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Kind: engine.EventTypeProsperityFounded, Player: "P1", Outcome: engine.OutcomeSuccess, Source: "SSS", Target: "VVV", Reason: "prosperity_fief"},
		{Kind: engine.EventTypeProsperityFounded, Outcome: engine.OutcomeSuccess, Source: "SSS", Target: "WWW", Reason: "prosperity_free"},
		{Kind: engine.EventTypeProsperityFounded, Player: "P2", Outcome: engine.OutcomeSuccess, Source: "SSS", Target: "XXX", Reason: "prosperity_leveled_up"},
	}}}
	// The winter report is public: every viewer reads the same villages, the
	// players and the observer alike, running or finished.
	for _, status := range []store.Status{store.StatusPlaying, store.StatusFinished} {
		for _, viewer := range []models.PlayerID{"P3", models.SpectatorViewer} {
			got := highlightsOfKind(buildChronicleOf(eventSnapshot(status, report), viewer), HighlightProsperity)
			if len(got) != 2 {
				t.Fatalf("%s %s: prosperity = %+v", status, viewer, got)
			}
			if got[0].Territory != "VVV" || got[0].Data["house"] != models.PlayerID("P1") || got[0].Data["reason"] != "prosperity_fief" || got[0].Data["source"] != models.TerritoryID("SSS") ||
				!reflect.DeepEqual(got[0].Players, []models.PlayerID{"P1"}) {
				t.Errorf("founded in a fief = %+v", got[0])
			}
			if _, houseKnown := got[1].Data["house"]; houseKnown || len(got[1].Players) != 0 || got[1].Territory != "WWW" {
				t.Errorf("village of nobody = %+v", got[1])
			}
		}
	}
}

func TestChronicleAwardsListTheirFeats(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P1")
	eventsOf := func(kind string) []chronicleEvent {
		t.Helper()
		events, ok := awardOf(t, view, kind).Data["events"].([]chronicleEvent)
		if !ok {
			t.Fatalf("%s carries no events: %+v", kind, awardOf(t, view, kind).Data)
		}
		return events
	}

	// Sword of honor: every victory of the laureate, with the opponents.
	sword := eventsOf(AwardSwordOfHonor)
	if len(sword) != 2 || sword[0].Turn != 0 || sword[1].Turn != 1 || sword[0].Kind != EventVictory || sword[0].Territory != "AAA" ||
		!reflect.DeepEqual(sword[0].Houses, []models.PlayerID{"P1", "P2"}) || sword[0].Winner != "P1" || !reflect.DeepEqual(sword[0].Nobles, []models.NobleCode{"ALA"}) || sword[0].Outcome != "attack_wins" {
		t.Errorf("sword events = %+v", sword)
	}

	// Field of Mars: every combat of the territory, the winner of each.
	mars := eventsOf(AwardFieldOfMars)
	if len(mars) != 4 || mars[2].Turn != 2 || mars[2].Winner != "P2" || mars[2].Kind != EventCombat {
		t.Errorf("field of mars events = %+v", mars)
	}

	// Unbreached rampart: the attackers of every assault the defender withstood;
	// the two assaults the attacker won are not listed.
	rampart := eventsOf(AwardUnbreachedRampart)
	if len(rampart) != 2 || rampart[0].Turn != 2 || rampart[1].Turn != 3 || rampart[0].Winner != "P2" || !reflect.DeepEqual(rampart[0].Attackers, []models.PlayerID{"P1"}) {
		t.Errorf("rampart events = %+v", rampart)
	}
}

func TestChronicleRisingStarTellsItsFirstFeat(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P1")
	feat, ok := awardOf(t, view, AwardRisingStar).Data["feat"].(chronicleEvent)
	if !ok || feat.Kind != EventTitle || feat.Source != TitleSourceAssignment || feat.Turn != 2 || feat.Winner != "P1" || !reflect.DeepEqual(feat.Nobles, []models.NobleCode{"EVE"}) ||
		feat.Territory != "FFF" || feat.Title != string(models.FiefTitleBarony) {
		t.Errorf("rising star feat = %+v", awardOf(t, view, AwardRisingStar).Data)
	}

	// A combat won before any title is the feat: its territory and the houses.
	snapshot := chronicleFixtureSnapshot()
	snapshot.Reports[2].Report.Winter = nil
	snapshot.Reports[2].Report.Combats = []engine.CombatReport{{
		Territory: "QQQ", Winner: "E1", Reason: "attack_wins",
		Contenders: []engine.CombatContender{{ArmyID: "E1", OwnerID: "P1", Force: 4}, {ArmyID: "Z1", OwnerID: "P3", Force: 3, Defender: true}},
	}}
	snapshot.Reports[2].Report.Orders = []engine.OrderReport{{Army: "E1", Noble: "EVE", Owner: "P1"}}
	award := awardOf(t, buildChronicleOf(snapshot, "P1"), AwardRisingStar)
	feat, _ = award.Data["feat"].(chronicleEvent)
	if award.Laureate.Noble != "EVE" || feat.Kind != EventVictory || feat.Territory != "QQQ" || !reflect.DeepEqual(feat.Houses, []models.PlayerID{"P1", "P3"}) {
		t.Errorf("rising star by a victory = %+v", award)
	}
}

func TestChronicleLastBreathTellsWhereAndBy(t *testing.T) {
	data := awardOf(t, buildChronicleOf(chronicleFixtureSnapshot(), "P1"), AwardLastBreath).Data
	if data["cause"] != models.DeathCauseAssassination || data["territory"] != models.TerritoryID("AAA") || data["by"] != models.PlayerID("P1") {
		t.Errorf("last breath data = %+v", data)
	}
}

func TestChronicleGallantListsItsSpouses(t *testing.T) {
	award := awardOf(t, buildChronicleOf(chronicleFixtureSnapshot(), "P1"), AwardGallant)
	unions, ok := award.Data["marriages"].([]chronicleUnion)
	if !ok || len(unions) != 2 {
		t.Fatalf("gallant marriages = %+v", award.Data)
	}
	first, second := unions[0], unions[1]
	if first.Spouse != "CAL" || first.SpouseName != "CAL name" || first.House != "P2" || first.Turn != 1 || first.End != UnionDissolved || first.EndTurn != 2 || first.EndHeader == nil || first.EndHeader.Turn != 2 {
		t.Errorf("first marriage = %+v", first)
	}
	if second.Spouse != "DAN" || second.House != "P2" || second.Turn != 3 || second.End != UnionOngoing || second.EndHeader != nil {
		t.Errorf("second marriage = %+v", second)
	}
	if award.Laureate.Sex != models.SexFemale {
		t.Errorf("gallant sex = %q, want female", award.Laureate.Sex)
	}

	// A spouse who dies ends the marriage: CAL, never divorced, leaves the lists
	// after report 2 and is recorded dead at turn 3.
	snapshot := chronicleFixtureSnapshot()
	snapshot.Reports[2].Report.Marriages = nil
	p2 := &snapshot.Reports[3].Report.Players[1]
	p2.Nobles = slices.DeleteFunc(p2.Nobles, func(noble engine.NobleReport) bool { return noble.Code == "CAL" })
	snapshot.State.RemovedNobles = append(snapshot.State.RemovedNobles, models.RemovedNoble{ID: "N3", Code: "CAL", Sex: models.SexFemale, OwnerID: "P2", Cause: models.DeathCauseNatural, Turn: 3})
	widowed := awardOf(t, buildChronicleOf(snapshot, "P1"), AwardGallant).Data["marriages"].([]chronicleUnion)[0]
	if widowed.Spouse != "CAL" || widowed.End != UnionDeath || widowed.EndTurn != 3 {
		t.Errorf("a marriage ended by a death = %+v", widowed)
	}
}

func TestChronicleMaskedLadyNamesHerDignity(t *testing.T) {
	award := awardOf(t, buildChronicleOf(chronicleFixtureSnapshot(), "P1"), AwardMaskedLady)
	if !reflect.DeepEqual(award.Data["dignities"], []models.Dignity{models.DignityWitch}) || award.Laureate.Sex != models.SexFemale {
		t.Errorf("masked lady = %+v", award)
	}
}

func TestChronicleCalamityNamesTheHousesConcerned(t *testing.T) {
	calamity := func(view chronicleView) chronicleHighlight {
		t.Helper()
		var got []chronicleHighlight
		for _, entry := range highlightsOfKind(view, HighlightCalamity) {
			if entry.Data["cardKind"] == models.CardKindPlague {
				got = append(got, entry)
			}
		}
		if len(got) != 1 {
			t.Fatalf("calamities = %+v", got)
		}
		return got[0]
	}
	// Finished: the army hit (P2) and the fief that covers a territory of the
	// region (P1, through the regions of the state).
	finished := calamity(buildChronicleOf(chronicleFixtureSnapshot(), "P3"))
	if !reflect.DeepEqual(finished.Players, []models.PlayerID{"P1", "P2"}) {
		t.Errorf("finished calamity players = %v", finished.Players)
	}
	// Running: the regions are not known, only the effects name houses.
	snapshot := chronicleFixtureSnapshot()
	snapshot.Status = store.StatusPlaying
	snapshot.State = nil
	running := calamity(buildChronicleOf(snapshot, "P3"))
	if !reflect.DeepEqual(running.Players, []models.PlayerID{"P2"}) {
		t.Errorf("running calamity players = %v", running.Players)
	}

	// A plague that kills a noble concerns that noble's house, a region income
	// line the house that holds land there.
	players := func(nobles ...engine.NobleReport) []engine.PlayerReport {
		return []engine.PlayerReport{{ID: "P1", Nobles: nobles}, {ID: "P2"}, {ID: "P3"}}
	}
	first := engine.TurnReport{Players: players(engine.NobleReport{Noble: "N1", Code: "ALA", Owner: "P1"})}
	second := engine.TurnReport{
		Players: players(),
		Income:  []engine.IncomeReport{{Owner: "P3", Region: "RRR"}},
		SeasonEffects: []engine.SeasonEffectReport{
			{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindPlague, Region: "RRR"},
			{Kind: engine.EventTypePlagueDeath, Region: "RRR", Noble: "ALA"},
		},
	}
	both := store.GameSnapshot{ID: "g", Status: store.StatusPlaying, Reports: []store.ReportRecord{{Report: first}, {Report: second}}}
	got := calamity(buildChronicleOf(both, models.SpectatorViewer))
	if !reflect.DeepEqual(got.Players, []models.PlayerID{"P1", "P3"}) {
		t.Errorf("plague death calamity players = %v", got.Players)
	}
}

// Two allied houses each carry the pair's combined score in the engine's total;
// the series keeps each house's own share, so that the pair curve is their sum.
func TestChronicleScoreIsTheOwnShareOfAnAllianceMember(t *testing.T) {
	report := engine.TurnReport{Players: []engine.PlayerReport{
		{ID: "P1", ScoreAfter: engine.ScoreBreakdown{Titles: 3, Hostages: 1, Ally: 1, Total: 5}},
		{ID: "P2", ScoreAfter: engine.ScoreBreakdown{Titles: 1, Ally: 4, Total: 5}},
		{ID: "P3", ScoreAfter: engine.ScoreBreakdown{Titles: 2, Alliance: 1, Total: 3}},
	}, HeadAlliances: []engine.HeadAlliance{{Players: [2]models.PlayerID{"P1", "P2"}, Marriages: 1}}}
	view := buildChronicleOf(store.GameSnapshot{ID: "game-1", Status: store.StatusPlaying, Reports: []store.ReportRecord{{Report: report}}}, "P1")
	points := map[models.PlayerID]chroniclePoint{}
	for _, point := range view.Turns[0].Players {
		points[point.Player] = point
	}
	if points["P1"].Score != 4 || points["P2"].Score != 1 || points["P3"].Score != 3 {
		t.Errorf("scores = %d, %d, %d; want 4, 1, 3", points["P1"].Score, points["P2"].Score, points["P3"].Score)
	}
	if points["P1"].Hostages != 1 || points["P1"].Ally != 1 || points["P2"].Ally != 4 || points["P3"].Alliance != 1 {
		t.Errorf("breakdown = %+v %+v %+v", points["P1"], points["P2"], points["P3"])
	}
	if pair := points["P1"].Score + points["P2"].Score; pair != 5 || pair != points["P1"].Score+points["P1"].Ally || pair != points["P2"].Score+points["P2"].Ally {
		t.Errorf("pair score = %d, want the engine's combined total 5", pair)
	}
	for _, stats := range view.Stats {
		if stats.Player == "P2" && stats.PeakScore.Value != 1 {
			t.Errorf("P2 peak score = %d, want its own share 1", stats.PeakScore.Value)
		}
	}
}

// Two calamities of a region in the same turn each name their own houses.
func TestChronicleCalamitiesOfOneRegionKeepTheirOwnHouses(t *testing.T) {
	report := engine.TurnReport{
		Income: []engine.IncomeReport{{Owner: "P3", Fief: "ZZZ", FiefTerritories: []models.TerritoryID{"ZZZ"}, Kind: engine.IncomeKindRent}},
		SeasonEffects: []engine.SeasonEffectReport{
			{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindPlague, Region: "RRR"},
			{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindPlague, Region: "RRR", Army: "A1", Owner: "P2", SizeBefore: 4, SizeAfter: 2},
			{Kind: engine.EventTypeCalamityApplied, CardKind: models.CardKindFamine, Region: "RRR"},
			{Kind: engine.EventTypeFamineLoss, CardKind: models.CardKindFamine, Region: "RRR", Territory: "ZZZ"},
			{Kind: engine.EventTypeCalamityCanceled, CardKind: models.CardKindBadWeather, Region: "RRR", Owner: "P1"},
		},
	}
	calamities := highlightsOfKind(buildChronicleOf(eventSnapshot(store.StatusPlaying, report), models.SpectatorViewer), HighlightCalamity)
	if len(calamities) != 2 || calamities[0].Data["cardKind"] != models.CardKindPlague || !reflect.DeepEqual(calamities[0].Players, []models.PlayerID{"P2"}) ||
		calamities[1].Data["cardKind"] != models.CardKindFamine || !reflect.DeepEqual(calamities[1].Players, []models.PlayerID{"P3"}) {
		t.Errorf("calamities = %+v", calamities)
	}
}

func TestChronicleBannerCursedFiefAndKingmakerListTheirFeats(t *testing.T) {
	view := buildChronicleOf(chronicleFixtureSnapshot(), "P1")
	events := func(kind string) []chronicleEvent {
		t.Helper()
		got, ok := awardOf(t, view, kind).Data["events"].([]chronicleEvent)
		if !ok {
			t.Fatalf("%s carries no events: %+v", kind, awardOf(t, view, kind).Data)
		}
		return got
	}

	// Wandering banner: each change of hands, who lost it, who took it, how;
	// the laureate carries the holder at the end.
	banner := events(AwardWanderingBanner)
	if len(banner) != 2 || banner[0].Turn != 1 || banner[1].Turn != 2 || banner[0].Kind != EventHandover || banner[0].From != "P1" || banner[0].To != "P2" || banner[0].Reason != "army" {
		t.Errorf("banner events = %+v", banner)
	}
	if holder := awardOf(t, view, AwardWanderingBanner).Laureate.Player; holder != "P2" {
		t.Errorf("banner holder = %q, want P2", holder)
	}

	// A fief conquered tells its reason, a territory abandoned its own.
	snapshot := chronicleFixtureSnapshot()
	snapshot.Reports[1].Report.Moves = []engine.MoveReport{{Kind: engine.EventTypeControlChanged, Territory: "CCC", PreviousOwner: "P1", Reason: "abandoned"}}
	snapshot.Reports[2].Report.Fiefs = append(snapshot.Reports[2].Report.Fiefs, engine.FiefReport{Kind: engine.EventTypeFiefConquered, Owner: "P3", PreviousOwner: "P2", Capital: "CCC", Reason: "claim"})
	snapshot.Reports[2].Report.Moves = []engine.MoveReport{{Kind: engine.EventTypeControlChanged, Territory: "CCC", PreviousOwner: "P2", Owner: "P3"}}
	other, _ := awardOf(t, buildChronicleOf(snapshot, "P1"), AwardWanderingBanner).Data["events"].([]chronicleEvent)
	if len(other) != 2 || other[0].Reason != "abandoned" || other[0].To != "" || other[1].Reason != "claim" || other[1].To != "P3" {
		t.Errorf("banner reasons = %+v", other)
	}

	// Cursed fief: the calamity, the change of lord and the two occupied turns,
	// in order, as many as the breakdown counts.
	cursed := awardOf(t, view, AwardCursedFief)
	listed := events(AwardCursedFief)
	kinds := []string{}
	for _, event := range listed {
		kinds = append(kinds, event.Kind)
	}
	if !reflect.DeepEqual(kinds, []string{EventCalamity, EventHandover, EventOccupation, EventOccupation}) {
		t.Fatalf("cursed fief events = %+v", listed)
	}
	if listed[0].Calamity != models.CardKindPlague || listed[0].Territory != "RRR" || listed[1].From != "P1" || listed[1].To != "P2" || listed[2].From != "P1" || listed[2].To != "P2" {
		t.Errorf("cursed fief details = %+v", listed)
	}
	if cursed.Data["calamities"] != 1 || cursed.Data["handovers"] != 1 || cursed.Data["turnsOccupied"] != 2 {
		t.Errorf("cursed fief breakdown = %+v", cursed.Data)
	}

	// Kingmaker: the elections the house decided, with the candidate and voices.
	kings := events(AwardKingmaker)
	if len(kings) != 2 || kings[0].Kind != EventElection || kings[0].Office != "king" || kings[0].Winner != "P1" || !reflect.DeepEqual(kings[0].Nobles, []models.NobleCode{"ALA"}) ||
		kings[0].CandidateName != "ALA name" || kings[0].Voices != 2 || kings[1].Turn != 3 || kings[1].CandidateName != "EVE name" {
		t.Errorf("kingmaker events = %+v", kings)
	}
}

// The loss of a sacrifice or a slaughter is anchored on the turn whose report
// records it, and the troops series of the house (the armies of that report)
// drop by the same amount at that turn: the label and the curve agree.
func TestChronicleTroopLossesShowAsADropOfTheSeriesAtTheirTurn(t *testing.T) {
	armies := func(owner models.PlayerID, sizes ...int) []engine.ArmyReport {
		list := []engine.ArmyReport{}
		for index, size := range sizes {
			list = append(list, engine.ArmyReport{ID: models.ArmyID(string(owner) + string(rune('a'+index))), Owner: owner, Size: size})
		}
		return list
	}
	header := func(turn int) models.CalendarPosition {
		return models.CalendarPosition{Turn: turn, CalendarTurn: turn + 1, Year: 1, Season: models.SeasonSpring}
	}
	snapshot := store.GameSnapshot{ID: "game-1", Status: store.StatusPlaying, Reports: []store.ReportRecord{
		{Report: engine.TurnReport{Header: header(0), Players: []engine.PlayerReport{
			{ID: "P1", Armies: armies("P1", 3, 3)}, {ID: "P2", Armies: armies("P2", 5)},
		}}},
		{Report: engine.TurnReport{Header: header(1), Players: []engine.PlayerReport{
			{ID: "P1", Armies: armies("P1", 3, 1)}, {ID: "P2", Armies: armies("P2", 3)},
		}, SeasonEffects: []engine.SeasonEffectReport{
			{Kind: engine.EventTypeSacrifice, Owner: "P1", Territory: "AAA", Troops: 2, SizeBefore: 3, SizeAfter: 1},
			{Kind: engine.EventTypeSlaughter, Owner: "P1", VictimOwner: "P2", Territory: "BBB", Troops: 2, Cards: 1, SizeBefore: 5, SizeAfter: 3},
		}}},
	}}
	view := buildChronicleOf(snapshot, "P1")
	troops := func(index int, player models.PlayerID) int {
		for _, point := range view.Turns[index].Players {
			if point.Player == player {
				return point.Troops
			}
		}
		t.Fatalf("no point for %s at turn %d", player, index)
		return 0
	}
	losses := highlightsOfKind(view, HighlightTroopLoss)
	if len(losses) != 2 {
		t.Fatalf("troop losses = %+v, want two", losses)
	}
	for _, loss := range losses {
		house := loss.Data["house"].(models.PlayerID)
		if loss.Turn != 1 {
			t.Errorf("%v loss anchored on turn %d, want 1", loss.Data["cause"], loss.Turn)
		}
		// No reinforcement in these reports: the drop is the whole loss.
		if drop := troops(loss.Turn-1, house) - troops(loss.Turn, house); drop != loss.Data["troops"] {
			t.Errorf("%v loss of %v troops: the series of %s drops by %d", loss.Data["cause"], loss.Data["troops"], house, drop)
		}
	}
}

func TestChronicleTaxHighlightsTellTheTaxesLevied(t *testing.T) {
	tax := func(owner models.PlayerID, territory models.TerritoryID, fief models.FiefTitle, reason string) engine.SeasonEffectReport {
		return engine.SeasonEffectReport{
			Kind: engine.EventTypeBonusEffect, CardKind: models.CardKindSeigneurialTax,
			Owner: owner, Territory: territory, Fief: fief, Reason: reason,
		}
	}
	report := engine.TurnReport{SeasonEffects: []engine.SeasonEffectReport{
		tax("P1", "AAA", "county", ""),
		tax("P2", "BBB", "duchy", "royal_tax"),
		tax("P3", "CCC", "", "tithe"),
		{Kind: engine.EventTypeBonusEffect, CardKind: models.CardKindJustice, Owner: "P1"},
		{Kind: engine.EventTypeCardCanceled, CardKind: models.CardKindSeigneurialTax, Owner: "P1", Territory: "AAA"},
	}}
	taxes := highlightsOfKind(buildChronicleOf(eventSnapshot(store.StatusPlaying, report), "P2"), HighlightTax)
	if len(taxes) != 3 {
		t.Fatalf("taxes = %+v, want the three levied, not the canceled card nor another bonus", taxes)
	}
	want := []struct {
		house     models.PlayerID
		territory models.TerritoryID
		kind      string
		fief      any
	}{
		{"P1", "AAA", taxSeigneurial, models.FiefTitle("county")},
		{"P2", "BBB", taxRoyal, models.FiefTitle("duchy")},
		{"P3", "CCC", taxTithe, nil},
	}
	for index, entry := range want {
		got := taxes[index]
		if !reflect.DeepEqual(got.Players, []models.PlayerID{entry.house}) || got.Territory != entry.territory ||
			got.Data["house"] != entry.house || got.Data["tax"] != entry.kind || got.Data["fief"] != entry.fief {
			t.Errorf("tax %d = %+v, want %+v", index, got, entry)
		}
	}
}
