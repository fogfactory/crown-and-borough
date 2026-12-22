package assetgen

import (
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestLoadSpecialOrdersBalance(t *testing.T) {
	dir := t.TempDir()
	writeAssets(t, dir, "", "")
	writeBalance(t, dir, validBalance)
	balance, err := LoadBalance(dir)
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	if balance.SpecialOrders.HandLimit != 4 || balance.SpecialOrders.DrawOrdersLimit != 2 || balance.SpecialOrders.DeckSize(2) != 31 {
		t.Fatalf("special order limits = %#v", balance.SpecialOrders)
	}
	if balance.SpecialOrders.EmbassyTokensPerYear != 1 || balance.SpecialOrders.EmbassyTokenCap != 2 {
		t.Fatalf("embassy tokens = %#v", balance.SpecialOrders)
	}
	if balance.SpecialOrders.CalamitySlotsFor(2) != 2 || balance.SpecialOrders.CalamityWeights[models.CardKindPlague] != 1 {
		t.Fatalf("special order weights/slots = %#v", balance.SpecialOrders)
	}
}

func TestLoadSpecialOrdersBalanceRejectsInvalidValues(t *testing.T) {
	cases := []struct {
		name string
		edit func(string) string
		want string
	}{
		{name: "missing cards per slot", edit: func(value string) string {
			return strings.Replace(value, "  calamity_cards_per_slot: 4.5\n", "", 1)
		}, want: "special_orders.calamity_cards_per_slot"},
		{name: "missing embassy tokens per year", edit: func(value string) string {
			return strings.Replace(value, "  embassy_tokens_per_year: 1\n", "", 1)
		}, want: "special_orders.embassy_tokens_per_year"},
		{name: "embassy cap below the yearly amount", edit: func(value string) string {
			return strings.Replace(value, "embassy_token_cap: 2", "embassy_token_cap: 0", 1)
		}, want: "embassy_token_cap"},
		{name: "zero cards per slot", edit: func(value string) string {
			return strings.Replace(value, "calamity_cards_per_slot: 4.5", "calamity_cards_per_slot: 0", 1)
		}, want: "calamity_cards_per_slot"},
		{name: "odds of 100 percent", edit: func(value string) string {
			return strings.Replace(value, "calamity_odds_percent: 62", "calamity_odds_percent: 100", 1)
		}, want: "calamity_odds_percent"},
		{name: "odds no deck can give", edit: func(value string) string {
			return strings.Replace(value, "calamity_odds_percent: 62", "calamity_odds_percent: 99", 1)
		}, want: "no bonus card count gives"},
		{name: "zero slot region ratio", edit: func(value string) string {
			return strings.Replace(value, "calamity_slot_region_ratio: 2", "calamity_slot_region_ratio: 0", 1)
		}, want: "calamity_slot_region_ratio"},
		{name: "negative weight", edit: func(value string) string { return strings.Replace(value, "    plague: 1", "    plague: -1", 1) }, want: "must be >= 0"},
		{name: "zero weights", edit: func(value string) string {
			return strings.Replace(value, "    plague: 1\n    bad_weather: 6\n    famine: 6", "    plague: 0\n    bad_weather: 0\n    famine: 0", 1)
		}, want: "must not all be zero"},
		{name: "invalid revolt bounds", edit: func(value string) string {
			return strings.Replace(value, "revolt_army_min_size: 1\n    revolt_army_max_size: 3", "revolt_army_min_size: 4\n    revolt_army_max_size: 3", 1)
		}, want: "minimum exceeds maximum"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			writeAssets(t, dir, "", "")
			writeBalance(t, dir, test.edit(validBalance))
			if _, err := LoadBalance(dir); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("LoadBalance error = %v, want %q", err, test.want)
			}
		})
	}
}

func TestWeightedCountsUsesLargestRemaindersInCanonicalOrder(t *testing.T) {
	canonical := []models.CardKind{models.CardKindPlague, models.CardKindBadWeather, models.CardKindFamine}
	counts := weightedCounts(9, map[models.CardKind]int{
		models.CardKindPlague:     1,
		models.CardKindBadWeather: 6,
		models.CardKindFamine:     6,
	}, canonical)
	want := map[models.CardKind]int{
		models.CardKindPlague:     1,
		models.CardKindBadWeather: 4,
		models.CardKindFamine:     4,
	}
	for kind, expected := range want {
		if counts[kind] != expected {
			t.Errorf("count[%q] = %d, want %d", kind, counts[kind], expected)
		}
	}
}

// A small deck still holds every kind of positive weight, even when the
// rounding would give a rare kind none; the cards come from the biggest kind.
func TestWeightedCountsKeepsEveryWeightedKind(t *testing.T) {
	canonical := []models.CardKind{models.CardKindPlague, models.CardKindBadWeather, models.CardKindFamine}
	weights := map[models.CardKind]int{models.CardKindPlague: 1, models.CardKindBadWeather: 6, models.CardKindFamine: 6}
	for total := len(canonical); total <= 12; total++ {
		counts := weightedCounts(total, weights, canonical)
		sum := 0
		for _, kind := range canonical {
			if counts[kind] < 1 {
				t.Errorf("total %d: count[%q] = %d, want at least 1", total, kind, counts[kind])
			}
			sum += counts[kind]
		}
		if sum != total {
			t.Errorf("total %d: counts sum to %d", total, sum)
		}
	}
	if counts := weightedCounts(4, weights, canonical); counts[models.CardKindPlague] != 1 || counts[models.CardKindBadWeather] != 1 || counts[models.CardKindFamine] != 2 {
		t.Errorf("4 cards = %#v, want 1 plague, 1 bad weather, 2 famine (the first biggest kind gives)", counts)
	}
	// Fewer cards than kinds: nothing is forced.
	if counts := weightedCounts(2, weights, canonical); counts[models.CardKindBadWeather]+counts[models.CardKindFamine] != 2 {
		t.Errorf("2 cards = %#v, want no plague", counts)
	}
}

// The deck grows with the table (specs/ordres-speciaux.md): 9 calamities per
// calamity slot, the bonus cards the odds of meeting a calamity allow, and a
// slot per season for at most one region out of two, the map having
// players + 1 regions.
func TestSpecialOrdersScaleWithPlayers(t *testing.T) {
	balance, err := LoadBalance("../../../assets")
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	special := balance.SpecialOrders
	for _, test := range []struct{ players, bonus, calamities, slots int }{
		{2, 24, 18, 2}, {3, 27, 18, 2}, {4, 39, 27, 3}, {6, 54, 36, 4}, {8, 69, 45, 5}, {12, 99, 63, 7},
	} {
		if got := special.BonusCardCount(test.players); got != test.bonus {
			t.Errorf("BonusCardCount(%d) = %d, want %d", test.players, got, test.bonus)
		}
		if got := special.CalamityCardCount(test.players); got != test.calamities {
			t.Errorf("CalamityCardCount(%d) = %d, want %d", test.players, got, test.calamities)
		}
		if got := special.DeckSize(test.players); got != test.bonus+test.calamities {
			t.Errorf("DeckSize(%d) = %d, want %d", test.players, got, test.bonus+test.calamities)
		}
		if got := special.CalamitySlotsFor(test.players); got != test.slots {
			t.Errorf("CalamitySlotsFor(%d) = %d, want %d", test.players, got, test.slots)
		}
	}
}

// With every hand full of bonus cards, a player who draws 2 cards meets at
// least one calamity three times in four, whatever the number of players: the
// criterion the deck sizes were chosen for.
func TestSpecialDeckCalamityOddsWithFullHands(t *testing.T) {
	balance, err := LoadBalance("../../../assets")
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	special := balance.SpecialOrders
	for players := models.MinimumGamePlayers; players <= models.MaximumGamePlayers; players++ {
		bonus := special.BonusCardCount(players) - special.HandLimit*players
		calamities := special.CalamityCardCount(players)
		if bonus < special.BonusCardsReserve {
			t.Fatalf("%d players: %d bonus cards left in the pile with full hands, want at least %d", players, bonus, special.BonusCardsReserve)
		}
		total := bonus + calamities
		noCalamity := float64(bonus*(bonus-1)) / float64(total*(total-1))
		if noCalamity > 0.25 {
			t.Errorf("%d players: P(no calamity in 2 draws) = %.2f, want <= 0.25", players, noCalamity)
		}
	}
}

// The deck sizes follow the balance: a smaller hand lets the pile hold fewer
// bonus cards, a higher ratio of regions per slot gives fewer slots and so
// fewer calamities.
func TestSpecialDeckSizesFollowTheBalance(t *testing.T) {
	balance, err := LoadBalance("../../../assets")
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	special := balance.SpecialOrders
	smallerHand := special
	smallerHand.HandLimit = special.HandLimit - 1
	if smallerHand.BonusCardCount(4) >= special.BonusCardCount(4) {
		t.Errorf("a hand of %d gives %d bonus cards, want fewer than the %d of a hand of %d",
			smallerHand.HandLimit, smallerHand.BonusCardCount(4), special.BonusCardCount(4), special.HandLimit)
	}
	fewerSlots := special
	fewerSlots.CalamitySlotRegionRatio = 3
	if fewerSlots.CalamitySlotsFor(8) >= special.CalamitySlotsFor(8) || fewerSlots.CalamityCardCount(8) >= special.CalamityCardCount(8) {
		t.Errorf("a ratio of 3 gives %d slots and %d calamities, want fewer than %d and %d",
			fewerSlots.CalamitySlotsFor(8), fewerSlots.CalamityCardCount(8), special.CalamitySlotsFor(8), special.CalamityCardCount(8))
	}
}
