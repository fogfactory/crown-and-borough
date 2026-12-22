package engine

import (
	"fmt"
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func buyCardinal(id models.OrderID, noble models.NobleCode) models.WinterOrder {
	return models.WinterOrder{ID: id, Type: models.WinterOrderTypeBuyCardinal, NobleCode: noble}
}

// cardinalTestState gives P1 two bishops (HUG, OTO) and 20 R on AAA; the cap is
// 1 cardinal for 3 players.
func cardinalTestState(t *testing.T) *models.GameState {
	t.Helper()
	state := electionTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N4"}}
	setTerritoryResources(state, "AAA", 20)
	return state
}

func TestBuyCardinalPaysAndPromotesAtInvestiture(t *testing.T) {
	state := cardinalTestState(t)
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {buyCardinal("O1", "HUG")}})
	if !resolution.State.IsCardinal("N1") {
		t.Fatalf("cardinals = %v, want N1", resolution.State.Cardinals)
	}
	purchases := eventsOfType(resolution.Events, EventTypeCardinalPurchase)
	if len(purchases) != 1 || purchases[0].ResourceSpent != 8 {
		t.Fatalf("purchase events = %#v, want one costing 8", purchases)
	}
	if reasons := electionRejections(resolution.Events); len(reasons) != 0 {
		t.Fatalf("rejections = %#v", reasons)
	}
}

func TestBuyCardinalRejections(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*models.GameState)
		orders []models.WinterOrder
		want   string
	}{
		{"not a bishop", func(s *models.GameState) {}, []models.WinterOrder{buyCardinal("O1", "LEO")}, "cardinal_requires_bishop"},
		{"free noble", func(s *models.GameState) { s.Bishops = nil }, []models.WinterOrder{buyCardinal("O1", "HUG")}, "cardinal_requires_bishop"},
		{"already cardinal", func(s *models.GameState) { s.Cardinals = []models.NobleID{"N1"} }, []models.WinterOrder{buyCardinal("O1", "HUG")}, "already_cardinal"},
		{"bid below the price", func(s *models.GameState) {}, []models.WinterOrder{buyCardinalFor("O1", "HUG", 7)}, "bid_below_price"},
		{"cap already reached", func(s *models.GameState) { s.Cardinals = []models.NobleID{"N4"} }, []models.WinterOrder{buyCardinal("O1", "HUG")}, "cardinal_cap_reached"},
		{"second bid of the player", func(s *models.GameState) {}, []models.WinterOrder{buyCardinal("O0", "HUG"), buyCardinal("O1", "OTO")}, "cardinal_bid_limit"},
		{"duplicate order", func(s *models.GameState) {}, []models.WinterOrder{buyCardinal("O0", "HUG"), buyCardinal("O1", "HUG")}, "cardinal_bid_limit"},
		{"insufficient resources", func(s *models.GameState) {
			setTerritoryResources(s, "AAA", 7)
		}, []models.WinterOrder{buyCardinal("O1", "HUG")}, "insufficient_resources"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := cardinalTestState(t)
			test.mutate(state)
			wasCardinal := state.IsCardinal("N4")
			resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{"P1": test.orders})
			if got := electionRejections(resolution.Events)["O1"]; got != test.want {
				t.Fatalf("reason = %q, want %q", got, test.want)
			}
			if resolution.State.IsCardinal("N4") != wasCardinal {
				t.Fatalf("N4 must not be promoted")
			}
		})
	}
}

func cardinalCardOrder(id models.OrderID, noble models.NobleCode) models.WinterOrder {
	return models.WinterOrder{ID: id, Type: models.WinterOrderTypeDignity, NobleCode: noble, CardCode: models.DignityCardinalCardCode}
}

func giveCardinalCard(state *models.GameState, playerID models.PlayerID) models.NobleCardID {
	return giveCard(state, playerID, models.NobleCard{Kind: models.NobleCardKindDignity, Code: models.DignityCardinalCardCode, Dignity: models.DignityCardinal})
}

func TestCardinalCardIsFreeAndIndependentFromPurchaseCap(t *testing.T) {
	state := cardinalTestState(t)
	cardID := giveCardinalCard(state, "P1")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinal("O1", "OTO"), cardinalCardOrder("O2", "HUG")},
	})
	// 3 players: one purchase (cap 1) and one card are both allowed.
	if !resolution.State.IsCardinal("N1") || !resolution.State.IsCardinal("N4") {
		t.Fatalf("cardinals = %v, want N1 (card) and N4 (purchase)", resolution.State.Cardinals)
	}
	if reasons := electionRejections(resolution.Events); len(reasons) != 0 {
		t.Fatalf("rejections = %#v", reasons)
	}
	if !resolution.State.Nobles[0].Has(models.DignityCardinal) || resolution.State.Nobles[3].Has(models.DignityCardinal) {
		t.Fatalf("only the card cardinal carries the dignity")
	}
	deck := resolution.State.NobleDeck
	if len(deck.Played) != 1 || deck.Played[0].Card != cardID || len(deck.Hands["P1"]) != 0 {
		t.Fatalf("deck = %+v, want the card lying on N1", deck)
	}
	if got := PurchasedCardinals(resolution.State); got != 1 {
		t.Fatalf("purchased cardinals = %d, want 1", got)
	}
	if spent := eventsOfType(resolution.Events, EventTypeCardinalPurchase); len(spent) != 1 || spent[0].ResourceSpent != 8 {
		t.Fatalf("only the purchase is paid: %#v", spent)
	}
}

func TestCardinalCardRejections(t *testing.T) {
	state := cardinalTestState(t)
	giveCardinalCard(state, "P1")
	giveCardinalCard(state, "P1")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {cardinalCardOrder("O1", "LEO"), cardinalCardOrder("O2", "HUG"), cardinalCardOrder("O3", "HUG")},
	})
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "cardinal_requires_bishop" || reasons["O3"] != "already_cardinal" || len(reasons) != 2 {
		t.Fatalf("rejections = %#v", reasons)
	}
	if len(resolution.State.NobleDeck.Hands["P1"]) != 1 {
		t.Fatalf("a rejected card must stay in hand")
	}
}

func TestCardinalCardPlayedOnOpponentBishop(t *testing.T) {
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	giveCardinalCard(state, "P1")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {cardinalCardOrder("O1", "LEO")},
	})
	if reasons := electionRejections(resolution.Events); len(reasons) != 0 {
		t.Fatalf("rejections = %#v", reasons)
	}
	if !resolution.State.IsCardinal("N2") {
		t.Fatalf("cardinals = %v, want the opponent bishop N2", resolution.State.Cardinals)
	}
	if len(resolution.State.NobleDeck.Hands["P1"]) != 0 {
		t.Fatalf("the card must be consumed")
	}
}

func TestExcommunicatedCardCardinalGivesCardBackAndPurchasedFreesItsPlace(t *testing.T) {
	state := cardinalTestState(t)
	cardID := giveCardinalCard(state, "P1")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinal("O1", "OTO"), cardinalCardOrder("O2", "HUG")},
	})
	next := resolution.State
	next.Turn += 4
	ctx := newResolutionContext(next, testBalance())
	ctx.excommunicate(models.Excommunication{Noble: "N1", Reason: models.ExcommunicationExOfficio, Turn: next.Turn})
	ctx.excommunicate(models.Excommunication{Noble: "N4", Reason: models.ExcommunicationExOfficio, Turn: next.Turn})
	deck := ctx.state.NobleDeck
	if len(ctx.state.Cardinals) != 0 || ctx.state.Nobles[0].Has(models.DignityCardinal) {
		t.Fatalf("cardinals = %v, dignities = %v, want both titles gone", ctx.state.Cardinals, ctx.state.Nobles[0].Dignities)
	}
	if len(deck.Played) != 0 || len(deck.Discard) != 1 || deck.Discard[0] != cardID {
		t.Fatalf("deck = %+v, want the card back in the discard", deck)
	}
	if got := PurchasedCardinals(ctx.state); got != 0 {
		t.Fatalf("purchased cardinals = %d, want the place free again", got)
	}
	validateTestState(t, ctx.state)
}

// castFor runs the vacant R2 election with P1 backing OTO and returns the
// voices P1 cast, after the given extra P1 orders.
func castFor(t *testing.T, extra ...models.WinterOrder) int {
	t.Helper()
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}}
	giveCardinalCard(state, "P1")
	orders := append(extra, candidacy("K1", "OTO", "DDD"), ballot("K2", "OTO", "DDD"))
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{"P1": orders})
	for _, event := range eventsOfType(resolution.Events, EventTypeElectionResult) {
		if event.Election.Region == "R2" {
			return event.Election.Cast
		}
	}
	t.Fatalf("no result for R2")
	return 0
}

func TestCardinalCardVotesInTheSameWinterButPurchaseDoesNot(t *testing.T) {
	base := castFor(t)
	if got := castFor(t, buyCardinal("O1", "HUG")); got != base {
		t.Fatalf("voices after a purchase = %d, want unchanged %d (title conferred at the investiture)", got, base)
	}
	// A bishop weighs 1 voice, a cardinal 2.
	if got := castFor(t, cardinalCardOrder("O1", "HUG")); got != base+1 {
		t.Fatalf("voices after a card = %d, want %d (cardinal at once)", got, base+1)
	}
}

func buyCardinalFor(id models.OrderID, noble models.NobleCode, amount int) models.WinterOrder {
	order := buyCardinal(id, noble)
	order.Amount = amount
	return order
}

// bidState makes LEO (P2, 20 R on CCC) a bishop next to P1's HUG, so that two
// players compete for the only place of the purchase cap.
func bidState(t *testing.T) *models.GameState {
	t.Helper()
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	setTerritoryResources(state, "CCC", 20)
	return state
}

func TestCardinalBidHighestWinsAndPaysItsBid(t *testing.T) {
	state := bidState(t)
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinalFor("O1", "HUG", 12)},
		"P2": {buyCardinalFor("O2", "LEO", 9)},
	})
	if !resolution.State.IsCardinal("N1") || resolution.State.IsCardinal("N2") {
		t.Fatalf("cardinals = %v, want only N1", resolution.State.Cardinals)
	}
	purchases := eventsOfType(resolution.Events, EventTypeCardinalPurchase)
	if len(purchases) != 1 || purchases[0].ResourceSpent != 12 {
		t.Fatalf("purchases = %#v, want one costing 12", purchases)
	}
	if got := electionRejections(resolution.Events)["O2"]; got != "cardinal_outbid" {
		t.Fatalf("loser reason = %q", got)
	}
}

func TestCardinalBidTieLeavesThePlaceVacantAndCostsNothing(t *testing.T) {
	state := bidState(t)
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinalFor("O1", "HUG", 10)},
		"P2": {buyCardinalFor("O2", "LEO", 10)},
	})
	if len(resolution.State.Cardinals) != 0 {
		t.Fatalf("cardinals = %v, want none", resolution.State.Cardinals)
	}
	if purchases := eventsOfType(resolution.Events, EventTypeCardinalPurchase); len(purchases) != 0 {
		t.Fatalf("purchases = %#v, want none", purchases)
	}
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "cardinal_bid_tied" || reasons["O2"] != "cardinal_bid_tied" {
		t.Fatalf("reasons = %#v", reasons)
	}
}

func TestCardinalBidUnaffordableIsInvalid(t *testing.T) {
	state := cardinalTestState(t)
	setTerritoryResources(state, "AAA", 10)
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {buyCardinalFor("O1", "HUG", 11)}})
	if got := electionRejections(resolution.Events)["O1"]; got != "insufficient_resources" {
		t.Fatalf("reason = %q, want insufficient_resources", got)
	}
}

// A failed bid leaves its R to the other orders, while a winning bid is paid
// before them.
func TestCardinalBidReservesFundsOnlyWhenWon(t *testing.T) {
	troop := func(id models.OrderID) models.WinterOrder {
		return models.WinterOrder{ID: id, Type: models.WinterOrderTypeRecruitTroop, TerritoryID: "AAA"}
	}
	run := func(p2Bid int) map[models.OrderID]string {
		state := bidState(t)
		setTerritoryResources(state, "AAA", 11)
		sheets := map[models.PlayerID][]models.WinterOrder{"P1": {buyCardinalFor("O1", "HUG", 10), troop("O2"), troop("O4")}}
		if p2Bid > 0 {
			sheets["P2"] = []models.WinterOrder{buyCardinalFor("O3", "LEO", p2Bid)}
		}
		resolution := resolveElectionSheets(t, state, sheets)
		return electionRejections(resolution.Events)
	}
	if reasons := run(0); reasons["O4"] != "insufficient_resources" {
		t.Fatalf("a won bid must be paid before the troops: rejections = %#v", reasons)
	}
	if reasons := run(10); reasons["O1"] != "cardinal_bid_tied" || reasons["O4"] != "" || reasons["O2"] != "" {
		t.Fatalf("a tied bid must free its R for the troops: rejections = %#v", reasons)
	}
}

// threeBidderState gives each of the three players a bishop (HUG, LEO, ABE) and
// 20 R in their own territory; the purchase cap is 1 place.
func threeBidderState(t *testing.T) *models.GameState {
	t.Helper()
	state := bidState(t)
	state.Regions = []models.Region{
		{ID: "R1", Name: "Ros", Seed: "AAA", Territories: []models.TerritoryID{"AAA", "BBB"}},
		{ID: "R2", Name: "Woo", Seed: "CCC", Territories: []models.TerritoryID{"CCC"}},
		{ID: "R3", Name: "Elm", Seed: "DDD", Territories: []models.TerritoryID{"DDD"}},
	}
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}, {Region: "R3", Noble: "N3"}}
	setTerritoryResources(state, "DDD", 20)
	return state
}

func resolveThreeBids(t *testing.T, p1, p2, p3 int) Resolution {
	t.Helper()
	return resolveElectionSheets(t, threeBidderState(t), map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinalFor("O1", "HUG", p1)},
		"P2": {buyCardinalFor("O2", "LEO", p2)},
		"P3": {buyCardinalFor("O3", "ABE", p3)},
	})
}

func TestCardinalBidTieAboveAThirdBidWinsNothing(t *testing.T) {
	resolution := resolveThreeBids(t, 12, 12, 9)
	if len(resolution.State.Cardinals) != 0 {
		t.Fatalf("cardinals = %v, want none", resolution.State.Cardinals)
	}
	if purchases := eventsOfType(resolution.Events, EventTypeCardinalPurchase); len(purchases) != 0 {
		t.Fatalf("purchases = %#v, want none", purchases)
	}
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "cardinal_bid_tied" || reasons["O2"] != "cardinal_bid_tied" || reasons["O3"] != "cardinal_outbid" {
		t.Fatalf("reasons = %#v", reasons)
	}
}

func TestCardinalBidTieBelowAThirdBidLetsTheThirdWin(t *testing.T) {
	resolution := resolveThreeBids(t, 9, 9, 12)
	if !resolution.State.IsCardinal("N3") || len(resolution.State.Cardinals) != 1 {
		t.Fatalf("cardinals = %v, want only N3", resolution.State.Cardinals)
	}
	purchases := eventsOfType(resolution.Events, EventTypeCardinalPurchase)
	if len(purchases) != 1 || purchases[0].OwnerID != "P3" || purchases[0].ResourceSpent != 12 {
		t.Fatalf("purchases = %#v, want P3 paying 12", purchases)
	}
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "cardinal_outbid" || reasons["O2"] != "cardinal_outbid" || len(reasons) != 2 {
		t.Fatalf("reasons = %#v", reasons)
	}
}

// Both players spend their whole stock on the bid plus extra troops. The loser
// keeps the R of its bid and recruits for that amount; the winner, who paid its
// bid first, cannot recruit.
func TestCardinalBidLoserSpendsItsBidElsewhereWinnerCannot(t *testing.T) {
	state := bidState(t)
	for territoryID, stock := range map[models.TerritoryID]int{"AAA": 12, "CCC": 9} {
		setTerritoryResources(state, territoryID, stock)
	}
	troops := func(prefix string, territoryID models.TerritoryID, count int) []models.WinterOrder {
		orders := make([]models.WinterOrder, 0, count)
		for i := range count {
			orders = append(orders, models.WinterOrder{ID: models.OrderID(fmt.Sprintf("%s%d", prefix, i)), Type: models.WinterOrderTypeRecruitTroop, TerritoryID: territoryID})
		}
		return orders
	}
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": append([]models.WinterOrder{buyCardinalFor("B1", "HUG", 12)}, troops("W", "AAA", 3)...),
		"P2": append([]models.WinterOrder{buyCardinalFor("B2", "LEO", 9)}, troops("L", "CCC", 9)...),
	})
	if !resolution.State.IsCardinal("N1") || resolution.State.IsCardinal("N2") {
		t.Fatalf("cardinals = %v, want only N1", resolution.State.Cardinals)
	}
	reasons := electionRejections(resolution.Events)
	for _, id := range []models.OrderID{"W0", "W1", "W2"} {
		if reasons[id] != "insufficient_resources" {
			t.Errorf("winner order %s: reason = %q, want insufficient_resources", id, reasons[id])
		}
	}
	if reasons["B2"] != "cardinal_outbid" {
		t.Errorf("loser bid: reason = %q, want cardinal_outbid", reasons["B2"])
	}
	for i := range 9 {
		if id := models.OrderID(fmt.Sprintf("L%d", i)); reasons[id] != "" {
			t.Errorf("loser order %s rejected: %q", id, reasons[id])
		}
	}
}

func TestBuyCardinalOnOpponentBishop(t *testing.T) {
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {buyCardinal("O1", "LEO")}})
	if reasons := electionRejections(resolution.Events); len(reasons) != 0 {
		t.Fatalf("rejections = %#v", reasons)
	}
	if !resolution.State.IsCardinal("N2") {
		t.Fatalf("cardinals = %v, want the opponent bishop N2", resolution.State.Cardinals)
	}
	if spent := eventsOfType(resolution.Events, EventTypeCardinalPurchase); len(spent) != 1 || spent[0].OwnerID != "P1" {
		t.Fatalf("P1 must pay: %#v", spent)
	}
}

func TestBuyableCardinalsIncludeOpponentBishops(t *testing.T) {
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	for _, viewer := range []models.PlayerID{"P1", "P2", "P3"} {
		aids := ForecastWinterAids(state, testBalance(), viewer)
		if aids == nil {
			t.Fatalf("%s: aids = nil in winter", viewer)
		}
		got := slices.Clone(aids.BuyableCardinals)
		slices.Sort(got)
		if !slices.Equal(got, []models.NobleCode{"HUG", "LEO"}) {
			t.Errorf("%s: buyable cardinals = %v, want every bishop", viewer, got)
		}
	}
}

func TestCardinalBidsOnSameBishopHighestWins(t *testing.T) {
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	setTerritoryResources(state, "CCC", 20)
	// P1 files first with the lower bid; the higher bid of P2 must still win.
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinalFor("O1", "LEO", 8)},
		"P2": {buyCardinalFor("O2", "LEO", 12)},
	})
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "already_cardinal" || len(reasons) != 1 {
		t.Fatalf("rejections = %#v, want only the lower bid rejected", reasons)
	}
	purchases := eventsOfType(resolution.Events, EventTypeCardinalPurchase)
	if len(purchases) != 1 || purchases[0].OwnerID != "P2" || purchases[0].ResourceSpent != 12 {
		t.Fatalf("purchases = %#v, want P2 paying 12", purchases)
	}
}

func TestCardinalBidsOnSameBishopTie(t *testing.T) {
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	setTerritoryResources(state, "CCC", 20)
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinalFor("O1", "LEO", 10)},
		"P2": {buyCardinalFor("O2", "LEO", 10)},
	})
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "cardinal_bid_tied" || reasons["O2"] != "cardinal_bid_tied" || len(reasons) != 2 {
		t.Fatalf("rejections = %#v, want both tied", reasons)
	}
	if len(eventsOfType(resolution.Events, EventTypeCardinalPurchase)) != 0 {
		t.Fatalf("a tied bid pays nothing")
	}
}

func TestWonBidBeatsCardOnTheSameBishop(t *testing.T) {
	state := cardinalTestState(t)
	state.Bishops = []models.Bishop{{Region: "R1", Noble: "N1"}, {Region: "R2", Noble: "N2"}}
	setTerritoryResources(state, "CCC", 20)
	giveCardinalCard(state, "P2")
	resolution := resolveElectionSheets(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {buyCardinal("O1", "LEO")},
		"P2": {cardinalCardOrder("O2", "LEO")},
	})
	// The bids are ranked before the other management orders: the card finds
	// the bishop already promoted and stays in hand.
	reasons := electionRejections(resolution.Events)
	if reasons["O2"] != "already_cardinal" || len(reasons) != 1 {
		t.Fatalf("rejections = %#v, want only the card rejected", reasons)
	}
	if !resolution.State.IsCardinal("N2") || len(resolution.State.NobleDeck.Hands["P2"]) != 1 {
		t.Fatalf("N2 must be promoted by the bid and the card kept: %v", resolution.State.Cardinals)
	}
}
