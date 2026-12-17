package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// TestPlagueDeathsAreRecordedOnceAcrossRolls checks that a noble killed by the
// start-of-turn plague roll is not recorded again when the arrival roll kills
// another one the same turn: RemovedNobles must stay free of duplicates.
func TestPlagueDeathsAreRecordedOnceAcrossRolls(t *testing.T) {
	state := plagueMovementState()
	addNoble(state, "N1", "ONE", "P1", "AAA")
	addNoble(state, "N2", "TWO", "P2", "CCC")
	balance := plagueBalance()
	balance.SpecialOrders.Effects.PlagueNobleMortalityPercentage = 100
	ctx := newResolutionContext(state, balance)
	resolveSeasonEffects(ctx) // N1 stands in the region at the start: dies
	for index := range ctx.state.Nobles {
		if ctx.state.Nobles[index].ID == "N2" {
			ctx.state.Nobles[index].LocationID = "BBB" // N2 arrives in the region
		}
	}
	applyArrivalPlague(ctx)

	if len(ctx.state.Nobles) != 0 {
		t.Fatalf("nobles = %#v, want both dead", ctx.state.Nobles)
	}
	seen := map[models.NobleID]int{}
	for _, removed := range ctx.state.RemovedNobles {
		seen[removed.ID]++
	}
	if len(ctx.state.RemovedNobles) != 2 || seen["N1"] != 1 || seen["N2"] != 1 {
		t.Fatalf("removed nobles = %#v, want N1 and N2 once each", ctx.state.RemovedNobles)
	}
	if err := ctx.state.Validate(); err != nil {
		t.Fatalf("state invalid: %v", err)
	}
}
