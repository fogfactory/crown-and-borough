package mapgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

var testConfig = playerTestConfig(4)

var minimumTestConfig = Config{
	Width:      100,
	Height:     100,
	SiteCount:  8,
	StartCount: 1,
	SeatCount:  1,
}

var testSeeds = []string{
	"crown-and-borough-dev",
	"alpha",
	"beta",
	"gamma",
	"delta",
	"epsilon",
	"zeta",
	"eta",
	"theta",
	"iota",
	"kappa",
	"lambda",
	"mu",
	"nu",
	"xi",
	"omicron",
	"pi",
	"rho",
	"sigma",
	"tau",
}

func TestDeterminism(t *testing.T) {
	if testConfig.SiteCount != 52 || testConfig.StartCount != 4 || testConfig.SeatCount != 5 {
		t.Fatalf("test config = %+v, want 52 territories, 4 starts and 5 seats", testConfig)
	}

	assets := loadTestAssets(t)
	first := generateTestMap(t, "crown-and-borough-dev", assets)
	second := generateTestMap(t, "crown-and-borough-dev", assets)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("Generate returned different map data for the same seed")
	}

	firstJSON, err := json.Marshal(first)
	if err != nil {
		t.Fatalf("marshal first map: %v", err)
	}
	secondJSON, err := json.Marshal(second)
	if err != nil {
		t.Fatalf("marshal second map: %v", err)
	}
	if !bytes.Equal(firstJSON, secondJSON) {
		t.Fatal("JSON output differs for the same seed")
	}
	if bytes.Contains(firstJSON, []byte(`"borders":null`)) {
		t.Fatal("map JSON encodes a border list as null")
	}
	for _, territory := range first.Territories {
		if territory.Borders == nil {
			t.Errorf("%s has a nil border list", territory.ID)
		}
	}

	different := generateTestMap(t, "beta", assets)
	differentJSON, err := json.Marshal(different)
	if err != nil {
		t.Fatalf("marshal different map: %v", err)
	}
	if bytes.Equal(firstJSON, differentJSON) {
		t.Fatal("different seeds returned identical JSON")
	}
}

func TestGeneratedRegionsHaveBoundedSizeVariance(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		minimum := len(data.Regions[0].Territories)
		maximum := minimum
		for _, region := range data.Regions[1:] {
			minimum = min(minimum, len(region.Territories))
			maximum = max(maximum, len(region.Territories))
		}
		limit := 2 * (testConfig.SeatCount - 1)
		if difference := maximum - minimum; difference > limit {
			t.Fatalf("seed %q region sizes range from %d to %d, difference %d exceeds player bound %d", seed, minimum, maximum, difference, limit)
		}
	})
}

func TestNoBorderPadding(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		assertPaddedGeometry(t, data, testConfig)
	})
}

func TestFrameAbsorbsBorder(t *testing.T) {
	configs := []struct {
		name string
		cfg  Config
	}{
		{name: "players-2", cfg: playerTestConfig(2)},
		{name: "players-3", cfg: playerTestConfig(3)},
		{name: "players-4", cfg: playerTestConfig(4)},
		{name: "players-5", cfg: playerTestConfig(5)},
		{name: "minimum-100x100", cfg: minimumTestConfig},
	}

	for _, test := range configs {
		test := test
		t.Run(test.name, func(t *testing.T) {
			forEachTestSeed(t, func(t *testing.T, seed string) {
				sites, grid := generateTestRaster(seed, test.cfg)
				if len(sites) <= test.cfg.SiteCount {
					t.Fatalf("generateSites returned %d sites, want interior sites plus a frame", len(sites))
				}
				if !rasterHasEveryRegion(grid, test.cfg.SiteCount) {
					t.Fatal("raster has an unassigned interior region")
				}
				assertFrameAbsorbsBorder(t, grid, test.cfg.SiteCount, len(sites))
			})
		})
	}
}

func TestSharedFrontierCoherence(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		geometry := extractTestFrontiers(t, seed, testConfig)
		if len(geometry.polygons) != len(data.Territories) {
			t.Fatalf("frontier polygon count = %d, want %d", len(geometry.polygons), len(data.Territories))
		}
		for index, polygon := range geometry.polygons {
			if !reflect.DeepEqual(polygon, data.Territories[index].Points) {
				t.Errorf("%s points differ from extracted frontier geometry", data.Territories[index].ID)
			}
		}

		assertSharedFrontierCoherence(t, data, geometry, collectDTOArcs(t, data).union)
	})
}

func TestNoStaircase(t *testing.T) {
	if minimumChainSegment != 2 {
		t.Fatalf("minimum chain segment = %v, want 2 grid cells", minimumChainSegment)
	}

	forEachTestSeed(t, func(t *testing.T, seed string) {
		geometry := extractTestFrontiers(t, seed, testConfig)
		for chainIndex, chain := range geometry.chains {
			if len(chain.grid) != len(chain.points) || len(chain.grid) != len(chain.junctions) {
				t.Errorf("chain %d metadata lengths are grid=%d points=%d junctions=%d", chainIndex, len(chain.grid), len(chain.points), len(chain.junctions))
				continue
			}
			if len(chain.raw) < len(chain.grid) {
				t.Errorf("chain %d has %d simplified points from %d raw points", chainIndex, len(chain.grid), len(chain.raw))
			}
			for pointIndex := 1; pointIndex < len(chain.grid); pointIndex++ {
				if gridPointDistance(chain.grid[pointIndex-1], chain.grid[pointIndex]) < minimumChainSegment &&
					!chain.junctions[pointIndex-1] && !chain.junctions[pointIndex] {
					t.Errorf("chain %d retains a %.2f-cell staircase segment between %v and %v", chainIndex, gridPointDistance(chain.grid[pointIndex-1], chain.grid[pointIndex]), chain.grid[pointIndex-1], chain.grid[pointIndex])
				}
			}
		}
	})
}

func TestAllArcsGeometric(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		want := extractTestFrontiers(t, seed, testConfig).edges
		got := collectDTOArcs(t, data)
		if !reflect.DeepEqual(got.union, want) {
			t.Errorf("DTO arc union = %v, want raster adjacency %v", got.union, want)
		}
	})
}

func TestGraphInvariants(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		assertGraphInvariants(t, generateTestMap(t, seed, assets))
	})
}

func TestFrontierRemovalChance(t *testing.T) {
	tests := []struct {
		name          string
		first, second models.Terrain
		want          float64
	}{
		{name: "mountain-mountain", first: models.TerrainMountain, second: models.TerrainMountain, want: 0.40},
		{name: "mountain-swamp", first: models.TerrainMountain, second: models.TerrainSwamp, want: 0.40},
		{name: "swamp-mountain", first: models.TerrainSwamp, second: models.TerrainMountain, want: 0.40},
		{name: "plain-plain", first: models.TerrainPlain, second: models.TerrainPlain, want: 0},
		{name: "plain-forest", first: models.TerrainPlain, second: models.TerrainForest, want: 0.10},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := frontierRemovalChance(test.first, test.second); got != test.want {
				t.Errorf("frontierRemovalChance(%q, %q) = %v, want %v", test.first, test.second, got, test.want)
			}
		})
	}
}

func TestGeneratedGraphsHaveTwoVertexDisjointPaths(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		indexes := make(map[string]int, len(data.Territories))
		for index, territory := range data.Territories {
			indexes[territory.ID] = index
		}
		var arcs [][2]int
		for index, territory := range data.Territories {
			for _, neighbor := range territory.Neighbors(models.ReachSupport) {
				arcs = append(arcs, [2]int{index, indexes[neighbor]})
			}
		}
		matrix := edgeMatrix(len(data.Territories), arcs)
		articulation := articulationPoints(matrix, len(data.Territories))
		if len(articulation) > maxLockPoints {
			t.Fatalf("generated graph has articulation territories %v, want at most %d", articulation, maxLockPoints)
		}
		if len(articulation) > 0 {
			// Locks are deliberate chokepoints: pairs they separate have a
			// single route by design.
			return
		}

		// A connected graph without articulation points is biconnected. By
		// Menger's theorem, every pair therefore has two internally
		// vertex-disjoint paths.
		for first := 0; first < len(data.Territories); first++ {
			for second := first + 1; second < len(data.Territories); second++ {
				if !hasTwoVertexDisjointPaths(matrix, len(data.Territories), first, second) {
					t.Errorf("%s and %s do not have two vertex-disjoint paths", data.Territories[first].ID, data.Territories[second].ID)
				}
			}
		}
	})
}

func TestValidateGraphLimitsArticulation(t *testing.T) {
	plain := func(n int) []models.Terrain {
		terrain := make([]models.Terrain, n)
		for index := range terrain {
			terrain[index] = models.TerrainPlain
		}
		return terrain
	}
	// Two cycles share site 0: one chokepoint is a deliberate lock.
	oneLock := [][2]int{{0, 1}, {1, 2}, {0, 2}, {0, 3}, {3, 4}, {0, 4}}
	if err := validateBorderGraph(newBorderGraph(5, oneLock), plain(5)); err != nil {
		t.Fatalf("validateBorderGraph rejected a single chokepoint: %v", err)
	}
	// A chain of four triangles has three articulation points, above the limit.
	tooMany := [][2]int{
		{0, 1}, {1, 2}, {0, 2},
		{2, 3}, {3, 4}, {2, 4},
		{4, 5}, {5, 6}, {4, 6},
		{6, 7}, {7, 8}, {6, 8},
	}
	if err := validateBorderGraph(newBorderGraph(9, tooMany), plain(9)); err == nil {
		t.Fatal("validateBorderGraph accepted three articulation points")
	} else if !strings.Contains(err.Error(), "articulation") {
		t.Fatalf("validateBorderGraph error = %q, want an articulation diagnostic", err)
	}
}

func TestVillageCount(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		count := 0
		for _, territory := range data.Territories {
			if territory.Village {
				count++
			}
		}
		want := 2*testConfig.StartCount + 1
		if count != want {
			t.Fatalf("village count = %d, want %d", count, want)
		}
	})
}

// TestRegionSeedsAreChefsLieuxOnly checks that the N+1 region seeds are
// exactly the chefs-lieux: every seed is a village, and the remaining
// villages (one per starting position) never seed a region themselves.
func TestRegionSeedsAreChefsLieuxOnly(t *testing.T) {
	assets := loadTestAssets(t)
	for _, players := range []int{2, 4, 8, 16} {
		players := players
		t.Run(fmt.Sprintf("players-%d", players), func(t *testing.T) {
			cfg := playerTestConfig(players)
			for _, seed := range testSeeds[:4] {
				data := generateMap(t, seed, assets, cfg)
				if len(data.Regions) != players+1 {
					t.Fatalf("seed %q: regions = %d, want %d", seed, len(data.Regions), players+1)
				}
				villageByID := make(map[string]bool, len(data.Territories))
				for _, territory := range data.Territories {
					villageByID[territory.ID] = territory.Village
				}
				seeds := make(map[string]bool, len(data.Regions))
				for _, region := range data.Regions {
					seedID := string(region.Seed)
					if seeds[seedID] {
						t.Errorf("seed %q: duplicate region seed %s", seed, seedID)
					}
					seeds[seedID] = true
					if !villageByID[seedID] {
						t.Errorf("seed %q: region seed %s is not a village", seed, seedID)
					}
				}
				homeVillages := 0
				for id, isVillage := range villageByID {
					if isVillage && !seeds[id] {
						homeVillages++
					}
				}
				if homeVillages != players {
					t.Errorf("seed %q: home villages = %d, want %d", seed, homeVillages, players)
				}
			}
		})
	}
}

// TestHomeVillageEquity checks the D2 placement contract for every starting
// position: no village sits adjacent to a start, exactly one village sits at
// graph distance 2 (its dedicated home village), and that home village is at
// least 3 hops from every other start.
func TestHomeVillageEquity(t *testing.T) {
	assets := loadTestAssets(t)
	for _, players := range []int{2, 3, 4, 5, 8, 16} {
		players := players
		t.Run(fmt.Sprintf("players-%d", players), func(t *testing.T) {
			cfg := playerTestConfig(players)
			for _, seed := range testSeeds[:6] {
				data := generateMap(t, seed, assets, cfg)
				if len(data.Starts) != players {
					t.Fatalf("seed %q: starts = %d, want %d", seed, len(data.Starts), players)
				}
				adjacency := make(map[string][]string, len(data.Territories))
				villageByID := make(map[string]bool, len(data.Territories))
				for _, territory := range data.Territories {
					adjacency[territory.ID] = territory.Neighbors(models.ReachSupport)
					villageByID[territory.ID] = territory.Village
				}
				for _, start := range data.Starts {
					if villageByID[start] {
						t.Fatalf("seed %q: start %s is itself a village", seed, start)
					}
					fromStart := territoryDistances(adjacency, start)
					homes := make([]string, 0, 1)
					for id, distance := range fromStart {
						if distance == 1 && villageByID[id] {
							t.Errorf("seed %q: start %s has an adjacent village %s", seed, start, id)
						}
						if distance == 2 && villageByID[id] {
							homes = append(homes, id)
						}
					}
					if len(homes) != 1 {
						t.Fatalf("seed %q: start %s has %d villages at distance 2, want exactly 1 (%v)", seed, start, len(homes), homes)
					}
					fromHome := territoryDistances(adjacency, homes[0])
					for _, other := range data.Starts {
						if other == start {
							continue
						}
						if fromHome[other] < 3 {
							t.Errorf("seed %q: home village %s of start %s is %d from start %s, want >= 3", seed, homes[0], start, fromHome[other], other)
						}
					}
				}
			}
		})
	}
}

// TestStartEligibility checks that every generated starting territory is
// non-mountain and has at least two non-mountain passable neighbours, across
// player counts and seeds, so a capital always has room to place its
// outpost armies without risking turn-one famine (#203).
func TestStartEligibility(t *testing.T) {
	assets := loadTestAssets(t)
	for _, players := range []int{2, 3, 4, 5, 8, 16} {
		players := players
		t.Run(fmt.Sprintf("players-%d", players), func(t *testing.T) {
			cfg := playerTestConfig(players)
			for _, seed := range testSeeds[:10] {
				data := generateMap(t, seed, assets, cfg)
				terrainByID := make(map[string]models.Terrain, len(data.Territories))
				adjacencyByID := make(map[string][]string, len(data.Territories))
				for _, territory := range data.Territories {
					terrainByID[territory.ID] = territory.Terrain
					adjacencyByID[territory.ID] = territory.Neighbors(models.ReachSupport)
				}
				for _, start := range data.Starts {
					if terrainByID[start] == models.TerrainMountain {
						t.Errorf("seed %q: start %s is a mountain", seed, start)
					}
					nonMountainNeighbours := 0
					for _, neighbour := range adjacencyByID[start] {
						if terrainByID[neighbour] != models.TerrainMountain {
							nonMountainNeighbours++
						}
					}
					if nonMountainNeighbours < 2 {
						t.Errorf("seed %q: start %s has %d non-mountain neighbours, want >= 2", seed, start, nonMountainNeighbours)
					}
				}
			}
		})
	}
}

func territoryDistances(adjacency map[string][]string, start string) map[string]int {
	distances := map[string]int{start: 0}
	queue := []string{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range adjacency[current] {
			if _, visited := distances[next]; visited {
				continue
			}
			distances[next] = distances[current] + 1
			queue = append(queue, next)
		}
	}
	return distances
}

// TestSeatSpread checks that chefs-lieux, which are placed by greedy max-min
// centroid spread like every neutral village before them, stay well apart
// from each other. Home villages are pinned at graph distance 2 from their
// start instead, so they are not held to this geometric spread.
func TestSeatSpread(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		bounds, ok := derivedBounds(data)
		if !ok {
			t.Fatal("map has no polygon points")
		}

		byID := make(map[string]int, len(data.Territories))
		for index, territory := range data.Territories {
			byID[territory.ID] = index
		}

		// Seats are spread by greedy max-min placement over the delivered,
		// re-anchored map, but the eligible pool now excludes every site
		// within the start/home exclusion radius, so the achievable spread
		// is tighter than when every village shared the whole map.
		minDistance := 0.08 * math.Hypot(float64(bounds.width), float64(bounds.height))
		seats := make([]int, 0, len(data.Regions))
		for _, region := range data.Regions {
			seats = append(seats, byID[string(region.Seed)])
		}
		for firstIndex, first := range seats {
			for _, second := range seats[firstIndex+1:] {
				firstCentroid := polygonCentroid(data.Territories[first].Points)
				secondCentroid := polygonCentroid(data.Territories[second].Points)
				actual := math.Hypot(firstCentroid[0]-secondCentroid[0], firstCentroid[1]-secondCentroid[1])
				if actual < minDistance {
					t.Errorf("seats %s and %s are %v apart, want >= %v", data.Territories[first].ID, data.Territories[second].ID, actual, minDistance)
				}
			}
		}
	})
}

func TestTrigrams(t *testing.T) {
	assets := loadTestAssets(t)
	territoryCode := regexp.MustCompile(`^[A-Z]{3}$`)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		seen := make(map[string]bool, len(data.Territories))
		for _, territory := range data.Territories {
			if !territoryCode.MatchString(territory.ID) {
				t.Errorf("territory has invalid id %q", territory.ID)
			}
			if seen[territory.ID] {
				t.Errorf("duplicate id %q", territory.ID)
			}
			seen[territory.ID] = true
		}
	})
}

func TestNaming(t *testing.T) {
	assets := loadTestAssets(t)
	communesByName := make(map[string]assetgen.Commune, len(assets.Communes))
	for _, commune := range assets.Communes {
		communesByName[commune.Name] = commune
	}
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		seenTerrain := make(map[models.Terrain]bool, len(allTerrains))
		seenNames := make(map[string]bool, len(data.Territories))
		for _, territory := range data.Territories {
			if territory.Name == "" {
				t.Errorf("%s has an empty name", territory.ID)
			}
			seenTerrain[territory.Terrain] = true
			commune, ok := communesByName[territory.Name]
			if !ok {
				t.Errorf("%s has name %q outside communes.csv", territory.ID, territory.Name)
				continue
			}
			if territory.ID != commune.Code {
				t.Errorf("%s has id %q, want commune code %q", territory.Name, territory.ID, commune.Code)
			}
			if seenNames[territory.Name] {
				t.Errorf("duplicate territory name %q", territory.Name)
			}
			seenNames[territory.Name] = true
		}
		for _, terrain := range allTerrains {
			if !seenTerrain[terrain] {
				t.Errorf("terrain %q is absent", terrain)
			}
		}
	})
}

func TestNamingAffinity(t *testing.T) {
	assets := loadTestAssets(t)
	communesByName := make(map[string]assetgen.Commune, len(assets.Communes))
	for _, commune := range assets.Communes {
		communesByName[commune.Name] = commune
	}
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		seenTerrain := make(map[models.Terrain]bool, len(allTerrains))
		usedAffinity := make(map[models.Terrain]bool, len(allTerrains))
		affine := 0
		for _, territory := range data.Territories {
			commune, ok := communesByName[territory.Name]
			if !ok {
				t.Errorf("%s has name %q outside communes.csv", territory.ID, territory.Name)
				continue
			}
			seenTerrain[territory.Terrain] = true
			if commune.Terrain == string(territory.Terrain) || commune.Terrain == "any" {
				affine++
			}
			if commune.Terrain == string(territory.Terrain) {
				usedAffinity[territory.Terrain] = true
			}
		}
		ratio := float64(affine) / float64(len(data.Territories))
		if ratio < 0.90 {
			t.Errorf("affinity ratio = %.2f, want >= 0.90", ratio)
		}
		for _, terrain := range allTerrains {
			if seenTerrain[terrain] && !usedAffinity[terrain] {
				t.Errorf("no %q-affinity commune used for present terrain", terrain)
			}
		}
	})
}

func TestNamingCollisions(t *testing.T) {
	assets := assetgen.Assets{
		Communes: []assetgen.Commune{
			{Code: "AAP", Name: "Aubepine", Terrain: "plain"},
			{Code: "BEP", Name: "Beaupre", Terrain: "plain"},
			{Code: "BOF", Name: "Boisfort", Terrain: "forest"},
			{Code: "BRH", Name: "Bruyeres", Terrain: "hill"},
			{Code: "MOM", Name: "Montdore", Terrain: "mountain"},
			{Code: "FOS", Name: "Fougeres", Terrain: "swamp"},
			{Code: "ANY", Name: "Belval", Terrain: "any"},
		},
	}
	terrain := []models.Terrain{
		models.TerrainPlain,
		models.TerrainPlain,
		models.TerrainPlain,
		models.TerrainPlain,
		models.TerrainPlain,
		models.TerrainPlain,
		models.TerrainForest,
	}

	first, err := nameTerritories(NewRNG("collision", "naming"), assets, terrain)
	if err != nil {
		t.Fatalf("first naming pass: %v", err)
	}
	second, err := nameTerritories(NewRNG("collision", "naming"), assets, terrain)
	if err != nil {
		t.Fatalf("second naming pass: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("naming collisions are not deterministic")
	}

	seenNames := make(map[string]bool)
	seenCodes := make(map[string]bool)
	for _, name := range first {
		if seenNames[name.name] || seenCodes[name.code] {
			t.Fatalf("duplicate collision result for %q / %q", name.name, name.code)
		}
		seenNames[name.name] = true
		seenCodes[name.code] = true
	}
	for _, code := range []string{"BRH", "MOM", "FOS"} {
		if !seenCodes[code] {
			t.Fatalf("naming did not use fallback commune %q", code)
		}
	}

	exhaustedTerrain := append(append([]models.Terrain(nil), terrain...), models.TerrainPlain)
	if _, err := nameTerritories(NewRNG("collision", "naming"), assets, exhaustedTerrain); err == nil {
		t.Fatal("naming with more sites than communes returned no error")
	}
}

func TestConfigValidation(t *testing.T) {
	assets := loadTestAssets(t)
	invalid := []Config{
		{Width: 99, Height: 700, SiteCount: 32, StartCount: 4, SeatCount: 5},
		{Width: 1000, Height: 99, SiteCount: 32, StartCount: 4, SeatCount: 5},
		{Width: 1000, Height: 700, SiteCount: 7, StartCount: 4, SeatCount: 5},
		{Width: 1000, Height: 700, SiteCount: gridW*gridH + 1, StartCount: 1, SeatCount: 1},
		{Width: 1000, Height: 700, SiteCount: 32, StartCount: 0, SeatCount: 5},
		{Width: 1000, Height: 700, SiteCount: 32, StartCount: -1, SeatCount: 5},
		{Width: 1000, Height: 700, SiteCount: 32, StartCount: 4, SeatCount: 0},
		{Width: 1000, Height: 700, SiteCount: 32, StartCount: 4, SeatCount: -1},
		{Width: 1000, Height: 700, SiteCount: 8, StartCount: 4, SeatCount: 5},
	}
	for _, cfg := range invalid {
		if _, err := Generate("invalid", assets, cfg); err == nil {
			t.Errorf("Generate(%+v) returned no validation error", cfg)
		}
	}
	if _, err := Generate("assets", assetgen.Assets{}, testConfig); err == nil {
		t.Error("Generate with empty assets returned no error")
	}
	if _, err := Generate("assets", assetgen.Assets{Communes: assets.Communes[:testConfig.SiteCount-1]}, testConfig); err == nil {
		t.Error("Generate with too few communes returned no error")
	}
}

func TestMinimumConfig(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateMap(t, seed, assets, minimumTestConfig)
		if len(data.Territories) != minimumTestConfig.SiteCount {
			t.Errorf("territory count = %d, want %d", len(data.Territories), minimumTestConfig.SiteCount)
		}
		count := 0
		for _, territory := range data.Territories {
			if territory.Village {
				count++
			}
		}
		want := minimumTestConfig.StartCount + minimumTestConfig.SeatCount
		if count != want {
			t.Errorf("village count = %d, want %d", count, want)
		}
		assertPaddedGeometry(t, data, minimumTestConfig)
	})
}

func loadTestAssets(t *testing.T) assetgen.Assets {
	t.Helper()
	assets, err := assetgen.Load("../../../assets")
	if err != nil {
		t.Fatalf("load test assets: %v", err)
	}
	return assets
}

func generateTestMap(t *testing.T, seed string, assets assetgen.Assets) MapData {
	t.Helper()
	return generateMap(t, seed, assets, testConfig)
}

// generatedMaps keeps the maps the tests already generated: the tests ask for
// the same few hundred (seed, config) pairs again and again, and generation is
// the cost of this package's test suite.
var generatedMaps sync.Map

// generateMap returns the map of a seed and a config, generating it once per
// test binary. The map is shared: a test must not edit it (copy first).
func generateMap(t *testing.T, seed string, assets assetgen.Assets, cfg Config) MapData {
	t.Helper()
	key := fmt.Sprintf("%s|%+v", seed, cfg)
	if cached, ok := generatedMaps.Load(key); ok {
		return cached.(MapData)
	}
	data, err := Generate(seed, assets, cfg)
	if err != nil {
		t.Fatalf("Generate(%q): %v", seed, err)
	}
	cached, _ := generatedMaps.LoadOrStore(key, data)
	return cached.(MapData)
}

func playerTestConfig(players int) Config {
	baseTerritories := TerritoriesPerPlayer * players
	return Config{
		Width:      1000,
		Height:     700,
		SiteCount:  baseTerritories + TerritoriesPerSeat*(players+1),
		StartCount: players,
		SeatCount:  players + 1,
	}
}

func forEachTestSeed(t *testing.T, run func(t *testing.T, seed string)) {
	t.Helper()
	if len(testSeeds) < 20 {
		t.Fatalf("test seed count = %d, want at least 20", len(testSeeds))
	}
	seen := make(map[string]bool, len(testSeeds))
	hasDevSeed := false
	for _, seed := range testSeeds {
		if seen[seed] {
			t.Fatalf("duplicate test seed %q", seed)
		}
		seen[seed] = true
		if seed == "crown-and-borough-dev" {
			hasDevSeed = true
		}
	}
	if !hasDevSeed {
		t.Fatal("test seeds do not include crown-and-borough-dev")
	}
	for _, seed := range testSeeds {
		seed := seed
		t.Run(seed, func(t *testing.T) {
			run(t, seed)
		})
	}
}

func generateTestRaster(seed string, cfg Config) ([]point, []int) {
	sites := generateSites(NewRNG(seed, "sites"), cfg)
	return sites, assignRaster(sites, cfg)
}

// acceptedAttemptSeed returns the seed of the generation attempt that
// Generate keeps for seed, since earlier attempts may have been rejected.
func acceptedAttemptSeed(t *testing.T, seed string, cfg Config) string {
	t.Helper()
	key := fmt.Sprintf("%s|%+v", seed, cfg)
	if used, ok := acceptedAttemptSeeds.Load(key); ok {
		return used.(string)
	}
	_, used, err := generateWithAttempts(seed, loadTestAssets(t), cfg)
	if err != nil {
		t.Fatalf("Generate(%q): %v", seed, err)
	}
	acceptedAttemptSeeds.Store(key, used)
	return used
}

var acceptedAttemptSeeds sync.Map

func extractTestFrontiers(t *testing.T, seed string, cfg Config) frontierGeometry {
	t.Helper()
	seed = acceptedAttemptSeed(t, seed, cfg)
	sites, grid := generateTestRaster(seed, cfg)
	geometry, err := extractInteriorFrontiers(grid, len(sites), cfg.SiteCount, cfg, seed)
	if err != nil {
		t.Fatalf("extract interior frontiers for %q: %v", seed, err)
	}
	return geometry
}

func assertFrameAbsorbsBorder(t *testing.T, grid []int, interiorCount, siteCount int) {
	t.Helper()
	if len(grid) != gridW*gridH {
		t.Fatalf("raster length = %d, want %d", len(grid), gridW*gridH)
	}
	for x := 0; x < gridW; x++ {
		assertFrameOwner(t, grid[x], x, 0, interiorCount, siteCount)
		assertFrameOwner(t, grid[(gridH-1)*gridW+x], x, gridH-1, interiorCount, siteCount)
	}
	for y := 0; y < gridH; y++ {
		assertFrameOwner(t, grid[y*gridW], 0, y, interiorCount, siteCount)
		assertFrameOwner(t, grid[y*gridW+gridW-1], gridW-1, y, interiorCount, siteCount)
	}
}

func assertFrameOwner(t *testing.T, owner, x, y, interiorCount, siteCount int) {
	t.Helper()
	if owner < interiorCount || owner >= siteCount {
		t.Fatalf("border raster cell (%d, %d) belongs to site %d, want a frame site in [%d, %d)", x, y, owner, interiorCount, siteCount)
	}
}

type mapBounds struct {
	minX, minY    int
	maxX, maxY    int
	width, height int
}

func derivedBounds(data MapData) (mapBounds, bool) {
	bounds := mapBounds{}
	set := false
	for _, territory := range data.Territories {
		for _, point := range territory.Points {
			if !set {
				bounds.minX, bounds.maxX = point[0], point[0]
				bounds.minY, bounds.maxY = point[1], point[1]
				set = true
				continue
			}
			if point[0] < bounds.minX {
				bounds.minX = point[0]
			}
			if point[0] > bounds.maxX {
				bounds.maxX = point[0]
			}
			if point[1] < bounds.minY {
				bounds.minY = point[1]
			}
			if point[1] > bounds.maxY {
				bounds.maxY = point[1]
			}
		}
	}
	if !set {
		return mapBounds{}, false
	}
	bounds.width = bounds.maxX + bounds.minX
	bounds.height = bounds.maxY + bounds.minY
	return bounds, true
}

func assertPaddedGeometry(t *testing.T, data MapData, cfg Config) {
	t.Helper()
	if len(data.Territories) != cfg.SiteCount {
		t.Errorf("territory count = %d, want %d", len(data.Territories), cfg.SiteCount)
	}
	bounds, ok := derivedBounds(data)
	if !ok {
		t.Fatal("map has no polygon points")
	}
	padding := mapPadding(cfg)
	if bounds.minX != padding || bounds.minY != padding {
		t.Errorf("polygon minimum = (%d, %d), want padding (%d, %d)", bounds.minX, bounds.minY, padding, padding)
	}
	for _, territory := range data.Territories {
		if len(territory.Points) < 3 {
			t.Errorf("%s has %d points, want at least 3", territory.ID, len(territory.Points))
			continue
		}
		if polygonAreaTwice(territory.Points) <= 0 {
			t.Errorf("%s has non-positive polygon area", territory.ID)
		}
		for _, point := range territory.Points {
			if point[0] < padding || point[0] > bounds.width-padding || point[1] < padding || point[1] > bounds.height-padding {
				t.Errorf("%s point %v is outside the derived padded viewport %dx%d", territory.ID, point, bounds.width, bounds.height)
			}
		}
	}
}

type dtoArcs struct {
	passable   [][2]int
	impassable [][2]int
	union      [][2]int
}

func collectDTOArcs(t *testing.T, data MapData) dtoArcs {
	t.Helper()
	indexes := make(map[string]int, len(data.Territories))
	for index, territory := range data.Territories {
		if !isTrigram(territory.ID) {
			t.Errorf("territory at index %d has invalid ID %q", index, territory.ID)
		}
		if _, exists := indexes[territory.ID]; exists {
			t.Errorf("duplicate territory ID %q", territory.ID)
		}
		indexes[territory.ID] = index
	}

	passableCounts := make(map[[2]int]int)
	impassableCounts := make(map[[2]int]int)
	for owner, territory := range data.Territories {
		collect := func(field string, values []string, counts map[[2]int]int) {
			for valueIndex, adjacentID := range values {
				if valueIndex > 0 && values[valueIndex-1] >= adjacentID {
					t.Errorf("%s %s are not strictly sorted", territory.ID, field)
				}
				adjacent, exists := indexes[adjacentID]
				if !exists {
					t.Errorf("%s %s references unknown territory %s", territory.ID, field, adjacentID)
					continue
				}
				if adjacent == owner {
					t.Errorf("%s has a self %s", territory.ID, field)
					continue
				}
				if !hasSharedPolygonEdge(territory.Points, data.Territories[adjacent].Points) {
					// A corner link between two territories that only touch at a vertex.
					continue
				}
				first, second := orderedPair(owner, adjacent)
				counts[[2]int{first, second}]++
			}
		}
		collect("adjacencies", territory.Neighbors(models.ReachAttack), passableCounts)
		collect("impassable", impassableIDs(territory), impassableCounts)
	}

	var arcs dtoArcs
	for first := 0; first < len(data.Territories); first++ {
		for second := first + 1; second < len(data.Territories); second++ {
			edge := [2]int{first, second}
			passableCount := passableCounts[edge]
			impassableCount := impassableCounts[edge]
			if passableCount > 0 && impassableCount > 0 {
				t.Errorf("%s/%s is classified as both passable and impassable", data.Territories[first].ID, data.Territories[second].ID)
			}
			if passableCount > 0 {
				assertArcSymmetry(t, data, edge, false, passableCount)
				arcs.passable = append(arcs.passable, edge)
			}
			if impassableCount > 0 {
				assertArcSymmetry(t, data, edge, true, impassableCount)
				arcs.impassable = append(arcs.impassable, edge)
			}
			if passableCount > 0 || impassableCount > 0 {
				arcs.union = append(arcs.union, edge)
			}
		}
	}
	return arcs
}

func assertArcSymmetry(t *testing.T, data MapData, edge [2]int, impassable bool, count int) {
	t.Helper()
	classification := "adjacency"
	firstValues := data.Territories[edge[0]].Neighbors(models.ReachAttack)
	secondValues := data.Territories[edge[1]].Neighbors(models.ReachAttack)
	if impassable {
		classification = "impassable arc"
		firstValues = impassableIDs(data.Territories[edge[0]])
		secondValues = impassableIDs(data.Territories[edge[1]])
	}
	if count != 2 {
		t.Errorf("%s between %s and %s appears %d times, want twice", classification, data.Territories[edge[0]].ID, data.Territories[edge[1]].ID, count)
	}
	if !containsID(firstValues, data.Territories[edge[1]].ID) || !containsID(secondValues, data.Territories[edge[0]].ID) {
		t.Errorf("%s between %s and %s is not symmetric", classification, data.Territories[edge[0]].ID, data.Territories[edge[1]].ID)
	}
}

func assertSharedFrontierCoherence(t *testing.T, data MapData, geometry frontierGeometry, arcs [][2]int) {
	t.Helper()
	deltaX, deltaY, ok := frontierReanchorOffset(geometry)
	if !ok {
		t.Fatal("frontier geometry has no chain points")
	}
	for _, edge := range arcs {
		if !hasSharedPolygonEdge(data.Territories[edge[0]].Points, data.Territories[edge[1]].Points) {
			t.Errorf("geometric arc %s/%s has no exact shared polygon edge", data.Territories[edge[0]].ID, data.Territories[edge[1]].ID)
		}
		qualifyingChainCount := 0
		for chainIndex, chain := range geometry.chains {
			if chain.owners != edge {
				continue
			}
			qualifyingChainCount++
			points := translatedChainPoints(chain, deltaX, deltaY)
			if len(points) < 2 {
				t.Errorf("chain %d for %s/%s has %d distinct points", chainIndex, data.Territories[edge[0]].ID, data.Territories[edge[1]].ID, len(points))
				continue
			}
			if !hasCyclicPath(data.Territories[edge[0]].Points, points) {
				t.Errorf("chain %d for %s/%s is absent from %s", chainIndex, data.Territories[edge[0]].ID, data.Territories[edge[1]].ID, data.Territories[edge[0]].ID)
			}
			if !hasCyclicPath(data.Territories[edge[1]].Points, points) {
				t.Errorf("chain %d for %s/%s is absent from %s", chainIndex, data.Territories[edge[0]].ID, data.Territories[edge[1]].ID, data.Territories[edge[1]].ID)
			}
		}
		if qualifyingChainCount == 0 {
			t.Errorf("geometric arc %s/%s has no frontier chain", data.Territories[edge[0]].ID, data.Territories[edge[1]].ID)
		}
	}
}

func frontierReanchorOffset(geometry frontierGeometry) (int, int, bool) {
	set := false
	minX, minY := 0, 0
	for _, chain := range geometry.chains {
		for _, point := range chain.points {
			if !set {
				minX, minY = point[0], point[1]
				set = true
				continue
			}
			if point[0] < minX {
				minX = point[0]
			}
			if point[1] < minY {
				minY = point[1]
			}
		}
	}
	if !set {
		return 0, 0, false
	}
	return geometry.padding - minX, geometry.padding - minY, true
}

func translatedChainPoints(chain frontierChain, deltaX, deltaY int) [][2]int {
	points := make([][2]int, len(chain.points))
	for index, point := range chain.points {
		points[index] = [2]int{point[0] + deltaX, point[1] + deltaY}
	}
	return removeConsecutiveDuplicates(points)
}

func hasCyclicPath(polygon, path [][2]int) bool {
	if len(path) < 2 || len(path) > len(polygon) {
		return false
	}
	for start, point := range polygon {
		if point != path[0] {
			continue
		}
		forward, reverse := true, true
		for offset := 1; offset < len(path); offset++ {
			if polygon[(start+offset)%len(polygon)] != path[offset] {
				forward = false
			}
			if polygon[(start-offset+len(polygon))%len(polygon)] != path[offset] {
				reverse = false
			}
		}
		if forward || reverse {
			return true
		}
	}
	return false
}

func hasSharedPolygonEdge(first, second [][2]int) bool {
	for firstIndex, firstPoint := range first {
		firstNext := first[(firstIndex+1)%len(first)]
		for secondIndex, secondPoint := range second {
			secondNext := second[(secondIndex+1)%len(second)]
			if (firstPoint == secondPoint && firstNext == secondNext) ||
				(firstPoint == secondNext && firstNext == secondPoint) {
				return true
			}
		}
	}
	return false
}

func assertGraphInvariants(t *testing.T, data MapData) {
	t.Helper()
	if len(data.Territories) == 0 {
		t.Fatal("map has no territories")
	}
	indexes := make(map[string]int, len(data.Territories))
	for index, territory := range data.Territories {
		if _, exists := indexes[territory.ID]; exists {
			t.Fatalf("duplicate territory ID %q", territory.ID)
		}
		indexes[territory.ID] = index
	}

	for _, territory := range data.Territories {
		caps := capsOf(territory.Terrain)
		if caps == (degreeCaps{}) {
			t.Errorf("%s has terrain %q without a degree cap", territory.ID, territory.Terrain)
		}
		maneuver := len(territory.Neighbors(models.ReachManeuver))
		if maneuver < 2 || maneuver > caps.maneuver+cornerManeuverSlack {
			t.Errorf("%s has manoeuvre degree %d, want [2, %d] for %q", territory.ID, maneuver, caps.maneuver+cornerManeuverSlack, territory.Terrain)
		}
		if support := len(territory.Neighbors(models.ReachSupport)); support > caps.support {
			t.Errorf("%s has support degree %d, want at most %d for %q", territory.ID, support, caps.support, territory.Terrain)
		}
		if attack := len(territory.Neighbors(models.ReachAttack)); attack > caps.attack {
			t.Errorf("%s has attack degree %d, want at most %d for %q", territory.ID, attack, caps.attack, territory.Terrain)
		}
		for index, border := range territory.Borders {
			if index > 0 && territory.Borders[index-1].ID >= border.ID {
				t.Errorf("%s borders are not strictly sorted", territory.ID)
			}
			if string(border.ID) == territory.ID {
				t.Errorf("%s has a border with itself", territory.ID)
			}
			if !border.Kind.IsValid() {
				t.Errorf("%s has a border of unknown kind %q", territory.ID, border.Kind)
			}
			other, exists := indexes[string(border.ID)]
			if !exists {
				t.Errorf("%s references unknown territory %s", territory.ID, border.ID)
				continue
			}
			if !slices.Contains(data.Territories[other].Borders, models.Border{ID: models.TerritoryID(territory.ID), Kind: border.Kind}) {
				t.Errorf("%s -> %s is not symmetric", territory.ID, border.ID)
			}
		}
	}

	for _, reach := range []struct {
		name      string
		neighbors func(Territory) []string
	}{
		{"attack", func(t Territory) []string { return t.Neighbors(models.ReachAttack) }},
		{"manoeuvre", func(t Territory) []string { return t.Neighbors(models.ReachManeuver) }},
	} {
		seen := make([]bool, len(data.Territories))
		seen[0] = true
		queue := []int{0}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			for _, adjacentID := range reach.neighbors(data.Territories[current]) {
				adjacent, exists := indexes[adjacentID]
				if exists && !seen[adjacent] {
					seen[adjacent] = true
					queue = append(queue, adjacent)
				}
			}
		}
		for territory, reached := range seen {
			if !reached {
				t.Errorf("%s BFS from %s does not reach %s", reach.name, data.Territories[0].ID, data.Territories[territory].ID)
			}
		}
	}
}

func hasTwoVertexDisjointPaths(matrix []bool, n, first, second int) bool {
	if first == second {
		return false
	}
	degree := degreesFromMatrix(matrix, n)
	if degree[first] < 2 || degree[second] < 2 {
		return false
	}
	for removed := -1; removed < n; removed++ {
		if removed == first || removed == second {
			continue
		}
		if !reachableWithoutVertex(matrix, n, first, second, removed) {
			return false
		}
	}
	return true
}

func reachableWithoutVertex(matrix []bool, n, first, second, removed int) bool {
	seen := make([]bool, n)
	if removed >= 0 {
		seen[removed] = true
	}
	seen[first] = true
	queue := []int{first}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if current == second {
			return true
		}
		for neighbor := 0; neighbor < n; neighbor++ {
			if !seen[neighbor] && matrixHasEdge(matrix, n, current, neighbor) {
				seen[neighbor] = true
				queue = append(queue, neighbor)
			}
		}
	}
	return false
}

func containsID(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func TestCornerContactsAreNonAdjacentPointTouches(t *testing.T) {
	assets := loadTestAssets(t)
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		byID := make(map[string]Territory, len(data.Territories))
		for _, territory := range data.Territories {
			byID[territory.ID] = territory
		}
		for _, contact := range data.CornerContacts {
			first, second := byID[contact.Between[0]], byID[contact.Between[1]]
			if hasSharedPolygonEdge(first.Points, second.Points) {
				t.Errorf("corner contact %v: %s and %s share a frontier", contact.Point, first.ID, second.ID)
			}
			// The pair is linked by a corner border: a lake lets an army manoeuvre
			// across, mountains allow nothing, and the contact shows the most
			// restrictive kind of its vertex.
			linkKind := models.BorderKind("")
			for _, border := range first.Borders {
				if string(border.ID) == second.ID {
					linkKind = border.Kind
				}
			}
			if linkKind != models.BorderLake && linkKind != models.BorderMountains {
				t.Errorf("corner contact %v: %s and %s are linked by a %q border, want a lake or mountains", contact.Point, first.ID, second.ID, linkKind)
			}
			if contact.Kind != models.BorderLake && contact.Kind != models.BorderMountains {
				t.Errorf("corner contact %v has kind %q", contact.Point, contact.Kind)
			}
			if linkKind == models.BorderMountains && contact.Kind != models.BorderMountains {
				t.Errorf("corner contact %v shows %s though %s-%s is a wall", contact.Point, contact.Kind, first.ID, second.ID)
			}
			for _, territory := range []Territory{first, second} {
				if !slices.Contains(territory.Points, contact.Point) {
					t.Errorf("corner contact %v is not a vertex of %s", contact.Point, territory.ID)
				}
			}
		}
	})
}

func TestCornerContactsOfSquares(t *testing.T) {
	square := func(id string, x, y int) Territory {
		return Territory{ID: id, Points: [][2]int{{x, y}, {x + 10, y}, {x + 10, y + 10}, {x, y + 10}}}
	}
	got := cornerContacts([]Territory{square("AAA", 0, 0), square("BBB", 10, 10), square("CCC", 10, 0)})
	want := []CornerContact{{Point: [2]int{10, 10}, Between: [2]string{"AAA", "BBB"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("cornerContacts = %v, want %v", got, want)
	}
	if got := cornerContacts([]Territory{square("AAA", 0, 0), square("CCC", 10, 0)}); len(got) != 0 {
		t.Fatalf("cornerContacts of edge neighbours = %v, want none", got)
	}
}

// minimumStartShare is the smallest acceptable share of the map for the
// least-served start, as a fraction of an equal split. Fair placements observed
// over thirty seeds stayed above 0.76; 0.65 leaves a margin.
const minimumStartShare = 0.65

// siteGraph returns the passable edges of the generated map by site index,
// and the site index of each territory code.
func siteGraph(data MapData) (edges [][2]int, index map[string]int) {
	index = make(map[string]int, len(data.Territories))
	for site, territory := range data.Territories {
		index[territory.ID] = site
	}
	for site, territory := range data.Territories {
		for _, adjacent := range territory.Neighbors(models.ReachSupport) {
			if site < index[adjacent] {
				edges = append(edges, [2]int{site, index[adjacent]})
			}
		}
	}
	return edges, index
}

// TestStartsShareTheMapFairly checks that no start is squeezed: each start is
// at least as close as any rival to a fair fraction of the territories.
func TestStartsShareTheMapFairly(t *testing.T) {
	assets := loadTestAssets(t)
	for _, players := range []int{3, 4, 5} {
		cfg := playerTestConfig(players)
		cfg.Width, cfg.Height = 1000*players/4, 700*players/4
		forEachTestSeed(t, func(t *testing.T, seed string) {
			data := generateMap(t, seed, assets, cfg)
			edges, index := siteGraph(data)
			starts := make([]int, len(data.Starts))
			for i, start := range data.Starts {
				starts[i] = index[start]
			}
			smallest, _ := startShareRange(siteDistances(edges, len(data.Territories)), starts)
			fair := float64(len(data.Territories)) / float64(players)
			if ratio := smallest / fair; ratio < minimumStartShare {
				t.Errorf("%d players: smallest start share is %.2f of the fair share, want at least %.2f", players, ratio, minimumStartShare)
			}
		})
	}
}

// impassableIDs lists the territories across the territory's restrictive
// borders (every border that is not plain).
func impassableIDs(territory Territory) []string {
	ids := []string{}
	for _, border := range territory.Borders {
		if border.Kind != models.BorderNone {
			ids = append(ids, string(border.ID))
		}
	}
	return ids
}

// TestKindDrawFollowsTheTerrainsMostOfTheTime checks that the draw of a
// restrictive border's kind is biased towards the kind its terrains suggest,
// without being dictated by them.
func TestKindDrawFollowsTheTerrainsMostOfTheTime(t *testing.T) {
	for _, pair := range [][2]models.Terrain{
		{models.TerrainPlain, models.TerrainHill},
		{models.TerrainSwamp, models.TerrainPlain},
		{models.TerrainMountain, models.TerrainForest},
	} {
		suggested := models.BorderKindBetween(pair[0], pair[1])
		counts := map[models.BorderKind]int{}
		const draws = 1000
		for index := 0; index < draws; index++ {
			counts[drawKind(float64(index)/draws, pair[0], pair[1])[0]]++
		}
		if share := float64(counts[suggested]) / draws; share < 0.5 || share > 0.9 {
			t.Errorf("%v: the suggested %s is drawn %.0f%% of the time, want most but not all", pair, suggested, share*100)
		}
		for _, kind := range restrictions {
			if counts[kind] == 0 {
				t.Errorf("%v: %s is never drawn", pair, kind)
			}
		}
	}
}

func TestDrawKindListsEveryKindWithThePreferredFirst(t *testing.T) {
	for _, roll := range []float64{0, 0.3, 0.6, 0.9, 0.999} {
		order := drawKind(roll, models.TerrainPlain, models.TerrainHill)
		if len(order) != len(restrictions) {
			t.Fatalf("roll %v: %v, want every restriction once", roll, order)
		}
		seen := map[models.BorderKind]bool{}
		for _, kind := range order {
			seen[kind] = true
		}
		if len(seen) != len(restrictions) {
			t.Errorf("roll %v: %v repeats a kind", roll, order)
		}
	}
	// A swamp suggests a marsh: it is the likeliest draw.
	if got := drawKind(0, models.TerrainSwamp, models.TerrainPlain)[0]; got != models.BorderMarsh {
		t.Errorf("lowest roll on a swamp border drew %s, want marsh", got)
	}
}

func TestCapsPreferTheLeastRestrictiveKindThatRelievesThem(t *testing.T) {
	// Four sites, all plain borders: any one arc can be demoted without
	// breaking the map.
	arcs := [][2]int{{0, 1}, {0, 2}, {0, 3}, {1, 2}, {1, 3}, {2, 3}}
	mountains := []models.Terrain{models.TerrainMountain, models.TerrainMountain, models.TerrainPlain, models.TerrainPlain}
	graph := newBorderGraph(4, arcs)
	var support, attack capReach
	for _, reach := range capReaches {
		switch reach.relief[0] {
		case models.BorderLake:
			support = reach
		case models.BorderMarsh:
			attack = reach
		}
	}
	// Even on a border the terrains suggest to be mountains, the support cap
	// prefers a lake and the attack cap a marsh.
	if kind, ok := reliefKind(graph, 0, 1, support, mountains); !ok || kind != models.BorderLake {
		t.Errorf("support cap relief on a mountain border = %s (%v), want lake", kind, ok)
	}
	if kind, ok := reliefKind(graph, 0, 1, attack, mountains); !ok || kind != models.BorderMarsh {
		t.Errorf("attack cap relief on a mountain border = %s (%v), want marsh", kind, ok)
	}
	if graph.kind(0, 1) != models.BorderNone {
		t.Error("reliefKind must leave the graph unchanged")
	}
}

func TestCapDegreesFallsBackToThePlainGraph(t *testing.T) {
	// A star: the centre has six neighbors, above every plain-terrain cap, and
	// every leaf has a single neighbor. The pruned graph cannot be capped, so
	// the fallback error must come from the plain graph too.
	arcs := [][2]int{{0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}, {0, 6}}
	terrain := make([]models.Terrain, 7)
	for index := range terrain {
		terrain[index] = models.TerrainPlain
	}
	centroids := make([][2]float64, 7)
	plain := newBorderGraph(7, arcs)
	if _, err := enforceDegreeCaps(plain.clone(), plain, terrain, centroids); err == nil {
		t.Fatal("enforceDegreeCaps capped a star whose leaves cannot lose their only neighbor")
	}
}

func TestLinkCornersDecidesTheKindOfEachCorner(t *testing.T) {
	plains := func(n int) []models.Terrain {
		terrain := make([]models.Terrain, n)
		for index := range terrain {
			terrain[index] = models.TerrainPlain
		}
		return terrain
	}
	t.Run("a corner between plains is a lake", func(t *testing.T) {
		graph := newBorderGraph(4, [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}})
		kinds := linkCorners(graph, []cornerLink{{point: [2]int{5, 5}, first: 0, second: 3, owners: []int{0, 1, 2, 3}}}, plains(4))
		if graph.kind(0, 3) != models.BorderLake || kinds[[2]int{5, 5}] != models.BorderLake {
			t.Errorf("corner = %q, vertex = %q, want a lake", graph.kind(0, 3), kinds[[2]int{5, 5}])
		}
	})
	t.Run("a mountain terrain makes it mountains", func(t *testing.T) {
		graph := newBorderGraph(4, [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}})
		terrain := plains(4)
		terrain[3] = models.TerrainMountain
		linkCorners(graph, []cornerLink{{point: [2]int{5, 5}, first: 0, second: 3, owners: []int{0, 1, 2, 3}}}, terrain)
		if graph.kind(0, 3) != models.BorderMountains {
			t.Errorf("corner = %q, want mountains", graph.kind(0, 3))
		}
	})
	t.Run("a mountains border at the vertex makes it mountains", func(t *testing.T) {
		graph := newBorderGraph(4, [][2]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}})
		graph.set(0, 1, models.BorderMountains)
		kinds := linkCorners(graph, []cornerLink{{point: [2]int{5, 5}, first: 0, second: 3, owners: []int{0, 1, 2, 3}}}, plains(4))
		if graph.kind(0, 3) != models.BorderMountains || kinds[[2]int{5, 5}] != models.BorderMountains {
			t.Errorf("corner = %q, vertex = %q, want mountains", graph.kind(0, 3), kinds[[2]int{5, 5}])
		}
	})
	t.Run("a lake that would break the manoeuvre cap is mountains", func(t *testing.T) {
		// Site 0 is a swamp with its cap of four manoeuvre neighbors, plus the
		// one a corner link may add: a second corner link must not pass.
		arcs := [][2]int{{0, 1}, {0, 2}, {0, 3}, {0, 4}, {1, 5}, {6, 5}}
		graph := newBorderGraph(7, arcs)
		terrain := plains(7)
		terrain[0] = models.TerrainSwamp
		linkCorners(graph, []cornerLink{
			{point: [2]int{5, 5}, first: 0, second: 5, owners: []int{0, 5}},
			{point: [2]int{6, 6}, first: 0, second: 6, owners: []int{0, 6}},
		}, terrain)
		if graph.kind(0, 5) != models.BorderLake {
			t.Errorf("first corner = %q, want a lake within the slack", graph.kind(0, 5))
		}
		if graph.kind(0, 6) != models.BorderMountains {
			t.Errorf("second corner = %q, want mountains because site 0 is at its cap plus slack", graph.kind(0, 6))
		}
	})
}

func TestCornerLinksFindEveryPairThatOnlyTouches(t *testing.T) {
	square := func(x, y int) [][2]int { return [][2]int{{x, y}, {x + 10, y}, {x + 10, y + 10}, {x, y + 10}} }
	links := cornerLinks([][][2]int{square(0, 0), square(10, 0), square(0, 10), square(10, 10)})
	if len(links) != 2 {
		t.Fatalf("links = %v, want the two diagonals of the 2x2 grid", links)
	}
	for _, link := range links {
		if link.point != [2]int{10, 10} || len(link.owners) != 4 {
			t.Errorf("link %v should join at (10, 10) among four owners", link)
		}
	}
}

// TestLakeCornersAreManeuverShortcuts checks that a corner link of kind lake
// lets an army manoeuvre between two territories that only touch at a vertex,
// without letting it attack or support across, and that a mountains corner
// allows nothing.
func TestLakeCornersAreManeuverShortcuts(t *testing.T) {
	assets := loadTestAssets(t)
	lakes, walls := 0, 0
	forEachTestSeed(t, func(t *testing.T, seed string) {
		data := generateTestMap(t, seed, assets)
		byID := make(map[string]Territory, len(data.Territories))
		for _, territory := range data.Territories {
			byID[territory.ID] = territory
		}
		for _, contact := range data.CornerContacts {
			first, second := byID[contact.Between[0]], byID[contact.Between[1]]
			for _, border := range first.Borders {
				if string(border.ID) != second.ID {
					continue
				}
				if border.Kind == models.BorderLake {
					lakes++
				} else {
					walls++
				}
				allowsManeuver := slices.Contains(first.Neighbors(models.ReachManeuver), second.ID)
				if allowsManeuver != (border.Kind == models.BorderLake) {
					t.Errorf("corner %s-%s (%s): manoeuvre = %v", first.ID, second.ID, border.Kind, allowsManeuver)
				}
				if slices.Contains(first.Neighbors(models.ReachAttack), second.ID) || slices.Contains(first.Neighbors(models.ReachSupport), second.ID) {
					t.Errorf("corner %s-%s (%s) lets an attack or a support across", first.ID, second.ID, border.Kind)
				}
			}
		}
	})
	if lakes == 0 || walls == 0 {
		t.Errorf("the maps should hold lake and mountains corners, got %d and %d", lakes, walls)
	}
}
