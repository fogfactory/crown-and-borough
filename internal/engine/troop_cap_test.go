package engine

import (
	"fmt"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func troopCapBalance() assetgen.Balance {
	balance := testBalance()
	balance.TroopCap = assetgen.TroopCapBalance{PerNoble: 2, PerTerritory: 1, KingGuard: 2, QueenGuard: 1, PapalGuard: 1, FiefRank: assetgen.FiefRankCapBonus{County: 1, Marquisate: 2, Duchy: 3}}
	return balance
}

// troopCapState is a line AAA-BBB-CCC-DDD where P1 holds a barony on AAA, BBB
// (the capital) and CCC, and armies on AAA (size 3, led by the noble ONE), CCC
// (size 4) and DDD (size 2, a free cell): cap 2 + 3 = 5 for a total of 9.
func troopCapState(t *testing.T) *models.GameState {
	t.Helper()
	state := winterTestState(t, []models.Territory{
		territory("AAA", "AAA", "BBB"),
		territory("BBB", "BBB", "AAA", "CCC"),
		territory("CCC", "CCC", "BBB", "DDD"),
		territory("DDD", "DDD", "CCC"),
	}, []models.Army{
		{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3},
		{ID: "A2", OwnerID: "P1", TerritoryID: "CCC", Size: 4},
		{ID: "A3", OwnerID: "P1", TerritoryID: "DDD", Size: 2},
	})
	addNoble(state, "N1", "ONE", "P1", "AAA")
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID:                 "F1",
		Title:              models.FiefTitleBarony,
		CapitalTerritoryID: "BBB",
		Territories:        []models.TerritoryID{"BBB", "AAA", "CCC"},
		OwnerID:            "P1",
	})
	validateTestState(t, state)
	return state
}

func armySizes(state *models.GameState) map[models.ArmyID]int {
	sizes := map[models.ArmyID]int{}
	for _, army := range state.Armies {
		sizes[army.ID] = army.Size
	}
	return sizes
}

func TestTroopCapCountsNoblesTerritoriesAndGuards(t *testing.T) {
	state := troopCapState(t)
	balance := troopCapBalance().TroopCap
	if got := TroopCap(state, balance, "P1"); got != 5 {
		t.Fatalf("cap = %d, want 5 (one noble x2 + the three territories of the fief, not the cell DDD an army holds)", got)
	}
	addNoble(state, "N2", "TWO", "P1", "AAA")
	addNoble(state, "N3", "TRE", "P1", "AAA")
	state.Nobles[1].Status = models.NobleStatusHostage
	state.Nobles[2].Status = models.NobleStatusDungeon
	if got := TroopCap(state, balance, "P1"); got != 7 {
		t.Fatalf("cap = %d, want 7: a hostage counts, a noble in a dungeon does not", got)
	}
	king := models.NobleID("N1")
	state.King = &king
	if got := TroopCap(state, balance, "P1"); got != 9 {
		t.Fatalf("cap = %d, want 9 with the king's guard", got)
	}
	state.Nobles[0].Status = models.NobleStatusDungeon
	if got := TroopCap(state, balance, "P1"); got != 5 {
		t.Fatalf("cap = %d, want 5: a king in a dungeon loses his noble share and his guard", got)
	}
	pope := models.NobleID("N2")
	state.Pope = &pope
	if got := TroopCap(state, balance, "P1"); got != 6 {
		t.Fatalf("cap = %d, want 6 with the papal guard", got)
	}
	if got := TroopCap(state, balance, "P2"); got != 0 {
		t.Fatalf("cap of a house without nobles nor territories = %d, want 0", got)
	}
}

func TestRecruitTroopRejectedAtTheCap(t *testing.T) {
	state := troopCapState(t)
	state.Armies = state.Armies[:2] // total 7, cap 5
	state.TerritoryStates["DDD"] = models.TerritoryState{}
	validateTestState(t, state)
	ctx := newResolutionContext(state, troopCapBalance())
	recruitTroopOrder{order: models.WinterOrder{ID: "O1", TerritoryID: "AAA"}}.Apply(&ExecutionContext{resolution: ctx, playerID: "P1"})
	rejected := eventsOfType(ctx.events, EventTypeRejected)
	if len(rejected) != 1 || rejected[0].Reason != "troop_cap_reached" {
		t.Fatalf("events = %#v, want one troop_cap_reached rejection", ctx.events)
	}
	if got := troopTotal(state, "P1"); got != 7 {
		t.Fatalf("total = %d, want 7 after the refusal", got)
	}
}

func TestMarkedTroopsFollowTheDemobilizationOrder(t *testing.T) {
	state := troopCapState(t)
	statuses := TroopCapStatuses(state, troopCapBalance())
	status := statuses["P1"]
	if status.Cap != 5 || status.Total != 9 {
		t.Fatalf("status = %+v, want cap 5, total 9", status)
	}
	// No grid: the armies without a noble go first, the one outside the fief
	// (DDD) before the one inside (CCC), and the noble's army AAA is spared.
	if len(status.Marked) != 2 || status.Marked["DDD"] != 2 || status.Marked["CCC"] != 2 {
		t.Fatalf("marked = %v, want DDD:2 and CCC:2", status.Marked)
	}
	state.Season = models.SeasonSpring
	if marked := TroopCapStatuses(state, troopCapBalance())["P1"].Marked; len(marked) != 0 {
		t.Fatalf("marked = %v, want none outside winter", marked)
	}
}

func TestMarkedTroopsSpareTheLastTroopOfANobleArmy(t *testing.T) {
	state := troopCapState(t)
	// Cap 5 (one noble, three territories). A1, led by the noble, holds 8 of the
	// 11 troops: the excess of 6 marks A3 and A2 first, then 3 of the 7 spare
	// troops of A1, which keeps its noble's troop and the rest.
	state.Armies[0].Size = 8
	state.Armies[1].Size = 1
	state.Armies[2].Size = 2
	marked := TroopCapStatuses(state, troopCapBalance())["P1"].Marked
	if marked["CCC"] != 1 || marked["DDD"] != 2 || marked["AAA"] != 3 || len(marked) != 3 {
		t.Fatalf("marked = %v, want CCC:1 DDD:2 AAA:3", marked)
	}
	// The noble goes to a dungeon: cap 3 for a total of 6, and nothing leads
	// AAA. DDD, outside the fief, goes first, then AAA before CCC by trigram.
	state.Armies[0].Size = 4
	state.Armies[1].Size = 1
	state.Armies[2].Size = 1
	state.Nobles[0].Status = models.NobleStatusDungeon
	marked = TroopCapStatuses(state, troopCapBalance())["P1"].Marked
	if marked["DDD"] != 1 || marked["AAA"] != 2 || len(marked) != 2 {
		t.Fatalf("marked = %v, want DDD:1 AAA:2 (no noble leads AAA)", marked)
	}
}

func TestWinterDisbandsTheExcessAtTheEnd(t *testing.T) {
	state := troopCapState(t)
	resolution, err := ResolveWinter(state, troopCapBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	sizes := armySizes(resolution.State)
	if _, exists := sizes["A3"]; exists || sizes["A1"] != 3 || sizes["A2"] != 2 {
		t.Fatalf("sizes = %v, want A3 gone, A2 down to 2, A1 untouched", sizes)
	}
	if got, limit := troopTotal(resolution.State, "P1"), TroopCap(resolution.State, troopCapBalance().TroopCap, "P1"); got > limit {
		t.Fatalf("total %d is still above the cap %d at the end of winter", got, limit)
	}
	if state.Territories == nil || troopTotal(state, "P1") != 9 {
		t.Fatalf("the input state must not change")
	}
	disbanded := eventsOfType(resolution.Events, EventTypeTroopsDisbanded)
	if len(disbanded) != 2 || disbanded[0].Troops != 2 || disbanded[0].ArmyID != "A3" || disbanded[1].Troops != 2 || disbanded[1].ArmyID != "A2" {
		t.Fatalf("events = %#v, want A3 (2 troops) then A2 (2 troops) disbanded", disbanded)
	}
	if resolution.State.TerritoryStates["DDD"].Army != nil {
		t.Fatalf("DDD still points to a removed army")
	}
}

func TestWinterDemobilizeThenRecruitRedeploys(t *testing.T) {
	state := troopCapState(t)
	orders := map[models.PlayerID][]models.WinterOrder{"P1": {
		{ID: "O1", Type: models.WinterOrderTypeDemobilizeTroop, TerritoryID: "CCC"},
		{ID: "O2", Type: models.WinterOrderTypeDemobilizeTroop, TerritoryID: "CCC"},
		{ID: "O3", Type: models.WinterOrderTypeDemobilizeTroop, TerritoryID: "CCC"},
		{ID: "O4", Type: models.WinterOrderTypeDemobilizeTroop, TerritoryID: "DDD"},
		{ID: "O5", Type: models.WinterOrderTypeDemobilizeTroop, TerritoryID: "BBB"},
		{ID: "O6", Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"},
	}}
	resolution, err := ResolveWinter(state, troopCapBalance(), orders)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if rejected := eventsOfType(resolution.Events, EventTypeRejected); len(rejected) != 2 ||
		rejected[0].Reason != "no_army_to_demobilize" || rejected[1].Reason != "troop_cap_reached" {
		t.Fatalf("rejections = %#v, want the empty BBB then the recruit at the cap", rejected)
	}
	if got := len(eventsOfType(resolution.Events, EventTypeTroopsDemobilized)); got != 4 {
		t.Fatalf("demobilized events = %d, want 4", got)
	}
	// 9 - 4 = 5 = cap: nothing vanishes and the recruit was refused.
	if got := troopTotal(resolution.State, "P1"); got != 5 {
		t.Fatalf("total = %d, want 5", got)
	}
	if len(eventsOfType(resolution.Events, EventTypeTroopsDisbanded)) != 0 {
		t.Fatalf("no troop should vanish once the player demobilized the excess")
	}
}

func TestWinterRaisingTheCapLiftsTheMarks(t *testing.T) {
	state := troopCapState(t)
	// Excess 4. The cap lifts when a noble comes: here a second noble is already
	// held in the dungeon of nobody, so free him through the status instead.
	addNoble(state, "N2", "TWO", "P1", "AAA")
	addNoble(state, "N3", "TRE", "P1", "AAA")
	validateTestState(t, state)
	resolution, err := ResolveWinter(state, troopCapBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	// Cap 6 + 3 = 9 = total: nothing vanishes.
	if got := troopTotal(resolution.State, "P1"); got != 9 {
		t.Fatalf("total = %d, want 9", got)
	}
}

func TestAnnexingACellHeldByAnArmyRaisesTheCap(t *testing.T) {
	state := troopCapState(t)
	balance := troopCapBalance().TroopCap
	before := TroopCap(state, balance, "P1")
	state.Fiefs[0].Territories = append(state.Fiefs[0].Territories, "DDD")
	if got := TroopCap(state, balance, "P1"); got != before+1 {
		t.Fatalf("cap = %d, want %d: the annexed cell DDD now counts", got, before+1)
	}
}

func TestDemobilizationOrderIsFrozenForTheWinter(t *testing.T) {
	state := troopCapState(t)
	ctx := newResolutionContext(state, troopCapBalance())
	ctx.freezeDemobilization()
	order := func() []models.ArmyID {
		var ids []models.ArmyID
		for _, army := range ctx.demobilizationOrder("P1") {
			ids = append(ids, army.ID)
		}
		return ids
	}
	frozen := order()
	if len(frozen) != 3 || frozen[0] != "A3" || frozen[1] != "A2" || frozen[2] != "A1" {
		t.Fatalf("order = %v, want A3 (outside the fief), A2, then the noble's A1", frozen)
	}
	// Annexing DDD moves A3 from "outside the fief" to "inside": the list marked at
	// the start of winter still decides which troops vanish.
	ctx.state.Fiefs[0].Territories = append(ctx.state.Fiefs[0].Territories, "DDD")
	if got := order(); got[0] != "A3" || got[1] != "A2" || got[2] != "A1" {
		t.Fatalf("order = %v after the annexation, want the frozen order", got)
	}
}

// Removing an army shifts the others in the slice: every army marked must
// still vanish, not the one that slid into its place.
func TestWinterDisbandsSeveralArmiesWhoseRemovalShiftsTheSlice(t *testing.T) {
	state := troopCapState(t)
	state.Fiefs = nil
	state.Nobles = nil
	resolution, err := ResolveWinter(state, troopCapBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if got := len(resolution.State.Armies); got != 0 {
		t.Fatalf("armies = %v, want none: cap 0 for a house without noble nor fief", resolution.State.Armies)
	}
	if got := len(eventsOfType(resolution.Events, EventTypeTroopsDisbanded)); got != 3 {
		t.Fatalf("disbanded events = %d, want 3", got)
	}
}

func TestTroopCapAddsABonusPerFiefRank(t *testing.T) {
	state := troopCapState(t)
	balance := troopCapBalance().TroopCap
	for title, bonus := range map[models.FiefTitle]int{
		models.FiefTitleBarony: 0, models.FiefTitleCounty: 1, models.FiefTitleMarquisate: 2, models.FiefTitleDuchy: 3,
	} {
		state.Fiefs[0].Title = title
		if got := TroopCap(state, balance, "P1"); got != 5+bonus {
			t.Errorf("cap of a %s = %d, want %d", title, got, 5+bonus)
		}
	}
}

func TestDemobilizeRefusesTheLastTroopOfANobleArmy(t *testing.T) {
	state := troopCapState(t) // A1 (3 troops) on AAA is led by the noble ONE
	var orders []models.WinterOrder
	for index := 1; index <= 3; index++ {
		orders = append(orders, models.WinterOrder{ID: models.OrderID(fmt.Sprintf("O%d", index)), Type: models.WinterOrderTypeDemobilizeTroop, TerritoryID: "AAA"})
	}
	resolution, err := ResolveWinter(state, troopCapBalance(), map[models.PlayerID][]models.WinterOrder{"P1": orders})
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	rejected := eventsOfType(resolution.Events, EventTypeRejected)
	if len(rejected) != 1 || rejected[0].Reason != "noble_army_last_troop" {
		t.Fatalf("rejections = %#v, want the third D T refused with noble_army_last_troop", rejected)
	}
	if got := armySizes(resolution.State)["A1"]; got != 1 {
		t.Fatalf("A1 = %d troops, want 1 left", got)
	}
}

func TestTroopCapBreakdownSumsToTheCap(t *testing.T) {
	state := troopCapState(t)
	balance := troopCapBalance().TroopCap
	addNoble(state, "N2", "TWO", "P1", "AAA")
	addNoble(state, "N3", "TRE", "P1", "AAA")
	state.Nobles[1].Status = models.NobleStatusHostage
	state.Nobles[2].Status = models.NobleStatusDungeon
	state.Fiefs[0].Title = models.FiefTitleCounty
	king, pope := models.NobleID("N1"), models.NobleID("N2")
	state.King, state.Pope = &king, &pope
	breakdown := TroopCapBreakdownOf(state, balance, "P1")
	if want := TroopCap(state, balance, "P1"); breakdown.Total != want {
		t.Fatalf("breakdown total = %d, want the cap %d", breakdown.Total, want)
	}
	if len(breakdown.Nobles) != 2 || breakdown.Nobles[1].Status != models.NobleStatusHostage {
		t.Fatalf("nobles = %+v, want ONE and the hostage TWO", breakdown.Nobles)
	}
	if len(breakdown.Excluded) != 1 || breakdown.Excluded[0] != "TRE" {
		t.Fatalf("excluded = %v, want the noble in the dungeon", breakdown.Excluded)
	}
	if len(breakdown.Territories) != 3 || breakdown.Territories[0] != "AAA" {
		t.Fatalf("territories = %v, want the three cells of the fief, sorted", breakdown.Territories)
	}
	if len(breakdown.Ranks) != 1 || breakdown.Ranks[0].Bonus != 1 || breakdown.Ranks[0].Title != models.FiefTitleCounty {
		t.Fatalf("ranks = %+v, want the county bonus", breakdown.Ranks)
	}
	if len(breakdown.Guards) != 2 || breakdown.Guards[0].Kind != TroopGuardKing || breakdown.Guards[0].Noble != "ONE" || breakdown.Guards[1].Kind != TroopGuardPope {
		t.Fatalf("guards = %+v, want the king's and the pope's", breakdown.Guards)
	}
}

func TestMarkedArmiesFollowTheFrozenOrderWithTheirRanking(t *testing.T) {
	state := troopCapState(t)
	balance := troopCapBalance()
	resolution, err := ResolveWinter(state, balance, nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	start := newResolutionContext(cloneGameState(state), balance)
	armies := troopCapMarkedArmies(start, "P1", resolution.Events)
	if len(armies) != 2 {
		t.Fatalf("armies = %+v, want two", armies)
	}
	first, second := armies[0], armies[1]
	if first.Territory != "DDD" || first.Marked != 2 || first.Size != 2 || first.Partial || first.Led {
		t.Fatalf("first = %+v, want DDD wholly marked", first)
	}
	if first.Grid != nil || first.Fief != nil || first.House != nil {
		t.Fatalf("first = %+v, want no grid, outside every fief, no capital: every distance unreachable", first)
	}
	if second.Territory != "CCC" || second.Marked != 2 || second.Size != 4 || !second.Partial {
		t.Fatalf("second = %+v, want CCC marked in part", second)
	}
	if second.Fief == nil || *second.Fief != 1 {
		t.Fatalf("second = %+v, want one step from the capital of its fief", second)
	}
}

func TestMarkedArmiesFlagAnArmyRaisedDuringWinter(t *testing.T) {
	state := troopCapState(t)
	balance := troopCapBalance()
	start := newResolutionContext(cloneGameState(state), balance)
	events := []Event{{Type: EventTypeTroopsDisbanded, OwnerID: "P1", ArmyID: "RAISED", TerritoryID: "EEE", Troops: 1, SizeBefore: 1, SizeAfter: 0}}
	armies := troopCapMarkedArmies(start, "P1", events)
	if len(armies) != 1 || !armies[0].Born || armies[0].Led {
		t.Fatalf("armies = %+v, want one army flagged as raised during winter", armies)
	}
}

func TestWinterStatusExplainsTheCapBeforeAnyOrder(t *testing.T) {
	state := troopCapState(t)
	state.Armies[0].Size = 8
	status := TroopCapStatuses(state, troopCapBalance())["P1"]
	if status.Breakdown == nil || status.Breakdown.Total != status.Cap {
		t.Fatalf("breakdown = %+v, want one that sums to the cap %d", status.Breakdown, status.Cap)
	}
	if len(status.Armies) != len(status.Marked) {
		t.Fatalf("armies = %+v, want one entry per marked army %v", status.Armies, status.Marked)
	}
	for _, army := range status.Armies {
		if army.Marked != status.Marked[army.Territory] {
			t.Errorf("army %+v, want %d marked troops", army, status.Marked[army.Territory])
		}
	}
	state.Season = models.SeasonSpring
	if outside := TroopCapStatuses(state, troopCapBalance())["P1"]; outside.Breakdown != nil || outside.Armies != nil {
		t.Errorf("outside winter = %+v, want no breakdown nor armies", outside)
	}
}
