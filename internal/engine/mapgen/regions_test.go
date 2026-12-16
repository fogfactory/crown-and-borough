package mapgen

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestValidateRegions(t *testing.T) {
	territories := []Territory{
		{ID: "AAA", Borders: plainBorders("BBB")},
		{ID: "BBB", Borders: plainBorders("AAA", "CCC")},
		{ID: "CCC", Borders: plainBorders("BBB", "DDD")},
		{ID: "DDD", Borders: plainBorders("CCC")},
	}
	valid := []models.Region{
		{ID: "R-AAA", Seed: "AAA", Territories: []models.TerritoryID{"AAA", "BBB"}},
		{ID: "R-CCC", Seed: "CCC", Territories: []models.TerritoryID{"CCC", "DDD"}},
	}
	if err := ValidateRegions(territories, valid); err != nil {
		t.Fatalf("valid regions: %v", err)
	}
	cases := []struct {
		name    string
		regions []models.Region
	}{
		{name: "missing territory", regions: []models.Region{{ID: "R-AAA", Seed: "AAA", Territories: []models.TerritoryID{"AAA"}}}},
		{name: "duplicate territory", regions: []models.Region{{ID: "R-AAA", Seed: "AAA", Territories: []models.TerritoryID{"AAA", "BBB"}}, {ID: "R-CCC", Seed: "CCC", Territories: []models.TerritoryID{"BBB", "CCC", "DDD"}}}},
		{name: "unsorted territories", regions: []models.Region{{ID: "R-AAA", Seed: "AAA", Territories: []models.TerritoryID{"BBB", "AAA"}}, {ID: "R-CCC", Seed: "CCC", Territories: []models.TerritoryID{"CCC", "DDD"}}}},
		{name: "disconnected territories", regions: []models.Region{{ID: "R-AAA", Seed: "AAA", Territories: []models.TerritoryID{"AAA", "CCC"}}, {ID: "R-BBD", Seed: "BBB", Territories: []models.TerritoryID{"BBB", "DDD"}}}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if err := ValidateRegions(territories, test.regions); err == nil {
				t.Fatal("ValidateRegions() = nil, want error")
			}
		})
	}
}

func TestGenerateRegionsUsesStableTieBreakAndSortsOutput(t *testing.T) {
	territories := []Territory{
		{ID: "ZZZ", Borders: plainBorders("AAA", "BBB")},
		{ID: "AAA", Village: true, Borders: plainBorders("ZZZ")},
		{ID: "BBB", Village: true, Borders: plainBorders("ZZZ")},
	}
	regions, err := generateRegions(territories, []models.TerritoryID{"AAA", "BBB"})
	if err != nil {
		t.Fatalf("generateRegions = %v", err)
	}
	if len(regions) != 2 || regions[0].Seed != "AAA" || regions[1].Seed != "BBB" {
		t.Fatalf("regions = %#v, want AAA then BBB", regions)
	}
	// ZZZ joins the seed that reaches it at the lower step cost, AAA on a tie.
	winner, loser := 0, 1
	if regionStepCost("ZZZ", "BBB") < regionStepCost("ZZZ", "AAA") {
		winner, loser = 1, 0
	}
	if got := regions[winner].Territories; len(got) != 2 || got[0] > got[1] {
		t.Fatalf("%s territories = %#v, want its seed and ZZZ sorted", regions[winner].Seed, got)
	}
	if got := regions[loser].Territories; len(got) != 1 || got[0] != regions[loser].Seed {
		t.Fatalf("%s territories = %#v, want only its seed", regions[loser].Seed, got)
	}
}

func TestGenerateRegionsRequiresConnectedCoverage(t *testing.T) {
	territories := []Territory{
		{ID: "AAA", Village: true},
		{ID: "BBB"},
	}
	if _, err := generateRegions(territories, []models.TerritoryID{"AAA"}); err == nil {
		t.Fatal("generateRegions = nil error, want disconnected coverage error")
	}
}

func TestGenerateRegionsRejectsUnknownSeed(t *testing.T) {
	territories := []Territory{
		{ID: "AAA", Borders: plainBorders("BBB"), Village: true},
		{ID: "BBB", Borders: plainBorders("AAA")},
	}
	if _, err := generateRegions(territories, []models.TerritoryID{"ZZZ"}); err == nil {
		t.Fatal("generateRegions = nil error, want unknown seed error")
	}
}

func TestGenerateRegionsRejectsNoSeeds(t *testing.T) {
	territories := []Territory{{ID: "AAA"}}
	if _, err := generateRegions(territories, nil); err == nil {
		t.Fatal("generateRegions = nil error, want no-seeds error")
	}
}

func TestGeneratedRegionsAreNamedAfterTheirSeedCommune(t *testing.T) {
	assets := loadTestAssets(t)
	data, err := Generate("bishopric-names", assets, testConfig)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, territory := range data.Territories {
		names[territory.ID] = territory.Name
	}
	for _, region := range data.Regions {
		if region.Name == "" || region.Name != names[string(region.Seed)] {
			t.Errorf("region %q name = %q, want seed commune %q", region.ID, region.Name, names[string(region.Seed)])
		}
	}
}

func plainBorders(ids ...string) []models.Border {
	borders := make([]models.Border, len(ids))
	for index, id := range ids {
		borders[index] = models.Border{ID: models.TerritoryID(id), Kind: models.BorderNone}
	}
	return borders
}
