package engine

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/models/modelstest"
)

// weatherTunnelContext is a P1 army on BBB with bad weather on AAA and CCC
// (each its own region), and the given tunnels played as source - target.
func weatherTunnelContext(tunnels ...[2]models.TerritoryID) (*resolutionContext, models.Army) {
	state := effectTestState()
	state.Territories = []models.Territory{
		{ID: "AAA", Name: "AAA", Terrain: models.TerrainPlain, Borders: modelstest.PlainBorders("BBB")},
		{ID: "BBB", Name: "BBB", Terrain: models.TerrainPlain, Borders: modelstest.PlainBorders("AAA", "CCC")},
		{ID: "CCC", Name: "CCC", Terrain: models.TerrainPlain, Borders: modelstest.PlainBorders("BBB")},
	}
	state.TerritoryStates = map[models.TerritoryID]models.TerritoryState{"AAA": {}, "BBB": {Army: armyPointer("A1")}, "CCC": {}}
	state.Regions = []models.Region{
		{ID: "AAA", Seed: "AAA", Territories: []models.TerritoryID{"AAA"}},
		{ID: "BBB", Seed: "BBB", Territories: []models.TerritoryID{"BBB"}},
		{ID: "CCC", Seed: "CCC", Territories: []models.TerritoryID{"CCC"}},
	}
	state.Armies = []models.Army{{ID: "A1", OwnerID: "P1", TerritoryID: "BBB", Size: 3}}
	ctx := newResolutionContext(state, testBalance())
	ctx.badWeatherRegions["AAA"], ctx.badWeatherRegions["CCC"] = true, true
	for _, tunnel := range tunnels {
		ctx.pendingTunnels = append(ctx.pendingTunnels, deckOrderIntent{playerID: "P1", order: models.DeckOrder{SourceTerritoryID: tunnel[0], TargetTerritoryID: tunnel[1]}})
	}
	return ctx, state.Armies[0]
}

func TestTunnelLiftsTheBadWeatherOfAnAttackASupportAndAManeuver(t *testing.T) {
	attack := models.Order{Type: models.OrderTypeAttack, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}}
	support := models.Order{Type: models.OrderTypeSupport, PositionID: "BBB", TargetIDs: []models.TerritoryID{"AAA"}}
	offensive := models.Order{Type: models.OrderTypeSupport, PositionID: "BBB", TargetIDs: []models.TerritoryID{"CCC", "AAA"}}
	cases := map[string]struct {
		order   models.Order
		tunnels [][2]models.TerritoryID
		blocked bool
	}{
		"attack, no tunnel":                             {order: attack, blocked: true},
		"attack, tunnel":                                {order: attack, tunnels: [][2]models.TerritoryID{{"BBB", "AAA"}}},
		"attack, tunnel the other way":                  {order: attack, tunnels: [][2]models.TerritoryID{{"AAA", "BBB"}}, blocked: true},
		"support, no tunnel":                            {order: support, blocked: true},
		"support, tunnel":                               {order: support, tunnels: [][2]models.TerritoryID{{"BBB", "AAA"}}},
		"offensive support, tunnel on the target only":  {order: offensive, tunnels: [][2]models.TerritoryID{{"BBB", "AAA"}}, blocked: true},
		"offensive support, the attack is tunneled too": {order: offensive, tunnels: [][2]models.TerritoryID{{"BBB", "AAA"}, {"CCC", "AAA"}}},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			ctx, army := weatherTunnelContext(test.tunnels...)
			record := &orderRecord{armyID: "A1", order: test.order}
			ctx.enumerateOrder(record, army)
			if got := record.reason == "bad_weather"; got != test.blocked {
				t.Fatalf("record = %#v, blocked = %v, want %v", record, got, test.blocked)
			}
		})
	}
}

func TestTunnelManeuverSendsNoTroopsToAnotherBadWeatherDestination(t *testing.T) {
	ctx, army := weatherTunnelContext([2]models.TerritoryID{"BBB", "AAA"})
	record := &orderRecord{armyID: "A1", order: maneuverOrder("BBB", false, models.TerritoryID("AAA"), 1, models.TerritoryID("CCC"), 1)}
	ctx.enumerateOrder(record, army)
	intent := ctx.maneuvers["A1"]
	if record.outcome != "" || intent == nil || len(intent.groups) != 1 || intent.groups[0].target != "AAA" {
		t.Fatalf("record = %#v intent = %#v, want only the tunneled destination AAA served", record, intent)
	}
}

func TestTunnelManeuverFromABadWeatherOrigin(t *testing.T) {
	ctx, army := weatherTunnelContext([2]models.TerritoryID{"BBB", "AAA"})
	ctx.badWeatherRegions["BBB"] = true
	record := &orderRecord{armyID: "A1", order: maneuverOrder("BBB", false, models.TerritoryID("AAA"), 1)}
	ctx.enumerateOrder(record, army)
	if record.outcome != "" || ctx.maneuvers["A1"] == nil {
		t.Fatalf("record = %#v, want the tunneled maneuver to leave the stricken origin", record)
	}
	other := &orderRecord{armyID: "A1", order: maneuverOrder("BBB", false, models.TerritoryID("CCC"), 1)}
	ctx.enumerateOrder(other, army)
	if other.reason != "bad_weather" {
		t.Fatalf("record = %#v, want the untunneled destination blocked", other)
	}
}

func TestTunnelAttackReasonTellsWhatTheTunnelGotPast(t *testing.T) {
	order := models.DeckOrder{SourceTerritoryID: "BBB", TargetTerritoryID: "AAA"}

	ctx, _ := weatherTunnelContext()
	if got := ctx.tunnelAttackReason(order); got != TunnelBypassWeatherReason {
		t.Fatalf("under bad weather, reason = %q, want %q", got, TunnelBypassWeatherReason)
	}

	ctx, _ = weatherTunnelContext()
	ctx.badWeatherRegions = map[models.TerritoryID]bool{}
	if got := ctx.tunnelAttackReason(order); got != TunnelIdleReason {
		t.Fatalf("under clear skies and no fortifications, reason = %q, want %q", got, TunnelIdleReason)
	}
}
