package engine

import (
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// titheState: P1 and P2 hold capital castles on PCP and QCP, in bishoprics PCP
// (bishop N1 of P1) and QCP (bishop N2 of P2); the bishopric MIL has no
// bishop and a level-3 mill, held by a P3 army. N1 and N2 are cardinals.
func titheState(t *testing.T) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{territory("PCP", "PCP", "MIL"), territory("QCP", "QCP", "MIL"), territory("MIL", "MIL", "PCP", "QCP")},
		nil,
	)
	state.Season = models.SeasonSpring
	state.Regions = []models.Region{
		{ID: "PCP", Seed: "PCP", Territories: []models.TerritoryID{"PCP"}},
		{ID: "QCP", Seed: "QCP", Territories: []models.TerritoryID{"QCP"}},
		{ID: "MIL", Seed: "MIL", Territories: []models.TerritoryID{"MIL"}},
	}
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "PCP"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "QCP"})
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeMill, Level: 3, TerritoryID: "MIL"})
	setCapital(state, "P1", "I1")
	setCapital(state, "P2", "I2")
	addAnchorArmy(t, state, "A3", "P3", "MIL")
	addNoble(state, "N1", "AAA", "P1", "PCP")
	addNoble(state, "N2", "BBB", "P2", "QCP")
	addNoble(state, "N3", "CCC", "P3", "MIL")
	state.Bishops = []models.Bishop{{Region: "PCP", Noble: "N1"}, {Region: "QCP", Noble: "N2"}, {Region: "MIL", Noble: "N3"}}
	state.Cardinals = []models.NobleID{"N1", "N2"}
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{
			{ID: "C1", Kind: models.CardKindSeigneurialTax}, {ID: "C2", Kind: models.CardKindSeigneurialTax},
		},
		DrawPile: []models.SpecialCardID{},
		Discard:  []models.SpecialCardID{},
		Hands:    map[models.PlayerID][]models.SpecialCardID{"P1": {"C1"}, "P2": {"C2"}},
	}
	validateTestState(t, state)
	return state
}

func tithe(noble models.NobleID, seed models.TerritoryID) []models.DeckOrder {
	return []models.DeckOrder{{ID: "O-" + models.OrderID(noble), Type: models.DeckOrderTypePlay, Kind: models.CardKindSeigneurialTax, TargetNobleID: noble, TargetTerritoryID: seed, Tithe: true}}
}

func supplyProduction(events []Event, source models.TerritoryID) int {
	for _, event := range eventsOfType(events, EventTypeSupply) {
		if event.SourceID == source {
			return event.Production
		}
	}
	return -1
}

func TestTitheDivertsMillProductionToTheCapital(t *testing.T) {
	state := titheState(t)
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "MIL")})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if got := supplyProduction(resolution.Events, "PCP"); got != 3 {
		t.Errorf("capital production = %d, want the mill's 3 R", got)
	}
	mills := eventsOfType(resolution.Events, EventTypeMillProduction)
	if len(mills) != 1 || mills[0].Production != 0 {
		t.Errorf("mill events = %#v, want the mill's own production diverted", mills)
	}
	if mills[0].TithedProduction != 3 {
		t.Errorf("mill TithedProduction = %d, want the 3 R handed over", mills[0].TithedProduction)
	}
	incomes := eventsOfType(resolution.Events, EventTypeTitheIncome)
	if len(incomes) != 1 || incomes[0].OwnerID != "P1" || incomes[0].Production != 3 || incomes[0].DestinationID != "PCP" {
		t.Errorf("tithe income events = %#v, want 3 R reported to P1's capital", incomes)
	}
	if len(resolution.State.TithedRegions) != 1 {
		t.Errorf("TithedRegions = %#v, want one window", resolution.State.TithedRegions)
	}
}

func TestLocalBishopTitheOutranksCardinalsAndPope(t *testing.T) {
	state := titheState(t)
	// P1's N1 is the bishop of PCP; P2's cardinal N2 also taxes PCP.
	state.SpecialDeck.Hands["P1"] = []models.SpecialCardID{"C1"}
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": tithe("N1", "PCP"), "P2": tithe("N2", "PCP"),
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	canceled := eventsOfType(resolution.Events, EventTypeCardCanceled)
	if len(canceled) != 1 || canceled[0].OwnerID != "P2" || canceled[0].Reason != "tithe_outranked" {
		t.Fatalf("canceled = %#v, want P2's tithe outranked by the local bishop", canceled)
	}
}

func TestCardinalsShareTheMillAndLeaveTheRemainderOnSite(t *testing.T) {
	state := titheState(t)
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": tithe("N1", "MIL"), "P2": tithe("N2", "MIL"),
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if p1, p2 := supplyProduction(resolution.Events, "PCP"), supplyProduction(resolution.Events, "QCP"); p1 != 1 || p2 != 1 {
		t.Errorf("capital production = %d and %d, want 1 R each (3 R split in two)", p1, p2)
	}
	mills := eventsOfType(resolution.Events, EventTypeMillProduction)
	if len(mills) != 1 || mills[0].Production != 1 {
		t.Errorf("mill events = %#v, want the 1 R remainder left on the mill", mills)
	}
}

func TestPopeTitheYieldsToACardinal(t *testing.T) {
	state := titheState(t)
	pope := models.NobleID("N1")
	state.Pope = &pope
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": tithe("N1", ""), "P2": tithe("N2", "MIL"),
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	canceled := eventsOfType(resolution.Events, EventTypeCardCanceled)
	if len(canceled) != 1 || canceled[0].OwnerID != "P1" || canceled[0].Reason != "tithe_outranked" {
		t.Errorf("canceled = %#v, want the pope outranked on the cardinal's bishopric only", canceled)
	}
	if got := supplyProduction(resolution.Events, "QCP"); got != 3 {
		t.Errorf("P2 capital production = %d, want the mill's 3 R", got)
	}
}

func TestBishopCannotTitheAnotherBishopric(t *testing.T) {
	state := titheState(t)
	state.Cardinals = nil
	_, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "MIL")})
	if err == nil {
		t.Fatalf("a bishop taxing a foreign bishopric must be rejected")
	}
}

func TestTitheOpensRevoltOnTheWholeBishopric(t *testing.T) {
	state := titheState(t)
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "MIL")})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	next := resolution.State
	ctx := newResolutionContext(next, testBalance())
	if !ctx.revoltEligibleByTax("MIL") {
		t.Errorf("a tithed bishopric must stay open to Révolte on the following turn")
	}
}

func TestPopeTitheCoversEveryBishopric(t *testing.T) {
	state := titheState(t)
	pope := models.NobleID("N1")
	state.Pope = &pope
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "")})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if got := supplyProduction(resolution.Events, "PCP"); got != 3 {
		t.Errorf("pope capital production = %d, want the mill's 3 R from an untargeted tithe", got)
	}
}

func TestCardinalCannotTitheAVacantBishopric(t *testing.T) {
	state := titheState(t)
	state.Bishops = []models.Bishop{{Region: "PCP", Noble: "N1"}, {Region: "QCP", Noble: "N2"}}
	_, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "MIL")})
	if err == nil || !strings.Contains(err.Error(), "tithe_requires_constituted_bishopric") {
		t.Fatalf("err = %v, want tithe_requires_constituted_bishopric for a bishopric without a bishop", err)
	}
}

func TestPopeTitheSkipsVacantBishoprics(t *testing.T) {
	state := titheState(t)
	pope := models.NobleID("N1")
	state.Pope = &pope
	state.Bishops = []models.Bishop{{Region: "PCP", Noble: "N1"}, {Region: "QCP", Noble: "N2"}}
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "")})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if got := supplyProduction(resolution.Events, "PCP"); got == 3 {
		t.Errorf("pope capital production = %d, the vacant bishopric's mill must not be tithed", got)
	}
}

func TestTitheWithoutTargetRequiresThePope(t *testing.T) {
	state := titheState(t)
	_, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "")})
	if err == nil {
		t.Fatal("a cardinal's tithe without a bishopric must be rejected")
	}
}

func TestPopeTitheTakesNoTarget(t *testing.T) {
	state := titheState(t)
	pope := models.NobleID("N1")
	state.Pope = &pope
	_, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "MIL")})
	if err == nil {
		t.Fatal("a pope naming a bishopric must be rejected rather than silently tithing all of them")
	}
}

func TestSuspendedPopeCannotTithe(t *testing.T) {
	state := titheState(t)
	pope := models.NobleID("N1")
	state.Pope = &pope
	setNobleStatus(state, "N1", models.NobleStatusDungeon)
	_, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "")})
	if err == nil || !strings.Contains(err.Error(), "tithe_requires_cleric") {
		t.Fatalf("err = %v, want tithe_requires_cleric for a pope held in a dungeon", err)
	}
}

// TestTitheDivertsUncontrolledMillProduction checks #470: an uncontrolled
// mill produces like any other, so the tithe of its bishopric diverts that
// production to the tithing capital instead of the mill's own stock.
func TestTitheDivertsUncontrolledMillProduction(t *testing.T) {
	state := titheState(t)
	removeArmy(state, "A3")
	validateTestState(t, state)
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": tithe("N1", "MIL")})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if got := supplyProduction(resolution.Events, "PCP"); got != 3 {
		t.Errorf("capital production = %d, want the uncontrolled mill's 3 R", got)
	}
	if got := resolution.State.TerritoryStates["MIL"].Resources; got != 0 {
		t.Errorf("MIL stock = %d, want its production diverted", got)
	}
}

// TestCardinalsLeaveTheRemainderInAnUncontrolledMill checks #470: when two
// cardinals split an uncontrolled mill's 3 R, the 1 R remainder stays in the
// mill's own stock.
func TestCardinalsLeaveTheRemainderInAnUncontrolledMill(t *testing.T) {
	state := titheState(t)
	removeArmy(state, "A3")
	validateTestState(t, state)
	resolution, err := ResolveWithDeckOrders(state, testBalance(), map[models.PlayerID][]models.DeckOrder{
		"P1": tithe("N1", "MIL"), "P2": tithe("N2", "MIL"),
	})
	if err != nil {
		t.Fatalf("ResolveWithDeckOrders: %v", err)
	}
	if p1, p2 := supplyProduction(resolution.Events, "PCP"), supplyProduction(resolution.Events, "QCP"); p1 != 1 || p2 != 1 {
		t.Errorf("capital production = %d and %d, want 1 R each (3 R split in two)", p1, p2)
	}
	if got := resolution.State.TerritoryStates["MIL"].Resources; got != 1 {
		t.Errorf("MIL stock = %d, want the 1 R remainder", got)
	}
}
