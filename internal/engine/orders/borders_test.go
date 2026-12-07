package orders

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/models/modelstest"
)

// borderTestState adds a marsh border ROS-BRU and a lake border ROS-CHA to the
// order test map.
func borderTestState() *models.GameState {
	game := orderTestState()
	link := func(first, second models.TerritoryID, kind models.BorderKind) {
		for i := range game.Territories {
			territory := &game.Territories[i]
			var other models.TerritoryID
			switch territory.ID {
			case first:
				other = second
			case second:
				other = first
			default:
				continue
			}
			territory.Borders = append(territory.Borders, models.Border{ID: other, Kind: kind})
		}
	}
	link("ROS", "BRU", models.BorderMarsh)
	link("ROS", "CHA", models.BorderLake)
	if err := game.Validate(); err != nil {
		panic(err)
	}
	return game
}

func TestImpassableBordersRestrictOrders(t *testing.T) {
	game := borderTestState()
	for line, valid := range map[string]bool{
		// Across a passable border everything is allowed.
		"ros a boi":   true,
		"ros s boi":   true,
		"ros m boi/1": true,
		// A marsh allows support and manoeuvre, not attack.
		"ros a bru":   false,
		"ros s bru":   true,
		"ros m bru/1": true,
		// A lake allows manoeuvre only.
		"ros a cha":   false,
		"ros s cha":   false,
		"ros m cha/1": true,
		"ros d cha":   false,
		// A support into a marsh destination is fine when the supported army
		// can attack it across a passable border.
		"ros s boi - bru": true,
		// A lake destination cannot be supported.
		"ros s boi - cha": false,
	} {
		chain := mustParseChain(t, game, "jea\n"+line)
		errs := ValidateChain(game, chain)
		if valid && len(errs) != 0 {
			t.Errorf("%q: rejected: %#v", line, errs)
		}
		if !valid && !hasValidationCode(errs, ValidationCodeNotAdjacent) {
			t.Errorf("%q: want %q, got %#v", line, ValidationCodeNotAdjacent, errs)
		}
	}
}

func TestTerritoryNeighborLists(t *testing.T) {
	territory := models.Territory{
		Borders: append(modelstest.PlainBorders("AAA"),
			models.Border{ID: "BBB", Kind: models.BorderMarsh},
			models.Border{ID: "CCC", Kind: models.BorderLake},
			models.Border{ID: "DDD", Kind: models.BorderMountains},
		),
	}
	if got := territory.Neighbors(models.ReachAttack); len(got) != 1 || got[0] != "AAA" {
		t.Errorf("attack neighbors = %v", got)
	}
	if got := territory.Neighbors(models.ReachSupport); len(got) != 2 || got[1] != "BBB" {
		t.Errorf("support neighbors = %v", got)
	}
	if !territory.Crosses(models.ReachManeuver, "CCC") || territory.Crosses(models.ReachSupport, "CCC") || territory.Crosses(models.ReachManeuver, "DDD") {
		t.Errorf("CCC must be a manoeuvre-only neighbor and DDD no neighbor")
	}
	if len(territory.Borders) != 4 {
		t.Errorf("neighbor lists must not alias the territory's own slice")
	}
}

func TestBorderKindBetween(t *testing.T) {
	for _, tc := range []struct {
		first, second models.Terrain
		want          models.BorderKind
	}{
		{models.TerrainSwamp, models.TerrainMountain, models.BorderMarsh},
		{models.TerrainSwamp, models.TerrainPlain, models.BorderMarsh},
		{models.TerrainHill, models.TerrainMountain, models.BorderMountains},
		{models.TerrainHill, models.TerrainPlain, models.BorderLake},
		{models.TerrainForest, models.TerrainForest, models.BorderLake},
	} {
		if got := models.BorderKindBetween(tc.first, tc.second); got != tc.want {
			t.Errorf("%s/%s: got %s want %s", tc.first, tc.second, got, tc.want)
		}
	}
}
