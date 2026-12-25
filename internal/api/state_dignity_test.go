package api

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func eonState() *models.GameState {
	state := models.NewGameState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	state.Nobles = []models.Noble{{
		ID: "N1", Code: "GUI", Name: "Guillaume", Sex: models.SexMale, SecretCode: "ELA", SecretName: "Eleonore", SecretSex: models.SexFemale,
		OwnerID: "P1", Status: models.NobleStatusFree,
		Dignities: []models.Dignity{models.DignityDEon, models.DignityBastard},
	}}
	return state
}

func TestProjectStateKeepsTheSecretIdentityAndHiddenDignityForTheOwner(t *testing.T) {
	state := eonState()
	owner := ProjectStateForPlayer(state, "P1", assetgen.Balance{}).Nobles[0]
	if owner.Secret == nil || owner.Secret.Name != "Eleonore" || owner.Secret.Sex != models.SexFemale || len(owner.Dignities) != 2 {
		t.Errorf("owner view = %+v, want the secret identity and both dignities", owner)
	}
	other := ProjectStateForPlayer(state, "P2", assetgen.Balance{}).Nobles[0]
	if other.Secret != nil || other.Sex != models.SexMale || other.Name != "Sieur Guillaume" ||
		len(other.Dignities) != 1 || other.Dignities[0] != models.DignityBastard {
		t.Errorf("other view = %+v, want only the public male noble", other)
	}
}

func TestProjectReportDropsOthersHiddenDignityNomination(t *testing.T) {
	report := engine.TurnReport{Winter: &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Kind: engine.EventTypeDignity, Player: "P1", Dignity: models.DignityDEon},
		{Kind: engine.EventTypeDignity, Player: "P1", Dignity: models.DignityDArc},
		{Kind: engine.EventTypeRejected, Player: "P1", Order: &models.WinterOrder{Type: models.WinterOrderTypeDignity, CardCode: "SOR"}},
		{Kind: engine.EventTypeRejected, Player: "P1", Order: &models.WinterOrder{Type: models.WinterOrderTypeDignity, CardCode: "ARC"}},
	}}}
	if got := len(ProjectReport(report, "P1", nil).Winter.Investments); got != 4 {
		t.Errorf("owner investments = %d, want 4", got)
	}
	other := ProjectReport(report, "P2", nil).Winter.Investments
	if len(other) != 2 || other[0].Dignity != models.DignityDArc || other[1].Kind != engine.EventTypeRejected || other[1].Order != nil {
		t.Errorf("other investments = %+v, want the public dignity and a bare rejection", other)
	}
	if len(report.Winter.Investments) != 4 {
		t.Error("projection mutated the source report")
	}
}

// An Éon recruit gives nothing of the lady to the other houses: the public
// recruit entry names the male noble, and neither the private identity entry
// nor a rejected R N ... EON reach them.
func TestProjectReportShowsTheLadyBehindAnEonToItsOwnerOnly(t *testing.T) {
	recruit := &models.WinterOrder{Type: models.WinterOrderTypeRecruitNoble, CardCode: "ELA", Eon: true}
	report := engine.TurnReport{Winter: &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Kind: engine.EventTypeRecruit, Player: "P1", NobleCode: "GUI", NobleName: "Sieur Guillaume"},
		{Kind: engine.EventTypeEonIdentity, Player: "P1", NobleCode: "GUI", NobleName: "Sieur Guillaume", SecretCode: "ELA", SecretName: "Eleonore"},
		{Kind: engine.EventTypeRejected, Player: "P1", Reason: "no_free_name", Order: recruit},
	}}}
	owner := ProjectReport(report, "P1", nil).Winter.Investments
	if len(owner) != 3 || owner[1].SecretName != "Eleonore" {
		t.Errorf("owner investments = %+v, want the three entries with the lady revealed", owner)
	}
	for _, viewer := range []models.PlayerID{"P2"} {
		other := ProjectReport(report, viewer, nil).Winter.Investments
		if len(other) != 1 || other[0].Kind != engine.EventTypeRecruit || other[0].NobleName != "Sieur Guillaume" || other[0].SecretName != "" || other[0].SecretCode != "" {
			t.Errorf("%s investments = %+v, want the public male recruit only", viewer, other)
		}
	}
}

func TestProjectStateForecastsCalamitiesForAnAstrologerInWinter(t *testing.T) {
	state := models.NewGameState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	state.Season = models.SeasonWinter
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{
			{ID: "C1", Kind: models.CardKindPlague}, {ID: "C2", Kind: models.CardKindFairWeather},
			{ID: "C3", Kind: models.CardKindFamine}, {ID: "C4", Kind: models.CardKindBadWeather},
			{ID: "C5", Kind: models.CardKindPlague}, {ID: "C6", Kind: models.CardKindFamine},
		},
		DrawPile: []models.SpecialCardID{"C1", "C2", "C3", "C4", "C5", "C6"}, Discard: []models.SpecialCardID{},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {}, "P2": {}},
	}
	state.Nobles = []models.Noble{{
		ID: "N1", Code: "ELE", Name: "Eleonore", Sex: models.SexFemale, OwnerID: "P1",
		Status: models.NobleStatusFree, Dignities: []models.Dignity{models.DignityAstrologer},
	}}
	got := ProjectStateForPlayer(state, "P1", assetgen.Balance{}).CalamityForecast
	if len(got) != 4 || got[0] != models.CardKindPlague || got[1] != models.CardKindFamine || got[2] != models.CardKindBadWeather || got[3] != models.CardKindPlague {
		t.Errorf("forecast = %v, want the four calamities in draw order", got)
	}
	if other := ProjectStateForPlayer(state, "P2", assetgen.Balance{}).CalamityForecast; len(other) != 0 {
		t.Errorf("other player forecast = %v, want none", other)
	}
	state.Nobles[0].Status = models.NobleStatusDungeon
	if prisoner := ProjectStateForPlayer(state, "P1", assetgen.Balance{}).CalamityForecast; len(prisoner) != 0 {
		t.Errorf("prisoner forecast = %v, want none", prisoner)
	}
	state.Nobles[0].Status = models.NobleStatusFree
	state.Season = models.SeasonSpring
	if spring := ProjectStateForPlayer(state, "P1", assetgen.Balance{}).CalamityForecast; len(spring) != 0 {
		t.Errorf("spring forecast = %v, want none outside winter", spring)
	}
}

func informationState() *models.GameState {
	state := models.NewGameState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	state.Territories = []models.Territory{{ID: "AAA"}, {ID: "BBB"}}
	state.Regions = []models.Region{{ID: "R", Seed: "AAA", Territories: []models.TerritoryID{"AAA", "BBB"}}}
	state.Armies = []models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "AAA", Size: 1}}
	state.TerritoryStates = map[models.TerritoryID]models.TerritoryState{"AAA": {Army: ptr(models.ArmyID("A1"))}, "BBB": {}}
	return state
}

func ptr[T any](value T) *T { return &value }

// informationZoneState: region R1 holds AAA and BBB, R2 holds CCC; P2 owns the
// fiefs of AAA and BBB, P3 the one of CCC. P2's army A1 stands on BBB under
// the chain H1 and P3's army A2 on CCC under H2; AAA carries a castle and
// BBB a village.
func informationZoneState() *models.GameState {
	state := models.NewGameState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}, {ID: "P3", Name: "Three"}}
	state.Territories = []models.Territory{{ID: "AAA"}, {ID: "BBB"}, {ID: "CCC"}}
	state.Regions = []models.Region{
		{ID: "R1", Seed: "AAA", Territories: []models.TerritoryID{"AAA", "BBB"}},
		{ID: "R2", Seed: "CCC", Territories: []models.TerritoryID{"CCC"}},
	}
	state.Fiefs = []models.Fief{
		{ID: "F1", CapitalTerritoryID: "AAA", Territories: []models.TerritoryID{"AAA"}, OwnerID: "P2"},
		{ID: "F2", CapitalTerritoryID: "BBB", Territories: []models.TerritoryID{"BBB"}, OwnerID: "P2"},
		{ID: "F3", CapitalTerritoryID: "CCC", Territories: []models.TerritoryID{"CCC"}, OwnerID: "P3"},
	}
	state.Infrastructures = []models.Infrastructure{
		{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"},
		{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"},
	}
	state.Nobles = []models.Noble{
		{ID: "N2", Code: "HUG", OwnerID: "P2", LocationID: "BBB", Status: models.NobleStatusFree, Sex: models.SexMale},
		{ID: "N3", Code: "BER", OwnerID: "P3", LocationID: "CCC", Status: models.NobleStatusFree, Sex: models.SexMale},
	}
	state.Armies = []models.Army{
		{ID: "A1", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
		{ID: "A2", OwnerID: "P3", TerritoryID: "CCC", Size: 1},
	}
	state.TerritoryStates = map[models.TerritoryID]models.TerritoryState{
		"AAA": {}, "BBB": {Army: ptr(models.ArmyID("A1"))}, "CCC": {Army: ptr(models.ArmyID("A2"))},
	}
	state.Chains = []models.Chain{
		{ID: "H1", NobleID: "N2", ArmyID: "A1", Orders: []models.Order{{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}}}},
		{ID: "H2", NobleID: "N3", ArmyID: "A2", Orders: []models.Order{{Type: models.OrderTypeAttack, PositionID: "CCC", TargetIDs: []models.TerritoryID{"AAA"}}}},
	}
	return state
}

func addLady(state *models.GameState, location models.TerritoryID, status models.NobleStatus, dignity models.Dignity) {
	state.Nobles = append(state.Nobles, models.Noble{
		ID: "N1", Code: "ELE", OwnerID: "P1", LocationID: location, Status: status, Sex: models.SexFemale,
		Dignities: []models.Dignity{dignity},
	})
}

// resolveEnd runs the privacy tracking of an empty resolution on the state.
func resolveEnd(state *models.GameState) *models.PrivacyMeta {
	trackTurnPrivacy(state, state, engine.OrdersInput{}, engine.TurnReport{})
	return state.Privacy
}

func knownChains(privacy *models.PrivacyMeta, viewer models.PlayerID) []models.ChainID {
	var ids []models.ChainID
	for id := range privacy.ChainKnowledge[viewer] {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func wantKnown(t *testing.T, privacy *models.PrivacyMeta, viewer models.PlayerID, want ...models.ChainID) {
	t.Helper()
	if got := knownChains(privacy, viewer); !slices.Equal(got, want) && (len(got) != 0 || len(want) != 0) {
		t.Errorf("%s knows %v, want %v", viewer, got, want)
	}
}

func TestCorrespondentSeesTheChainsEmittedThisTurnAndSpySeesHisHand(t *testing.T) {
	state := informationZoneState()
	addLady(state, "BBB", models.NobleStatusHostage, models.DignityCorrespondent)
	state.Nobles[2].Dignities = append(state.Nobles[2].Dignities, models.DignitySpy)
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindFairWeather}}, DrawPile: []models.SpecialCardID{}, Discard: []models.SpecialCardID{},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {}, "P2": {"C1"}, "P3": {}},
	}
	// A chain that is not emitted this turn is not revealed.
	wantKnown(t, resolveEnd(state), "P1")

	privacy := ensurePrivacy(state)
	emitted, other := state.Chains[0], state.Chains[1]
	recordDignityKnowledge(state, privacy, other, state.Nobles[1], makeChainSnapshot(other, 1))
	wantKnown(t, privacy, "P1")
	recordDignityKnowledge(state, privacy, emitted, state.Nobles[0], makeChainSnapshot(emitted, 1))
	wantKnown(t, privacy, "P1", "H1")

	report := engine.BuildTurnReport(state, state, nil, nil)
	hands := ProjectReport(report, "P1", nil).SpiedHands
	if len(hands) != 1 || hands[0].Player != "P2" || len(hands[0].SpecialHand) != 1 {
		t.Errorf("spied hands = %+v, want the host's hand", hands)
	}
	for _, viewer := range []models.PlayerID{"P2", "P3", models.SpectatorViewer} {
		if hands := ProjectReport(report, viewer, nil).SpiedHands; len(hands) != 0 {
			t.Errorf("%s reads spied hands %+v, want none", viewer, hands)
		}
	}
	state.Nobles[2].Status = models.NobleStatusDungeon
	if hands := ProjectReport(engine.BuildTurnReport(state, state, nil, nil), "P1", nil).SpiedHands; len(hands) != 0 {
		t.Errorf("prisoner spy hands = %+v, want none", hands)
	}
}

func TestCastellanSeesEveryFiefOfTheCastleOwner(t *testing.T) {
	state := informationZoneState()
	addLady(state, "AAA", models.NobleStatusFree, models.DignityCastellan)
	// H1 was emitted elsewhere or earlier and stands on another fief of the
	// owner of the castle; H2 stands on a fief of another player.
	privacy := resolveEnd(state)
	wantKnown(t, privacy, "P1", "H1")
	wantKnown(t, privacy, "P3")

	// The army enters the fief of the castle with a chain emitted elsewhere.
	state.Armies[1].TerritoryID = "AAA"
	state.TerritoryStates["CCC"] = models.TerritoryState{}
	state.TerritoryStates["AAA"] = models.TerritoryState{Army: ptr(models.ArmyID("A2"))}
	wantKnown(t, resolveEnd(state), "P1", "H1", "H2")

	// The chain progresses: the snapshot is refreshed.
	state.Chains[1].CurrentIndex = 1
	if resolveEnd(state); state.Privacy.ChainKnowledge["P1"]["H2"].CurrentIndex != 1 {
		t.Error("the castellan's snapshot was not refreshed")
	}
	// The army did not follow the plan and has no chain left: dropped.
	state.Chains = state.Chains[:1]
	state.Armies[1].TerritoryID = "DDD"
	state.TerritoryStates["AAA"] = models.TerritoryState{}
	wantKnown(t, resolveEnd(state), "P1", "H1")
}

func TestCastellanNeedsACastleAndHerCaptorSharesIt(t *testing.T) {
	state := informationZoneState()
	addLady(state, "BBB", models.NobleStatusFree, models.DignityCastellan)
	wantKnown(t, resolveEnd(state), "P1")

	state = informationZoneState()
	addLady(state, "AAA", models.NobleStatusDungeon, models.DignityCastellan)
	wantKnown(t, resolveEnd(state), "P1")

	// A hostage in the castle of P2, held by P2's army: both see the fiefs.
	state = informationZoneState()
	addLady(state, "AAA", models.NobleStatusHostage, models.DignityCastellan)
	state.Armies = append(state.Armies, models.Army{ID: "A3", OwnerID: "P2", TerritoryID: "AAA", Size: 1})
	state.TerritoryStates["AAA"] = models.TerritoryState{Army: ptr(models.ArmyID("A3"))}
	privacy := resolveEnd(state)
	wantKnown(t, privacy, "P1", "H1")
	wantKnown(t, privacy, "P2", "H1")
}

func TestEonSeesHerWholeRegionFromAnySettlement(t *testing.T) {
	state := informationZoneState()
	addLady(state, "BBB", models.NobleStatusFree, models.DignityDEon)
	state.Armies = append(state.Armies, models.Army{ID: "A3", OwnerID: "P3", TerritoryID: "AAA", Size: 1})
	state.TerritoryStates["AAA"] = models.TerritoryState{Army: ptr(models.ArmyID("A3"))}
	state.Chains = append(state.Chains, models.Chain{ID: "H3", NobleID: "N3", ArmyID: "A3", Orders: []models.Order{{PositionID: "AAA"}}})
	// Village of BBB: the armies of AAA and BBB, not the one of CCC.
	wantKnown(t, resolveEnd(state), "P1", "H1", "H3")

	castle := informationZoneState()
	addLady(castle, "AAA", models.NobleStatusFree, models.DignityDEon)
	wantKnown(t, resolveEnd(castle), "P1", "H1")

	outside := informationZoneState()
	addLady(outside, "CCC", models.NobleStatusFree, models.DignityDEon)
	wantKnown(t, resolveEnd(outside), "P1")

	dungeon := informationZoneState()
	addLady(dungeon, "BBB", models.NobleStatusDungeon, models.DignityDEon)
	wantKnown(t, resolveEnd(dungeon), "P1")

	ruin := informationZoneState()
	ruin.Infrastructures[1].Level = 0
	addLady(ruin, "BBB", models.NobleStatusFree, models.DignityDEon)
	wantKnown(t, resolveEnd(ruin), "P1")
}

func TestAViewerWithoutAnInformationDignityLearnsNothing(t *testing.T) {
	state := informationZoneState()
	addLady(state, "AAA", models.NobleStatusFree, models.DignityHerbalist)
	privacy := resolveEnd(state)
	wantKnown(t, privacy, "P1")
	wantKnown(t, privacy, "P2")
}

// A chain revealed by a dignity makes the report of its viewer detailed.
func TestRevealedChainDetailsTheReportOfItsViewerOnly(t *testing.T) {
	state := informationZoneState()
	addLady(state, "AAA", models.NobleStatusFree, models.DignityCastellan)
	privacy := resolveEnd(state)
	report := engine.TurnReport{
		Orders: []engine.OrderReport{{Chain: "H1", Army: "A1", Owner: "P2", Outcome: "success"}},
		Movements: []engine.ArmyMovement{
			{Kind: engine.MovementMove, Army: "A1", Owner: "P2", Chain: "H1", Legs: []engine.MovementLeg{{From: "BBB", To: "AAA"}}},
		},
	}
	informed := ProjectReport(report, "P1", privacy)
	if informed.Orders[0].Visibility != "known" || informed.Movements[0].Legs[0].From != "BBB" {
		t.Errorf("informed viewer sees %+v / %+v, want the detailed entries", informed.Orders[0], informed.Movements[0])
	}
	other := ProjectReport(report, "P3", privacy)
	if other.Orders[0].Visibility != "hidden" || other.Movements[0].Legs[0].From != "" {
		t.Errorf("other viewer sees %+v / %+v, want the redacted entries", other.Orders[0], other.Movements[0])
	}
}

func TestAbbessStillSeesOnlyTheChainsStartedInHerRegion(t *testing.T) {
	state := informationState()
	state.Nobles = []models.Noble{
		{ID: "N1", Code: "ELE", OwnerID: "P1", LocationID: "AAA", Status: models.NobleStatusFree, Sex: models.SexFemale, AbbeyRegion: "AAA", Dignities: []models.Dignity{models.DignityAbbess}},
		{ID: "N2", Code: "HUG", OwnerID: "P2", LocationID: "BBB", Status: models.NobleStatusFree, Sex: models.SexMale},
	}
	inside := models.Chain{ID: "H1", NobleID: "N2", ArmyID: "A1", Orders: []models.Order{{PositionID: "AAA"}}}
	outside := models.Chain{ID: "H2", NobleID: "N2", ArmyID: "A1", Orders: []models.Order{{PositionID: "ZZZ"}}}
	privacy := ensurePrivacy(state)
	recordDignityKnowledge(state, privacy, outside, state.Nobles[1], makeChainSnapshot(outside, 1))
	wantKnown(t, privacy, "P1")
	recordDignityKnowledge(state, privacy, inside, state.Nobles[1], makeChainSnapshot(inside, 1))
	wantKnown(t, privacy, "P1", "H1")
	// Not a standing power: a later resolution adds nothing to the abbess.
	state.Chains = []models.Chain{{ID: "H9", NobleID: "N2", ArmyID: "A1", Orders: []models.Order{{PositionID: "AAA"}}}}
	if resolveEnd(state); len(knownChains(state.Privacy, "P1")) > 1 {
		t.Errorf("abbess learned %v from a chain she did not see start", knownChains(state.Privacy, "P1"))
	}
}

func TestAbbessOutsideHerRegionSeesNoChain(t *testing.T) {
	state := informationState()
	// ZZZ lies outside the region.
	state.Nobles = []models.Noble{
		{ID: "N1", Code: "ELE", OwnerID: "P1", LocationID: "ZZZ", Status: models.NobleStatusFree, Sex: models.SexFemale, AbbeyRegion: "AAA", Dignities: []models.Dignity{models.DignityAbbess}},
		{ID: "N2", Code: "HUG", OwnerID: "P2", LocationID: "AAA", Status: models.NobleStatusFree, Sex: models.SexMale},
	}
	inside := models.Chain{ID: "H1", NobleID: "N2", ArmyID: "A1", Orders: []models.Order{{PositionID: "AAA"}}}
	privacy := ensurePrivacy(state)
	recordDignityKnowledge(state, privacy, inside, state.Nobles[1], makeChainSnapshot(inside, 1))
	wantKnown(t, privacy, "P1")
}

func TestProjectStateExposesBishopricsAndReligiousStandings(t *testing.T) {
	state := eonState()
	state.Nobles = append(state.Nobles, models.Noble{ID: "N2", Code: "ADE", Name: "Adhemar", Sex: models.SexMale, OwnerID: "P2", Status: models.NobleStatusDungeon})
	state.Regions = []models.Region{
		{ID: "AAA", Name: "Aaa", Seed: "AAA", Territories: []models.TerritoryID{"AAA"}},
		{ID: "BBB", Name: "Bbb", Seed: "BBB", Territories: []models.TerritoryID{"BBB"}},
	}
	pope := models.NobleID("N1")
	state.Bishops = []models.Bishop{{Region: "AAA", Noble: "N1"}}
	state.Cardinals = []models.NobleID{"N1"}
	state.Pope = &pope
	state.Excommunications = []models.Excommunication{{Noble: "N2", Reason: models.ExcommunicationPapal, By: "N1", Turn: 1}}

	state.Nobles = append(state.Nobles, models.Noble{ID: "N3", Code: "ABB", Name: "Abbesse", Sex: models.SexFemale, OwnerID: "P1", Status: models.NobleStatusFree, AbbeyRegion: "BBB", Dignities: []models.Dignity{models.DignityAbbess}})

	view := ProjectStateForPlayer(state, "P2", assetgen.Balance{})
	if got := view.Bishoprics[1].Abbesses; len(got) != 1 || got[0] != "ABB" || len(view.Bishoprics[0].Abbesses) != 0 {
		t.Errorf("abbesses = %v / %v, want ABB in the second bishopric only", view.Bishoprics[0].Abbesses, got)
	}
	if len(view.Bishoprics) != 2 || view.Bishoprics[0].Bishop == nil || *view.Bishoprics[0].Bishop != "GUI" || view.Bishoprics[1].Bishop != nil || view.Bishoprics[0].Name != "Aaa" {
		t.Errorf("bishoprics = %+v", view.Bishoprics)
	}
	if view.Pope == nil || *view.Pope != "GUI" || len(view.Cardinals) != 1 || len(view.Excommunicated) != 1 || view.Excommunicated[0].Noble != "ADE" {
		t.Errorf("pope %v cardinals %v excommunicated %v", view.Pope, view.Cardinals, view.Excommunicated)
	}
	if n := view.Nobles[0]; n.ReligiousTitle != models.ReligiousTitlePope {
		t.Errorf("pope noble view = %+v", n)
	}
	if n := view.Nobles[1]; n.ReligiousTitle != "" {
		t.Errorf("untitled noble view = %+v", n)
	}
	empty := ProjectState(nil, assetgen.Balance{})
	if empty.Bishoprics == nil || empty.Cardinals == nil || empty.Excommunicated == nil {
		t.Error("empty projection must serialize [] not null")
	}
}

func TestRedactHiddenDignitiesHidesRejectedBallots(t *testing.T) {
	winter := &engine.WinterReport{Investments: []engine.WinterInvestmentReport{
		{Player: "P1", Order: &models.WinterOrder{Type: models.WinterOrderTypeVote, NobleCode: "HUG"}},
		{Player: "P1", Order: &models.WinterOrder{Type: models.WinterOrderTypeCandidacy, NobleCode: "HUG"}},
	}}
	if got := redactHiddenDignities(winter, "P2").Investments; len(got) != 1 || got[0].Order.Type != models.WinterOrderTypeCandidacy {
		t.Fatalf("other viewer sees %#v, want only the candidacy", got)
	}
	if got := redactHiddenDignities(winter, "P1").Investments; len(got) != 2 {
		t.Fatalf("author sees %d investments, want 2", len(got))
	}
}

func TestProjectStateExposesUsurpedFiefWithThePublicCodeOfAMaskedEon(t *testing.T) {
	state := eonState()
	state.Nobles = append(state.Nobles, models.Noble{
		ID: "N2", Code: "HUG", Name: "Hugon", Sex: models.SexMale, OwnerID: "P2", Status: models.NobleStatusFree,
	})
	holder, exile := models.NobleID("N2"), models.NobleID("N1")
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA", Territories: []models.TerritoryID{"AAA"},
		OwnerID: "P2", HolderNobleID: &holder, ExiledNobleID: &exile,
	}}
	for _, viewer := range []models.PlayerID{"P1", "P2"} {
		fief := ProjectStateForPlayer(state, viewer, assetgen.Balance{}).Fiefs[0]
		if fief.Holder == nil || *fief.Holder != "HUG" || fief.Exiled == nil || *fief.Exiled != "GUI" {
			t.Errorf("fief seen by %s = %+v, want usurped by HUG with GUI (public code) exiled", viewer, fief)
		}
	}
}

// finishingTurn returns the start and the end of a resolution in which P2's
// army A1 carries out the last order of H1 (BBB to AAA) and ends its chain,
// and P3's army A2 enters AAA with a chain emitted elsewhere that ends there.
func finishingTurn(lady func(*models.GameState)) (before, after *models.GameState, report engine.TurnReport) {
	before = informationZoneState()
	lady(before)
	after = informationZoneState()
	lady(after)
	after.Chains = nil
	after.Armies[0].TerritoryID = "AAA"
	after.Armies[1].TerritoryID = "AAA"
	report = engine.TurnReport{
		Orders: []engine.OrderReport{
			{Chain: "H1", Army: "A1", Owner: "P2", Type: "attack", Outcome: "success"},
			{Chain: "H2", Army: "A2", Owner: "P3", Type: "support", Outcome: "success"},
		},
		Movements: []engine.ArmyMovement{
			{Kind: engine.MovementMove, Army: "A1", Owner: "P2", Chain: "H1", Legs: []engine.MovementLeg{{From: "BBB", To: "AAA"}}},
		},
	}
	return before, after, report
}

func TestInformationDignitiesKnowTheChainsThatEndThisTurn(t *testing.T) {
	dignities := map[string]func(*models.GameState){
		"castellan": func(s *models.GameState) { addLady(s, "AAA", models.NobleStatusFree, models.DignityCastellan) },
		"eon":       func(s *models.GameState) { addLady(s, "BBB", models.NobleStatusFree, models.DignityDEon) },
	}
	for name, lady := range dignities {
		before, after, report := finishingTurn(lady)
		trackTurnPrivacy(before, after, engine.OrdersInput{}, report)
		privacy := after.Privacy
		// H1 started in the zone; H2 ends in it after starting outside.
		wantKnown(t, privacy, "P1", "H1", "H2")
		informed := ProjectReport(report, "P1", privacy)
		if informed.Orders[0].Visibility != "known" || informed.Orders[1].Visibility != "known" || informed.Movements[0].Legs[0].From != "BBB" {
			t.Errorf("%s: informed viewer sees %+v", name, informed)
		}
		other := ProjectReport(report, "P3", privacy)
		if other.Orders[0].Visibility != "hidden" || other.Movements[0].Legs[0].From != "" {
			t.Errorf("%s: other viewer sees %+v", name, other)
		}

		// The next resolution retires the finished chains of the zone.
		next := informationZoneState()
		lady(next)
		next.Armies[0].TerritoryID, next.Armies[1].TerritoryID = "AAA", "AAA"
		next.Chains = nil
		next.Privacy = after.Privacy
		trackTurnPrivacy(next, next, engine.OrdersInput{}, engine.TurnReport{})
		wantKnown(t, next.Privacy, "P1")
	}
}

func TestInformationDignityKnowsAChainEmittedAndEndedThisTurn(t *testing.T) {
	before, after, report := finishingTurn(func(s *models.GameState) {
		addLady(s, "AAA", models.NobleStatusFree, models.DignityCastellan)
	})
	before.Chains = before.Chains[1:]
	before.NextChainID = 7
	orders := []models.Order{{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}}}
	chain := models.Chain{ID: "C7", NobleID: "N2", ArmyID: "A1", Orders: orders}
	received := []receivedChain{{chain: chain}}
	report.Orders[0].Chain = "C7"
	refreshDignityKnowledge(before, after, received)
	wantKnown(t, after.Privacy, "P1", "C7", "H2")
	if ProjectReport(report, "P1", after.Privacy).Orders[0].Visibility != "known" {
		t.Error("the castellan does not read the chain received and ended this turn")
	}
}

func TestCorrespondentKnowsAHostChainThatEndsThisTurn(t *testing.T) {
	before, after, report := finishingTurn(func(s *models.GameState) {
		addLady(s, "BBB", models.NobleStatusHostage, models.DignityCorrespondent)
	})
	privacy := ensurePrivacy(after)
	chain := before.Chains[0]
	recordDignityKnowledge(before, privacy, chain, before.Nobles[0], makeChainSnapshot(chain, 1))
	wantKnown(t, privacy, "P1", "H1")
	if ProjectReport(report, "P1", privacy).Orders[0].Visibility != "known" {
		t.Error("the correspondent does not read the chain her holder emitted and ended")
	}
}

// A revealed chain shows the whole fight of its army: the combat table, its
// contenders, supporters and outcome, to the viewer that knows it only.
func TestRevealedChainShowsItsCombatsToItsViewerOnly(t *testing.T) {
	dignities := map[string]func(*models.GameState){
		"castellan": func(s *models.GameState) { addLady(s, "AAA", models.NobleStatusFree, models.DignityCastellan) },
		"eon":       func(s *models.GameState) { addLady(s, "BBB", models.NobleStatusFree, models.DignityDEon) },
	}
	for name, lady := range dignities {
		before, after, _ := finishingTurn(lady)
		before.Armies = append(before.Armies, models.Army{ID: "A4", OwnerID: "P3", TerritoryID: "CCC", Size: 1})
		after.Armies = append(after.Armies, models.Army{ID: "A4", OwnerID: "P3", TerritoryID: "CCC", Size: 1})
		report := engine.TurnReport{Combats: []engine.CombatReport{{
			Territory: "AAA", Winner: "A1", Supporters: []models.ArmyID{"A4"},
			Contenders: []engine.CombatContender{{ArmyID: "A1", OwnerID: "P2", Force: 3}, {ArmyID: "A2", OwnerID: "P3", Force: 2, Defender: true}},
		}}}
		trackTurnPrivacy(before, after, engine.OrdersInput{}, report)
		// P1 knows H1 (army A1), so the combat is exact for it; P4 knows nothing.
		informed := ProjectReport(report, "P1", after.Privacy).Combats
		if len(informed) != 1 || informed[0].Visibility != "exact" || len(informed[0].Contenders) != 2 || len(informed[0].Supporters) != 1 || informed[0].Winner != "A1" {
			t.Errorf("%s: informed viewer sees %+v, want the full combat table", name, informed)
		}
		other := ProjectReport(report, "P4", after.Privacy).Combats
		if len(other) != 1 || other[0].Visibility != "general" {
			t.Errorf("%s: outsider sees %+v, want the general outcome", name, other)
		}
	}
}
