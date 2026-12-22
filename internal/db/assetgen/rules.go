package assetgen

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

const (
	// DefaultRulesLanguage is used when the API request omits ?lang.
	DefaultRulesLanguage = "fr"
	playerRulesAsset     = "regles-joueurs.md"
	englishRulesAsset    = "regles-joueurs.en.md"
)

// Rules contains the player-facing rules documents loaded from the assets
// directory. French is required; additional translations are optional.
type Rules struct {
	documents map[string][]byte
}

// LoadRules reads the required French player rules document and any optional
// translations available alongside it. When a balance is provided, supported
// placeholders in the documents are rendered from its values.
func LoadRules(dir string, balances ...Balance) (Rules, error) {
	documents := make(map[string][]byte, 2)
	var balance *Balance
	if len(balances) > 0 {
		balance = &balances[0]
	}

	french, err := readRulesDocument(filepath.Join(dir, playerRulesAsset), true, balance)
	if err != nil {
		return Rules{}, err
	}
	documents[DefaultRulesLanguage] = french

	english, err := readRulesDocument(filepath.Join(dir, englishRulesAsset), false, balance)
	if err != nil {
		return Rules{}, err
	}
	if english != nil {
		documents["en"] = english
	}

	return Rules{documents: documents}, nil
}

// Document returns a copy of the requested document so callers cannot mutate
// the asset retained by the server.
func (r Rules) Document(language string) ([]byte, bool) {
	if language == "" {
		language = DefaultRulesLanguage
	}
	document, ok := r.documents[strings.ToLower(strings.TrimSpace(language))]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), document...), true
}

func readRulesDocument(path string, required bool, balance *Balance) ([]byte, error) {
	document, err := os.ReadFile(path)
	if err != nil {
		if !required && errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("assetgen: %s: %w", path, err)
	}
	if len(bytes.TrimSpace(document)) == 0 {
		return nil, fmt.Errorf("assetgen: %s: empty file", path)
	}
	if balance != nil {
		rendered, err := renderRules(document, *balance)
		if err != nil {
			return nil, fmt.Errorf("assetgen: %s: %w", path, err)
		}
		document = rendered
	}
	return document, nil
}

// ruleArmyCostSizes are the army sizes whose supply cost can be rendered with
// {{army_cost.N}} in the rules documents.
const ruleArmyCostSizes = 5

func renderRules(document []byte, balance Balance) ([]byte, error) {
	values := map[string]string{
		"seigneurial_rent":                            stringValue(balance.SeigneurialRent),
		"occupation_income":                           stringValue(balance.OccupationIncome),
		"village_bonus":                               stringValue(balance.VillageBonus),
		"fief_capital_bonus":                          stringValue(balance.FiefCapitalBonus),
		"village_production":                          stringValue(balance.VillageProduction),
		"mill_production":                             stringValue(balance.MillProduction),
		"village_max_level":                           stringValue(balance.VillageMaxLevel),
		"supply_range":                                stringValue(balance.SupplyRange),
		"cost_base":                                   stringValue(balance.CostBase),
		"pillage_bonus":                               stringValue(balance.PillageBonus),
		"noble_command_bonus":                         stringValue(balance.NobleCommandBonus),
		"castle_defense_bonus":                        stringValue(balance.CastleDefenseBonus),
		"city_defense_bonus":                          stringValue(balance.CityDefenseBonus),
		"ration_terrain.plain":                        stringValue(balance.RationTerrain["plain"]),
		"ration_terrain.forest":                       stringValue(balance.RationTerrain["forest"]),
		"ration_terrain.hill":                         stringValue(balance.RationTerrain["hill"]),
		"ration_terrain.mountain":                     stringValue(balance.RationTerrain["mountain"]),
		"ration_terrain.swamp":                        stringValue(balance.RationTerrain["swamp"]),
		"winter_stock_divisor":                        stringValue(balance.WinterStockDivisor),
		"village_stock_cap":                           stringValue(balance.VillageStockCap),
		"castle_stock_cap":                            stringValue(balance.CastleStockCap),
		"prosperity_loss_threshold":                   stringValue(balance.ProsperityLossThreshold),
		"costs.castle":                                stringValue(balance.Costs.Castle),
		"costs.troop":                                 stringValue(balance.Costs.Troop),
		"costs.supply_depot":                          stringValue(balance.Costs.SupplyDepot),
		"costs.fief_per_territory":                    stringValue(balance.Costs.FiefPerTerritory),
		"costs.annex_per_territory":                   stringValue(balance.Costs.AnnexPerTerritory),
		"costs.rank_per_territory":                    stringValue(balance.Costs.RankPerTerritory),
		"costs.split_per_territory":                   stringValue(balance.Costs.SplitPerTerritory),
		"royal.orders_per_winter":                     stringValue(balance.Royal.OrdersPerWinter),
		"troop_cap.per_noble":                         stringValue(balance.TroopCap.PerNoble),
		"troop_cap.per_territory":                     stringValue(balance.TroopCap.PerTerritory),
		"troop_cap.king_guard":                        stringValue(balance.TroopCap.KingGuard),
		"troop_cap.queen_guard":                       stringValue(balance.TroopCap.QueenGuard),
		"troop_cap.papal_guard":                       stringValue(balance.TroopCap.PapalGuard),
		"troop_cap.fief_rank.barony":                  stringValue(balance.TroopCap.FiefRank.Barony),
		"troop_cap.fief_rank.county":                  stringValue(balance.TroopCap.FiefRank.County),
		"troop_cap.fief_rank.marquisate":              stringValue(balance.TroopCap.FiefRank.Marquisate),
		"troop_cap.fief_rank.duchy":                   stringValue(balance.TroopCap.FiefRank.Duchy),
		"noble_limit":                                 stringValue(balance.NobleLimit),
		"noble_limit_max":                             stringValue(balance.NobleLimitMax),
		"starting_nobles":                             stringValue(balance.StartingNobles),
		"starting_troops":                             stringValue(balance.StartingTroops),
		"starting_outposts":                           stringValue(balance.StartingOutposts),
		"starting_resources":                          stringValue(balance.StartingResources),
		"special_orders.slot_region_ratio":            stringValue(balance.SpecialOrders.CalamitySlotRegionRatio),
		"special_orders.deck_rows":                    specialDeckRows(balance.SpecialOrders),
		"special_orders.hand_limit":                   stringValue(balance.SpecialOrders.HandLimit),
		"special_orders.draw_orders_limit":            stringValue(balance.SpecialOrders.DrawOrdersLimit),
		"special_orders.embassy_tokens_per_year":      stringValue(balance.SpecialOrders.EmbassyTokensPerYear),
		"special_orders.embassy_token_cap":            stringValue(balance.SpecialOrders.EmbassyTokenCap),
		"special_orders.effects.plague_army_divisor":  stringValue(balance.SpecialOrders.Effects.PlagueArmyDivisor),
		"special_orders.effects.revolt_army_min_size": stringValue(balance.SpecialOrders.Effects.RevoltArmyMinSize),
		"special_orders.effects.revolt_army_max_size": stringValue(balance.SpecialOrders.Effects.RevoltArmyMaxSize),
		"special_orders.effects.reinforcement_troops": stringValue(balance.SpecialOrders.Effects.ReinforcementTroops),
		"religion.appeasement_cost_base":              stringValue(balance.Religion.AppeasementCostBase),
		"religion.cardinal_cost":                      stringValue(balance.Religion.CardinalCost),
	}
	for key, value := range allianceRuleValues(balance.Alliance) {
		values[key] = value
	}
	values["special_orders.effects.plague_noble_mortality_percentage"] =
		stringValue(balance.SpecialOrders.Effects.PlagueNobleMortalityPercentage)
	for index, cost := range balance.Costs.MillLevels {
		values[fmt.Sprintf("costs.mill_levels.%d", index)] = stringValue(cost)
	}
	cost := 1
	for size := 1; size <= ruleArmyCostSizes; size++ {
		values[fmt.Sprintf("army_cost.%d", size)] = stringValue(cost)
		cost *= balance.CostBase
	}
	keys := make([]string, 0, len(values)*2)
	for key, value := range values {
		keys = append(keys, "{{"+key+"}}", value)
	}
	return []byte(strings.NewReplacer(keys...).Replace(string(document))), nil
}

// The table of deck sizes of the player rules covers every player count of a
// game.
const (
	ruleDeckMinPlayers = models.MinimumGamePlayers
	ruleDeckMaxPlayers = models.MaximumGamePlayers
)

// specialDeckRows renders, one row per number of players, the bonus cards, the
// calamities, the deck size and the calamity slots per season of the special
// deck, for the "{{special_orders.deck_rows}}" placeholder of the rules.
func specialDeckRows(config SpecialOrdersBalance) string {
	rows := make([]string, 0, ruleDeckMaxPlayers-ruleDeckMinPlayers+1)
	for players := ruleDeckMinPlayers; players <= ruleDeckMaxPlayers; players++ {
		rows = append(rows, fmt.Sprintf("| %d | %d | %d | %d | %s |", players,
			config.BonusCardCount(players), config.CalamityCardCount(players), config.DeckSize(players),
			stringValue(config.CalamitySlotsFor(players))))
	}
	return strings.Join(rows, "\n")
}

// allianceRuleValues holds the placeholders of the alliance weights and of the
// worked example of the player rules: a couple whose spouses both sit at the
// third line position or later and hold a county (the head marriage), a couple
// holding a barony, and a spouse with no title. Each couple gains the density
// bonus for the other marriage between the same two houses.
func allianceRuleValues(alliance AllianceBalance) map[string]string {
	later := successionRank(alliance, 2)
	county := later + alliance.TitleRanks[models.FiefTitleCounty]
	barony := later + alliance.TitleRanks[models.FiefTitleBarony]
	return map[string]string{
		"alliance.succession_rank.first":  stringValue(successionRank(alliance, 0)),
		"alliance.succession_rank.second": stringValue(successionRank(alliance, 1)),
		"alliance.succession_rank.other":  stringValue(later),
		"alliance.title_rank.barony":      stringValue(alliance.TitleRanks[models.FiefTitleBarony]),
		"alliance.title_rank.county":      stringValue(alliance.TitleRanks[models.FiefTitleCounty]),
		"alliance.title_rank.marquisate":  stringValue(alliance.TitleRanks[models.FiefTitleMarquisate]),
		"alliance.title_rank.duchy":       stringValue(alliance.TitleRanks[models.FiefTitleDuchy]),
		"alliance.crown_rank":             stringValue(alliance.CrownRank),
		"alliance.density_bonus":          stringValue(alliance.DensityBonus),
		"alliance.weight_county":          stringValue(county),
		"alliance.weight_barony":          stringValue(barony),
		"alliance.weight_head":            stringValue(county + alliance.DensityBonus),
		"alliance.weight_second":          stringValue(barony + alliance.DensityBonus),
		"alliance.weight_untitled":        stringValue(later + alliance.DensityBonus),
	}
}

// successionRank is the alliance weight of the noble at the given line
// position; the last configured weight applies to every later position.
func successionRank(alliance AllianceBalance, position int) int {
	if len(alliance.SuccessionRanks) == 0 {
		return 0
	}
	return alliance.SuccessionRanks[min(position, len(alliance.SuccessionRanks)-1)]
}

func stringValue(value int) string {
	return fmt.Sprintf("%d", value)
}
