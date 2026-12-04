package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func ladyState(t *testing.T, dignity models.Dignity) *models.GameState {
	t.Helper()
	state := deckOrdersState(t)
	addNoble(state, "N1", "ELE", "P1", "AAA")
	state.Nobles[0].Sex = models.SexFemale
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindDignity, Code: dignity.Effect().CardCode, Dignity: dignity})
	state.NobleDeck.NamePool = []models.NobleName{
		{Code: "MAH", Name: "Mahaut", Sex: models.SexFemale},
		{Code: "GUI", Name: "Guillaume", Sex: models.SexMale},
	}
	return state
}

func playDignity(code string) models.WinterOrder {
	return models.WinterOrder{ID: "O1", Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: code}
}

func TestLadyDignityIsRejectedOnMenAndMarriedLadies(t *testing.T) {
	state := ladyState(t, models.DignityDArc)
	addNoble(state, "N2", "GUY", "P1", "AAA")
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindDignity, Code: "ARC", Dignity: models.DignityDArc})
	addNoble(state, "N3", "HUG", "P2", "AAA")
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}}
	state.Nobles[2].Sex = models.SexMale
	validateTestState(t, state)
	orders := []models.WinterOrder{
		{ID: "O1", Type: models.WinterOrderTypeDignity, NobleCode: "GUY", CardCode: "ARC"},
		{ID: "O2", Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: "ARC"},
	}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": orders})
	reasons := rejectionReasons(resolution.Events)
	if len(reasons) != 2 || reasons[0] != "dignity_female_only" || reasons[1] != "noble_married" {
		t.Errorf("rejections = %v, want dignity_female_only then noble_married", reasons)
	}
	if len(resolution.State.NobleDeck.Played) != 0 {
		t.Error("a rejected dignity card was consumed")
	}
}

func TestBlockedDignityForbidsMarriageButFreeOneDoesNot(t *testing.T) {
	for dignity, wantRejected := range map[models.Dignity]bool{models.DignityDArc: true, models.DignityAstrologer: false} {
		state := deckOrdersState(t)
		addNoble(state, "N1", "ELE", "P1", "AAA")
		addNoble(state, "N2", "GUY", "P2", "AAA")
		state.Nobles[0].Sex = models.SexFemale
		state.Nobles[0].Dignities = []models.Dignity{dignity}
		resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{
			"P1": {{ID: "O1", Type: models.WinterOrderTypeMarriage, NobleCode: "ELE", SpouseCode: "GUY"}},
			"P2": {{ID: "O1", Type: models.WinterOrderTypeMarriage, NobleCode: "GUY", SpouseCode: "ELE"}},
		})
		married := len(resolution.State.Marriages) == 1
		if married == wantRejected {
			t.Errorf("%s: married = %v, want %v", dignity, married, !wantRejected)
		}
	}
}

// eonRecruitState gives P1 the lady card ELE and the Éon card, with a castle
// to recruit on and a pool holding one free male name.
func eonRecruitState(t *testing.T) *models.GameState {
	t.Helper()
	state := deckOrdersState(t)
	giveNobleCard(state, "P1", "ELE", "Eleonore", models.SexFemale)
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindDignity, Code: models.DignityEonCardCode, Dignity: models.DignityChevalierDEon})
	state.NobleDeck.NamePool = []models.NobleName{
		{Code: "MAH", Name: "Mahaut", Sex: models.SexFemale},
		{Code: "GUI", Name: "Guillaume", Sex: models.SexMale},
	}
	return state
}

func recruitEon(cardCode string) models.WinterOrder {
	return models.WinterOrder{ID: "O1", Type: models.WinterOrderTypeRecruitNoble, CardCode: cardCode, TerritoryID: "AAA", Eon: true}
}

func TestEonRecruitAppearsAsAMaleNobleAndKeepsTheLadySecret(t *testing.T) {
	state := eonRecruitState(t)
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {recruitEon("ELE")}})
	if reasons := rejectionReasons(resolution.Events); len(reasons) != 0 {
		t.Fatalf("rejections = %v, want none", reasons)
	}
	if len(resolution.State.Nobles) != 1 {
		t.Fatalf("nobles = %+v, want one recruit", resolution.State.Nobles)
	}
	noble := resolution.State.Nobles[0]
	if noble.Sex != models.SexMale || noble.Code != "GUI" || noble.Name != "Guillaume de Aaa" || !noble.Has(models.DignityChevalierDEon) {
		t.Errorf("noble = %+v, want the male identity taken from the pool", noble)
	}
	if noble.SecretCode != "ELE" || noble.SecretName != "Eleonore de Aaa" || noble.SecretSex != models.SexFemale {
		t.Errorf("noble = %+v, want the lady's identity kept as a secret", noble)
	}
	deck := resolution.State.NobleDeck
	if len(deck.NamePool) != 1 || deck.NamePool[0].Code != "MAH" {
		t.Errorf("pool = %v, want the male name taken out", deck.NamePool)
	}
	if len(deck.Hands["P1"]) != 0 || len(deck.Played) != 2 {
		t.Errorf("hand = %v, played = %v, want both cards played on the noble", deck.Hands["P1"], deck.Played)
	}
	if !noble.Sex.CanHoldReligiousOrRoyalTitle() {
		t.Error("the Éon should hold the prerogatives of a man")
	}
	validateTestState(t, resolution.State)
}

// The male identity of an Éon is a card of the deck that was set aside: it
// lies on the noble like any card played on it, and the name pool is left as it
// was.
func TestEonRecruitTakesHerMaleIdentityFromTheReserve(t *testing.T) {
	state := eonRecruitState(t)
	state.NobleDeck.Cards = append(state.NobleDeck.Cards, models.NobleCard{ID: "K90", Kind: models.NobleCardKindNoble, Code: "GUY", Name: "Guy", Sex: models.SexMale})
	state.NobleDeck.Reserve = []models.NobleCardID{"K90"}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {recruitEon("ELE")}})
	noble := resolution.State.Nobles[0]
	if noble.Sex != models.SexMale || noble.Code != "GUY" || noble.Name != "Guy de Aaa" || noble.SecretCode != "ELE" {
		t.Errorf("noble = %+v, want the identity of the reserved card and the lady kept as a secret", noble)
	}
	deck := resolution.State.NobleDeck
	if len(deck.Reserve) != 0 || len(deck.NamePool) != 2 {
		t.Errorf("reserve = %v, pool = %v, want the card out of the reserve and the pool untouched", deck.Reserve, deck.NamePool)
	}
	if !slices.Contains(deck.Played, models.NobleCardPlay{Card: "K90", Noble: "N1"}) || len(deck.Played) != 3 {
		t.Errorf("played = %v, want the reserved card on the noble with the two played cards", deck.Played)
	}
	validateTestState(t, resolution.State)
}

// The public recruit event shows the male noble alone; the owner gets one
// private event naming the lady, and no dignity event is emitted.
func TestEonRecruitEventsRevealTheLadyToItsOwnerOnly(t *testing.T) {
	state := eonRecruitState(t)
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {recruitEon("ELE")}})
	recruits := eventsOfType(resolution.Events, EventTypeRecruit)
	if len(recruits) != 1 || recruits[0].NobleCode != "GUI" || recruits[0].NobleName != "Sieur Guillaume de Aaa" || recruits[0].Dignity != "" {
		t.Fatalf("recruit events = %+v, want the male noble only", recruits)
	}
	if dignities := eventsOfType(resolution.Events, EventTypeDignity); len(dignities) != 0 {
		t.Errorf("dignity events = %+v, want none", dignities)
	}
	identities := eventsOfType(resolution.Events, EventTypeEonIdentity)
	if len(identities) != 1 {
		t.Fatalf("identity events = %+v, want one", identities)
	}
	identity := identities[0]
	if identity.OwnerID != "P1" || identity.NobleCode != "GUI" || identity.NobleName != "Sieur Guillaume de Aaa" ||
		identity.SecretCode != "ELE" || identity.SecretName != "Eleonore de Aaa" {
		t.Errorf("identity event = %+v, want the lady revealed behind the male noble to P1", identity)
	}
	if identity.WinterOrder == nil || !identity.WinterOrder.Eon || identity.WinterOrder.CardCode != "ELE" {
		t.Errorf("identity order = %+v, want the Éon recruitment order for the report subtitle", identity.WinterOrder)
	}
	for _, event := range resolution.Events {
		if event.Type != EventTypeEonIdentity && (event.NobleName == "Eleonore de Aaa" || event.NobleCode == "ELE" || event.SecretName != "") {
			t.Errorf("event %+v leaks the lady", event)
		}
	}
}

func TestEonRecruitRejections(t *testing.T) {
	cases := map[string]struct {
		prepare func(*models.GameState)
		card    string
		want    string
	}{
		"male card": {
			prepare: func(state *models.GameState) { giveNobleCard(state, "P1", "GUY", "Guy", models.SexMale) },
			card:    "GUY", want: "dignity_female_only",
		},
		"no Éon card": {
			prepare: func(state *models.GameState) {
				state.NobleDeck.Hands["P1"] = state.NobleDeck.Hands["P1"][:1]
				state.NobleDeck.Cards = state.NobleDeck.Cards[:1]
			},
			card: "ELE", want: "card_not_in_hand",
		},
		"no free male name": {
			prepare: func(state *models.GameState) { state.NobleDeck.NamePool = state.NobleDeck.NamePool[:1] },
			card:    "ELE", want: "no_free_name",
		},
		"lady not in hand": {
			prepare: func(*models.GameState) {},
			card:    "XYZ", want: "card_not_in_hand",
		},
	}
	for name, test := range cases {
		state := eonRecruitState(t)
		test.prepare(state)
		resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {recruitEon(test.card)}})
		if reasons := rejectionReasons(resolution.Events); len(reasons) != 1 || reasons[0] != test.want {
			t.Errorf("%s: rejections = %v, want %s", name, reasons, test.want)
		}
		if len(resolution.State.Nobles) != 0 || len(resolution.State.NobleDeck.Played) != 0 {
			t.Errorf("%s: a rejected recruit consumed cards or created a noble", name)
		}
	}
}

func TestEonCardCannotBePlayedOnAPlacedNoble(t *testing.T) {
	state := ladyState(t, models.DignityChevalierDEon)
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {playDignity("EON")}})
	if reasons := rejectionReasons(resolution.Events); len(reasons) != 1 || reasons[0] != "eon_only_at_recruitment" {
		t.Errorf("rejections = %v, want eon_only_at_recruitment", reasons)
	}
	if noble := resolution.State.Nobles[0]; noble.Code != "ELE" || noble.Sex != models.SexFemale || len(noble.Dignities) != 0 {
		t.Errorf("noble = %+v, want the lady untouched", noble)
	}
}

// When the Éon dies, her two noble cards leave and the replacement of the
// reserved one goes back to the reserve, never to the discard pile.
func TestDeadEonLeavesANewCardInTheReserve(t *testing.T) {
	state := eonRecruitState(t)
	state.NobleDeck.Cards = append(state.NobleDeck.Cards, models.NobleCard{ID: "K90", Kind: models.NobleCardKindNoble, Code: "GUY", Name: "Guy", Sex: models.SexMale})
	state.NobleDeck.Reserve = []models.NobleCardID{"K90"}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {recruitEon("ELE")}})
	ctx := newResolutionContext(resolution.State, testBalance())
	ctx.releaseNobleCards(ctx.state.Nobles[0])
	deck := ctx.state.NobleDeck
	if len(deck.Reserve) != 1 || len(deck.Discard) != 2 {
		t.Fatalf("reserve = %v, discard = %v, want one new card in the reserve and the dignity card and the lady's replacement in the discard pile", deck.Reserve, deck.Discard)
	}
	card, _ := deck.Card(deck.Reserve[0])
	if card.Sex != models.SexMale || card.Code != "GUI" {
		t.Errorf("reserved card = %+v, want a new male card from the pool", card)
	}
	if _, found := deck.Card("K90"); found {
		t.Error("the card of the dead Éon is still in the deck")
	}
}

func TestDArcAddsForceOnTopOfCommandBonus(t *testing.T) {
	state := testState(t,
		[]models.Territory{territory("AAA", "AAA", "BBB"), territory("BBB", "BBB", "AAA")},
		[]models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 1}})
	addNoble(state, "N1", "ELE", "P1", "AAA")
	state.Nobles[0].Sex = models.SexFemale
	state.Nobles[0].Dignities = []models.Dignity{models.DignityDArc}
	ctx := newResolutionContext(state, testBalance())
	if got := nobleCommandBonus(ctx, state.Armies[0]); got != 2 {
		t.Errorf("bonus = %d, want 2 (command bonus and D'Arc)", got)
	}
	state.Nobles[0].Status = models.NobleStatusDungeon
	ctx = newResolutionContext(state, testBalance())
	if got := nobleCommandBonus(ctx, state.Armies[0]); got != 0 {
		t.Errorf("prisoner bonus = %d, want 0", got)
	}
}

func TestHerbalistProtectsFromPlageOnItsCellAndNeighbours(t *testing.T) {
	state := effectTestState()
	state.Armies = []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 5}, {ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 5}}
	state.TerritoryStates["AAA"] = models.TerritoryState{Army: armyPointer("A1")}
	state.TerritoryStates["BBB"] = models.TerritoryState{Army: armyPointer("A2")}
	addNoble(state, "N1", "ELE", "P1", "BBB")
	state.Nobles[0].Sex = models.SexFemale
	state.Nobles[0].Dignities = []models.Dignity{models.DignityHerbalist}
	setCurrentCalamity(state, models.CardKindPlague, "AAA")
	balance := testBalance()
	balance.SpecialOrders.Effects.PlagueArmyDivisor = 2
	balance.SpecialOrders.Effects.PlagueNobleMortalityPercentage = 100
	ctx := newResolutionContext(state, balance)
	resolveSeasonEffects(ctx)
	if got := ctx.armiesByID["A1"].Size; got != 5 {
		t.Errorf("adjacent protected army = %d, want 5", got)
	}
	if got := ctx.armiesByID["A2"].Size; got == 5 {
		t.Errorf("rival army = %d, want it hit by the plague", got)
	}
	if len(ctx.state.Nobles) != 1 {
		t.Error("the herbalist died of plague")
	}
}

func TestHerbalistSparesRationsAndPoisonerBurdensRivals(t *testing.T) {
	state := effectTestState()
	state.Armies = []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "AAA", Size: 3}, {ID: "A2", OwnerID: "P2", TerritoryID: "BBB", Size: 1}}
	state.TerritoryStates["AAA"] = models.TerritoryState{Army: armyPointer("A1")}
	state.TerritoryStates["BBB"] = models.TerritoryState{Army: armyPointer("A2")}
	base := armyCost(3, testBalance().CostBase)
	addNoble(state, "N1", "ELE", "P1", "AAA")
	state.Nobles[0].Sex = models.SexFemale
	state.Nobles[0].Dignities = []models.Dignity{models.DignityHerbalist}
	ctx := newResolutionContext(state, testBalance())
	if got := armyDemand(ctx, state.Armies[0]); got != base-2 {
		t.Errorf("demand = %d, want %d", got, base-2)
	}
	state.Nobles[0].Status = models.NobleStatusDungeon
	ctx = newResolutionContext(state, testBalance())
	if got := armyDemand(ctx, state.Armies[0]); got != base {
		t.Errorf("prisoner herbalist demand = %d, want %d", got, base)
	}
	// A hostage herbalist keeps her bonus and passes it to her holder.
	state.Nobles[0].Status = models.NobleStatusHostage
	state.Nobles[0].LocationID = "BBB"
	ctx = newResolutionContext(state, testBalance())
	if got := armyDemand(ctx, state.Armies[1]); got != 0 {
		t.Errorf("holder demand = %d, want 0 (cost 1 spared)", got)
	}
	// The poisoner burdens every rival army of her region, not her owner's.
	state.Nobles[0].Status = models.NobleStatusFree
	state.Nobles[0].LocationID = "AAA"
	state.Nobles[0].Dignities = []models.Dignity{models.DignityPoisoner}
	ctx = newResolutionContext(state, testBalance())
	if got := armyDemand(ctx, state.Armies[0]); got != base {
		t.Errorf("owner demand = %d, want %d", got, base)
	}
	if got := armyDemand(ctx, state.Armies[1]); got != 2 {
		t.Errorf("rival demand = %d, want 2", got)
	}
}

func TestAstrologerStrikesTheFirstForecastCalamityOfAKind(t *testing.T) {
	state := deckOrdersState(t)
	addNoble(state, "N1", "ELE", "P1", "AAA")
	state.Nobles[0].Sex = models.SexFemale
	state.Nobles[0].Dignities = []models.Dignity{models.DignityAstrologer}
	var pile []models.SpecialCardID
	var cards []models.SpecialCard
	// Forecast: a, c, d, e; the only bad weather (g) is beyond the four.
	for index, kind := range []models.CardKind{models.CardKindPlague, models.CardKindFairWeather, models.CardKindFamine, models.CardKindFamine, models.CardKindPlague, models.CardKindFamine, models.CardKindBadWeather} {
		id := models.SpecialCardID(string(rune('a' + index)))
		cards = append(cards, models.SpecialCard{ID: id, Kind: kind})
		pile = append(pile, id)
	}
	for index := 0; index < 8; index++ {
		id := models.SpecialCardID("z" + string(rune('a'+index)))
		cards = append(cards, models.SpecialCard{ID: id, Kind: models.CardKindFairWeather})
		pile = append(pile, id)
	}
	state.SpecialDeck = &models.SpecialDeck{Cards: cards, DrawPile: pile, Discard: []models.SpecialCardID{}, Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {}, "P2": {}}}
	strike := func(id models.OrderID, kind models.CardKind) models.WinterOrder {
		return models.WinterOrder{ID: id, Type: models.WinterOrderTypeRitual, Dignity: models.DignityAstrologer, NobleCode: "ELE", Calamity: kind}
	}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{
		"P1": {strike("O1", models.CardKindFamine), strike("O2", models.CardKindBadWeather)},
	})
	reasons := rejectionReasons(resolution.Events)
	if len(reasons) != 1 || reasons[0] != "calamity_not_forecast" {
		t.Errorf("rejections = %v, want the kind outside the forecast refused", reasons)
	}
	deck := resolution.State.SpecialDeck
	if len(deck.Discard) == 0 || deck.Discard[0] != "c" {
		t.Errorf("discard = %v, want the first forecast famine (c) struck", deck.Discard)
	}
	if outcome := eventsOfType(resolution.Events, EventTypeRitual); len(outcome) != 1 || outcome[0].Reason != "succeeded" || outcome[0].CardKind != models.CardKindFamine {
		t.Errorf("ritual events = %+v, want one success on the famine", outcome)
	}
	// A captor profits from the forecast but cannot strike calamities.
	state.Nobles[0].Status = models.NobleStatusHostage
	other := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P2": {strike("O1", models.CardKindFamine)}})
	if reasons := rejectionReasons(other.Events); len(reasons) != 1 || reasons[0] != "noble_not_astrologer" {
		t.Errorf("captor strike rejections = %v", reasons)
	}
}

func TestFreeDignityMayBePlayedOnAMarriedLadyButNotABlockedOne(t *testing.T) {
	state := ladyState(t, models.DignityAstrologer)
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindDignity, Code: "ARC", Dignity: models.DignityDArc})
	addNoble(state, "N3", "HUG", "P2", "AAA")
	state.Marriages = []models.Marriage{{NobleA: "N1", NobleB: "N3", Turn: 1}}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {
		{ID: "O1", Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: "AST"},
		{ID: "O2", Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: "ARC"},
	}})
	if reasons := rejectionReasons(resolution.Events); len(reasons) != 1 || reasons[0] != "noble_married" {
		t.Errorf("rejections = %v, want only the blocked dignity refused", reasons)
	}
	if !resolution.State.Nobles[0].Has(models.DignityAstrologer) {
		t.Error("the astrologer dignity was not conferred on the married lady")
	}
}

func TestAbbessNeedsARegionSeed(t *testing.T) {
	state := ladyState(t, models.DignityAbbess)
	state.Regions = []models.Region{{ID: "R1", Seed: "AAA", Territories: []models.TerritoryID{"AAA"}}}
	play := func(id models.OrderID, region models.TerritoryID) models.WinterOrder {
		return models.WinterOrder{ID: id, Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: "ABB", TerritoryID: region}
	}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {play("O1", ""), play("O2", "BBB"), play("O3", "AAA")}})
	if reasons := rejectionReasons(resolution.Events); len(reasons) != 2 || reasons[0] != "dignity_region_required" || reasons[1] != "dignity_region_unknown" {
		t.Errorf("rejections = %v", reasons)
	}
	if noble := resolution.State.Nobles[0]; noble.AbbeyRegion != "AAA" || !noble.Has(models.DignityAbbess) {
		t.Errorf("noble = %+v, want an abbess of AAA", noble)
	}
}

func TestDignityCanTargetANobleRecruitedEarlierInTheSameSheet(t *testing.T) {
	state := deckOrdersState(t)
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindNoble, Code: "MAH", Name: "Mahaut", Sex: models.SexFemale})
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindDignity, Code: "ARC", Dignity: models.DignityDArc})
	validateTestState(t, state)

	text := "R N MAH AAA\nD N MAH ARC"
	parsed, parseErrors := orders.ParseWinterOrders(text, state)
	if len(parseErrors) != 0 {
		t.Fatalf("ParseWinterOrders(%q) = %v, want the recruited noble to be targetable", text, parseErrors)
	}
	if _, parseErrors := orders.ParseWinterOrders("D N MAH ARC\nR N MAH AAA", state); len(parseErrors) == 0 {
		t.Error("a dignity before the recruit was accepted")
	}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": parsed})
	if reasons := rejectionReasons(resolution.Events); len(reasons) != 0 {
		t.Fatalf("rejections = %v, want none", reasons)
	}
	found := false
	for _, noble := range resolution.State.Nobles {
		if noble.Code == "MAH" {
			found = noble.Has(models.DignityDArc)
		}
	}
	if !found {
		t.Error("the recruited noble did not receive the dignity")
	}
}

func TestHiddenDignityIsPlayedOnOwnLadiesOnly(t *testing.T) {
	state := ladyState(t, models.DignityWitch)
	addNoble(state, "N3", "MAB", "P2", "AAA")
	state.Nobles[len(state.Nobles)-1].Sex = models.SexFemale
	state.Nobles[len(state.Nobles)-1].Dignities = []models.Dignity{models.DignityPoisoner}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {
		{ID: "O1", Type: models.WinterOrderTypeDignity, NobleCode: "MAB", CardCode: "SOR"},
	}})
	if reasons := rejectionReasons(resolution.Events); len(reasons) != 1 || reasons[0] != "dignity_hidden_own_only" {
		t.Errorf("rejections = %v, want dignity_hidden_own_only whether or not the lady hides one", reasons)
	}
}

func TestALadyCarriesOneVisibleAndOneHiddenDignity(t *testing.T) {
	state := ladyState(t, models.DignityWitch)
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindDignity, Code: "EMP", Dignity: models.DignityPoisoner})
	giveCard(state, "P1", models.NobleCard{Kind: models.NobleCardKindDignity, Code: "CTL", Dignity: models.DignityCastellan})
	state.Nobles[0].Dignities = []models.Dignity{models.DignityAstrologer}
	resolution := resolveNobleDeckWinter(t, state, map[models.PlayerID][]models.WinterOrder{"P1": {
		{ID: "O1", Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: "SOR"},
		{ID: "O2", Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: "EMP"},
		{ID: "O3", Type: models.WinterOrderTypeDignity, NobleCode: "ELE", CardCode: "CTL"},
	}})
	reasons := electionRejections(resolution.Events)
	if reasons["O1"] != "" || reasons["O2"] != "dignity_exclusive" || reasons["O3"] != "dignity_exclusive" {
		t.Errorf("rejections = %v, want the witch accepted next to the astrologer, then a second hidden and a second visible refused", reasons)
	}
	got := resolution.State.Nobles[0].Dignities
	if len(got) != 2 || got[0] != models.DignityAstrologer || got[1] != models.DignityWitch {
		t.Errorf("dignities = %v, want astrologer and witch", got)
	}
}
