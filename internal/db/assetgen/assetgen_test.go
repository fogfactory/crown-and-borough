package assetgen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	validCommunes = "code;nom;terrain\n" +
		"ROS;Rosemont;plain\n" +
		"BCL;Boisclair;forest\n" +
		"BRU;Bruyères;hill\n" +
		"MDO;Mont-Dore;mountain\n" +
		"FOU;Fougères;swamp\n" +
		"BLV;Belval;any\n"
	validPrenoms = "code;nom;sexe\n" +
		"GUI;Guillaume;male\n" +
		"ADE;Adélaïde;female\n" +
		"MAH;Mahaut;female\n"
	validBalance = `# The loader accepts YAML documentation comments.
seigneurial_rent: 1
occupation_income: 1
village_bonus: 1
fief_capital_bonus: 1
village_production: 1
mill_production: 1
supply_range: 3
cost_base: 2
pillage_bonus: 2
noble_command_bonus: 1
castle_defense_bonus: 1
city_defense_bonus: 2
ration_terrain:
  plain: 2
  forest: 1
  hill: 1
  mountain: 0
  swamp: 1
winter_stock_divisor: 2
village_stock_cap: 1
village_max_level: 3
castle_stock_cap: 2
prosperity_loss_threshold: 10
costs:
  castle: 10
  mill_levels: [3, 5, 7]
  troop: 1
  supply_depot: 3
  fief_per_territory: 2
  annex_per_territory: 2
  rank_per_territory: 2
  split_per_territory: 1
victory:
  solo_territory_percent: 50
  alliance_territory_percent: 66
  reference_fief_size: 4
alliance:
  succession_ranks: [3, 2, 1]
  title_ranks:
    barony: 1
    county: 2
    marquisate: 3
    duchy: 4
  crown_rank: 5
  density_bonus: 1
religion:
  cardinal_cost: 8
  cardinal_purchase_base: 1
  cardinal_purchase_players_per_extra: 6
  cardinal_card_base: 1
  cardinal_card_players_per_extra: 3
  excommunications_per_winter: 1
  excommunications_per_target_player: 1
  appeasement_success_rolls: 3
  appeasement_death_rolls: 1
  appeasement_cost_base: 2
  inquiry_cost:
    untitled: 1
    baron: 2
    count: 3
    marquis: 4
    duke: 5
    king: 5
    pope: 5
    bishop: 3
    cardinal: 4
  votes:
    territory: 1
    seat: 2
    bishop: 1
    cardinal: 2
    pope: 3
    abbess: 1
royal:
  orders_per_winter: 1
troop_cap:
  per_noble: 2
  per_territory: 1
  king_guard: 2
  queen_guard: 1
  papal_guard: 1
  fief_rank:
    barony: 0
    county: 1
    marquisate: 2
    duchy: 3
noble_limit: 4
noble_limit_max: 6
starting_nobles: 1
starting_troops: 1
starting_outposts: 2
starting_resources: 10
special_orders:
  hand_limit: 4
  draw_orders_limit: 2
  embassy_tokens_per_year: 1
  embassy_token_cap: 2
  calamity_cards_per_slot: 4.5
  calamity_odds_percent: 62
  bonus_cards_reserve: 6
  calamity_slot_region_ratio: 2
  calamity_weights:
    plague: 1
    bad_weather: 6
    famine: 6
  bonus_weights:
    fair_weather: 3
    abundant_harvest: 3
    revolt: 1
    seigneurial_tax: 2
    tunnel: 1
    ambush: 1
    slaughter: 1
    reinforcement: 1
    assassination: 1
    justice: 1
  effects:
    plague_army_divisor: 2
    plague_noble_mortality_percentage: 50
    revolt_army_min_size: 1
    revolt_army_max_size: 3
    reinforcement_troops: 1`
)

func writeAssets(t *testing.T, dir, communes, prenoms string) {
	t.Helper()
	if communes == "" {
		communes = validCommunes
	}
	if prenoms == "" {
		prenoms = validPrenoms
	}
	for name, content := range map[string]string{
		"communes.csv": communes,
		"prenoms.csv":  prenoms,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

func writeBalance(t *testing.T, dir, content string) {
	t.Helper()
	if content == "" {
		content = validBalance
	}
	if err := os.WriteFile(filepath.Join(dir, "balance.yaml"), []byte(content), 0o644); err != nil {
		t.Fatalf("write balance.yaml: %v", err)
	}
}

func TestLoadRealBalance(t *testing.T) {
	balance, err := LoadBalance("../../../assets")
	if err != nil {
		t.Fatalf("LoadBalance(real asset) = %v", err)
	}
	if balance.SeigneurialRent != 1 || balance.VillageProduction != 1 || balance.NobleCommandBonus != 1 || balance.WinterStockDivisor != 2 || balance.VillageStockCap != 1 || balance.CastleStockCap != 1 || balance.Costs.Castle != 10 || len(balance.Costs.MillLevels) != 3 || balance.Costs.MillLevels[0] != 3 || balance.Costs.MillLevels[1] != 5 || balance.Costs.MillLevels[2] != 7 {
		t.Errorf("loaded costs = %#v / %#v", balance, balance.Costs)
	}
	if len(balance.FirstNames) < 100 {
		t.Errorf("len(FirstNames) = %d, want >= 100", len(balance.FirstNames))
	}
}

func TestLoadBalanceValid(t *testing.T) {
	dir := t.TempDir()
	writeAssets(t, dir, "", "")
	writeBalance(t, dir, "")

	balance, err := LoadBalance(dir)
	if err != nil {
		t.Fatalf("LoadBalance(valid asset) = %v", err)
	}
	if balance.SupplyRange != 3 || balance.NobleCommandBonus != 1 ||
		balance.RationTerrain["plain"] != 2 || balance.RationTerrain["forest"] != 1 ||
		balance.RationTerrain["hill"] != 1 || balance.RationTerrain["mountain"] != 0 ||
		balance.RationTerrain["swamp"] != 1 {
		t.Errorf("loaded balance = %#v", balance)
	}
	if len(balance.FirstNames) != 3 {
		t.Errorf("len(FirstNames) = %d, want 3", len(balance.FirstNames))
	}
}

func TestLoadBalanceInvalid(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "missing explicit zero cost",
			content: strings.Replace(validBalance, "  supply_depot: 3\n", "", 1),
			want:    "costs.supply_depot",
		},
		{
			name:    "missing mill levels",
			content: strings.Replace(validBalance, "  mill_levels: [3, 5, 7]\n", "", 1),
			want:    "costs.mill_levels",
		},
		{
			name:    "negative mill level cost",
			content: strings.Replace(validBalance, "  mill_levels: [3, 5, 7]\n", "  mill_levels: [3, -5, 7]\n", 1),
			want:    "costs.mill_levels[1]",
		},
		{
			name:    "missing noble command bonus",
			content: strings.Replace(validBalance, "noble_command_bonus: 1\n", "", 1),
			want:    "noble_command_bonus",
		},
		{
			name:    "missing terrain value",
			content: strings.Replace(validBalance, "  mountain: 0\n  swamp: 1\n", "  mountain: 0\n", 1),
			want:    "ration_terrain.swamp",
		},
		{
			name:    "removed additive card bonus",
			content: strings.Replace(validBalance, "    revolt_army_max_size: 3", "    revolt_army_max_size: 3\n    bonus_army_ration: 1", 1),
			want:    "bonus_army_ration",
		},
		{
			name:    "removed infrastructure rations bonus",
			content: strings.Replace(validBalance, "seigneurial_rent: 1\n", "seigneurial_rent: 1\ninfra_rations_bonus: 2\n", 1),
			want:    "infra_rations_bonus",
		},
		{
			name:    "removed base production",
			content: strings.Replace(validBalance, "seigneurial_rent: 1\n", "base_production: 1\nseigneurial_rent: 1\n", 1),
			want:    "base_production",
		},
		{
			name:    "unknown setting",
			content: strings.Replace(validBalance, "seigneurial_rent: 1\n", "unknown_setting: 1\nseigneurial_rent: 1\n", 1),
			want:    "unknown_setting",
		},
		{
			name:    "negative rumors spread",
			content: strings.Replace(validBalance, "  hand_limit: 4\n", "  hand_limit: 4\n  rumors_spread: -1\n", 1),
			want:    "rumors_spread",
		},
		{
			name:    "malformed YAML",
			content: "seigneurial_rent: [\n",
			want:    "invalid YAML",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeAssets(t, dir, "", "")
			writeBalance(t, dir, tt.content)

			if _, err := LoadBalance(dir); err == nil {
				t.Fatal("LoadBalance = nil error, want error")
			} else if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not contain %q", err, tt.want)
			}
		})
	}
}

func TestLoadRealAssets(t *testing.T) {
	assets, err := Load("../../../assets")
	if err != nil {
		t.Fatalf("Load(real assets) = %v", err)
	}
	if len(assets.Communes) < 400 {
		t.Errorf("len(Communes) = %d, want >= 400", len(assets.Communes))
	}
	if len(assets.Prenoms) < 100 {
		t.Errorf("len(Prenoms) = %d, want >= 100", len(assets.Prenoms))
	}

	seenTerrains := make(map[string]bool, len(communeTerrains))
	for _, a := range assets.Communes {
		if !isTrigram(a.Code) {
			t.Errorf("commune %q: invalid code %q", a.Name, a.Code)
		}
		if a.Name == "" {
			t.Errorf("commune with empty name, code %q", a.Code)
		}
		if !validTerrains[a.Terrain] {
			t.Errorf("commune %q: invalid terrain %q", a.Name, a.Terrain)
		}
		seenTerrains[a.Terrain] = true
	}
	for _, terrain := range communeTerrains {
		if !seenTerrains[terrain] {
			t.Errorf("no commune with terrain %q", terrain)
		}
	}
	seenSexes := make(map[string]bool)
	for _, a := range assets.Prenoms {
		if !isTrigram(a.Code) {
			t.Errorf("prénom %q: invalid code %q", a.Name, a.Code)
		}
		if a.Name == "" {
			t.Errorf("prénom with empty name, code %q", a.Code)
		}
		if a.Sex != "male" && a.Sex != "female" {
			t.Errorf("prénom %q: invalid sex %q", a.Name, a.Sex)
		}
		seenSexes[a.Sex] = true
	}
	for _, sex := range []string{"male", "female"} {
		if !seenSexes[sex] {
			t.Errorf("no prénom with sex %q", sex)
		}
	}

	assertNoDuplicateCommunes(t, assets.Communes)
	assertNoDuplicates(t, assets.Prenoms)
}

func assertNoDuplicates(t *testing.T, assets []Asset) {
	t.Helper()
	seenCodes := make(map[string]bool)
	seenNames := make(map[string]bool)
	for _, a := range assets {
		if seenCodes[a.Code] {
			t.Errorf("duplicate code %q", a.Code)
		}
		if seenNames[a.Name] {
			t.Errorf("duplicate name %q", a.Name)
		}
		seenCodes[a.Code] = true
		seenNames[a.Name] = true
	}
}

func assertNoDuplicateCommunes(t *testing.T, communes []Commune) {
	t.Helper()
	seenCodes := make(map[string]bool)
	seenNames := make(map[string]bool)
	for _, commune := range communes {
		if seenCodes[commune.Code] {
			t.Errorf("duplicate code %q", commune.Code)
		}
		if seenNames[commune.Name] {
			t.Errorf("duplicate name %q", commune.Name)
		}
		seenCodes[commune.Code] = true
		seenNames[commune.Name] = true
	}
}

func TestLoadValid(t *testing.T) {
	dir := t.TempDir()
	writeAssets(t, dir, "", "")

	assets, err := Load(dir)
	if err != nil {
		t.Fatalf("Load(valid assets) = %v", err)
	}
	if len(assets.Communes) != 6 || len(assets.Prenoms) != 3 {
		t.Errorf("counts = %d/%d, want 6/3", len(assets.Communes), len(assets.Prenoms))
	}
}

func TestLoadEmptyDir(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir); err == nil {
		t.Fatal("Load(empty dir) = nil error, want error")
	}
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()
	writeAssets(t, dir, "", "")
	if err := os.Remove(filepath.Join(dir, "prenoms.csv")); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(dir); err == nil {
		t.Fatal("Load(missing prenoms.csv) = nil error, want error")
	} else if !strings.Contains(err.Error(), "prenoms.csv") {
		t.Errorf("error %q does not mention prenoms.csv", err)
	}
}

func TestLoadEmptyFile(t *testing.T) {
	dir := t.TempDir()
	writeAssets(t, dir, "", "")
	if err := os.WriteFile(filepath.Join(dir, "communes.csv"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(dir); err == nil {
		t.Fatal("Load(empty communes.csv) = nil error, want error")
	} else if !strings.Contains(err.Error(), "communes.csv") {
		t.Errorf("error %q does not mention communes.csv", err)
	}
}

func TestLoadHeaderOnly(t *testing.T) {
	dir := t.TempDir()
	writeAssets(t, dir, "code;nom;terrain\n", "")

	if _, err := Load(dir); err == nil {
		t.Fatal("Load(header-only communes.csv) = nil error, want error")
	}
}

func TestLoadInvalidPrenoms(t *testing.T) {
	tests := map[string]string{
		"invalid sex":        "code;nom;sexe\nGUI;Guillaume;other\n",
		"empty sex":          "code;nom;sexe\nGUI;Guillaume;\n",
		"missing sex column": "code;nom\nGUI;Guillaume\n",
	}
	for name, prenoms := range tests {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			writeAssets(t, dir, "", prenoms)
			if _, err := Load(dir); err == nil {
				t.Fatal("Load() = nil error, want error")
			} else if !strings.Contains(err.Error(), "prenoms.csv") {
				t.Errorf("error %q does not mention prenoms.csv", err)
			}
		})
	}
}

func TestLoadInvalid(t *testing.T) {
	tests := []struct {
		name     string
		communes string
		prenoms  string
	}{
		{
			name:     "duplicate code",
			communes: "code;nom;terrain\nVIL;Villeneuve;plain\nVIL;Villefort;forest\n",
		},
		{
			name:     "duplicate name",
			communes: "code;nom;terrain\nVIL;Villeneuve;plain\nVFO;Villeneuve;forest\n",
		},
		{
			name:     "invalid terrain",
			communes: "code;nom;terrain\nVIL;Villeneuve;desert\n",
		},
		{
			name:     "malformed row",
			communes: "code;nom;terrain\nVIL;Villeneuve;plain;extra\n",
		},
		{
			name:     "short row",
			communes: "code;nom;terrain\nVIL;Villeneuve\n",
		},
		{
			name:     "lowercase code",
			communes: "code;nom;terrain\nvil;Villeneuve;plain\n",
		},
		{
			name:     "two-letter code",
			communes: "code;nom;terrain\nVI;Villeneuve;plain\n",
		},
		{
			name:     "four-letter code",
			communes: "code;nom;terrain\nVILL;Villeneuve;plain\n",
		},
		{
			name:     "empty name",
			communes: "code;nom;terrain\nVIL;;plain\n",
		},
		{
			name:     "empty terrain",
			communes: "code;nom;terrain\nVIL;Villeneuve;\n",
		},
		{
			name: "missing affinity",
			communes: "code;nom;terrain\n" +
				"ROS;Rosemont;plain\n" +
				"VIL;Villeneuve;plain\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeAssets(t, dir, tt.communes, tt.prenoms)

			_, err := Load(dir)
			if err == nil {
				t.Fatal("Load = nil error, want error")
			}
			if !strings.Contains(err.Error(), "communes.csv") {
				t.Errorf("error %q does not mention communes.csv", err)
			}
		})
	}
}
