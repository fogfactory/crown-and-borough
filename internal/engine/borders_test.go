package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// TestCreateGameSplitsImpassableBordersByVariant checks that the impassable
// borders of the generated map become marsh, lake or mountain borders by the
// terrains they separate, and that mountains cross no list.
// TestCreateGameKeepsTheBorderKinds checks that the tagged borders of the
// generated map reach the game state, and that the neighbor lists of each
// kind are what the rules expect.
func TestCreateGameKeepsTheBorderKinds(t *testing.T) {
	assets := loadGameTestAssets(t)
	players := []PlayerInit{{Name: "One"}, {Name: "Two"}, {Name: "Three"}, {Name: "Four"}}
	mapData, err := GenerateMap("variant-test", len(players), assets)
	if err != nil {
		t.Fatalf("GenerateMap: %v", err)
	}
	game, err := CreateGameFromMap("variant-test", mapData, players, 10, testBalance(), assets)
	if err != nil {
		t.Fatalf("CreateGameFromMap: %v", err)
	}
	counts := map[models.BorderKind]int{}
	for index, territory := range game.Territories {
		if !slices.Equal(territory.Borders, mapData.Territories[index].Borders) {
			t.Fatalf("%s: borders differ from the generated map", territory.ID)
		}
		attack := territory.Neighbors(models.ReachAttack)
		support := territory.Neighbors(models.ReachSupport)
		for _, border := range territory.Borders {
			counts[border.Kind]++
			want := map[models.BorderKind][3]bool{
				models.BorderNone:      {true, true, true},
				models.BorderMarsh:     {false, true, true},
				models.BorderLake:      {false, false, true},
				models.BorderMountains: {false, false, false},
			}[border.Kind]
			got := [3]bool{slices.Contains(attack, border.ID), slices.Contains(support, border.ID), territory.Crosses(models.ReachManeuver, border.ID)}
			if got != want {
				t.Errorf("%s-%s (%s): attack/support/maneuver = %v, want %v", territory.ID, border.ID, border.Kind, got, want)
			}
		}
	}
	if counts[models.BorderMarsh] == 0 || counts[models.BorderLake] == 0 {
		t.Errorf("the generated map should carry marsh and lake borders, got %v", counts)
	}
}

// setBorderKind changes the kind of the border between two territories, on both
// sides.
func setBorderKind(state *models.GameState, first, second models.TerritoryID, kind models.BorderKind) {
	for index := range state.Territories {
		territory := &state.Territories[index]
		other := models.TerritoryID("")
		switch territory.ID {
		case first:
			other = second
		case second:
			other = first
		default:
			continue
		}
		for border := range territory.Borders {
			if territory.Borders[border].ID == other {
				territory.Borders[border].Kind = kind
			}
		}
	}
}
