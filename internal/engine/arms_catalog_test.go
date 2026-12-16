package engine

import (
	"encoding/json"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The hotseat seats keep their arms: the table pins SeatArms byte for byte.
func TestSeatArmsAreUnchanged(t *testing.T) {
	type seat struct {
		field  models.Tincture
		metal  models.Metal
		charge models.Charge
		color  string
	}
	want := []seat{
		{"gules", "or", "bend", "#b3322b"},
		{"azure", "argent", "fess", "#2b5c9e"},
		{"vert", "or", "chevron", "#3f7d3c"},
		{"purpure", "argent", "cross", "#6e3f8f"},
		{"sable", "or", "saltire", "#2f2b27"},
		{"tenne", "argent", "pale", "#c8651b"},
		{"celeste", "or", "chief", "#4fa3c7"},
		{"murrey", "argent", "bordure", "#8c2f5a"},
		{"gules", "argent", "saltire", "#b3322b"},
		{"azure", "or", "pale", "#2b5c9e"},
		{"vert", "argent", "chief", "#3f7d3c"},
		{"purpure", "or", "bordure", "#6e3f8f"},
		{"sable", "argent", "bend", "#2f2b27"},
		{"tenne", "or", "fess", "#c8651b"},
		{"celeste", "argent", "chevron", "#4fa3c7"},
		{"murrey", "or", "cross", "#8c2f5a"},
	}
	for index, expected := range want {
		arms := SeatArms(index)
		color := TinctureColor(arms.Field)
		if arms.Field != expected.field || arms.Metal != expected.metal || arms.Charge != expected.charge || arms.Meuble != "" || color != expected.color {
			t.Errorf("seat %d = %+v %s, want %+v", index, arms, color, expected)
		}
	}
	arms := SeatArms(0)
	raw, err := json.Marshal(arms)
	if err != nil || string(raw) != `{"field":"gules","metal":"or","charge":"bend"}` {
		t.Fatalf("seat arms JSON = %s, %v", raw, err)
	}
}

func TestTinctureCatalog(t *testing.T) {
	colors := map[string]models.Tincture{}
	for _, tincture := range models.Tinctures() {
		color := TinctureColor(tincture)
		if color == "" || !tincture.IsValid() {
			t.Fatalf("tincture %s has no color", tincture)
		}
		if other, dup := colors[color]; dup {
			t.Fatalf("%s and %s share %s", tincture, other, color)
		}
		colors[color] = tincture
	}
	if len(colors) < 12 {
		t.Fatalf("%d tinctures, want at least 12", len(colors))
	}
	if colors["#7d766a"] != "" {
		t.Fatal("a tincture takes the rebel ash")
	}
	if TinctureColor("or") != "" || models.Tincture("or").IsValid() {
		t.Fatal("gold is never a tincture")
	}
}

func TestMetalIsDerivedFromTheField(t *testing.T) {
	want := map[models.Tincture]models.Metal{
		"gules": "argent", "azure": "or", "vert": "argent", "purpure": "or",
		"sable": "or", "tenne": "argent", "celeste": "argent", "murrey": "or",
		"pers": "or", "rose": "argent", "sanguine": "or", "turquoise": "or",
	}
	for _, tincture := range models.Tinctures() {
		arms := PlayerArms(ArmsChoice{Field: tincture, Charge: models.ChargeBend})
		if arms.Metal != want[tincture] || MetalFor(TinctureColor(tincture)) != want[tincture] {
			t.Errorf("%s: metal %s, want %s", tincture, arms.Metal, want[tincture])
		}
	}
}

func TestSeatPlayerBearsTheArmsOfItsInit(t *testing.T) {
	arms := PlayerArms(ArmsChoice{Field: models.TinctureRose, Charge: models.ChargePall, Meuble: models.MeubleLion, MeubleColor: "or"})
	player := SeatPlayer(0, PlayerInit{Arms: &arms})
	if player.Color != "#c24a86" || player.Arms == nil || *player.Arms != arms {
		t.Fatalf("player = %+v", player)
	}
	seated := SeatPlayer(0, PlayerInit{})
	if seated.Color != "#b3322b" || seated.Arms == nil || seated.Arms.Charge != models.ChargeBend {
		t.Fatalf("default seat = %+v", seated)
	}
}

func TestPlayerArmsChargeColorAndMeubleColor(t *testing.T) {
	// gules derives argent.
	cases := []struct {
		name   string
		choice ArmsChoice
		want   models.Arms
	}{
		{"derived", ArmsChoice{Field: "gules", Charge: "bend"}, models.Arms{Field: "gules", Metal: "argent", Charge: "bend"}},
		{"tincture charge", ArmsChoice{Field: "gules", Charge: "bend", ChargeColor: "pers"}, models.Arms{Field: "gules", Metal: "argent", Charge: "bend", ChargeColor: "pers"}},
		{"other metal", ArmsChoice{Field: "gules", Charge: "bend", ChargeColor: "or"}, models.Arms{Field: "gules", Metal: "argent", Charge: "bend", ChargeColor: "or"}},
		{"derived metal chosen", ArmsChoice{Field: "gules", Charge: "bend", ChargeColor: "argent"}, models.Arms{Field: "gules", Metal: "argent", Charge: "bend"}},
		{"collision with the field", ArmsChoice{Field: "gules", Charge: "bend", ChargeColor: "gules"}, models.Arms{Field: "gules", Metal: "argent", Charge: "bend"}},
		{"unknown color", ArmsChoice{Field: "gules", Charge: "bend", ChargeColor: "green"}, models.Arms{Field: "gules", Metal: "argent", Charge: "bend"}},
		{"no charge ignores the color", ArmsChoice{Field: "gules", ChargeColor: "pers"}, models.Arms{Field: "gules", Metal: "argent"}},
		{"meuble derived", ArmsChoice{Field: "sable", Charge: "pale", Meuble: "wolf"}, models.Arms{Field: "sable", Metal: "or", Charge: "pale", Meuble: "wolf"}},
		{"meuble other metal", ArmsChoice{Field: "sable", Meuble: "wolf", MeubleColor: "argent"}, models.Arms{Field: "sable", Metal: "or", Meuble: "wolf", MeubleColor: "argent"}},
		{"meuble tincture", ArmsChoice{Field: "sable", Meuble: "wolf", MeubleColor: "pers"}, models.Arms{Field: "sable", Metal: "or", Meuble: "wolf", MeubleColor: "pers"}},
		{"meuble color equal to the field", ArmsChoice{Field: "sable", Meuble: "wolf", MeubleColor: "sable"}, models.Arms{Field: "sable", Metal: "or", Meuble: "wolf"}},
		{"meuble color is the derived metal", ArmsChoice{Field: "sable", Meuble: "wolf", MeubleColor: "or"}, models.Arms{Field: "sable", Metal: "or", Meuble: "wolf"}},
		{"meuble color on a charge-free shield, not tied to the charge", ArmsChoice{Field: "sable", Charge: "pale", ChargeColor: "pers", Meuble: "wolf", MeubleColor: "pers"}, models.Arms{Field: "sable", Metal: "or", Charge: "pale", ChargeColor: "pers", Meuble: "wolf", MeubleColor: "pers"}},
		{"meuble color without meuble", ArmsChoice{Field: "sable", MeubleColor: "argent"}, models.Arms{Field: "sable", Metal: "or"}},
	}
	for _, tc := range cases {
		if got := PlayerArms(tc.choice); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestMeubleCatalog(t *testing.T) {
	if len(models.Meubles()) != 22 {
		t.Fatalf("%d meubles, want 22", len(models.Meubles()))
	}
	for _, id := range []models.Meuble{"mullet", "oak", "crescent", "none", ""} {
		if id.IsValid() {
			t.Errorf("%q is a catalog meuble", id)
		}
	}
}

// TestWebTinctureInfoMatchesTheCatalog keeps the lobby preview's table of the
// web (web/src/lib/map-palette.ts, TINCTURE_INFO) in step with the server's
// catalog: same tinctures, same colors, and the metal MetalFor derives.
func TestWebTinctureInfoMatchesTheCatalog(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "lib", "map-palette.ts"))
	if err != nil {
		t.Fatalf("read web palette: %v", err)
	}
	start := strings.Index(string(source), "export const TINCTURE_INFO")
	if start < 0 {
		t.Fatal("TINCTURE_INFO not found in the web palette")
	}
	table := string(source)[start:]
	table = table[:strings.Index(table, "\n}")]
	entry := regexp.MustCompile(`(\w+):\s*\{\s*color:\s*'(#[0-9a-fA-F]{6})',\s*metal:\s*'(\w+)'\s*\}`)
	web := make(map[models.Tincture][2]string)
	for _, match := range entry.FindAllStringSubmatch(table, -1) {
		web[models.Tincture(match[1])] = [2]string{match[2], match[3]}
	}
	if len(web) != len(models.Tinctures()) {
		t.Fatalf("web table has %d tinctures, the catalog %d", len(web), len(models.Tinctures()))
	}
	for _, tincture := range models.Tinctures() {
		color := TinctureColor(tincture)
		got, ok := web[tincture]
		if !ok {
			t.Errorf("%s is missing from the web table", tincture)
			continue
		}
		if !strings.EqualFold(got[0], color) {
			t.Errorf("%s: web color %s, server %s", tincture, got[0], color)
		}
		if got[1] != string(MetalFor(color)) {
			t.Errorf("%s: web metal %s, server %s", tincture, got[1], MetalFor(color))
		}
	}
}
