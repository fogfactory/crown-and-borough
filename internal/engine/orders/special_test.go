package orders

import (
	"fmt"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestParseDeckOrdersAliasesAndComments(t *testing.T) {
	game := orderTestState()
	game.Regions = []models.Region{{ID: "ROS", Seed: "ROS", Territories: []models.TerritoryID{"ROS", "BOI"}}}
	parsed, parseErrors := ParseDeckOrders(`
		d c bt # discard
		d c ah
		p fw ros
		p RA ros
	`, game)
	if len(parseErrors) != 0 {
		t.Fatalf("ParseDeckOrders errors = %#v", parseErrors)
	}
	if len(parsed) != 4 {
		t.Fatalf("parsed = %#v, want 4 orders", parsed)
	}
	if parsed[0].Type != models.DeckOrderTypeDiscard || parsed[0].Kind != models.CardKindFairWeather {
		t.Errorf("discard = %#v", parsed[0])
	}
	if parsed[1].Kind != models.CardKindAbundantHarvest {
		t.Errorf("aliases = %#v", parsed)
	}
	if parsed[2].Type != models.DeckOrderTypePlay || parsed[2].Kind != models.CardKindFairWeather || parsed[2].RegionSeed != "ROS" {
		t.Errorf("play = %#v", parsed[2])
	}
}

func TestParseDeckOrdersSeigneurialTaxTargetsFiefCapital(t *testing.T) {
	game := orderTestState()
	game.Regions = []models.Region{{ID: "ROS", Seed: "ROS", Territories: []models.TerritoryID{"ROS", "BOI"}}}
	game.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: "BOI",
		Territories: []models.TerritoryID{"BOI", "BRU", "CHA"}, OwnerID: "P1",
	}}
	parsed, parseErrors := ParseDeckOrders("p tx boi\nP ST BOI", game)
	if len(parseErrors) != 0 {
		t.Fatalf("ParseDeckOrders errors = %#v", parseErrors)
	}
	if len(parsed) != 2 {
		t.Fatalf("parsed = %#v, want 2 orders", parsed)
	}
	for _, order := range parsed {
		if order.Type != models.DeckOrderTypePlay || order.Kind != models.CardKindSeigneurialTax || order.TargetTerritoryID != "BOI" {
			t.Errorf("order = %#v, want a tax play targeting the fief capital BOI", order)
		}
	}
	// ROS is a region seed but not a fief capital: the tax exception to
	// "TER is a region's seed village" only allows a fief capital.
	if _, parseErrors := ParseDeckOrders("P TX ROS", game); len(parseErrors) != 1 || parseErrors[0].Code != ParseCodeSpecialRegion {
		t.Fatalf("parseErrors = %#v, want one ParseCodeSpecialRegion error for a non-capital target", parseErrors)
	}
}

func TestParseDeckOrdersRejectsInvalidShapesKindsAndSeeds(t *testing.T) {
	game := orderTestState()
	game.Regions = []models.Region{{ID: "ROS", Seed: "ROS", Territories: []models.TerritoryID{"ROS", "BOI"}}}
	_, parseErrors := ParseDeckOrders("P PL ROS\nP BT XXX\nP BT ROS EXTRA\nX C BT\nP XX ROS", game)
	if len(parseErrors) != 5 {
		t.Fatalf("parseErrors = %#v, want 5 errors", parseErrors)
	}
	wantCodes := []string{ParseCodeSpecialKind, ParseCodeSpecialRegion, ParseCodeTooManyTargets, ParseCodeUnknownSymbol, ParseCodeSpecialKind}
	for index, want := range wantCodes {
		if parseErrors[index].Code != want {
			t.Errorf("error[%d].Code = %q, want %q", index, parseErrors[index].Code, want)
		}
	}
	if parsed, _ := ParseDeckOrders("P N NNN", game); parsed != nil {
		t.Fatalf("parsed P N NNN = %#v, want nil", parsed)
	}
	if parsed, parseErrors := ParseDeckOrders("R C AH", game); parsed != nil || len(parseErrors) != 1 {
		t.Fatalf("parsed R C AH = %#v/%#v, want one error", parsed, parseErrors)
	}
	if parsed, parseErrors := ParseDeckOrders("J BT ROS", game); parsed != nil || len(parseErrors) != 1 {
		t.Fatalf("parsed J BT ROS = %#v/%#v, want one error", parsed, parseErrors)
	}
	if parsed, parseErrors := ParseDeckOrders("T C", game); parsed != nil || len(parseErrors) != 1 {
		t.Fatalf("parsed T C = %#v/%#v, want one error", parsed, parseErrors)
	}
}

func TestParseDeckOrdersPreservesLineNumbersAndAtomicity(t *testing.T) {
	game := orderTestState()
	game.Regions = []models.Region{{ID: "ROS", Seed: "ROS", Territories: []models.TerritoryID{"ROS"}}}
	parsed, parseErrors := ParseDeckOrders("\n# comment\nT C\nP BT BAD\n", game)
	if parsed != nil || len(parseErrors) != 2 || parseErrors[0].Line != 3 || parseErrors[1].Line != 4 {
		t.Fatalf("parsed/errors = %#v/%#v, want nil and lines 3/4", parsed, parseErrors)
	}
}

func TestParseDeckOrdersAppeasement(t *testing.T) {
	game := orderTestState()
	parsed, parseErrors := ParseDeckOrders("p ag jea ros\nP PQ ann BOI", game)
	if len(parseErrors) != 0 {
		t.Fatalf("ParseDeckOrders errors = %#v", parseErrors)
	}
	if parsed[0].Type != models.DeckOrderTypeAppeaseRite || parsed[0].TargetNobleID != "N1" || parsed[0].TargetTerritoryID != "ROS" {
		t.Errorf("rite = %#v", parsed[0])
	}
	if parsed[1].Type != models.DeckOrderTypeAppeasePaid || parsed[1].TargetNobleID != "N2" || parsed[1].TargetTerritoryID != "BOI" {
		t.Errorf("paid = %#v", parsed[1])
	}
	for _, line := range []string{"P AP JEA", "P AP JEA ROS BOI", "P AP XXX ROS", "P AP JEA ZZZ"} {
		if _, parseErrors := ParseDeckOrders(line, game); len(parseErrors) == 0 {
			t.Errorf("%q should not parse", line)
		}
	}
}

func TestParseIssuedTaxLine(t *testing.T) {
	game := &models.GameState{
		Nobles:  []models.Noble{{ID: "N1", Code: "AAA"}},
		Regions: []models.Region{{ID: "R1", Seed: "MIL"}},
		Fiefs:   []models.Fief{{ID: "F1", CapitalTerritoryID: "MIL"}},
	}
	order, parseError := parseDeckOrderLine("P TX AAA MIL", 1, game)
	if parseError != nil {
		t.Fatalf("parseDeckOrderLine: %v", parseError)
	}
	if order.Kind != models.CardKindSeigneurialTax || order.TargetNobleID != "N1" || order.TargetTerritoryID != "MIL" {
		t.Fatalf("order = %#v, want a tax issued by N1 on MIL", order)
	}
	if _, parseError := parseDeckOrderLine("P RE AAA MIL", 1, game); parseError == nil {
		t.Fatalf("a four-field order other than the tax must be rejected")
	}
}

func TestParseTaxOnABishopricSeedRequiresTitheCode(t *testing.T) {
	game := &models.GameState{
		Nobles:  []models.Noble{{ID: "N1", Code: "AAA"}},
		Regions: []models.Region{{ID: "R1", Seed: "MIL"}},
	}
	if _, parseError := parseDeckOrderLine("P TX AAA MIL", 1, game); parseError == nil {
		t.Fatalf("P TX on a bishopric seed that is no fief capital must be rejected: the tithe is P DI")
	}
	if tithe, parseError := parseDeckOrderLine("P DI AAA MIL", 1, game); parseError != nil || !tithe.Tithe {
		t.Fatalf("P DI = %#v, %v, want a tithe", tithe, parseError)
	}
}

func TestParseTitheOnAFiefCapitalSeed(t *testing.T) {
	game := &models.GameState{
		Nobles:  []models.Noble{{ID: "N1", Code: "AAA"}},
		Regions: []models.Region{{ID: "R1", Seed: "MIL"}},
		Fiefs:   []models.Fief{{ID: "F1", CapitalTerritoryID: "MIL"}},
	}
	tax, parseError := parseDeckOrderLine("P TX AAA MIL", 1, game)
	if parseError != nil || tax.Tithe {
		t.Fatalf("P TX on a fief capital = %#v, %v, want a seigneurial tax", tax, parseError)
	}
	tithe, parseError := parseDeckOrderLine("P DI AAA MIL", 1, game)
	if parseError != nil || !tithe.Tithe {
		t.Fatalf("P DI = %#v, %v, want a tithe", tithe, parseError)
	}
	if _, parseError := parseDeckOrderLine("P DI MIL", 1, game); parseError == nil {
		t.Fatalf("a tithe without issuer must be rejected")
	}
}

func TestParsePapalTitheHasNoTarget(t *testing.T) {
	pope := models.NobleID("N1")
	game := &models.GameState{
		Pope:    &pope,
		Nobles:  []models.Noble{{ID: "N1", Code: "AAA"}, {ID: "N2", Code: "BBB"}},
		Regions: []models.Region{{ID: "R1", Seed: "MIL"}},
	}
	order, parseError := parseDeckOrderLine("P DI AAA", 1, game)
	if parseError != nil || !order.Tithe || order.TargetNobleID != "N1" || order.TargetTerritoryID != "" {
		t.Fatalf("P DI <pope> = %#v, %v, want an untargeted tithe issued by the pope", order, parseError)
	}
	if _, parseError := parseDeckOrderLine("P DI BBB", 1, game); parseError == nil {
		t.Fatal("a tithe of a cleric who is not the pope needs a bishopric")
	}
	if _, parseError := parseDeckOrderLine("P DI AAA", 1, nil); parseError == nil {
		t.Fatal("an untargeted tithe cannot be read without a game state")
	}
}

func TestParseSpecialOrdersRoutesCardOrdersAndDeckOrders(t *testing.T) {
	game := orderTestState()
	deck, cards, parseErrors := ParseSpecialOrders(`
		d c bt
		r n ele ros # recruit
		c n jea ann
		d n jea cld
		d n jea cld ros
	`, game)
	if len(parseErrors) != 0 {
		t.Fatalf("ParseSpecialOrders errors = %#v", parseErrors)
	}
	if len(deck) != 1 || deck[0].Type != models.DeckOrderTypeDiscard || deck[0].ID != "O1" {
		t.Fatalf("deck = %#v, want the discard as O1", deck)
	}
	if len(cards) != 4 {
		t.Fatalf("cards = %#v, want 4 orders", cards)
	}
	want := []models.WinterOrderType{models.WinterOrderTypeRecruitNoble, models.WinterOrderTypeClaim, models.WinterOrderTypeDignity, models.WinterOrderTypeDignity}
	for index, card := range cards {
		if card.Type != want[index] {
			t.Errorf("cards[%d].Type = %q, want %q", index, card.Type, want[index])
		}
		if wantID := models.OrderID(fmt.Sprintf("O%d", index+2)); card.ID != wantID {
			t.Errorf("cards[%d].ID = %q, want %q (one counter for the whole text)", index, card.ID, wantID)
		}
	}
}

func TestParseSpecialOrdersRecruitWithEonCard(t *testing.T) {
	_, cards, parseErrors := ParseSpecialOrders("r n ele ros eon", orderTestState())
	if len(parseErrors) != 0 || len(cards) != 1 || cards[0].Type != models.WinterOrderTypeRecruitNoble || !cards[0].Eon || cards[0].CardCode != "ELE" {
		t.Errorf("ParseSpecialOrders = %#v, %#v, want one recruit with the Éon card", cards, parseErrors)
	}
}

func TestParseSpecialOrdersRejectsMalformedCardOrders(t *testing.T) {
	game := orderTestState()
	for _, line := range []string{"R N", "R N ELE", "R N ELE ZZZ", "R N ELE ROS BOI", "R N ELE ROS EON BOI", "C N JEA", "C N JEA JEA", "C N JEA ZZZ", "D N JEA", "D N ZZZ CLD"} {
		deck, cards, parseErrors := ParseSpecialOrders("D C BT\n"+line, game)
		if len(parseErrors) != 1 || parseErrors[0].Line != 2 {
			t.Errorf("ParseSpecialOrders(%q) errors = %#v, want one error on line 2", line, parseErrors)
		}
		if deck != nil || cards != nil {
			t.Errorf("ParseSpecialOrders(%q) = %#v, %#v, want nothing on error", line, deck, cards)
		}
	}
}

func TestParseDeckOrdersLeavesCardOrdersOut(t *testing.T) {
	game := orderTestState()
	parsed, parseErrors := ParseDeckOrders("R N ELE ROS\nD C BT", game)
	if len(parseErrors) != 0 || len(parsed) != 1 || parsed[0].Type != models.DeckOrderTypeDiscard {
		t.Errorf("ParseDeckOrders = %#v, %#v, want the discard only", parsed, parseErrors)
	}
}

func TestParseDeckOrdersReinforcementTargetsATerritory(t *testing.T) {
	game := orderTestState()
	parsed, parseErrors := ParseDeckOrders("p rf BOI\nP RI ROS", game)
	if len(parseErrors) != 0 || len(parsed) != 2 {
		t.Fatalf("parsed = %#v, errors = %#v", parsed, parseErrors)
	}
	if parsed[0].Kind != models.CardKindReinforcement || parsed[0].TargetTerritoryID != "BOI" || parsed[1].Kind != models.CardKindReinforcement {
		t.Errorf("reinforcement = %#v", parsed)
	}
	if _, parseErrors := ParseDeckOrders("P RF ZZZ", game); len(parseErrors) == 0 {
		t.Error("an unknown territory was accepted")
	}
}

func TestParseGiftOrders(t *testing.T) {
	game := orderTestState()
	parsed, parseErrors := ParseDeckOrders("g bt p2\nG CLM P3\nG ABC P10", game)
	if len(parseErrors) != 0 {
		t.Fatalf("ParseDeckOrders errors = %#v", parseErrors)
	}
	want := []models.DeckOrder{
		{ID: "O1", Type: models.DeckOrderTypeGive, Kind: models.CardKindFairWeather, CardCode: "BT", TargetPlayerID: "P2"},
		{ID: "O2", Type: models.DeckOrderTypeGive, CardCode: "CLM", TargetPlayerID: "P3"},
		{ID: "O3", Type: models.DeckOrderTypeGive, CardCode: "ABC", TargetPlayerID: "P10"},
	}
	if len(parsed) != len(want) {
		t.Fatalf("parsed = %#v, want %d gifts", parsed, len(want))
	}
	for index := range want {
		if parsed[index] != want[index] {
			t.Errorf("gift %d = %#v, want %#v", index, parsed[index], want[index])
		}
	}
}

func TestParseGiftOrdersRejectsInvalidShapes(t *testing.T) {
	game := orderTestState()
	// The chain order shape, a missing or foreign target, a calamity, an
	// unknown kind.
	for _, line := range []string{"G AAA BBB 2", "G BT", "G BT ROS", "G BT P", "G PE P2", "G XX P2", "G BT P2 P3"} {
		if parsed, parseErrors := ParseDeckOrders(line, game); parsed != nil || len(parseErrors) != 1 {
			t.Errorf("ParseDeckOrders(%q) = %#v/%#v, want one error", line, parsed, parseErrors)
		}
	}
}
