package orders

import (
	"fmt"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// ParseDeckOrders parses the deck orders of a special orders text. The card
// orders of the noble deck (R N, C N, D N) that share the text are left out of
// the result; ParseSpecialOrders returns them. Any parsing error makes the
// returned batch empty.
func ParseDeckOrders(text string, game *models.GameState) ([]models.DeckOrder, []ParseError) {
	deck, _, parseErrors := ParseSpecialOrders(text, game)
	if len(parseErrors) != 0 {
		return nil, parseErrors
	}
	return deck, nil
}

// ParseSpecialOrders parses a special orders text: the special-card orders
// (deck) and the noble-deck card orders R N, C N and D N (cards), which are
// typed in the same box. Source line numbers are preserved, order IDs come from
// one counter across both kinds so an outcome keyed by OrderID never collides,
// and any parsing error makes both returned batches empty.
func ParseSpecialOrders(text string, game *models.GameState) ([]models.DeckOrder, []models.WinterOrder, []ParseError) {
	deck := []models.DeckOrder{}
	cards := []models.WinterOrder{}
	parseErrors := []ParseError{}
	for _, line := range ParseSpecialLines(text, game) {
		id := models.OrderID(fmt.Sprintf("O%d", len(deck)+len(cards)+1))
		switch {
		case line.Error != nil:
			parseErrors = append(parseErrors, *line.Error)
		case line.Card != nil:
			card := *line.Card
			card.ID = id
			cards = append(cards, card)
		default:
			order := *line.Deck
			order.ID = id
			deck = append(deck, order)
		}
	}
	if len(parseErrors) != 0 {
		return nil, nil, parseErrors
	}
	return deck, cards, nil
}

// SpecialLine is one non-empty line of a special orders text parsed on its
// own: exactly one of Deck, Card or Error is set.
type SpecialLine struct {
	Line  int
	Deck  *models.DeckOrder
	Card  *models.WinterOrder
	Error *ParseError
}

// ParseSpecialLines parses every line of a special orders text independently,
// so a draft preview can report valid lines next to malformed ones. Order IDs
// are left empty for the caller to assign.
func ParseSpecialLines(text string, game *models.GameState) []SpecialLine {
	lines := []SpecialLine{}
	for lineNumber, sourceLine := range strings.Split(text, "\n") {
		line := normalizeLine(sourceLine)
		if line == "" {
			continue
		}
		parsed := SpecialLine{Line: lineNumber + 1}
		if card, parseError, isCard := parseSpecialCardLine(line, lineNumber+1, game); isCard {
			if parseError != nil {
				parsed.Error = parseError
			} else {
				parsed.Card = &card
			}
		} else if order, parseError := parseDeckOrderLine(line, lineNumber+1, game); parseError != nil {
			parsed.Error = parseError
		} else {
			parsed.Deck = &order
		}
		lines = append(lines, parsed)
	}
	return lines
}

// parseSpecialCardLine parses a noble-deck card order (T N, D C CCC, R N XXX YYY
// [EON], C N HHH CCC, D N XXX CCC [YYY]) found in a special orders text. isCard is false for
// any other line, which belongs to the special-card parser.
func parseSpecialCardLine(line string, lineNumber int, game *models.GameState) (order models.WinterOrder, parseError *ParseError, isCard bool) {
	fields := strings.Fields(line)
	if len(fields) >= 2 && fields[0] == "T" && fields[1] == "N" {
		order, parseError = parseDrawNobleLine(fields, lineNumber)
		return order, parseError, true
	}
	if len(fields) >= 2 && fields[0] == "D" && fields[1] == "C" && !isSpecialDiscardLine(fields) {
		order, parseError = parseDiscardNobleLine(fields, lineNumber)
		return order, parseError, true
	}
	if len(fields) < 2 || fields[1] != "N" {
		return models.WinterOrder{}, nil, false
	}
	if fields[0] != "R" && fields[0] != "C" && fields[0] != "D" {
		return models.WinterOrder{}, nil, false
	}
	// Indexing the game is deferred to card lines: the other special lines,
	// parsed one by one by the drafts, never need it.
	indexes := indexGame(game)
	switch fields[0] {
	case "R":
		order, parseError = parseRecruitNobleLine(fields, lineNumber, indexes)
	case "C":
		order, parseError = parseClaimOrderLine(fields, lineNumber, indexes)
	case "D":
		order, parseError = parseDignityOrderLine(fields, lineNumber, indexes)
	}
	return order, parseError, true
}

func parseDeckOrderLine(line string, lineNumber int, game *models.GameState) (models.DeckOrder, *ParseError) {
	fields := strings.Fields(line)
	if order, parseError, handled := parseAppeasementLine(fields, lineNumber, game); handled {
		return order, parseError
	}
	if fields[0] == "G" {
		return parseGiftLine(fields, lineNumber)
	}
	if len(fields) < 3 {
		error := parseMessage(lineNumber, ParseCodeMissingTarget, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error
	}
	if len(fields) == 3 && isTitheCode(fields[1]) {
		// "P DI HHH" is the pope's tithe: it has no target, and covers every
		// bishopric. Any other cleric needs one.
		nobleID, found := nobleIDByCode(game, fields[2])
		if fields[0] != "P" || !found || !game.IsPope(nobleID) {
			error := parseMessage(lineNumber, ParseCodeMissingTarget, i18n.DeckOrderShape)
			return models.DeckOrder{}, &error
		}
		return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: models.CardKindSeigneurialTax, TargetNobleID: nobleID, Tithe: true}, nil
	}
	if len(fields) == 5 && fields[0] == "P" && isTunnelCode(fields[1]) {
		return parseTunnelAttackLine(fields, lineNumber, game)
	}
	if len(fields) == 4 && fields[0] == "P" && isAmbushCode(fields[1]) {
		return parseAttackCardLine(models.CardKindAmbush, fields, lineNumber, game)
	}
	if len(fields) == 4 && fields[0] == "P" && fields[1] == "BO" {
		return parseAttackCardLine(models.CardKindSlaughter, fields, lineNumber, game)
	}
	if len(fields) == 4 && fields[0] == "P" && isAssassinationCode(fields[1]) {
		return parseAssassinationLine(fields, lineNumber, game)
	}
	if len(fields) > 4 || (len(fields) == 4 && !isTaxCode(fields[1]) && !isTitheCode(fields[1])) {
		error := parseMessage(lineNumber, ParseCodeTooManyTargets, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error
	}
	if len(fields) == 4 {
		return parseIssuedTaxLine(fields, lineNumber, game)
	}
	if fields[0] == "D" && fields[1] == "C" {
		kind, parseError := parseSpecialKind(fields[2], lineNumber)
		if parseError != nil {
			return models.DeckOrder{}, parseError
		}
		if !kind.IsBonus() {
			error := parseMessage(lineNumber, ParseCodeSpecialKind, i18n.DeckOrderKindNotPlayable, fields[2])
			return models.DeckOrder{}, &error
		}
		return models.DeckOrder{Type: models.DeckOrderTypeDiscard, Kind: kind}, nil
	}
	if fields[0] != "P" {
		error := parseMessage(lineNumber, ParseCodeUnknownSymbol, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error
	}
	kind, parseError := parseSpecialKind(fields[1], lineNumber)
	if parseError != nil {
		return models.DeckOrder{}, parseError
	}
	if !kind.IsBonus() {
		error := parseMessage(lineNumber, ParseCodeSpecialKind, i18n.DeckOrderKindNotPlayable, fields[1])
		return models.DeckOrder{}, &error
	}
	target := models.TerritoryID(fields[2])
	if kind == models.CardKindRevolt {
		if !isTerritory(game, target) {
			error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderRegionUnknown, fields[2])
			return models.DeckOrder{}, &error
		}
		return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: kind, TargetTerritoryID: target}, nil
	}
	if kind == models.CardKindReinforcement {
		// "P RF TER": the army standing on TER receives the reinforcement;
		// that TER holds an army is checked later by CanPlay.
		if !isTerritory(game, target) {
			error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderRegionUnknown, fields[2])
			return models.DeckOrder{}, &error
		}
		return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: kind, TargetTerritoryID: target}, nil
	}
	if kind == models.CardKindSeigneurialTax {
		// TER is a fief capital here, by exception to the usual "TER is a
		// region's seed village" rule (titres.md "Taxe seigneuriale"):
		// ownership of the targeted fief is checked later by CanPlay.
		if !game.IsFiefCapital(target) {
			error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderRegionUnknown, fields[2])
			return models.DeckOrder{}, &error
		}
		return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: kind, TargetTerritoryID: target}, nil
	}
	if kind == models.CardKindTunnel || kind == models.CardKindJustice {
		// "P SO NNN" frees the detained noble NNN (the attack form, with a
		// dash, is parsed by parseTunnelAttackLine); "P JU HHH" tries the
		// noble HHH, whoever owns them.
		nobleID, found := nobleIDByCode(game, fields[2])
		if !found {
			error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderNobleUnknown, fields[2])
			return models.DeckOrder{}, &error
		}
		return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: kind, TargetNobleID: nobleID}, nil
	}
	if !isSpecialRegionSeed(game, target) {
		error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderRegionUnknown, fields[2])
		return models.DeckOrder{}, &error
	}
	return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: kind, RegionSeed: target}, nil
}

// parseGiftLine parses "G KIND Pn": the gift of a card of the player's hand to
// the house Pn (specs/ordres-speciaux.md § Dons de cartes). KIND is a bonus
// card code (two letters) or the CCC code of a card of the noble deck (noble
// trigram, dignity code or CLM). Whether the card is held, the house exists and
// the player has a token is checked at submission and resolution. The shape
// differs from the chain order "G XXX YYY N" by its player identifier.
func parseGiftLine(fields []string, lineNumber int) (models.DeckOrder, *ParseError) {
	if len(fields) != 3 {
		code := ParseCodeMissingTarget
		if len(fields) > 3 {
			code = ParseCodeTooManyTargets
		}
		error := parseMessage(lineNumber, code, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error
	}
	if !isPlayerCode(fields[2]) {
		error := parseMessage(lineNumber, ParseCodeUnknownSymbol, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error
	}
	order := models.DeckOrder{Type: models.DeckOrderTypeGive, CardCode: fields[1], TargetPlayerID: models.PlayerID(fields[2])}
	if isCode(fields[1]) {
		return order, nil
	}
	kind, parseError := parseSpecialKind(fields[1], lineNumber)
	if parseError != nil {
		return models.DeckOrder{}, parseError
	}
	if !kind.IsBonus() {
		error := parseMessage(lineNumber, ParseCodeSpecialKind, i18n.GiftCardKindInvalid, fields[1])
		return models.DeckOrder{}, &error
	}
	order.Kind = kind
	return order, nil
}

// isPlayerCode reports whether the code looks like a house identifier: P and
// its number (P1, P2...).
func isPlayerCode(code string) bool {
	if len(code) < 2 || code[0] != 'P' {
		return false
	}
	for _, character := range code[1:] {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func isAssassinationCode(code string) bool { return code == "AS" }

func isJusticeCode(code string) bool { return code == "JU" }

// parseAssassinationLine parses "P AS HHH NNN": the assassination card played
// by the commissioner HHH on the noble NNN (specs/ordres-speciaux.md
// § Assassinat). Whose nobles they are is checked later by CanPlay.
func parseAssassinationLine(fields []string, lineNumber int, game *models.GameState) (models.DeckOrder, *ParseError) {
	order := models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: models.CardKindAssassination}
	for index, code := range fields[2:] {
		nobleID, found := nobleIDByCode(game, code)
		if !found {
			error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderNobleUnknown, code)
			return models.DeckOrder{}, &error
		}
		if index == 0 {
			order.CommissionerNobleID = nobleID
		} else {
			order.TargetNobleID = nobleID
		}
	}
	return order, nil
}

func isTunnelCode(code string) bool { return code == "SO" || code == "TU" }

// parseTunnelAttackLine parses "P SO AAA - BBB": the tunnel card played on the
// attack from AAA to BBB (specs/ordres-speciaux.md § Souterrain). Whether the
// player really plans that attack is checked later by CanPlay.
func parseTunnelAttackLine(fields []string, lineNumber int, game *models.GameState) (models.DeckOrder, *ParseError) {
	if fields[3] != "-" {
		error := parseMessage(lineNumber, ParseCodeUnknownSymbol, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error
	}
	source, target := models.TerritoryID(fields[2]), models.TerritoryID(fields[4])
	for _, code := range []models.TerritoryID{source, target} {
		if !isTerritory(game, code) {
			error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderRegionUnknown, string(code))
			return models.DeckOrder{}, &error
		}
	}
	return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: models.CardKindTunnel, SourceTerritoryID: source, TargetTerritoryID: target}, nil
}

func isAmbushCode(code string) bool { return code == "EM" || code == "AM" }

// parseAttackCardLine parses "P EM AAA BBB" or "P BO AAA BBB": the ambush or
// slaughter card played on the attack from AAA to BBB (specs/ordres-speciaux.md
// § Embuscade, specs/boucherie.md). Whether the player really plans that
// attack is checked later by CanPlay.
func parseAttackCardLine(kind models.CardKind, fields []string, lineNumber int, game *models.GameState) (models.DeckOrder, *ParseError) {
	source, target := models.TerritoryID(fields[2]), models.TerritoryID(fields[3])
	for _, code := range []models.TerritoryID{source, target} {
		if !isTerritory(game, code) {
			error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderRegionUnknown, string(code))
			return models.DeckOrder{}, &error
		}
	}
	return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: kind, SourceTerritoryID: source, TargetTerritoryID: target}, nil
}

func isTaxCode(code string) bool { return code == "TX" || code == "ST" }

// isTitheCode reports the tithe code ("P DI HHH XXX"). A tithe is never written
// with the tax code: "P TX" only targets a fief capital.
func isTitheCode(code string) bool { return code == "DI" || code == "TT" }

// parseIssuedTaxLine parses "P TX HHH XXX" (seigneurial or royal tax, XXX being
// a fief capital) and "P DI HHH XXX" (tithe, religieux.md "Dîme", XXX being a
// bishopric's seed village). HHH is the issuing noble. Whether the issuer may
// tax the target is checked later by CanPlay.
func parseIssuedTaxLine(fields []string, lineNumber int, game *models.GameState) (models.DeckOrder, *ParseError) {
	if fields[0] != "P" {
		error := parseMessage(lineNumber, ParseCodeUnknownSymbol, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error
	}
	nobleID, found := nobleIDByCode(game, fields[2])
	if !found {
		error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderNobleUnknown, fields[2])
		return models.DeckOrder{}, &error
	}
	target := models.TerritoryID(fields[3])
	tithe := isTitheCode(fields[1])
	if tithe && !isSpecialRegionSeed(game, target) || !tithe && !game.IsFiefCapital(target) {
		message := i18n.DeckOrderRegionUnknown
		// A bishopric's seed is no fief capital: its tithe must be asked for
		// explicitly with "DI".
		if !tithe && isSpecialRegionSeed(game, target) {
			message = i18n.DeckOrderTaxNotFiefCapital
		}
		error := parseMessage(lineNumber, ParseCodeSpecialRegion, message, fields[3])
		return models.DeckOrder{}, &error
	}
	return models.DeckOrder{Type: models.DeckOrderTypePlay, Kind: models.CardKindSeigneurialTax, TargetNobleID: nobleID, TargetTerritoryID: target, Tithe: tithe}, nil
}

func isTerritory(game *models.GameState, territoryID models.TerritoryID) bool {
	if game == nil {
		return false
	}
	for _, territory := range game.Territories {
		if territory.ID == territoryID {
			return true
		}
	}
	return false
}

func nobleIDByCode(game *models.GameState, code string) (models.NobleID, bool) {
	if game == nil {
		return "", false
	}
	for _, noble := range game.Nobles {
		if noble.Code == code {
			return noble.ID, true
		}
	}
	return "", false
}

func parseSpecialKind(value string, lineNumber int) (models.CardKind, *ParseError) {
	kind, exists := map[string]models.CardKind{
		"BT": models.CardKindFairWeather,
		"FW": models.CardKindFairWeather,
		"RA": models.CardKindAbundantHarvest,
		"AH": models.CardKindAbundantHarvest,
		"PE": models.CardKindPlague,
		"PL": models.CardKindPlague,
		"MT": models.CardKindBadWeather,
		"BW": models.CardKindBadWeather,
		"RE": models.CardKindRevolt,
		"RV": models.CardKindRevolt,
		"FA": models.CardKindFamine,
		"FN": models.CardKindFamine,
		"TX": models.CardKindSeigneurialTax,
		"ST": models.CardKindSeigneurialTax,
		"DI": models.CardKindSeigneurialTax,
		"TT": models.CardKindSeigneurialTax,
		"SO": models.CardKindTunnel,
		"TU": models.CardKindTunnel,
		"RF": models.CardKindReinforcement,
		"RI": models.CardKindReinforcement,
		"EM": models.CardKindAmbush,
		"AM": models.CardKindAmbush,
		"BO": models.CardKindSlaughter,
		"AS": models.CardKindAssassination,
		"JU": models.CardKindJustice,
	}[value]
	if !exists {
		error := parseMessage(lineNumber, ParseCodeSpecialKind, i18n.DeckOrderKindUnknown, value)
		return "", &error
	}
	return kind, nil
}

func isSpecialRegionSeed(game *models.GameState, seed models.TerritoryID) bool {
	if game == nil {
		return false
	}
	for _, region := range game.Regions {
		if region.Seed == seed {
			return true
		}
	}
	return false
}

// parseAppeasementLine reads "P AG HHH TER" (free rite) and "P AP HHH TER"
// (paid appeasement): HHH is the cleric's noble code and TER a territory (EN
// aliases FQ and PQ). handled is false for any other line.
func parseAppeasementLine(fields []string, lineNumber int, game *models.GameState) (models.DeckOrder, *ParseError, bool) {
	if len(fields) < 2 || fields[0] != "P" {
		return models.DeckOrder{}, nil, false
	}
	var orderType models.DeckOrderType
	switch fields[1] {
	case "AG", "FQ":
		orderType = models.DeckOrderTypeAppeaseRite
	case "AP", "PQ":
		orderType = models.DeckOrderTypeAppeasePaid
	default:
		return models.DeckOrder{}, nil, false
	}
	if len(fields) < 4 {
		error := parseMessage(lineNumber, ParseCodeMissingTarget, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error, true
	}
	if len(fields) > 4 {
		error := parseMessage(lineNumber, ParseCodeTooManyTargets, i18n.DeckOrderShape)
		return models.DeckOrder{}, &error, true
	}
	nobleID, found := nobleIDByCode(game, fields[2])
	if !found {
		error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderNobleUnknown, fields[2])
		return models.DeckOrder{}, &error, true
	}
	target := models.TerritoryID(fields[3])
	if !isTerritory(game, target) {
		error := parseMessage(lineNumber, ParseCodeSpecialRegion, i18n.DeckOrderRegionUnknown, fields[3])
		return models.DeckOrder{}, &error, true
	}
	return models.DeckOrder{Type: orderType, TargetNobleID: nobleID, TargetTerritoryID: target}, nil, true
}
