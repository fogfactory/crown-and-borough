package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// splitTestState builds on foundFiefTestState (line AAA-…-GGG, all P1, castle
// on AAA) with a duchy F1 of the seven territories held by N1 (HUG), plus a
// castle on EEE: T F HUG EEE FFF GGG detaches a barony and leaves AAA-DDD.
func splitTestState(t *testing.T) *models.GameState {
	t.Helper()
	state := foundFiefTestState(t)
	state.Fiefs = []models.Fief{{
		ID: "F1", Title: models.FiefTitleDuchy, CapitalTerritoryID: "AAA",
		Territories: []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE", "FFF", "GGG"},
		OwnerID:     "P1", HolderNobleID: nobleIDPtr("N1"),
	}}
	addInfrastructure(state, models.Infrastructure{ID: "I2", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "EEE"})
	return state
}

func splitOrder(ids ...models.TerritoryID) models.WinterOrder {
	return models.WinterOrder{NobleCode: "HUG", TerritoryID: ids[0], TerritoryIDs: ids}
}

func applySplit(ctx *resolutionContext, id models.OrderID, order models.WinterOrder) Event {
	order.ID = id
	order.Type = models.WinterOrderTypeFoundFief
	foundFiefOrder{order: order}.Apply(&ExecutionContext{resolution: ctx, playerID: "P1"})
	return ctx.events[len(ctx.events)-1]
}

func TestSplitFiefValid(t *testing.T) {
	state := splitTestState(t)
	ctx := newResolutionContext(state, testBalance())
	event := applySplit(ctx, "O1", splitOrder("EEE", "FFF", "GGG"))
	if event.Type != EventTypeFiefSplit || event.FiefTitle != models.FiefTitleBarony || event.TerritoryID != "EEE" {
		t.Fatalf("event = %#v, want fief_split barony on EEE", event)
	}
	if want := ctx.balance.Costs.SplitPerTerritory * 3; want == 0 || event.ResourceSpent != want {
		t.Errorf("ResourceSpent = %d, want %d", event.ResourceSpent, want)
	}
	if got := ctx.state.TerritoryStates["AAA"].Resources + ctx.state.TerritoryStates["EEE"].Resources; got != 50-event.ResourceSpent {
		t.Errorf("stock after payment = %d, want %d", got, 50-event.ResourceSpent)
	}
	origin := ctx.fiefByCapital("AAA")
	if want := []models.TerritoryID{"AAA", "BBB", "CCC", "DDD"}; !slices.Equal(origin.Territories, want) {
		t.Errorf("origin territories = %v, want %v", origin.Territories, want)
	}
	if origin.Title != models.FiefTitleDuchy {
		t.Errorf("origin title = %q, want duchy untouched", origin.Title)
	}
	created := ctx.fiefByCapital("EEE")
	if created == nil || created.Title != models.FiefTitleBarony || created.OwnerID != "P1" ||
		created.HolderNobleID == nil || *created.HolderNobleID != "N1" ||
		!slices.Equal(created.Territories, []models.TerritoryID{"EEE", "FFF", "GGG"}) {
		t.Errorf("new fief = %#v", created)
	}
	if !state.IsFiefCapital("EEE") {
		t.Errorf("EEE should be a fief capital (a city)")
	}
	if err := state.Validate(); err != nil {
		t.Fatalf("state invalid after split: %v", err)
	}
}

// TestSplitFiefScoreAndRoyalRent: a split adds one fief, hence one point and
// one more R of royal rent.
func TestSplitFiefScoreAndRoyalRent(t *testing.T) {
	state := splitTestState(t)
	before := ComputeScores(state, testBalance())["P1"].Titles
	rentBefore := royalRents(state)
	ctx := newResolutionContext(state, testBalance())
	if event := applySplit(ctx, "O1", splitOrder("EEE", "FFF", "GGG")); event.Type != EventTypeFiefSplit {
		t.Fatalf("event = %#v, want fief_split", event)
	}
	if after := ComputeScores(ctx.state, testBalance())["P1"].Titles; after != before+1 {
		t.Errorf("titles = %d, want %d", after, before+1)
	}
	if rentBefore != nil {
		t.Fatalf("test assumes no king: rents = %v", rentBefore)
	}
	king, queen := models.NobleID("N1"), models.NobleID("N1")
	ctx.state.King, ctx.state.Queen = &king, &queen
	total := 0
	for _, rent := range royalRents(ctx.state) {
		total += rent.amount
	}
	if want := len(ctx.state.Fiefs) + (len(ctx.state.Fiefs)+1)/2; total != want || len(ctx.state.Fiefs) != 2 {
		t.Errorf("rent total = %d with %d fiefs, want %d", total, len(ctx.state.Fiefs), want)
	}
}

func TestSplitFiefMultipleInOneWinter(t *testing.T) {
	state := splitTestState(t)
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "CCC"})
	ctx := newResolutionContext(state, testBalance())
	// The first split leaves AAA-DDD (a county-sized remainder of a duchy).
	if event := applySplit(ctx, "O1", splitOrder("EEE", "FFF", "GGG")); event.Type != EventTypeFiefSplit {
		t.Fatalf("first split = %#v", event)
	}
	// The second order reads the current state: the origin now holds AAA-DDD,
	// so detaching 3 of them would leave it with a single territory.
	event := applySplit(ctx, "O2", splitOrder("CCC", "DDD", "BBB"))
	if event.Type != EventTypeRejected || event.Reason != "split_origin_too_small" {
		t.Fatalf("second split = %#v, want split_origin_too_small", event)
	}
	if len(ctx.state.Fiefs) != 2 {
		t.Fatalf("fiefs = %d, want 2", len(ctx.state.Fiefs))
	}
}

func TestSplitFiefTwoSplitsFromLargeDuchy(t *testing.T) {
	state := splitTestState(t)
	// Extend the line with three more territories so two barony splits fit.
	for _, id := range []models.TerritoryID{"HHH", "III", "JJJ"} {
		state.Territories = append(state.Territories, territory(string(id), string(id)))
		state.TerritoryStates[id] = models.TerritoryState{}
	}
	link := func(a, b models.TerritoryID) {
		for i := range state.Territories {
			switch state.Territories[i].ID {
			case a:
				state.Territories[i].Borders = append(state.Territories[i].Borders, models.Border{ID: b, Kind: models.BorderNone})
			case b:
				state.Territories[i].Borders = append(state.Territories[i].Borders, models.Border{ID: a, Kind: models.BorderNone})
			}
		}
	}
	link("GGG", "HHH")
	link("HHH", "III")
	link("III", "JJJ")
	for _, id := range []models.TerritoryID{"HHH", "III", "JJJ"} {
		setTerritoryOwner(state, id, "P1")
	}
	state.Fiefs[0].Territories = append(state.Fiefs[0].Territories, "HHH", "III", "JJJ")
	addInfrastructure(state, models.Infrastructure{ID: "I3", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "HHH"})
	ctx := newResolutionContext(state, testBalance())
	if event := applySplit(ctx, "O1", splitOrder("HHH", "III", "JJJ")); event.Type != EventTypeFiefSplit {
		t.Fatalf("first split = %#v", event)
	}
	event := applySplit(ctx, "O2", splitOrder("EEE", "FFF", "GGG"))
	if event.Type != EventTypeFiefSplit {
		t.Fatalf("second split = %#v, want fief_split", event)
	}
	if len(ctx.state.Fiefs) != 3 || len(ctx.fiefByCapital("AAA").Territories) != 4 {
		t.Fatalf("fiefs = %#v", ctx.state.Fiefs)
	}
}

func TestSplitFiefRejections(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(state *models.GameState)
		order  models.WinterOrder
		reason string
	}{
		{name: "unknown noble", order: models.WinterOrder{NobleCode: "ZZZ", TerritoryID: "EEE", TerritoryIDs: []models.TerritoryID{"EEE", "FFF", "GGG"}}, reason: "unknown_noble"},
		{name: "noble of another player", mutate: func(s *models.GameState) { addNoble(s, "N2", "BOB", "P2", "AAA") }, order: models.WinterOrder{NobleCode: "BOB", TerritoryID: "EEE", TerritoryIDs: []models.TerritoryID{"EEE", "FFF", "GGG"}}, reason: "fief_holder_not_owned"},
		{name: "noble blocked by the line", mutate: func(s *models.GameState) { s.Fiefs[0].HolderNobleID = nil; addNoble(s, "N2", "ANN", "P1", "AAA") }, order: models.WinterOrder{NobleCode: "ANN", TerritoryID: "EEE", TerritoryIDs: []models.TerritoryID{"EEE", "FFF", "GGG"}}, reason: "succession_rank_blocked"},
		{name: "duplicate territory", order: splitOrder("EEE", "FFF", "FFF"), reason: "fief_duplicate_territory"},
		{name: "too small", order: splitOrder("EEE", "FFF"), reason: "fief_too_small"},
		{name: "unknown territory", order: splitOrder("EEE", "FFF", "ZZZ"), reason: "unknown_territory"},
		{name: "fief of another player", mutate: func(s *models.GameState) { s.Fiefs[0].OwnerID = "P2" }, order: splitOrder("EEE", "FFF", "GGG"), reason: "fief_not_owned"},
		{
			name: "group spans two fiefs",
			mutate: func(s *models.GameState) {
				s.Fiefs[0].Territories = []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE", "FFF"}
				s.Fiefs = append(s.Fiefs, models.Fief{ID: "F2", Title: models.FiefTitleBarony, CapitalTerritoryID: "GGG", Territories: []models.TerritoryID{"GGG"}, OwnerID: "P1"})
			},
			order: splitOrder("EEE", "FFF", "GGG"), reason: "split_not_same_fief",
		},
		{
			name: "free territory in a split group",
			mutate: func(s *models.GameState) {
				s.Fiefs[0].Territories = []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE", "FFF"}
			},
			order: splitOrder("EEE", "FFF", "GGG"), reason: "split_not_same_fief",
		},
		{
			name: "fief member in a group whose capital is free",
			mutate: func(s *models.GameState) {
				s.Fiefs[0].Territories = []models.TerritoryID{"AAA", "BBB", "CCC", "DDD", "EEE"}
				addInfrastructure(s, models.Infrastructure{ID: "I8", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "FFF"})
			},
			order: splitOrder("FFF", "GGG", "EEE"), reason: "fief_territory_already_in_fief",
		},
		{name: "group contains the origin capital", order: splitOrder("AAA", "BBB", "CCC"), reason: "split_origin_capital"},
		{name: "enemy army in the group", mutate: func(s *models.GameState) { placeArmyAt(s, "A9", "P2", "FFF", 2) }, order: splitOrder("EEE", "FFF", "GGG"), reason: "fief_territory_occupied_by_other_player"},
		{name: "neutral army in the group", mutate: func(s *models.GameState) { placeArmyAt(s, "A9", models.NeutralPlayerID, "GGG", 2) }, order: splitOrder("EEE", "FFF", "GGG"), reason: "fief_territory_occupied_by_other_player"},
		{name: "capital without castle", order: splitOrder("FFF", "EEE", "GGG"), reason: "fief_capital_requires_castle"},
		{
			name: "ruined castle",
			mutate: func(s *models.GameState) {
				for i := range s.Infrastructures {
					if s.Infrastructures[i].ID == "I2" {
						s.Infrastructures[i].Ruined = true
					}
				}
			},
			order: splitOrder("EEE", "FFF", "GGG"), reason: "fief_capital_ruined",
		},
		{name: "group not contiguous", order: splitOrder("EEE", "GGG", "DDD"), reason: "fief_not_contiguous"},
		{name: "title not strictly lower (barony)", mutate: func(s *models.GameState) { s.Fiefs[0].Title = models.FiefTitleBarony }, order: splitOrder("EEE", "FFF", "GGG"), reason: "split_title_not_lower"},
		{name: "same title as origin (county)", mutate: func(s *models.GameState) {
			s.Fiefs[0].Title = models.FiefTitleCounty
			addInfrastructure(s, models.Infrastructure{ID: "I9", Type: models.InfraTypeCastle, Level: 1, TerritoryID: "DDD"})
		}, order: splitOrder("DDD", "EEE", "FFF", "GGG"), reason: "split_title_not_lower"},
		{name: "origin keeps fewer than 3", order: splitOrder("EEE", "DDD", "CCC", "FFF", "GGG"), reason: "split_origin_too_small"},
		{
			name: "insufficient resources",
			mutate: func(s *models.GameState) {
				ts := s.TerritoryStates["AAA"]
				ts.Resources = 0
				s.TerritoryStates["AAA"] = ts
			},
			order: splitOrder("EEE", "FFF", "GGG"), reason: "insufficient_resources",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := splitTestState(t)
			if tc.mutate != nil {
				tc.mutate(state)
			}
			ctx := newResolutionContext(state, testBalance())
			fiefsBefore := len(state.Fiefs)
			stockBefore := state.TerritoryStates["AAA"].Resources
			event := applySplit(ctx, "O1", tc.order)
			if event.Type != EventTypeRejected || event.Reason != tc.reason {
				t.Fatalf("event = %#v, want rejected %s", event, tc.reason)
			}
			if len(ctx.state.Fiefs) != fiefsBefore || ctx.state.TerritoryStates["AAA"].Resources != stockBefore {
				t.Errorf("a rejected split must change and spend nothing")
			}
		})
	}
}
