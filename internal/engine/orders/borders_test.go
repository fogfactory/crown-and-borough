package orders

import (
	"fmt"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/i18n"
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

// TestNotAdjacentMessageNamesTheBorderEachOrderNeeds checks that every order
// that can miss its border says which borders it crosses: the error code is
// shared, the message key is the order's own.
func TestNotAdjacentMessageNamesTheBorderEachOrderNeeds(t *testing.T) {
	game := borderTestState()
	// BOI-FOU is a mountain border, which nothing crosses.
	for i := range game.Territories {
		switch game.Territories[i].ID {
		case "BOI":
			game.Territories[i].Borders = append(game.Territories[i].Borders, models.Border{ID: "FOU", Kind: models.BorderMountains})
		case "FOU":
			game.Territories[i].Borders = append(game.Territories[i].Borders, models.Border{ID: "BOI", Kind: models.BorderMountains})
		}
	}
	if err := game.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		line string
		key  string
		args []any
	}{
		{"attack across a marsh", "ros a bru", i18n.ValidationNotAdjacentAttack, []any{"BRU", "ROS"}},
		{"defensive support across a lake", "ros s cha", i18n.ValidationNotAdjacentSupport, []any{"CHA", "ROS"}},
		{"offensive support from a position the destination is not next to", "ros s boi - cha", i18n.ValidationNotAdjacentSupport, []any{"CHA", "ROS"}},
		{"offensive support of an army that cannot attack the destination", "fou s ros - bru", i18n.ValidationNotAdjacentSupportedAttack, []any{"ROS", "BRU"}},
		{"maneuver across mountains", "boi m fou", i18n.ValidationNotAdjacentManeuver, []any{"FOU", "BOI"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var notAdjacent []ValidationError
			for _, validationError := range ValidateChain(game, mustParseChain(t, game, "jea\n"+test.line)) {
				if validationError.Code == ValidationCodeNotAdjacent {
					notAdjacent = append(notAdjacent, validationError)
				}
			}
			if len(notAdjacent) != 1 || notAdjacent[0].MessageKey != test.key {
				t.Fatalf("not_adjacent errors = %#v, want one with key %q", notAdjacent, test.key)
			}
			if got := len(notAdjacent[0].MessageArgs); got != len(test.args) {
				t.Fatalf("message args = %#v, want %d", notAdjacent[0].MessageArgs, len(test.args))
			}
			for index, want := range test.args {
				if got := fmt.Sprint(notAdjacent[0].MessageArgs[index]); !strings.Contains(got, want.(string)) {
					t.Errorf("message arg %d = %q, want it to name %s", index, got, want)
				}
			}
		})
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
