package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func incomeEventFor(t *testing.T, events []Event, ownerID models.PlayerID, destinationID models.TerritoryID) Event {
	t.Helper()
	for _, event := range events {
		if event.Type == EventTypeIncome && event.OwnerID == ownerID && event.DestinationID == destinationID {
			return event
		}
	}
	t.Fatalf("events = %#v, want an income event for %q -> %q", events, ownerID, destinationID)
	return Event{}
}

func hasIncomeEventFor(events []Event, ownerID models.PlayerID) bool {
	for _, event := range events {
		if event.Type == EventTypeIncome && event.OwnerID == ownerID {
			return true
		}
	}
	return false
}

// TestResolveTerritoryIncomeCreditsCapital covers the issue's first hotseat
// scenario: a player holding a 5-territory fief with a village, receives the
// seigneurial rent (1) per territory plus the village bonus (1) and the fief
// capital bonus (1), all credited to the fief capital.
func TestResolveTerritoryIncomeCreditsCapital(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("AAA", "AAA", "BBB"),
			territory("BBB", "BBB", "AAA", "CCC"),
			territory("CCC", "CCC", "BBB", "DDD"),
			territory("DDD", "DDD", "CCC", "EEE"),
			territory("EEE", "EEE", "DDD"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "BBB"})
	setCapital(state, "P1", "I1")
	// No army garrisons any of these territories: anchor all five under
	// P1's fief so control resolution (now ahead of ravitaillement, #208)
	// does not release the unowned-by-army ones as unanchored before income
	// can credit them.
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleMarquisate, CapitalTerritoryID: "AAA",
		Territories: []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	event := incomeEventFor(t, resolution.Events, "P1", "AAA")
	if event.TerritoryCount != 5 || event.VillageCount != 1 || event.Production != 7 || event.Lost {
		t.Fatalf("income event = %#v, want 5 territories, 1 village, 7 R credited to the capital", event)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 7 {
		t.Errorf("capital stock = %d, want 7", got)
	}
}

// TestResolveTerritoryIncomeNeverInWinter checks that ResolveWinter never
// resolves or credits territory income: Resolve itself refuses winter
// states, so this exercises the only path a winter turn can take.
func TestResolveTerritoryIncomeNeverInWinter(t *testing.T) {
	state := winterTestState(t, []models.Territory{territory("AAA", "AAA")}, nil)
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	validateTestState(t, state)

	resolution, err := ResolveWinter(state, testBalance(), nil)
	if err != nil {
		t.Fatalf("ResolveWinter: %v", err)
	}
	if hasIncomeEventFor(resolution.Events, "P1") {
		t.Errorf("events = %#v, want no income event in winter", resolution.Events)
	}
	if got := resolution.State.TerritoryStates["AAA"].Resources; got != 0 {
		t.Errorf("AAA stock = %d, want 0, territory income must not apply in winter", got)
	}
}

// TestTerritoryIncomeFallsBackToClosestControlledCastle covers the issue's
// second hotseat scenario: once a player's capital falls, income is routed
// to the closest controlled castle instead.
func TestTerritoryIncomeFallsBackToClosestControlledCastle(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("PLN", "PLN", "NEA", "FAR"),
			territory("NEA", "NEA", "PLN"),
			territory("FAR", "FAR", "PLN", "END"),
			territory("END", "END", "FAR"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "NEA"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "END"})
	// No capital is designated (it just fell): PLN must reach its closest
	// controlled castle, NEA, rather than the more distant END. None of the
	// four is a fief member either, so each needs its own anchor army
	// against control resolution's unanchored release (now ahead of
	// ravitaillement, #208).
	addAnchorArmy(t, state, "A1", "P1", "PLN")
	addAnchorArmy(t, state, "A2", "P1", "NEA")
	addAnchorArmy(t, state, "A3", "P1", "FAR")
	addAnchorArmy(t, state, "A4", "P1", "END")
	// Occupation income needs a free noble of the occupier on each territory.
	addNoble(state, "N1", "AAA", "P1", "PLN")
	addNoble(state, "N2", "BBB", "P1", "NEA")
	addNoble(state, "N3", "CCC", "P1", "FAR")
	addNoble(state, "N4", "DDD", "P1", "END")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	event := incomeEventFor(t, resolution.Events, "P1", "NEA")
	if event.TerritoryCount != 2 || event.Production != 2 {
		t.Fatalf("NEA income event = %#v, want PLN and NEA routed there", event)
	}
	other := incomeEventFor(t, resolution.Events, "P1", "END")
	if other.TerritoryCount != 2 || other.Production != 2 {
		t.Fatalf("END income event = %#v, want FAR and END routed there", other)
	}
}

// TestTerritoryIncomeFallbackTrigramTieBreak checks that equidistant
// controlled castles are ordered by trigram (territory ID) when no capital
// exists.
func TestTerritoryIncomeFallbackTrigramTieBreak(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("CTR", "CTR", "ZZZ", "AAA"),
			territory("ZZZ", "ZZZ", "CTR"),
			territory("AAA", "AAA", "CTR"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "ZZZ"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	// None of the three is a fief member or a capital: each needs its own
	// anchor army against control resolution's unanchored release (now ahead
	// of ravitaillement, #208).
	addAnchorArmy(t, state, "A1", "P1", "CTR")
	addAnchorArmy(t, state, "A2", "P1", "ZZZ")
	addAnchorArmy(t, state, "A3", "P1", "AAA")
	addNoble(state, "N1", "AAA", "P1", "CTR")
	addNoble(state, "N2", "BBB", "P1", "ZZZ")
	addNoble(state, "N3", "CCC", "P1", "AAA")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// ZZZ and AAA each have their own castle and always route to
	// themselves first (distance 0); only CTR, equidistant from both, is
	// actually tie-broken, and must go to the lower trigram AAA.
	event := incomeEventFor(t, resolution.Events, "P1", "AAA")
	if event.TerritoryCount != 2 || event.Production != 2 {
		t.Fatalf("AAA income event = %#v, want CTR routed to the lower trigram AAA over ZZZ", event)
	}
	zzz := incomeEventFor(t, resolution.Events, "P1", "ZZZ")
	if zzz.TerritoryCount != 1 || zzz.Production != 1 {
		t.Fatalf("ZZZ income event = %#v, want only its own territory income", zzz)
	}
}

// TestTerritoryIncomeFallsBackToVillage checks that income falls back to the
// closest controlled village when the player controls no castle at all.
func TestTerritoryIncomeFallsBackToVillage(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("PLN", "PLN", "VIL"),
			territory("VIL", "VIL", "PLN"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "VIL"})
	// Neither is a fief member or a capital: each needs its own anchor army
	// against control resolution's unanchored release (now ahead of
	// ravitaillement, #208).
	addAnchorArmy(t, state, "A1", "P1", "PLN")
	addAnchorArmy(t, state, "A2", "P1", "VIL")
	addNoble(state, "N1", "AAA", "P1", "PLN")
	addNoble(state, "N2", "BBB", "P1", "VIL")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	event := incomeEventFor(t, resolution.Events, "P1", "VIL")
	if event.TerritoryCount != 2 || event.VillageCount != 1 || event.Production != 3 {
		t.Fatalf("VIL income event = %#v, want both territories' occupation income (2) plus the village bonus (1)", event)
	}
}

// TestTerritoryIncomeLostWithoutAnySettlement checks that income is lost
// when the player controls neither a capital, a castle, nor a village.
func TestTerritoryIncomeLostWithoutAnySettlement(t *testing.T) {
	state := testState(t, []models.Territory{territory("PLN", "PLN")}, nil)
	// Not a fief member or a capital: an anchor army keeps it owned by P1
	// against control resolution's unanchored release (now ahead of
	// ravitaillement, #208), without giving it any settlement.
	addAnchorArmy(t, state, "A1", "P1", "PLN")
	addNoble(state, "N1", "AAA", "P1", "PLN")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	// Production still reports the amount that would have been earned, so
	// the report can show how much was lost; Lost marks it as uncredited.
	event := incomeEventFor(t, resolution.Events, "P1", "")
	if !event.Lost || event.TerritoryCount != 1 || event.Production != 1 {
		t.Fatalf("income event = %#v, want the lone territory's income lost", event)
	}
	if got := resolution.State.TerritoryStates["PLN"].Resources; got != 0 {
		t.Errorf("PLN stock = %d, want 0, lost income is not banked locally", got)
	}
}

// TestTerritoryIncomeHarvestEffects checks that a bad harvest suppresses
// territory income in its region and an abundant harvest doubles it, exactly
// as they do for rations and mills.
func TestTerritoryIncomeHarvestEffects(t *testing.T) {
	tests := []struct {
		name       string
		calamity   models.CardKind
		bonus      models.CardKind
		wantBase   int
		wantBonus  int
		wantSupp   int
		wantCredit int
	}{
		{name: "no effect", wantBase: 1, wantCredit: 1},
		{name: "bad harvest suppresses it", calamity: models.CardKindFamine, wantSupp: 1, wantCredit: 0},
		{name: "abundant harvest doubles it", bonus: models.CardKindAbundantHarvest, wantBase: 1, wantBonus: 1, wantCredit: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := effectTestState()
			addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
			setTerritoryOwner(state, "AAA", "P1")
			setCapital(state, "P1", "I1")
			if tt.calamity != "" {
				setCurrentCalamity(state, tt.calamity, "AAA")
			}
			ctx := newResolutionContext(state, testBalance())
			if tt.bonus != "" {
				ctx.deckIntents = []deckOrderIntent{{playerID: "P1", order: models.DeckOrder{ID: "O1", Kind: tt.bonus, RegionSeed: "AAA"}}}
			}
			resolveSeasonEffects(ctx)
			resolveTerritoryIncome(ctx)
			event := incomeEventFor(t, ctx.events, "P1", "AAA")
			if event.BaseProduction != tt.wantBase || event.BonusProduction != tt.wantBonus || event.SuppressedProduction != tt.wantSupp || event.Production != tt.wantCredit {
				t.Fatalf("income event = %#v, want base %d bonus %d suppressed %d credited %d",
					event, tt.wantBase, tt.wantBonus, tt.wantSupp, tt.wantCredit)
			}
		})
	}
}

// enemyOccupiedFief builds a fief of P1 (capital CCC, members AAA and BBB)
// whose non-capital member AAA is occupied by an army of the occupier. P2 holds
// the capital DDD, next to AAA. AAA must be a
// fief member (not a bare, unanchored territory, and not the fief's own
// capital, which pass1 lets a visiting army capture like any other): those are
// the only territories control resolution still leaves under their holder's
// ownership despite a same-turn enemy visitor.
func enemyOccupiedFief(t *testing.T, occupier models.PlayerID) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{
			territory("CCC", "CCC", "AAA"),
			territory("AAA", "AAA", "CCC", "BBB", "DDD"),
			territory("BBB", "BBB", "AAA"),
			territory("DDD", "DDD", "AAA"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "DDD"})
	setCapital(state, "P2", "I2")
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CCC",
		Territories: []models.TerritoryID{"CCC", "AAA", "BBB"}, OwnerID: "P1",
	}}
	enemyArmy := models.Army{ID: "A1", OwnerID: occupier, TerritoryID: "AAA", Size: 1}
	state.Armies = append(state.Armies, enemyArmy)
	aaaState := state.TerritoryStates["AAA"]
	armyID := enemyArmy.ID
	aaaState.Army = &armyID
	state.TerritoryStates["AAA"] = aaaState
	state.NextArmyID = nextArmyID(state.Armies)
	return state
}

// TestTerritoryRentLostUnderEnemyOccupation checks that a fief member occupied
// by an adverse army does not pay its rent: the holder is paid for the two
// other members (and the capital bonus) only. Without a noble of the occupier
// on it, the occupation brings nothing to the occupier.
func TestTerritoryRentLostUnderEnemyOccupation(t *testing.T) {
	state := enemyOccupiedFief(t, "P2")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	event := incomeEventFor(t, resolution.Events, "P1", "CCC")
	if event.Lost || event.TerritoryCount != 2 || event.Production != 3 || len(event.LostRents) != 1 || event.LostRents[0].Territory != "AAA" {
		t.Fatalf("income event = %#v, want P1 paid 3 R for CCC (with the capital bonus) and BBB, AAA's rent lost", event)
	}
	occupation := incomeEventFor(t, resolution.Events, "P2", "DDD")
	if occupation.Production != 1 {
		t.Fatalf("occupier income event = %#v, want only the capital DDD paying its occupation income", occupation)
	}
}

// TestOccupationOfAdverseFiefEarnsOccupationIncome checks that the occupier of
// an adverse fief's territory earns the occupation income (plus the village
// bonus) with a free noble of theirs on it, credited to their own capital.
func TestOccupationOfAdverseFiefEarnsOccupationIncome(t *testing.T) {
	state := enemyOccupiedFief(t, "P2")
	addInfrastructure(state, models.Infrastructure{ID: "V1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "AAA"})
	addNoble(state, "N1", "AAA", "P2", "AAA")
	validateTestState(t, state)

	reports, perTerritory := computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := reports["P1"]["CCC"][incomeGroup{fief: "F1"}]; got == nil || got.territories != 2 || got.base != 3 {
		t.Fatalf("holder report = %#v, want the rent of CCC (with the capital bonus) and BBB", got)
	}
	occupation := reports["P2"]["DDD"][incomeGroup{region: regionForTerritory(newResolutionContext(cloneGameState(state), testBalance()), "AAA")}]
	if occupation == nil || occupation.kind != IncomeKindOccupation || occupation.territories != 2 || occupation.villages != 1 || occupation.base != 3 {
		t.Fatalf("occupier report = %#v, want AAA's 2 R (occupation income + village bonus) and DDD's own 1 R routed to P2's capital", occupation)
	}
	if got := perTerritory["AAA"]; got.Beneficiary != "P2" || got.Kind != IncomeKindOccupation || got.Amount != 2 || got.Destination != "DDD" {
		t.Errorf("AAA forecast = %#v, want 2 R of occupation income to P2 at DDD", got)
	}
}

// TestFiefRentLostWhenCapitalOccupied verifies that an adverse army on the
// fief's capital cuts the rent of the whole fief; with a free noble of theirs
// there, the occupier earns the occupation income of the capital.
func TestFiefRentLostWhenCapitalOccupied(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("FCP", "FCP", "MEM"),
			territory("MEM", "MEM", "FCP", "OTH"),
			territory("OTH", "OTH", "MEM"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P2", TerritoryID: "FCP", Size: 3}},
	)
	// testState sets FCP's owner from the P2 army stationed there; restore
	// P1's transitive fief control (an occupied capital is not conquered).
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "FCP"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "FCP",
		Territories: []models.TerritoryID{"FCP", "MEM", "OTH"}, OwnerID: "P1",
	}}
	addNoble(state, "N1", "AAA", "P2", "FCP")
	validateTestState(t, state)

	reports, perTerritory := computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	report := reports["P1"]["FCP"][incomeGroup{fief: "F1"}]
	if report == nil || report.territories != 0 || report.base != 0 || len(report.lostRents) != 3 {
		t.Fatalf("holder report = %#v, want the rent of the three members lost", report)
	}
	for _, id := range []models.TerritoryID{"MEM", "OTH"} {
		if got := perTerritory[id]; got.Amount != 0 || got.Beneficiary != "P1" || got.Kind != IncomeKindRent {
			t.Errorf("%s forecast = %#v, want a lost rent of P1", id, got)
		}
	}
	if got := perTerritory["FCP"]; got.Beneficiary != "P2" || got.Kind != IncomeKindOccupation {
		t.Errorf("FCP forecast = %#v, want the occupation income of P2", got)
	}
	occupation := reports["P2"][""][incomeGroup{region: regionForTerritory(newResolutionContext(cloneGameState(state), testBalance()), "FCP")}]
	if occupation == nil || !occupation.lost || occupation.territories != 1 || occupation.base != 1 {
		t.Fatalf("occupier report = %#v, want the occupation income of FCP (lost for lack of a capital)", occupation)
	}
}

// TestOwnFiefTerritoryNotPaidTwice checks that an army of the holder standing
// on a territory of their own fief earns no occupation income: the territory
// pays its rent only, even with a noble there.
func TestOwnFiefTerritoryNotPaidTwice(t *testing.T) {
	state := enemyOccupiedFief(t, "P1")
	addNoble(state, "N1", "AAA", "P1", "AAA")
	validateTestState(t, state)

	reports, perTerritory := computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := perTerritory["AAA"]; got.Kind != IncomeKindRent || got.Amount != 1 {
		t.Fatalf("AAA forecast = %#v, want its rent only", got)
	}
	if len(reports["P1"]) != 1 || reports["P1"]["CCC"][incomeGroup{fief: "F1"}].base != 4 {
		t.Fatalf("reports = %#v, want one rent line of 4 R (3 members and the capital bonus)", reports["P1"])
	}
}

// occupationOnly builds P1 with a capital and an army on the plain territory
// OCC outside any fief.
func occupationOnly(t *testing.T, occupier models.PlayerID) *models.GameState {
	t.Helper()
	state := testState(t,
		[]models.Territory{territory("CAP", "CAP", "OCC"), territory("OCC", "OCC", "CAP")},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CAP"})
	setCapital(state, "P1", "I1")
	addAnchorArmy(t, state, "A1", occupier, "OCC")
	return state
}

// TestOccupationIncomeNeedsNoble checks that an army outside any fief earns
// the occupation income only with a free noble of the occupier on the
// territory; without one it brings nothing and is not reported.
func TestOccupationIncomeNeedsNoble(t *testing.T) {
	state := occupationOnly(t, "P1")
	validateTestState(t, state)
	_, perTerritory := computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := perTerritory["OCC"]; got.Amount != 0 {
		t.Errorf("OCC forecast without noble = %#v, want nothing", got)
	}
	reports, _ := computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if report := reports["P1"]["CAP"][incomeGroup{region: regionForTerritory(newResolutionContext(cloneGameState(state), testBalance()), "CAP")}]; report == nil || report.territories != 1 {
		t.Errorf("P1 report = %#v, want only the capital counted, OCC unreported", report)
	}

	addNoble(state, "N1", "AAA", "P1", "OCC")
	_, perTerritory = computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := perTerritory["OCC"]; got.Amount != 1 || got.Destination != "CAP" || got.Beneficiary != "P1" || got.Kind != IncomeKindOccupation {
		t.Errorf("OCC forecast with a noble = %#v, want 1 R of occupation income to CAP", got)
	}

	// A noble that is not free (here, a rival's) does not count.
	state = occupationOnly(t, "P1")
	addNoble(state, "N2", "BBB", "P2", "OCC")
	_, perTerritory = computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := perTerritory["OCC"]; got.Amount != 0 {
		t.Errorf("OCC forecast with a rival noble = %#v, want nothing", got)
	}
}

// TestSeigneurialTaxDoesNotDoubleOccupationIncome checks that the tax of a
// fief doubles its rent only, not the occupation income.
func TestSeigneurialTaxDoesNotDoubleOccupationIncome(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("CAP", "CAP", "MEM", "OCC"),
			territory("MEM", "MEM", "CAP", "OTH"),
			territory("OTH", "OTH", "MEM"),
			territory("OCC", "OCC", "CAP"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CAP"})
	setCapital(state, "P1", "I1")
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CAP",
		Territories: []models.TerritoryID{"CAP", "MEM", "OTH"}, OwnerID: "P1",
	}}
	addAnchorArmy(t, state, "A1", "P1", "OCC")
	addNoble(state, "N1", "AAA", "P1", "OCC")
	validateTestState(t, state)

	ctx := newResolutionContext(cloneGameState(state), testBalance())
	ctx.taxedFiefsThisTurn = map[models.FiefID]bool{"F1": true}
	ctx.taxedFiefOwnerAtApply = map[models.FiefID]models.PlayerID{"F1": "P1"}
	_, perTerritory := computeTerritoryIncome(ctx)
	if got := perTerritory["CAP"]; got.Kind != IncomeKindRent || got.Amount != 4 {
		t.Errorf("CAP forecast = %#v, want the taxed rent (1 + capital bonus 1, doubled)", got)
	}
	if got := perTerritory["MEM"]; got.Kind != IncomeKindRent || got.Amount != 2 {
		t.Errorf("MEM forecast = %#v, want the taxed rent (1, doubled)", got)
	}
	if got := perTerritory["OCC"]; got.Kind != IncomeKindOccupation || got.Amount != 1 {
		t.Errorf("OCC forecast = %#v, want the occupation income undoubled", got)
	}
}

// TestCapitalOutsideFiefPaysItselfWithoutNoble checks that a player's capital
// outside any fief pays the occupation income to itself without a noble, unless
// an adverse army occupies it.
func TestCapitalOutsideFiefPaysItselfWithoutNoble(t *testing.T) {
	state := occupationOnly(t, "P1")
	validateTestState(t, state)
	_, perTerritory := computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := perTerritory["CAP"]; got.Amount != 1 || got.Destination != "CAP" || got.Kind != IncomeKindOccupation {
		t.Errorf("CAP forecast = %#v, want 1 R to itself without any noble", got)
	}

	// P1's own army standing on its capital changes nothing.
	addAnchorArmy(t, state, "A2", "P1", "CAP")
	_, perTerritory = computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := perTerritory["CAP"]; got.Amount != 1 || got.Destination != "CAP" {
		t.Errorf("CAP forecast with its own army = %#v, want 1 R to itself", got)
	}

	// An adverse army on it, with no noble of theirs, leaves P1 nothing.
	removeAnchorArmy(state, "CAP")
	addAnchorArmy(t, state, "A3", "P2", "CAP")
	_, perTerritory = computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got := perTerritory["CAP"]; got.Amount != 0 || got.Beneficiary == "P1" {
		t.Errorf("occupied CAP forecast = %#v, want nothing for P1", got)
	}
}

// TestNeutralArmyPaysNobody checks that a neutral army's territory brings
// income to nobody.
func TestNeutralArmyPaysNobody(t *testing.T) {
	state := occupationOnly(t, models.NeutralPlayerID)
	addNoble(state, "N1", "AAA", "P1", "OCC")
	reports, perTerritory := computeTerritoryIncome(newResolutionContext(cloneGameState(state), testBalance()))
	if got, ok := perTerritory["OCC"]; ok {
		t.Errorf("OCC forecast = %#v, want none under a neutral army", got)
	}
	if len(reports) != 1 || reports["P1"]["CAP"] == nil {
		t.Errorf("reports = %#v, want only P1's capital line", reports)
	}
}

// TestTerritoryIncomeFeedsSupplyTheSameTurn checks that income credited to a
// source is immediately available to cover a deficit in the same
// resolution, since it is credited before rationing.
func TestTerritoryIncomeFeedsSupplyTheSameTurn(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			supplyTerritory("AAA", "AAA", models.TerrainMountain, "BBB"),
			supplyTerritory("BBB", "BBB", models.TerrainMountain, "AAA"),
		},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 2}},
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "BBB"})
	// No army garrisons BBB: anchor it as P1's capital so control resolution
	// (now ahead of ravitaillement, #208) does not release it as unanchored
	// before supply can use its income as a source.
	setCapital(state, "P1", "I1")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if hasFamineEvent(resolution.Events, "A1") {
		t.Fatalf("events = %#v, want A1 fed by BBB's territory income this same turn", resolution.Events)
	}
}

// TestForecastIncomeReflectsScheduledCalamities checks that ForecastIncome
// and ForecastTerritoryIncome show the income a calamity already scheduled
// for the current season and region suppresses.
func TestForecastIncomeReflectsScheduledCalamities(t *testing.T) {
	state := effectTestState()
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	setCapital(state, "P1", "I1")
	setCurrentCalamity(state, models.CardKindFamine, "AAA")

	events := ForecastIncome(state, testBalance())
	event := incomeEventFor(t, events, "P1", "AAA")
	if event.SuppressedProduction != 1 || event.Production != 0 {
		t.Fatalf("forecast event = %#v, want the income suppressed by the bad harvest", event)
	}
	if forecast := ForecastTerritoryIncome(state, testBalance())["AAA"]; forecast.Amount != 0 {
		t.Errorf("AAA territory forecast = %#v, want 0 under the bad harvest", forecast)
	}
	if got := state.TerritoryStates["AAA"].Resources; got != 0 {
		t.Errorf("input state was mutated: AAA stock = %d, want 0", got)
	}
}

// TestForecastTerritoryIncomePerTerritory checks the per-territory forecast
// backing the territory detail panel's "rapporte X R à YYY" line.
func TestForecastTerritoryIncomePerTerritory(t *testing.T) {
	state := testState(t,
		[]models.Territory{territory("AAA", "AAA", "BBB"), territory("BBB", "BBB", "AAA")},
		nil,
	)
	setTerritoryOwner(state, "AAA", "P1")
	setTerritoryOwner(state, "BBB", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "AAA",
		Territories: []models.TerritoryID{"AAA", "BBB"}, OwnerID: "P1",
	}}

	forecast := ForecastTerritoryIncome(state, testBalance())
	aaa, ok := forecast["AAA"]
	if !ok || aaa.Amount != 2 || aaa.Destination != "AAA" || aaa.Beneficiary != "P1" || aaa.Kind != IncomeKindRent {
		t.Fatalf("AAA forecast = %#v, want 2 R of rent (rent + fief capital bonus) routed to itself", aaa)
	}
	bbb, ok := forecast["BBB"]
	if !ok || bbb.Amount != 1 || bbb.Destination != "AAA" || bbb.Kind != IncomeKindRent {
		t.Fatalf("BBB forecast = %#v, want 1 R routed to AAA", bbb)
	}
}

// incomeEventForFief is incomeEventFor filtered further by fiefID, for
// scenarios where two income lines share the same destination (a fief
// capital coinciding with the player's own capital, see #196).
func incomeEventForFief(t *testing.T, events []Event, ownerID models.PlayerID, destinationID models.TerritoryID, fiefID models.FiefID) Event {
	t.Helper()
	for _, event := range events {
		if event.Type == EventTypeIncome && event.OwnerID == ownerID && event.DestinationID == destinationID && event.FiefID == fiefID {
			return event
		}
	}
	t.Fatalf("events = %#v, want an income event for %q -> %q (fief %q)", events, ownerID, destinationID, fiefID)
	return Event{}
}

// TestFiefMemberIncomeRoutedToFiefCapital verifies that a fief member's
// territory income is credited to the fief's capital rather than the
// player's own capital (titres.md, #196).
func TestFiefMemberIncomeRoutedToFiefCapital(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("PCP", "PCP", "FCP"),
			territory("FCP", "FCP", "PCP", "MEM"),
			territory("MEM", "MEM", "FCP", "OTH"),
			territory("OTH", "OTH", "MEM"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "PCP"})
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "FCP"})
	setCapital(state, "P1", "I1")
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "FCP",
		Territories: []models.TerritoryID{"FCP", "MEM", "OTH"}, OwnerID: "P1",
	}}
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	fiefEvent := incomeEventForFief(t, resolution.Events, "P1", "FCP", "F1")
	if fiefEvent.TerritoryCount != 3 || fiefEvent.Production != 4 || fiefEvent.IncomeKind != IncomeKindRent {
		t.Fatalf("fief income event = %#v, want 3 territories, 4 R (rent plus fief capital bonus) credited to the fief capital", fiefEvent)
	}
	playerEvent := incomeEventForFief(t, resolution.Events, "P1", "PCP", "")
	if playerEvent.TerritoryCount != 1 || playerEvent.Production != 1 || playerEvent.IncomeKind != IncomeKindOccupation {
		t.Fatalf("player income event = %#v, want the capital's occupation income routed to itself", playerEvent)
	}
	if got := resolution.State.TerritoryStates["FCP"].Resources; got != 4 {
		t.Errorf("FCP stock = %d, want 4 (all three fief members and the capital bonus)", got)
	}
	if got := resolution.State.TerritoryStates["PCP"].Resources; got != 1 {
		t.Errorf("PCP stock = %d, want 1 (its own income only)", got)
	}

	report := BuildTurnReport(state, resolution.State, resolution.Events, nil)
	fiefReport := incomeReportFor(t, report.Income, "P1", "FCP")
	if fiefReport.Fief != "FCP" || fiefReport.Title != models.FiefTitleBarony {
		t.Fatalf("fief income report = %#v, want Fief=FCP Title=barony", fiefReport)
	}
}

func incomeReportFor(t *testing.T, reports []IncomeReport, ownerID models.PlayerID, destination models.TerritoryID) IncomeReport {
	t.Helper()
	for _, report := range reports {
		if report.Owner == ownerID && report.Destination == destination && report.Fief != "" {
			return report
		}
	}
	t.Fatalf("income reports = %#v, want a fief line for %q -> %q", reports, ownerID, destination)
	return IncomeReport{}
}

// TestFiefIncomeSeparateLineWhenCapitalCoincidesWithPlayerCapital verifies
// that a fief whose capital happens to also be the player's own capital
// still produces its own income report line, distinct from the player's
// non-fief territories routed to the same destination (#196).
func TestFiefIncomeSeparateLineWhenCapitalCoincidesWithPlayerCapital(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("CAP", "CAP", "MEM", "OUT"),
			territory("MEM", "MEM", "CAP", "OTH"),
			territory("OTH", "OTH", "MEM"),
			territory("OUT", "OUT", "CAP"),
		},
		nil,
	)
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CAP"})
	setCapital(state, "P1", "I1")
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "CAP",
		Territories: []models.TerritoryID{"CAP", "MEM", "OTH"}, OwnerID: "P1",
	}}
	// OUT is deliberately outside the fief (the point of this test): it
	// needs its own anchor army against control resolution's unanchored
	// release (now ahead of ravitaillement, #208).
	addAnchorArmy(t, state, "A1", "P1", "OUT")
	addNoble(state, "N1", "AAA", "P1", "OUT")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	fiefEvent := incomeEventForFief(t, resolution.Events, "P1", "CAP", "F1")
	if fiefEvent.TerritoryCount != 3 {
		t.Fatalf("fief income event = %#v, want the 3 fief members only", fiefEvent)
	}
	nonFiefEvent := incomeEventForFief(t, resolution.Events, "P1", "CAP", "")
	if nonFiefEvent.TerritoryCount != 1 {
		t.Fatalf("non-fief income event = %#v, want OUT only", nonFiefEvent)
	}
	if got := resolution.State.TerritoryStates["CAP"].Resources; got != 5 {
		t.Errorf("CAP stock = %d, want 5 (rent 3 + capital bonus 1 + occupation 1, both lines credited to the same territory)", got)
	}
}

// TestIncomeReportGroupsByFiefAndRegion verifies the report grouping of
// territory income: one line per fief, listing its members and the levels of
// its villages, and one line per region for the territories held outside any
// fief; a mill carries the capital of the fief holding it, or none, and its
// region.
func TestIncomeReportGroupsByFiefAndRegion(t *testing.T) {
	state := testState(t,
		[]models.Territory{
			territory("CAP", "CAP", "MEM", "OUA", "OUB"),
			territory("MEM", "MEM", "CAP", "OTH", "MIL"),
			territory("OTH", "OTH", "MEM"),
			territory("MIL", "MIL", "MEM"),
			territory("OUA", "OUA", "CAP"),
			territory("OUB", "OUB", "CAP"),
		},
		nil,
	)
	state.Regions = []models.Region{
		{ID: "R1", Seed: "CAP", Territories: []models.TerritoryID{"CAP", "MEM", "OTH", "MIL"}},
		{ID: "R2", Seed: "OUA", Territories: []models.TerritoryID{"OUA"}},
		{ID: "R3", Seed: "OUB", Territories: []models.TerritoryID{"OUB"}},
	}
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CAP"})
	setCapital(state, "P1", "I1")
	addInfrastructure(state, models.Infrastructure{ID: "V1", Type: models.InfraTypeVillage, Level: 1, TerritoryID: "OTH"})
	addInfrastructure(state, models.Infrastructure{ID: "V2", Type: models.InfraTypeVillage, Level: 3, TerritoryID: "MEM"})
	addInfrastructure(state, models.Infrastructure{ID: "M1", Type: models.InfraTypeMill, Level: 2, TerritoryID: "MIL"})
	addInfrastructure(state, models.Infrastructure{ID: "M2", Type: models.InfraTypeMill, Level: 1, TerritoryID: "OUB"})
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleCounty, CapitalTerritoryID: "CAP",
		Territories: []models.TerritoryID{"CAP", "MEM", "OTH", "MIL"}, OwnerID: "P1",
	}}
	addAnchorArmy(t, state, "A1", "P1", "OUA")
	addAnchorArmy(t, state, "A2", "P1", "OUB")
	addNoble(state, "N1", "AAA", "P1", "OUA")
	addNoble(state, "N2", "BBB", "P1", "OUB")
	validateTestState(t, state)

	resolution, err := Resolve(state, testBalance())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	fief := incomeEventForFief(t, resolution.Events, "P1", "CAP", "F1")
	if want := []models.TerritoryID{"CAP", "MEM", "OTH", "MIL"}; !slices.Equal(fief.FiefTerritories, want) {
		t.Errorf("fief members = %v, want %v", fief.FiefTerritories, want)
	}
	wantVillages := []IncomeVillage{{Territory: "MEM", Level: 3, Amount: 1}, {Territory: "OTH", Level: 1, Amount: 1}}
	if !slices.Equal(fief.IncomeVillages, wantVillages) {
		t.Errorf("village income = %v, want %v", fief.IncomeVillages, wantVillages)
	}
	if fief.TerritoryAmount != 5 {
		t.Errorf("fief territory amount = %d, want 5 (4 rents and the capital bonus, the villages' 2 R apart)", fief.TerritoryAmount)
	}
	// Mutating the event must not reach the fief held in the state.
	fief.FiefTerritories[0] = "ZZZ"
	if resolution.State.Fiefs[0].Territories[0] != "CAP" {
		t.Errorf("fief territories aliased by the income event: %v", resolution.State.Fiefs[0].Territories)
	}

	var regions []models.TerritoryID
	for _, event := range resolution.Events {
		if event.Type == EventTypeIncome && event.OwnerID == "P1" && event.FiefID == "" {
			if event.TerritoryCount != 1 {
				t.Errorf("non-fief income event = %#v, want one territory per region", event)
			}
			regions = append(regions, event.RegionSeed)
		}
	}
	slices.Sort(regions)
	if want := []models.TerritoryID{"OUA", "OUB"}; !slices.Equal(regions, want) {
		t.Errorf("non-fief income regions = %v, want %v", regions, want)
	}

	mills := map[models.TerritoryID]Event{}
	for _, event := range resolution.Events {
		if event.Type == EventTypeMillProduction {
			mills[event.TerritoryID] = event
		}
	}
	if got := mills["MIL"]; got.FiefCapitalID != "CAP" || got.RegionSeed != "CAP" {
		t.Errorf("fief mill event = %#v, want fief CAP in region CAP", got)
	}
	if got := mills["OUB"]; got.FiefCapitalID != "" || got.RegionSeed != "OUB" {
		t.Errorf("outside mill event = %#v, want no fief in region OUB", got)
	}
}

// TestForecastIncomeWithDraftedBonusCards checks that an abundant harvest the
// viewer drafted cancels the scheduled bad harvest of its region, and that a
// card they do not hold is ignored.
func TestForecastIncomeWithDraftedBonusCards(t *testing.T) {
	state := effectTestState()
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	setCapital(state, "P1", "I1")
	setCurrentCalamity(state, models.CardKindFamine, "AAA")
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindAbundantHarvest}},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {"C1"}}, Discard: []models.SpecialCardID{},
	}
	draft := func(kind models.CardKind) map[models.PlayerID][]models.DeckOrder {
		return map[models.PlayerID][]models.DeckOrder{"P1": {{
			ID: "O1", Type: models.DeckOrderTypePlay, Kind: kind, RegionSeed: "AAA",
		}}}
	}

	got := ForecastTerritoryIncomeWith(state, testBalance(), draft(models.CardKindAbundantHarvest))["AAA"]
	if got.Amount != 1 {
		t.Errorf("AAA forecast with the counter card = %#v, want the normal income of 1", got)
	}
	got = ForecastTerritoryIncomeWith(state, testBalance(), draft(models.CardKindFairWeather))["AAA"]
	if got.Amount != 0 {
		t.Errorf("AAA forecast with a card not held = %#v, want 0 under the bad harvest", got)
	}
	if hand := state.SpecialDeck.Hands["P1"]; len(hand) != 1 {
		t.Errorf("input state was mutated: hand = %v", hand)
	}
}

// TestForecastIncomeWithTwoDraftedBonusCards checks that the first abundant
// harvest cancels the bad harvest and a second one doubles the income, like at
// resolution.
func TestForecastIncomeWithTwoDraftedBonusCards(t *testing.T) {
	state := effectTestState()
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	setCapital(state, "P1", "I1")
	setCurrentCalamity(state, models.CardKindFamine, "AAA")
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindAbundantHarvest}, {ID: "C2", Kind: models.CardKindAbundantHarvest}},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {"C1", "C2"}}, Discard: []models.SpecialCardID{},
	}
	play := func(id models.OrderID) models.DeckOrder {
		return models.DeckOrder{ID: id, Type: models.DeckOrderTypePlay, Kind: models.CardKindAbundantHarvest, RegionSeed: "AAA"}
	}
	drafts := map[models.PlayerID][]models.DeckOrder{"P1": {play("O1"), play("O2")}}
	if got := ForecastTerritoryIncomeWith(state, testBalance(), drafts)["AAA"]; got.Amount != 2 {
		t.Errorf("AAA forecast with two cards = %#v, want the income doubled (2)", got)
	}
}

// TestForecastWeatherEffects checks that the effects explaining the forecast
// follow the calamity and the drafted cards the way the income does.
func TestForecastWeatherEffects(t *testing.T) {
	state := effectTestState()
	setCurrentCalamity(state, models.CardKindFamine, "AAA")
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindAbundantHarvest}, {ID: "C2", Kind: models.CardKindAbundantHarvest}},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {"C1", "C2"}}, Discard: []models.SpecialCardID{},
	}
	play := func(id models.OrderID) models.DeckOrder {
		return models.DeckOrder{ID: id, Type: models.DeckOrderTypePlay, Kind: models.CardKindAbundantHarvest, RegionSeed: "AAA"}
	}
	kinds := func(deckOrders map[models.PlayerID][]models.DeckOrder) []ForecastEffectKind {
		var kinds []ForecastEffectKind
		for _, effect := range ForecastWeatherEffects(state, testBalance(), deckOrders, nil) {
			if effect.Region != "AAA" {
				t.Fatalf("effect %#v on the wrong region", effect)
			}
			kinds = append(kinds, effect.Kind)
		}
		return kinds
	}
	if got := kinds(nil); len(got) != 1 || got[0] != ForecastEffectFamine {
		t.Errorf("no draft: %v, want the famine", got)
	}
	if got := kinds(map[models.PlayerID][]models.DeckOrder{"P1": {play("O1")}}); len(got) != 1 || got[0] != ForecastEffectFamineCanceled {
		t.Errorf("one card: %v, want the famine canceled", got)
	}
	got := kinds(map[models.PlayerID][]models.DeckOrder{"P1": {play("O1"), play("O2")}})
	if len(got) != 2 || got[0] != ForecastEffectFamineCanceled || got[1] != ForecastEffectAbundantHarvest {
		t.Errorf("two cards: %v, want the famine canceled and the abundant harvest", got)
	}
}

// TestForecastWeatherEffectsAmounts checks the income and rations each effect
// costs or adds the viewer, and that nothing is quantified without a viewer.
func TestForecastWeatherEffectsAmounts(t *testing.T) {
	state := effectTestState()
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "AAA"})
	setCapital(state, "P1", "I1")
	setCurrentCalamity(state, models.CardKindFamine, "AAA")
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindAbundantHarvest}, {ID: "C2", Kind: models.CardKindAbundantHarvest}},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {"C1", "C2"}}, Discard: []models.SpecialCardID{},
	}
	play := func(id models.OrderID) models.DeckOrder {
		return models.DeckOrder{ID: id, Type: models.DeckOrderTypePlay, Kind: models.CardKindAbundantHarvest, RegionSeed: "AAA"}
	}
	viewer := models.PlayerID("P1")
	plainTerrain := testBalance().RationTerrain[models.TerrainPlain]

	famine := ForecastWeatherEffects(state, testBalance(), nil, &viewer)
	if len(famine) != 1 || famine[0].Income != -1 || famine[0].Rations != -plainTerrain {
		t.Fatalf("famine = %#v, want -1 R of income and -%d rations", famine, plainTerrain)
	}
	if blind := ForecastWeatherEffects(state, testBalance(), nil, nil); blind[0].Income != 0 || blind[0].Rations != 0 {
		t.Errorf("effects without a viewer = %#v, want no amounts", blind)
	}
	canceled := ForecastWeatherEffects(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": {play("O1")}}, &viewer)
	if len(canceled) != 1 || canceled[0].Income != 0 || canceled[0].Rations != 0 {
		t.Errorf("canceled = %#v, want no amounts", canceled)
	}
	doubled := ForecastWeatherEffects(state, testBalance(), map[models.PlayerID][]models.DeckOrder{"P1": {play("O1"), play("O2")}}, &viewer)
	if len(doubled) != 2 || doubled[1].Kind != ForecastEffectAbundantHarvest || doubled[1].Income != 1 || doubled[1].Rations != plainTerrain {
		t.Errorf("doubled = %#v, want +1 R and +%d rations from the abundant harvest", doubled, plainTerrain)
	}
}

// TestForecastWeatherEffectsMillAmounts checks that bad weather costs the
// viewer the production of their mills in the region, and fair weather
// doubles it.
func TestForecastWeatherEffectsMillAmounts(t *testing.T) {
	state := effectTestState()
	setTerritoryOwner(state, "AAA", "P1")
	addInfrastructure(state, models.Infrastructure{ID: "I1", Type: models.InfraTypeMill, Level: 2, TerritoryID: "AAA"})
	setCurrentCalamity(state, models.CardKindBadWeather, "AAA")
	viewer := models.PlayerID("P1")

	effects := ForecastWeatherEffects(state, testBalance(), nil, &viewer)
	if len(effects) != 1 || effects[0].Kind != ForecastEffectBadWeather || effects[0].Income != -2 || effects[0].Rations != 0 {
		t.Fatalf("bad weather = %#v, want -2 R of mill income and no rations", effects)
	}
	state.Auguries = map[int]models.YearAugury{}
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindFairWeather}},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {"C1"}}, Discard: []models.SpecialCardID{},
	}
	drafted := map[models.PlayerID][]models.DeckOrder{"P1": {{ID: "O1", Type: models.DeckOrderTypePlay, Kind: models.CardKindFairWeather, RegionSeed: "AAA"}}}
	effects = ForecastWeatherEffects(state, testBalance(), drafted, &viewer)
	if len(effects) != 1 || effects[0].Kind != ForecastEffectFairWeather || effects[0].Income != 2 {
		t.Fatalf("fair weather = %#v, want +2 R of mill income", effects)
	}
}
