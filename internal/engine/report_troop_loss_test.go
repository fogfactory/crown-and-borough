package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// reportTroops is the troops of a house as the chronicle series reads them:
// the sum of the armies of its player report.
func reportTroops(t *testing.T, report TurnReport, player models.PlayerID) int {
	t.Helper()
	for _, entry := range report.Players {
		if entry.ID == player {
			total := 0
			for _, army := range entry.Armies {
				total += army.Size
			}
			return total
		}
	}
	t.Fatalf("no player report for %s", player)
	return 0
}

func stateTroops(state *models.GameState, player models.PlayerID) int {
	total := 0
	for _, army := range state.Armies {
		if army.OwnerID == player {
			total += army.Size
		}
	}
	return total
}

// The troops a sacrifice or a slaughter takes are applied in the turn that
// reports them, so the troops of the report (the series of the chronicle) drop
// by that amount at the same turn: no reinforcement offsets them here. A game
// director that forges armies between two reports hides the drop.
func TestReportTroopsDropByTheSacrificeAndSlaughterLosses(t *testing.T) {
	t.Run("sacrifice", func(t *testing.T) {
		// 3 + 1 + 1 = 5 against 6 troops: the attack fails and the stake is lost.
		before := sacrificeLine(t, 3, 6, 1, false)
		start := stateTroops(before, "P1")
		resolution, err := Resolve(before, testBalance())
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		report := BuildTurnReport(before, resolution.State, resolution.Events, nil)
		losses := eventsOfType(resolution.Events, EventTypeSacrifice)
		if len(losses) != 1 || losses[0].Troops != 1 {
			t.Fatalf("sacrifice events = %#v, want one loss of 1 troop", losses)
		}
		if got := reportTroops(t, report, "P1"); got != start-losses[0].Troops {
			t.Errorf("P1 troops = %d after the sacrifice, want %d", got, start-losses[0].Troops)
		}
	})
	t.Run("slaughter", func(t *testing.T) {
		before := slaughterLine(t, 3, 5, 2, 1)
		start := stateTroops(before, "P2")
		resolution := resolveSlaughter(t, before, 1)
		report := BuildTurnReport(before, resolution.State, resolution.Events, nil)
		event := slaughterEventOf(t, resolution.Events, "A2")
		if event.Troops == 0 {
			t.Fatalf("slaughter event = %#v, want troops lost", event)
		}
		if got := reportTroops(t, report, "P2"); got != start-event.Troops {
			t.Errorf("P2 troops = %d after the slaughter, want %d", got, start-event.Troops)
		}
	})
}
