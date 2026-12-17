package api

import (
	"reflect"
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
			if len(got) != 3 {
				t.Fatalf("%s %s: prosperity = %+v", status, viewer, got)
			}
			if got[0].Territory != "VVV" || got[0].Data["house"] != models.PlayerID("P1") || got[0].Data["reason"] != "prosperity_fief" || got[0].Data["source"] != models.TerritoryID("SSS") ||
				!reflect.DeepEqual(got[0].Players, []models.PlayerID{"P1"}) {
				t.Errorf("founded in a fief = %+v", got[0])
			}
			if _, houseKnown := got[1].Data["house"]; houseKnown || len(got[1].Players) != 0 || got[1].Territory != "WWW" {
				t.Errorf("village of nobody = %+v", got[1])
			}
			if got[2].Data["reason"] != "prosperity_leveled_up" {
				t.Errorf("level up = %+v", got[2])
			}
		}
	}
}
