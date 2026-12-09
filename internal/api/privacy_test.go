package api

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

func TestProjectStateDistinguishesKnownHiddenAndAbsentChains(t *testing.T) {
	state := projectTestState()
	privacy := ensurePrivacy(state)
	snapshot := makeChainSnapshot(state.Chains[0], state.Turn)
	putChainSnapshot(privacy, "P1", snapshot)

	known := projectStateForPlayer(state, "P1", assetgen.Balance{})
	if got := known.Territories[0].Army.Chain; got == nil || got.Visibility != "known" {
		t.Fatalf("known chain = %#v, want visibility known", got)
	}
	if got := known.Territories[1].Army.Chain; got != nil {
		t.Fatalf("absent chain = %#v, want nil", got)
	}

	hidden := projectStateForPlayer(state, "P2", assetgen.Balance{})
	if got := hidden.Territories[0].Army.Chain; got == nil || got.Visibility != "hidden" {
		t.Fatalf("hidden chain = %#v, want visibility hidden", got)
	}
	data, err := json.Marshal(hidden)
	if err != nil {
		t.Fatalf("marshal hidden state: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode hidden state: %v", err)
	}
	chain := firstArmyChainObject(t, document)
	if !reflect.DeepEqual(chain, map[string]any{"visibility": "hidden"}) {
		t.Errorf("hidden chain JSON = %#v, want visibility-only object", chain)
	}
}

func TestProjectStateGivesSpectatorFullChainVisibility(t *testing.T) {
	state := projectTestState()
	view := projectStateForPlayer(state, models.SpectatorViewer, assetgen.Balance{})
	if got := view.Territories[0].Army.Chain; got == nil || got.Visibility != "known" {
		t.Fatalf("spectator chain = %#v, want visibility known", got)
	}
}

func TestThirdPartySnapshotSurvivesReplacementUntilContradiction(t *testing.T) {
	before := projectTestState()
	privacy := ensurePrivacy(before)
	oldSnapshot := makeChainSnapshot(before.Chains[0], before.Turn)
	putChainSnapshot(privacy, "P1", oldSnapshot)
	putChainSnapshot(privacy, "P2", oldSnapshot)

	after := clonePrivacyTestState(t, before)
	after.Chains = []models.Chain{{
		ID: "C2", NobleID: "N1", ArmyID: "A1", CurrentIndex: 0,
		Orders: []models.Order{{ID: "O3", ArmyID: "A1", Type: models.OrderTypeManeuver, PositionID: "ROS", TargetIDs: []models.TerritoryID{"ROS"}, Counts: []int{models.ManeuverRest}, Liaison: models.LiaisonModeSingle}},
	}}
	newChainID := models.ChainID("C2")
	after.Armies[0].ChainID = &newChainID

	trackTurnPrivacy(before, after, engine.OrdersInput{
		Chains: []engine.ChainSubmission{{Player: "P1", Noble: "HUG", Text: "HUG\nROS M ROS+"}},
	}, engine.TurnReport{
		Receptions: []engine.ReceptionReport{{Player: "P1", Noble: "HUG", Received: true}},
	})

	if _, exists := after.Privacy.ChainKnowledge["P1"]["C1"]; exists {
		t.Error("army owner retained knowledge of the replaced chain")
	}
	if _, exists := after.Privacy.ChainKnowledge["P1"]["C2"]; !exists {
		t.Error("army owner did not learn the replacement chain")
	}
	if _, exists := after.Privacy.ChainKnowledge["P2"]["C1"]; !exists {
		t.Error("third party lost the old chain at reception")
	}
	if _, exists := after.Privacy.ChainKnowledge["P2"]["C2"]; exists {
		t.Error("third party learned the replacement chain")
	}

	// BOI is a destination named by the known chain, so compatible progression
	// does not discard the third party's information.
	after.Armies[0].TerritoryID = "BOI"
	reconcileChainKnowledge(after)
	if _, exists := after.Privacy.ChainKnowledge["P2"]["C1"]; !exists {
		t.Error("compatible third-party snapshot was purged")
	}

	after.Armies[0].TerritoryID = "BRU"
	reconcileChainKnowledge(after)
	if _, exists := after.Privacy.ChainKnowledge["P2"]["C1"]; exists {
		t.Error("contradicted third-party snapshot was retained")
	}
}

func TestHostageHolderLearnsTheEmittedChain(t *testing.T) {
	before := projectTestState()
	before.Nobles[0].Status = models.NobleStatusHostage
	before.Nobles[0].LocationID = "BOI"
	after := clonePrivacyTestState(t, before)

	recordChainKnowledge(before, after, before.Chains[0], nil)
	if _, exists := after.Privacy.ChainKnowledge["P2"][before.Chains[0].ID]; !exists {
		t.Fatal("holder of the hostage noble did not learn the chain")
	}
}

func TestProjectStateDoesNotMutatePrivacyState(t *testing.T) {
	state := projectTestState()
	putChainSnapshot(ensurePrivacy(state), "P1", makeChainSnapshot(state.Chains[0], state.Turn))
	before, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("marshal before projection: %v", err)
	}

	_ = projectStateForPlayer(state, "P1", assetgen.Balance{})
	_ = projectStateForPlayer(state, "P2", assetgen.Balance{})
	_ = projectState(state, assetgen.Balance{})

	after, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("marshal after projection: %v", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("projection mutated source state\nbefore=%s\nafter=%s", before, after)
	}
}

func TestProjectReportUsesExactParticipationAndGeneralSpectatorView(t *testing.T) {
	report := engine.TurnReport{
		Combats: []engine.CombatReport{{
			Territory: "BOI", BaseDefense: 1, Defense: 2, CastleBonus: 0,
			Contenders: []engine.CombatContender{{ArmyID: "A1", OwnerID: "P1", Force: 3}, {ArmyID: "A3", OwnerID: "P3", Force: 2, Defender: true}},
			Supporters: []models.ArmyID{"A2"}, Winner: "A1", CutSupporters: []models.ArmyID{},
			Reason: "attack_wins",
		}, {
			Territory: "VID", Contenders: []engine.CombatContender{{ArmyID: "A1", OwnerID: "P1", Force: 3}},
			Winner: "A1", CutSupporters: []models.ArmyID{}, Reason: "attack_wins",
		}},
	}
	privacy := &models.PrivacyMeta{
		ChainKnowledge: map[models.PlayerID]map[models.ChainID]models.ChainSnapshot{},
		CombatParticipation: map[models.PlayerID]map[string]bool{
			"P1": {"combat-BOI": true, "combat-VID": true},
		},
	}

	exact := projectReport(report, "P1", privacy)
	if exact.Combats[0].Visibility != "exact" {
		t.Fatalf("participant visibility = %q, want exact", exact.Combats[0].Visibility)
	}
	general := projectReport(report, "P3", privacy)
	if general.Combats[0].Visibility != "general" {
		t.Fatalf("spectator visibility = %q, want general", general.Combats[0].Visibility)
	}
	if len(exact.Combats) != 2 {
		t.Fatalf("participant combats = %+v, want the unopposed move kept", exact.Combats)
	}
	if len(general.Combats) != 1 {
		t.Fatalf("spectator combats = %+v, want the unopposed move left out", general.Combats)
	}
	data, err := json.Marshal(general)
	if err != nil {
		t.Fatalf("marshal general report: %v", err)
	}
	for _, forbidden := range []string{"contenders", "supporters", "force", "army", "owner", "baseDefense", "defense", "castleBonus", "winner", "dislodged"} {
		if strings.Contains(string(data), `"`+forbidden+`"`) {
			t.Errorf("general report exposes private field %q: %s", forbidden, data)
		}
	}
	if !strings.Contains(string(data), `"visibility":"general"`) || !strings.Contains(string(data), `"outcome"`) {
		t.Errorf("general report = %s, want general outcome", data)
	}

	spectator := projectReport(report, models.SpectatorViewer, privacy)
	if spectator.Combats[0].Visibility != "exact" {
		t.Fatalf("spectator visibility = %q, want exact", spectator.Combats[0].Visibility)
	}
	if len(spectator.Combats[0].Contenders) != 2 {
		t.Fatalf("spectator combat contenders = %#v, want full combat details", spectator.Combats[0].Contenders)
	}
}

func TestProjectReportRedactsUnknownOrderDetails(t *testing.T) {
	report := engine.TurnReport{
		Orders: []engine.OrderReport{{
			Army: "A1", Chain: "C1", Order: "O1", Owner: "P1", Noble: "HUG",
			Type: models.OrderTypeAttack, Source: "ROS", Target: "BOI",
			Targets: []models.TerritoryID{"BOI"}, Liaison: models.LiaisonModeSingle,
			Outcome: engine.OutcomeSuccess, Progression: engine.ProgressionAdvanced,
			IndexAfter: 1,
		}},
	}
	privacy := &models.PrivacyMeta{
		ChainKnowledge:      map[models.PlayerID]map[models.ChainID]models.ChainSnapshot{},
		CombatParticipation: map[models.PlayerID]map[string]bool{},
	}
	view := projectReport(report, "P2", privacy)
	if view.Orders[0].Visibility != "hidden" || view.Orders[0].Outcome != engine.OutcomeSuccess {
		t.Fatalf("redacted order = %#v, want hidden successful outcome", view.Orders[0])
	}
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal redacted report: %v", err)
	}
	for _, forbidden := range []string{"A1", "C1", "O1", "HUG", "ROS", "BOI", "targets", "source"} {
		if strings.Contains(string(data), forbidden) {
			t.Errorf("redacted order report exposes %q: %s", forbidden, data)
		}
	}
}

func TestProjectReportNormalizesNilCollections(t *testing.T) {
	view := projectReport(engine.TurnReport{}, "P1", nil)
	data, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal empty projected report: %v", err)
	}
	var document map[string]any
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatalf("decode empty projected report: %v", err)
	}
	for _, field := range []string{"players", "receptions", "production", "income", "mills", "consumption", "combats", "orders", "moves", "nobles", "fiefs"} {
		if value, ok := document[field]; !ok || value == nil {
			t.Errorf("projected report field %q = %#v, want JSON array", field, value)
		}
	}
}

func TestProjectReportKeepsIncome(t *testing.T) {
	report := engine.TurnReport{
		Income: []engine.IncomeReport{{
			Owner: "P1", Destination: "ROS", Territories: 5, Villages: 1,
			Base: 6, Credited: 6, StockAfter: 6,
		}},
	}
	view := projectReport(report, "P1", nil)
	if len(view.Income) != 1 || view.Income[0].Owner != "P1" || view.Income[0].Credited != 6 {
		t.Fatalf("projected income = %#v, want the report's income line preserved", view.Income)
	}
}

func TestProjectReportKeepsFiefs(t *testing.T) {
	report := engine.TurnReport{
		Fiefs: []engine.FiefReport{{
			Kind: engine.EventTypeFiefConquered, Owner: "P2", PreviousOwner: "P1",
			Capital: "ROS", Title: models.FiefTitleBarony, Territories: []models.TerritoryID{"ROS", "BOI", "BRU"},
		}},
	}
	view := projectReport(report, "P1", nil)
	if len(view.Fiefs) != 1 || view.Fiefs[0].Owner != "P2" || view.Fiefs[0].PreviousOwner != "P1" || view.Fiefs[0].Capital != "ROS" {
		t.Fatalf("projected fiefs = %#v, want the report's fief line preserved", view.Fiefs)
	}
}

func TestProjectReportKeepsMills(t *testing.T) {
	report := engine.TurnReport{
		Mills: []engine.MillReport{{
			Territory: "MIL", Owner: "P1", Level: 2, Destination: "CAS", Production: 2,
		}},
	}
	view := projectReport(report, "P1", nil)
	if len(view.Mills) != 1 || view.Mills[0].Territory != "MIL" || view.Mills[0].Destination != "CAS" || view.Mills[0].Production != 2 {
		t.Fatalf("projected mills = %#v, want the report's mill line preserved", view.Mills)
	}
}

func TestProjectReportKeepsTithes(t *testing.T) {
	report := engine.TurnReport{
		Tithes: []engine.TitheIncomeReport{{Region: "VPR", Owner: "P1", Capital: "VPR", Amount: 3}},
	}
	view := projectReport(report, "P2", nil)
	if len(view.Tithes) != 1 || view.Tithes[0].Amount != 3 || view.Tithes[0].Owner != "P1" {
		t.Fatalf("projected tithes = %#v, want the report's tithe line preserved", view.Tithes)
	}
}

func TestCombatParticipationIncludesSupportingArmies(t *testing.T) {
	before := &models.GameState{Armies: []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1},
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1},
	}}
	after := &models.GameState{Armies: append([]models.Army(nil), before.Armies...)}
	privacy := ensurePrivacy(after)
	trackCombatParticipation(before, after, []engine.CombatReport{{
		Territory:  "CCC",
		Contenders: []engine.CombatContender{{ArmyID: "A1", OwnerID: "P1"}},
		Supporters: []models.ArmyID{"A2"},
	}}, privacy)

	if !privacy.CombatParticipation["P1"]["combat-CCC"] {
		t.Error("attacker was not marked as a combat participant")
	}
	if !privacy.CombatParticipation["P2"]["combat-CCC"] {
		t.Error("supporting player was not marked as a combat participant")
	}
}

// TestCombatParticipationSkipsAbandonedCastleOwner checks #215: once a
// castle's former controller has lost it to abandonment (no fief, capital,
// or army left there), territoryOwner finds no controller on both snapshots
// and grants combat visibility to nobody for the empty-defender contender,
// unlike TestCombatParticipationSkipsNeutralOwner's live neutral defender.
func TestCombatParticipationSkipsAbandonedCastleOwner(t *testing.T) {
	// AAA has no controller on either snapshot: P1 controlled it once, but its
	// army left and no anchor kept it, so it was already uncontrolled before
	// this later turn's combat.
	before := &models.GameState{Armies: []models.Army{
		{ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 2},
	}}
	after := &models.GameState{Armies: append([]models.Army(nil), before.Armies...)}
	privacy := ensurePrivacy(after)
	trackCombatParticipation(before, after, []engine.CombatReport{{
		Territory: "AAA",
		Contenders: []engine.CombatContender{
			{ArmyID: "A2", OwnerID: "P2", Force: 2},
			{ArmyID: "", OwnerID: "", Force: 0, Defender: true},
		},
	}}, privacy)

	if privacy.CombatParticipation["P1"]["combat-AAA"] {
		t.Error("P1, the castle's former controller, was marked as a combat participant")
	}
	if !privacy.CombatParticipation["P2"]["combat-AAA"] {
		t.Error("the attacker was not marked as a combat participant")
	}
}

func TestDevGamesAPITracksPrivateChainProjection(t *testing.T) {
	gameStore, rules := newGamesTestStore(t)
	handler := NewDevGamesHandler(gameStore, rules, "P1")
	game := createGameHTTP(t, handler, "P1", `{"name":"Privacy","seed":"privacy-orders","players":["One","Two"]}`)
	base := "/api/games/" + string(game.ID)

	snapshot, err := gameStore.State(context.Background(), store.Actor{ID: "P1", Development: true}, game.ID)
	if err != nil {
		t.Fatalf("load game state: %v", err)
	}
	noble := snapshot.State.Nobles[0]
	chainText := strings.ReplaceAll(noble.Code+"\n"+string(noble.LocationID)+" M "+string(noble.LocationID)+"+\n"+string(noble.LocationID)+" M "+string(noble.LocationID)+"+", "\n", `\n`)
	first := requestGames(t, handler, http.MethodPost, base+"/orders?player=P1",
		`{"chains":[{"noble":"`+noble.Code+`","text":"`+chainText+`"}],"winter":[]}`)
	if first.Code != http.StatusOK {
		t.Fatalf("P1 orders = %d: %s", first.Code, first.Body.String())
	}
	second := requestGames(t, handler, http.MethodPost, base+"/orders?player=P2", `{"chains":[],"winter":[]}`)
	if second.Code != http.StatusOK {
		t.Fatalf("P2 orders = %d: %s", second.Code, second.Body.String())
	}

	chainFor := func(viewer string) *ChainView {
		t.Helper()
		response := requestGames(t, handler, http.MethodGet, base+"/state?player="+viewer, "")
		if response.Code != http.StatusOK {
			t.Fatalf("GET %s state = %d: %s", viewer, response.Code, response.Body.String())
		}
		var view StateView
		if err := json.Unmarshal(response.Body.Bytes(), &view); err != nil {
			t.Fatalf("decode %s state: %v", viewer, err)
		}
		for _, territory := range view.Territories {
			// The noble's own territory: other P1 armies (outposts) carry no chain.
			if territory.ID == noble.LocationID && territory.Army != nil && territory.Army.Owner == "P1" {
				return territory.Army.Chain
			}
		}
		t.Fatalf("%s state has no P1 army", viewer)
		return nil
	}
	if chain := chainFor("P1"); chain == nil || chain.Visibility != "known" {
		t.Fatalf("P1 chain = %#v, want known", chain)
	}
	if chain := chainFor("P2"); chain == nil || chain.Visibility != "hidden" {
		t.Fatalf("P2 chain = %#v, want hidden", chain)
	}
}

func clonePrivacyTestState(t *testing.T, source *models.GameState) *models.GameState {
	t.Helper()
	data, err := json.Marshal(source)
	if err != nil {
		t.Fatalf("marshal state clone: %v", err)
	}
	var clone models.GameState
	if err := json.Unmarshal(data, &clone); err != nil {
		t.Fatalf("unmarshal state clone: %v", err)
	}
	return &clone
}

func firstArmyChainObject(t *testing.T, document map[string]any) map[string]any {
	t.Helper()
	territories, ok := document["territories"].([]any)
	if !ok {
		t.Fatalf("territories = %#v, want array", document["territories"])
	}
	for _, rawTerritory := range territories {
		territory, ok := rawTerritory.(map[string]any)
		if !ok {
			continue
		}
		army, ok := territory["army"].(map[string]any)
		if !ok {
			continue
		}
		chain, ok := army["chain"].(map[string]any)
		if ok {
			return chain
		}
	}
	t.Fatal("document contains no army chain object")
	return nil
}

func TestCombatParticipationSkipsNeutralOwner(t *testing.T) {
	before := &models.GameState{
		Turn:    1,
		Season:  models.SeasonSpring,
		Players: []models.Player{{ID: "P1", Name: "One"}},
		Territories: []models.Territory{
			{ID: "AAA", Name: "AAA", Terrain: models.TerrainPlain},
			{ID: "BBB", Name: "BBB", Terrain: models.TerrainPlain},
		},
		Armies: []models.Army{
			{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 3},
			{ID: "A9", OwnerID: models.NeutralPlayerID, TerritoryID: "AAA", Size: 2},
		},
	}
	after := &models.GameState{Armies: append([]models.Army(nil), before.Armies...)}
	privacy := ensurePrivacy(after)
	trackCombatParticipation(before, after, []engine.CombatReport{{
		Territory: "AAA",
		Contenders: []engine.CombatContender{
			{ArmyID: "A9", OwnerID: models.NeutralPlayerID, Force: 2},
			{ArmyID: "A1", OwnerID: "P1", Force: 3, Defender: true},
		},
	}}, privacy)

	if _, exists := privacy.CombatParticipation[models.NeutralPlayerID]; exists {
		t.Error("neutral ownership was recorded as a combat participant")
	}
	if !privacy.CombatParticipation["P1"]["combat-AAA"] {
		t.Error("the defender was not marked as a combat participant")
	}
	after.Privacy = privacy
	after.Turn = before.Turn
	after.Season = before.Season
	after.Players = before.Players
	after.Territories = before.Territories
	after.NextChainID = 1
	after.NextArmyID = 10
	armyID := models.ArmyID("A1")
	neutralID := models.ArmyID("A9")
	after.TerritoryStates = map[models.TerritoryID]models.TerritoryState{
		"AAA": {Army: &neutralID},
		"BBB": {Army: &armyID},
	}
	if err := after.Validate(); err != nil {
		t.Fatalf("state with revolt combat participation = %v, want a valid state", err)
	}
}

func TestTunnelEscapeIsKnownOnlyToItsPlayerAndTheHolder(t *testing.T) {
	report := engine.TurnReport{SeasonEffects: []engine.SeasonEffectReport{
		{Kind: engine.EventTypeTunnel, CardKind: models.CardKindTunnel, Reason: engine.TunnelEscapeReason, Owner: "P1", Holder: "P2", Noble: "ONE"},
		{Kind: engine.EventTypeTunnel, CardKind: models.CardKindTunnel, Reason: engine.TunnelBypassReason, Owner: "P1", Territory: "AAA", Target: "BBB"},
	}}
	want := map[models.PlayerID]int{"P1": 2, "P2": 2, "P3": 1, models.SpectatorViewer: 2}
	for viewer, count := range want {
		if got := len(ProjectReport(report, viewer, nil).SeasonEffects); got != count {
			t.Errorf("viewer %q sees %d season effects, want %d", viewer, got, count)
		}
	}
	for _, effect := range ProjectReport(report, "P3", nil).SeasonEffects {
		if effect.Reason == "tunnel_escape" {
			t.Fatalf("P3 sees the escape: %#v", effect)
		}
	}
}

func TestAssassinationNamesNoCulpritAndShowsTheCommissionerToTheAuthorOnly(t *testing.T) {
	report := engine.TurnReport{
		SeasonEffects: []engine.SeasonEffectReport{{
			Kind: engine.EventTypeAssassination, CardKind: models.CardKindAssassination, Reason: engine.AssassinationReason,
			Owner: "P1", VictimOwner: "P2", Noble: "TWO", Commissioner: "ONE", CommissionerName: "One",
		}},
		Cards: []engine.CardReport{
			{EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindAssassination, Player: "P1"},
			{EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindTunnel, Player: "P1"},
		},
	}
	want := map[models.PlayerID]struct {
		owner        models.PlayerID
		commissioner models.NobleCode
		cards        int
	}{
		"P1":                   {"P1", "ONE", 2},
		"P2":                   {"", "", 0},
		"P3":                   {"", "", 0},
		models.SpectatorViewer: {"P1", "ONE", 2},
	}
	for viewer, expected := range want {
		view := ProjectReport(report, viewer, nil)
		if len(view.SeasonEffects) != 1 {
			t.Fatalf("viewer %q sees %d season effects, want the public death", viewer, len(view.SeasonEffects))
		}
		effect := view.SeasonEffects[0]
		if effect.Noble != "TWO" || effect.Owner != expected.owner || effect.Commissioner != expected.commissioner ||
			(expected.commissioner == "" && effect.CommissionerName != "") {
			t.Errorf("viewer %q sees %#v, want owner %q and commissioner %q", viewer, effect, expected.owner, expected.commissioner)
		}
		if len(view.Cards) != expected.cards {
			t.Errorf("viewer %q sees %d cards, want %d", viewer, len(view.Cards), expected.cards)
		}
	}
}

func TestStateLinksTheCommissionerOnlyForThoseWhoKnowIt(t *testing.T) {
	state := models.NewGameState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}, {ID: "P3", Name: "Three"}, {ID: "P4", Name: "Four"}}
	state.Nobles = []models.Noble{
		{ID: "N1", Code: "ONE", OwnerID: "P1", Sex: models.SexMale, Status: models.NobleStatusFree},
	}
	state.RemovedNobles = []models.RemovedNoble{{
		ID: "N2", Code: "TWO", OwnerID: "P2", Sex: models.SexMale, Cause: models.DeathCauseAssassination,
		Commissioner: "N1", Author: "P1",
	}}
	// P3 inquired on the commissioner; P4 inquired on nobody.
	state.RecordInquiry("P3", "N1")
	known := map[models.PlayerID]bool{"P1": true, "P2": false, "P3": true, "P4": false, models.SpectatorViewer: true}
	for viewer, want := range known {
		view := ProjectStateForPlayer(state, viewer, assetgen.Balance{})
		if got := view.Deceased[0].Commissioner != nil; got != want {
			t.Errorf("viewer %q sees the commissioner = %v, want %v", viewer, got, want)
		}
		if want && (*view.Deceased[0].Commissioner != "ONE" || len(view.Nobles[0].Commissioned) != 1 || view.Nobles[0].Commissioned[0] != "TWO") {
			t.Errorf("viewer %q sees %#v / %#v, want ONE <-> TWO", viewer, view.Deceased[0], view.Nobles[0])
		}
		if !want && len(view.Nobles[0].Commissioned) != 0 {
			t.Errorf("viewer %q sees victims %v of ONE", viewer, view.Nobles[0].Commissioned)
		}
	}
	if view := ProjectState(state, assetgen.Balance{}); view.Deceased[0].Commissioner != nil || len(view.Nobles[0].Commissioned) != 0 {
		t.Errorf("the public projection reveals the commissioner: %#v", view)
	}
}

func TestAssassinationRevealedByAnInquiryIsReadByTheInquirerOnly(t *testing.T) {
	report := engine.TurnReport{SeasonEffects: []engine.SeasonEffectReport{{
		Kind: engine.EventTypeAssassinationRevealed, Owner: "P3", Noble: "TWO", Commissioner: "ONE", CommissionerName: "One",
	}}}
	want := map[models.PlayerID]int{"P1": 0, "P2": 0, "P3": 1, "": 0, models.SpectatorViewer: 1}
	for viewer, count := range want {
		if got := len(ProjectReport(report, viewer, nil).SeasonEffects); got != count {
			t.Errorf("viewer %q sees %d revelations, want %d", viewer, got, count)
		}
	}
}

func TestWinterAssassinationCardIsHiddenFromOtherPlayers(t *testing.T) {
	report := engine.TurnReport{Winter: &engine.WinterReport{Cards: []engine.CardReport{
		{EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindAssassination, Player: "P1"},
	}}}
	want := map[models.PlayerID]int{"P1": 1, "P2": 0, "": 0, models.SpectatorViewer: 1}
	for viewer, count := range want {
		if got := len(ProjectReport(report, viewer, nil).Winter.Cards); got != count {
			t.Errorf("viewer %q sees %d winter cards, want %d", viewer, got, count)
		}
	}
}

func TestRejectedWinterOrdersOfOthersLoseTheirPrivateTargets(t *testing.T) {
	report := engine.TurnReport{Winter: &engine.WinterReport{Investments: []engine.WinterInvestmentReport{{
		Kind: engine.EventTypeRejected, Player: "P1", Outcome: engine.OutcomeFailure, Reason: "card_not_in_hand",
		Noble: "N1", NobleCode: "ONE", NobleName: "One", Dignity: models.DignityBastard,
		Order: &models.WinterOrder{Type: models.WinterOrderTypeDignity, CardCode: "BAS"},
	}}}}
	own := ProjectReport(report, "P1", nil).Winter.Investments[0]
	if own.Order == nil || own.NobleCode != "ONE" {
		t.Fatalf("the author lost her rejection details: %#v", own)
	}
	for _, viewer := range []models.PlayerID{"P2", ""} {
		got := ProjectReport(report, viewer, nil).Winter.Investments
		if len(got) != 1 || got[0].Reason != "card_not_in_hand" || got[0].Order != nil || got[0].NobleCode != "" || got[0].Dignity != "" {
			t.Errorf("viewer %q sees %#v, want only the bare rejection", viewer, got)
		}
	}
	if spectator := ProjectReport(report, models.SpectatorViewer, nil).Winter.Investments[0]; spectator.Order == nil {
		t.Errorf("the spectator must see the whole rejection")
	}
}

func TestAssassinationCardEntryNamesVictimAndCommissionerToItsAuthor(t *testing.T) {
	report := engine.TurnReport{Cards: []engine.CardReport{{
		EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindAssassination, Player: "P1",
		Noble: "TWO", NobleName: "Two", Commissioner: "ONE", CommissionerName: "One",
	}}}
	cards := ProjectReport(report, "P1", nil).Cards
	if len(cards) != 1 || cards[0].Noble != "TWO" || cards[0].Commissioner != "ONE" {
		t.Fatalf("author sees %#v", cards)
	}
	if got := ProjectReport(report, "P2", nil).Cards; len(got) != 0 {
		t.Fatalf("P2 sees %#v", got)
	}
}

func TestJusticeExecutionIsPublicAndNamesItsPlayer(t *testing.T) {
	report := engine.TurnReport{
		SeasonEffects: []engine.SeasonEffectReport{{
			Kind: engine.EventTypeJustice, CardKind: models.CardKindJustice, Reason: engine.JusticeExecutedReason,
			Owner: "P1", VictimOwner: "P2", Noble: "TWO", NobleName: "Two",
		}},
		Cards: []engine.CardReport{
			{EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindJustice, Player: "P1", Noble: "TWO"},
		},
	}
	want := map[models.PlayerID]int{"P1": 1, "P2": 0, "P3": 0, models.SpectatorViewer: 1}
	for viewer, cards := range want {
		view := ProjectReport(report, viewer, nil)
		if len(view.SeasonEffects) != 1 || view.SeasonEffects[0].Owner != "P1" || view.SeasonEffects[0].Noble != "TWO" {
			t.Errorf("viewer %q sees %#v, want the execution naming P1 and TWO", viewer, view.SeasonEffects)
		}
		if len(view.Cards) != cards {
			t.Errorf("viewer %q sees %d card plays, want %d", viewer, len(view.Cards), cards)
		}
	}
}

func TestJusticeWithoutEffectIsToldToItsPlayerAlone(t *testing.T) {
	report := engine.TurnReport{
		SeasonEffects: []engine.SeasonEffectReport{{
			Kind: engine.EventTypeJustice, CardKind: models.CardKindJustice, Reason: engine.JusticeNoEffectReason,
			Owner: "P1", VictimOwner: "P2", Noble: "TWO", NobleName: "Two",
		}},
		Winter: &engine.WinterReport{Cards: []engine.CardReport{
			{EventType: engine.EventTypeDeckOrderPlayed, Kind: models.CardKindJustice, Player: "P1", Noble: "TWO"},
		}},
	}
	want := map[models.PlayerID]int{"P1": 1, "P2": 0, "P3": 0, models.SpectatorViewer: 1}
	for viewer, count := range want {
		view := ProjectReport(report, viewer, nil)
		if len(view.SeasonEffects) != count {
			t.Errorf("viewer %q sees %d failed justices, want %d", viewer, len(view.SeasonEffects), count)
		}
		if view.Winter == nil || len(view.Winter.Cards) != count {
			t.Errorf("viewer %q sees the winter cards %#v, want %d", viewer, view.Winter, count)
		}
	}
}

func TestRejectedCardPlaysOfOthersLoseTheirReason(t *testing.T) {
	report := engine.TurnReport{Winter: &engine.WinterReport{Investments: []engine.WinterInvestmentReport{{
		Kind: engine.EventTypeRejected, Player: "P1", Outcome: engine.OutcomeFailure, Reason: engine.JusticeKingReason,
	}}}}
	if own := ProjectReport(report, "P1", nil).Winter.Investments[0]; own.Reason != engine.JusticeKingReason {
		t.Fatalf("the author sees %#v", own)
	}
	if other := ProjectReport(report, "P2", nil).Winter.Investments; len(other) != 1 || other[0].Reason != "" {
		t.Fatalf("P2 sees %#v, want the bare rejection", other)
	}
}

func TestGeneralCombatOutcome(t *testing.T) {
	cases := []struct {
		name   string
		combat engine.CombatReport
		want   string
	}{
		{"standoff flag", engine.CombatReport{Standoff: true}, "standoff"},
		{"standoff reason", engine.CombatReport{Reason: "standoff"}, "standoff"},
		{"winner", engine.CombatReport{Winner: "A1"}, "attack_wins"},
		{"attack wins reason", engine.CombatReport{Reason: "attack_wins"}, "attack_wins"},
		{"defense holds", engine.CombatReport{Reason: "defense_holds"}, "defense_holds"},
	}
	for _, tc := range cases {
		if got := generalCombatOutcome(tc.combat); got != tc.want {
			t.Errorf("%s: outcome = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestProjectMovementsRedactsByWhatTheViewerMayKnow(t *testing.T) {
	movements := []engine.ArmyMovement{
		{Kind: engine.MovementVictory, Army: "A1", Owner: "P1", Chain: "c1", Combat: "BRU", Legs: []engine.MovementLeg{{From: "ROS", To: "BRU"}}},
		{Kind: engine.MovementMove, Army: "A2", Owner: "P2", Chain: "c2", Legs: []engine.MovementLeg{{From: "VAL", To: "CHA"}}},
	}
	privacy := &models.PrivacyMeta{
		ChainKnowledge:      map[models.PlayerID]map[models.ChainID]models.ChainSnapshot{"P1": {"c1": {}}},
		CombatParticipation: map[models.PlayerID]map[string]bool{"P3": {"combat-BRU": true}},
	}
	owner := projectMovements(movements, "P1", privacy)
	if len(owner) != 2 || owner[0].Visibility != "exact" || owner[0].Legs[0].From != "ROS" || owner[1].Legs[0].From != "" {
		t.Fatalf("owner view = %+v, want its own move with the origin", owner)
	}
	participant := projectMovements(movements, "P3", privacy)
	if len(participant) != 2 || participant[0].Army != "A1" || participant[0].Legs[0].From != "" ||
		participant[1].Army != "A2" || participant[1].Owner != "P2" || participant[1].Legs[0].From != "" || participant[1].Legs[0].To != "CHA" {
		t.Fatalf("participant view = %+v, want the army without its origin", participant)
	}
	other := projectMovements(movements, "P4", privacy)
	if len(other) != 2 || other[0].Visibility != "general" || other[0].Army != "" || other[0].Owner != "" || other[0].Legs[0].From != "" || other[1].Army != "A2" {
		t.Fatalf("outsider view = %+v, want a general outcome with no army, and the unopposed move without its origin", other)
	}
	hidden := []engine.ArmyMovement{{Kind: engine.MovementFailure, Army: "A3", Owner: "P2", Chain: "c3", Legs: []engine.MovementLeg{{From: "VAL", To: "CHA"}}}}
	if got := projectMovements(hidden, "P4", privacy); len(got) != 0 {
		t.Fatalf("failed move of an unknown order = %+v, want it dropped", got)
	}
	if spectator := projectMovements(movements, models.SpectatorViewer, privacy); len(spectator) != 2 || spectator[1].Legs[0].From != "VAL" {
		t.Fatalf("spectator view = %+v, want every move in full", spectator)
	}
}

// A maneuver can carry a chain to another army: the owner must keep seeing it.
func TestChainKnowledgeFollowsChainCarriedToAnotherArmy(t *testing.T) {
	state := projectTestState()
	putChainSnapshot(ensurePrivacy(state), "P1", makeChainSnapshot(state.Chains[0], state.Turn))

	carrier := state.Armies[0]
	carrier.ID = "A9"
	state.Armies = []models.Army{carrier}
	carriedID := state.Chains[0].ID
	state.Armies[0].ChainID = &carriedID
	state.Chains[0].ArmyID = "A9"

	reconcileChainKnowledge(state)
	snapshot, exists := state.Privacy.ChainKnowledge["P1"][carriedID]
	if !exists {
		t.Fatal("owner lost the chain carried to another army")
	}
	if snapshot.ArmyID != "A9" {
		t.Errorf("snapshot army = %s, want A9", snapshot.ArmyID)
	}
}

// The house of the noble who emitted a chain always reads it, even when the
// recorded knowledge was lost, and when the noble died since.
func TestEmitterHouseAlwaysKnowsItsChain(t *testing.T) {
	state := projectTestState()
	chain := state.Chains[0]
	var owner models.PlayerID
	for _, noble := range state.Nobles {
		if noble.ID == chain.NobleID {
			owner = noble.OwnerID
		}
	}
	if !viewerKnowsChain(state, owner, chain) {
		t.Fatal("emitter house does not know its chain")
	}
	other := models.PlayerID("P9")
	if viewerKnowsChain(state, other, chain) {
		t.Fatal("unrelated house knows the chain")
	}
	for index, noble := range state.Nobles {
		if noble.ID == chain.NobleID {
			state.RemovedNobles = append(state.RemovedNobles, models.RemovedNoble{ID: noble.ID, OwnerID: noble.OwnerID})
			state.Nobles = append(state.Nobles[:index], state.Nobles[index+1:]...)
			break
		}
	}
	if !viewerKnowsChain(state, owner, chain) {
		t.Fatal("emitter house lost its chain after the noble died")
	}
}

func TestProjectReportShowsDiscardsToTheirAuthorAndTheObserverOnly(t *testing.T) {
	report := engine.TurnReport{Discards: []engine.OrderDiscard{
		{Player: "P1", Scope: engine.DiscardScopeLine, Source: engine.InputSourceChain, Noble: "HUG", Line: 2, Code: "bad", Message: "bad line"},
		{Player: "P2", Scope: engine.DiscardScopeDraft, Code: "no_valid_line", Message: "none"},
	}}
	if got := projectReport(report, "P1", nil).Discards; len(got) != 1 || got[0].Player != "P1" {
		t.Fatalf("P1 discards = %#v, want its own", got)
	}
	if got := projectReport(report, models.SpectatorViewer, nil).Discards; len(got) != 2 {
		t.Fatalf("observer discards = %#v, want both", got)
	}
	other := projectReport(report, "P3", nil)
	if other.Discards == nil || len(other.Discards) != 0 {
		t.Fatalf("P3 discards = %#v, want an empty list", other.Discards)
	}
	data, err := json.Marshal(other)
	if err != nil || !strings.Contains(string(data), `"discards":[]`) {
		t.Fatalf("json = %s, %v, want discards as an empty array", data, err)
	}
}

func TestProjectReportDecodesAnOldReportWithoutDiscards(t *testing.T) {
	var report engine.TurnReport
	if err := json.Unmarshal([]byte(`{"header":{"year":1,"season":"spring","turn":1}}`), &report); err != nil {
		t.Fatalf("decode: %v", err)
	}
	view := projectReport(report, "P1", nil)
	if view.Discards == nil || len(view.Discards) != 0 {
		t.Fatalf("discards = %#v, want an empty list", view.Discards)
	}
}

func TestProjectReportListsTheHousesWithoutOrdersToEveryViewer(t *testing.T) {
	report := engine.TurnReport{NoOrders: []models.PlayerID{"P2"}}
	for _, viewer := range []models.PlayerID{"P1", "P2", models.SpectatorViewer} {
		if got := projectReport(report, viewer, nil).NoOrders; !reflect.DeepEqual(got, []models.PlayerID{"P2"}) {
			t.Fatalf("%s noOrders = %#v, want [P2]", viewer, got)
		}
	}
	var old engine.TurnReport
	if err := json.Unmarshal([]byte(`{"header":{"year":1,"season":"spring","turn":1}}`), &old); err != nil {
		t.Fatalf("decode: %v", err)
	}
	data, err := json.Marshal(projectReport(old, "P1", nil))
	if err != nil || !strings.Contains(string(data), `"noOrders":[]`) {
		t.Fatalf("json = %s, %v, want noOrders as an empty array", data, err)
	}
}

func TestLocalizeDiscardsFollowsTheRequestLanguage(t *testing.T) {
	// localizeDiscards works in place, on the slice of a projection.
	build := func() []engine.OrderDiscard {
		return []engine.OrderDiscard{
			{Player: "P1", Scope: engine.DiscardScopeLine, Code: "unknown_player", Message: "english", MessageKey: i18n.ErrorUnknownPlayer, MessageArgs: []any{"P9"}},
			{Player: "P1", Scope: engine.DiscardScopeDraft, Code: "no_valid_line", Message: "no valid line remains in the sketch"},
		}
	}
	french := localizeDiscards(build(), i18n.French)
	if french[0].Message != `le joueur "P9" n'existe pas` {
		t.Fatalf("French message = %q", french[0].Message)
	}
	if french[1].Message != "no valid line remains in the sketch" {
		t.Fatalf("keyless message = %q, want the English one", french[1].Message)
	}
	if english := localizeDiscards(build(), i18n.English); english[0].Message != `player "P9" does not exist` {
		t.Fatalf("English message = %q", english[0].Message)
	}
	// Whole numbers that went through JSON come back as float64.
	if got := narrowArgs([]any{float64(3), 2.5, "x"}); !reflect.DeepEqual(got, []any{3, 2.5, "x"}) {
		t.Fatalf("narrowArgs = %#v", got)
	}
}

func TestProjectReportShowsTheCandidaciesToEveryViewer(t *testing.T) {
	report := engine.TurnReport{
		Header:      models.CalendarPosition{Turn: 4, CalendarTurn: 4, Year: 1, Season: models.SeasonWinter, Phase: models.TurnPhaseCandidacy},
		Candidacies: []engine.CandidacyReport{{Kind: models.ElectionBishop, Region: "R1", Seat: "AAA", Noble: "N1", NobleCode: "HUG", NobleName: "Hugues", Owner: "P1"}},
	}
	for _, viewer := range []models.PlayerID{"P1", "P2", models.SpectatorViewer} {
		if got := projectReport(report, viewer, nil).Candidacies; !reflect.DeepEqual(got, report.Candidacies) {
			t.Fatalf("%s candidacies = %+v, want %+v", viewer, got, report.Candidacies)
		}
	}
	var old engine.TurnReport
	if err := json.Unmarshal([]byte(`{"header":{"year":1,"season":"spring","turn":1}}`), &old); err != nil {
		t.Fatalf("decode: %v", err)
	}
	data, err := json.Marshal(projectReport(old, "P1", nil))
	if err != nil || !strings.Contains(string(data), `"candidacies":[]`) {
		t.Fatalf("json = %s, %v, want candidacies as an empty array", data, err)
	}
}

func TestProjectReportShowsTheBallotsToEveryViewer(t *testing.T) {
	report := engine.TurnReport{
		Header: models.CalendarPosition{Turn: 4, CalendarTurn: 4, Year: 1, Season: models.SeasonWinter},
		Elections: []engine.ElectionResult{{
			Kind: models.ElectionBishop, Region: "R1", Seat: "AAA", Result: engine.ElectionElected, Winner: "N1", Cast: 3,
			Candidates: []engine.ElectionCandidate{{Noble: "N1", NobleCode: "HUG", Owner: "P1", Votes: 3}},
			Ballots:    []engine.ElectionBallot{{Player: "P1", Noble: "N1", Voices: 3}, {Player: "P2", Voices: 1}},
		}},
	}
	for _, viewer := range []models.PlayerID{"P1", "P2", models.SpectatorViewer} {
		if got := projectReport(report, viewer, nil).Elections; !reflect.DeepEqual(got, report.Elections) {
			t.Fatalf("%s elections = %+v, want %+v", viewer, got, report.Elections)
		}
	}
}

func TestProjectReportShowsATransferToItsSenderTheReceiverAndTheInterceptor(t *testing.T) {
	report := engine.TurnReport{
		Orders: []engine.OrderReport{{
			Army: "A1", Chain: "C1", Order: "O1", Owner: "P1", Type: models.OrderTypeTransfer,
			Source: "AAA", Target: "CCC", Amount: 2, Outcome: engine.OutcomeSuccess,
			Reason: "transferred_intercepted", InterceptedAt: "BBB",
		}},
		Transfers: []engine.TransferReport{{
			Chain: "C1", Order: "O1", Army: "A1", Owner: "P1", Source: "AAA", Target: "CCC",
			Recipient: "P2", Requested: 2, Amount: 2, Outcome: engine.OutcomeSuccess,
			Reason: "transferred_intercepted", InterceptedAt: "BBB", InterceptorArmy: "A3", InterceptorOwner: "P3",
		}},
	}

	sender := ProjectReport(report, "P1", nil)
	if len(sender.Transfers) != 1 || sender.Transfers[0].Source != "AAA" || sender.Transfers[0].Requested != 2 {
		t.Errorf("sender transfers = %#v, want the exact entry", sender.Transfers)
	}
	if order := sender.Orders[0]; order.Visibility != "known" || order.InterceptedAt != "BBB" {
		t.Errorf("sender order = %#v, want a known order with its interception cell", order)
	}
	for _, viewer := range []models.PlayerID{"P2", "P3"} {
		view := ProjectReport(report, viewer, nil)
		if len(view.Transfers) != 1 {
			t.Fatalf("%s transfers = %#v, want the credit", viewer, view.Transfers)
		}
		got := view.Transfers[0]
		if got.Source != "" || got.Army != "" || got.Chain != "" || got.Requested != 0 || got.Amount != 2 || got.InterceptedAt != "BBB" || got.Owner != "P1" {
			t.Errorf("%s transfer = %#v, want the arrival without its origin", viewer, got)
		}
		if view.Orders[0].Visibility != "hidden" {
			t.Errorf("%s order = %#v, want it hidden", viewer, view.Orders[0])
		}
	}
	if view := ProjectReport(report, "P4", nil); len(view.Transfers) != 0 {
		t.Errorf("P4 transfers = %#v, want none", view.Transfers)
	}
	if view := ProjectReport(report, models.SpectatorViewer, nil); len(view.Transfers) != 1 || view.Transfers[0].Source != "AAA" {
		t.Errorf("observer transfers = %#v, want the exact entry", view.Transfers)
	}
}
