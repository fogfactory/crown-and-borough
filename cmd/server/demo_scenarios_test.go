//go:build demo

package main

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// forgeDemoState applies a demo scenario to a hotseat game and hands the
// forged state to check, with the balance of the game.
func forgeDemoState(t *testing.T, scenario string, check func(*models.GameState, assetgen.Balance)) {
	t.Helper()
	_, memory := newTestServerWithStore(t, true)
	if err := createHotseatGame(context.Background(), memory); err != nil {
		t.Fatalf("createHotseatGame: %v", err)
	}
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	if err := demoRegistered(scenario, memory); err != nil {
		t.Fatalf("scenario %s: %v", scenario, err)
	}
	checked := false
	if err := memory.Forge(func(state *models.GameState) {
		checked = true
		check(state, balance)
	}); err != nil || !checked {
		t.Fatalf("forged state of %s: checked=%v err=%v", scenario, checked, err)
	}
}

// demoFief is the territories of the fief id of the forged state, capital
// first: the scenarios pick their cells on the map, the tests read them back.
func demoFief(t *testing.T, state *models.GameState, id models.FiefID) []models.TerritoryID {
	t.Helper()
	for _, fief := range state.Fiefs {
		if fief.ID == id {
			return fief.Territories
		}
	}
	t.Fatalf("the forged state has no fief %s", id)
	return nil
}

// demoArmyCell is the territory of the army with the given prefix of id and
// owner.
func demoArmyCell(t *testing.T, state *models.GameState, prefix string, owner models.PlayerID) models.TerritoryID {
	t.Helper()
	for _, army := range state.Armies {
		if army.OwnerID == owner && strings.HasPrefix(string(army.ID), prefix) {
			return army.TerritoryID
		}
	}
	t.Fatalf("the forged state has no %s army %s*", owner, prefix)
	return ""
}

func TestOccupationScenarioPaysTheOccupantAndLosesTheRent(t *testing.T) {
	forgeDemoState(t, "occupation", func(state *models.GameState, balance assetgen.Balance) {
		cells := demoFief(t, state, "ZO1")
		mid, village := cells[1], cells[2]
		income := engine.ForecastTerritoryIncome(state, balance)
		if got := income[village]; got.Kind != engine.IncomeKindOccupation || got.Beneficiary != "P2" || got.Amount == 0 || got.Destination == "" {
			t.Errorf("%s income = %+v, want a P2 occupation income at its capital", village, got)
		}
		if got := income[mid]; got.Kind != engine.IncomeKindRent || got.Beneficiary != "P1" {
			t.Errorf("%s income = %+v, want P1 rent", mid, got)
		}
		_, forecast := engine.ForecastSupplyWith(state, balance, nil, true)
		eaten := false
		for _, line := range forecast.Lines {
			if line.Owner != "P2" || line.Army != village {
				continue
			}
			for _, draw := range line.Draws {
				eaten = eaten || (draw.Source == village && draw.Amount > 0)
			}
		}
		if !eaten {
			t.Errorf("the P2 army on %s does not eat its stock: lines %+v", village, forecast.Lines)
		}
	})
}

func TestGridCutScenarioShowsEveryLayer(t *testing.T) {
	forgeDemoState(t, "grid-cut", func(state *models.GameState, balance assetgen.Balance) {
		cells := demoFief(t, state, "ZG1")
		capital, cutCell, mill, village := cells[0], cells[2], cells[3], cells[4]
		reach := demoArmyCell(t, state, "ZG", "P1")
		_, forecast := engine.ForecastSupplyWith(state, balance, nil, true)

		p1Grids := 0
		for _, grid := range forecast.Grids {
			if grid.Owner == "P1" {
				p1Grids++
				if len(grid.Nodes) == 0 {
					t.Errorf("P1 grid %+v has no node", grid)
				}
			}
		}
		if p1Grids != 2 {
			t.Errorf("P1 grids = %d, want 2 (the P2 army on %s splits the marquisate)", p1Grids, cutCell)
		}
		if !slicesContainsCut(forecast.Cuts, cutCell, "P1", "P2") {
			t.Errorf("cuts = %+v, want %s cut by P2", forecast.Cuts, cutCell)
		}

		if len(forecast.Mills) != 1 || forecast.Mills[0].Mill != mill || forecast.Mills[0].Destination != village {
			t.Errorf("mills = %+v, want the %s mill feeding the village %s", forecast.Mills, mill, village)
		}

		var drawn, cut bool
		for _, line := range forecast.Lines {
			if line.Owner != "P1" || line.Army != reach {
				continue
			}
			for _, draw := range line.Draws {
				drawn = drawn || (draw.Source == village && len(draw.Path) > 2)
			}
			for _, cutLine := range line.Cuts {
				cut = cut || (cutLine.Source == capital && cutLine.At == cutCell)
			}
		}
		if !drawn || !cut {
			t.Errorf("%s line: draws from %s = %v, cut from %s at %s = %v; lines %+v", reach, village, drawn, capital, cutCell, cut, forecast.Lines)
		}

		destination := state.Chains[len(state.Chains)-1].Orders[0].TargetIDs[0]
		transfer, err := engine.FindTransfer(state, balance, capital, destination)
		if err != nil {
			t.Fatalf("FindTransfer: %v", err)
		}
		wantCross := demoArmyCell(t, state, "ZG", "P3")
		if !transfer.Reachable || len(transfer.Interceptions) != 1 || transfer.Interceptions[0] != wantCross {
			t.Errorf("transfer %s -> %s = %+v, want a reachable path intercepted on %s", capital, destination, transfer, wantCross)
		}
	})
}

func slicesContainsCut(cuts []engine.SupplyCutLayer, node models.TerritoryID, owner, by models.PlayerID) bool {
	for _, cut := range cuts {
		if cut.Node == node && cut.Owner == owner && cut.By == by {
			return true
		}
	}
	return false
}

// TestEveryScenarioForgesAndValidates forges each registered scenario on a
// fresh hotseat game through a real MemoryStore, whose Forge validates the
// state, so a scenario hard-coding a stretch of the map cannot rot silently.
func TestEveryScenarioForgesAndValidates(t *testing.T) {
	for name := range demoScenarios {
		t.Run(name, func(t *testing.T) {
			forgeDemoState(t, name, func(*models.GameState, assetgen.Balance) {})
		})
	}
}

func TestConquestScenarioHasAWinnableTwoStepAttack(t *testing.T) {
	forgeDemoState(t, "conquest", func(state *models.GameState, _ assetgen.Balance) {
		origin := demoArmyCell(t, state, "ZC", "P1")
		sizes := map[models.ArmyID]models.Army{}
		for _, army := range state.Armies {
			sizes[army.ID] = army
		}
		attacker := sizes[*state.TerritoryStates[origin].Army]
		if attacker.Size != 4 {
			t.Errorf("attacker %+v, want 4 troops", attacker)
		}
		// Two steps away stands the one-troop P2 army, through a free cell.
		found := false
		for _, mid := range demoAdjacency(state, models.ReachAttack)[origin] {
			if state.TerritoryStates[mid].Army != nil {
				continue
			}
			for _, far := range demoAdjacency(state, models.ReachAttack)[mid] {
				if army := state.TerritoryStates[far].Army; army != nil && far != origin {
					target := sizes[*army]
					found = found || (target.OwnerID == "P2" && target.Size == 1)
				}
			}
		}
		if !found {
			t.Errorf("no one-troop P2 army two steps from %s through a free cell", origin)
		}
	})
}

func TestSupportScenarioHasATriangleAndACommander(t *testing.T) {
	forgeDemoState(t, "support", func(state *models.GameState, _ assetgen.Balance) {
		base := demoArmyCell(t, state, "ZS", "P1")
		adjacency := demoAdjacency(state, models.ReachAttack)
		triangle := false
		for _, first := range adjacency[base] {
			for _, second := range adjacency[base] {
				triangle = triangle || (first < second && state.TerritoryStates[first].Army == nil &&
					state.TerritoryStates[second].Army == nil && slices.Contains(adjacency[first], second))
			}
		}
		if !triangle {
			t.Errorf("%s touches no two free cells that touch each other", base)
		}
		capital := playerCapitalTerritory(state, "P1")
		if state.TerritoryStates[capital].Army == nil {
			t.Error("the P1 capital has no army")
		}
		count := 0
		for _, army := range state.Armies {
			if army.OwnerID == "P1" {
				count++
			}
		}
		if count != 3 {
			t.Errorf("P1 armies = %d, want 3", count)
		}
		commander := ownedNobles(state, "P1")[1]
		if state.Nobles[commander].LocationID != base {
			t.Errorf("commander on %s, want %s", state.Nobles[commander].LocationID, base)
		}
	})
}

// TestEveryScenarioForgesOnAnotherMap forges each scenario on maps of other
// seeds (4 players): the scenarios pick their cells on the map, so none may
// depend on the default one. A scenario that needs a terrain or a shape the map
// does not have (a lake and a marsh next to one cell, room around a capital...)
// fails loudly at forge time, naming what is missing; these seeds are known to
// offer every shape, a new scenario must be forged on them too.
func TestEveryScenarioForgesOnAnotherMap(t *testing.T) {
	for _, seed := range []string{"another-seed", "demo-map-2", "kingdom-of-tests"} {
		t.Run(seed, func(t *testing.T) {
			t.Setenv("SEED", seed)
			t.Setenv("PLAYERS", "4")
			for name := range demoScenarios {
				t.Run(name, func(t *testing.T) {
					forgeDemoState(t, name, func(*models.GameState, assetgen.Balance) {})
				})
			}
		})
	}
}

func TestGridWideScenarioShowsEveryPattern(t *testing.T) {
	forgeDemoState(t, "grid-wide", func(state *models.GameState, balance assetgen.Balance) {
		duchy, county, marquisate := demoFief(t, state, "ZW1"), demoFief(t, state, "ZW2"), demoFief(t, state, "ZW3")
		if len(duchy) < 6 || len(county) != 4 || len(marquisate) != 5 {
			t.Errorf("fiefs of %d, %d and %d territories, want a duchy (6 or more), a county (4) and a marquisate (5)", len(duchy), len(county), len(marquisate))
		}
		_, forecast := engine.ForecastSupplyWith(state, balance, nil, true)

		touching := false
		for _, link := range forecast.Inactive {
			touching = touching || (link.A == county[1] && link.B == marquisate[0]) || (link.B == county[1] && link.A == marquisate[0])
		}
		if !touching {
			t.Errorf("inactive links = %+v, want one between the village %s (P1) and the castle %s (P2)", forecast.Inactive, county[1], marquisate[0])
		}
		if !slicesContainsCut(forecast.Cuts, duchy[2], "P1", "P2") || !slicesContainsCut(forecast.Cuts, marquisate[1], "P2", "P1") {
			t.Errorf("cuts = %+v, want %s cut by P2 and %s cut by P1", forecast.Cuts, duchy[2], marquisate[1])
		}
		hungryCell := demoArmyCell(t, state, "ZWH", "P1")
		alone := false
		for _, grid := range forecast.Grids {
			alone = alone || (grid.Owner == "P1" && len(grid.Nodes) == 1 && grid.Nodes[0] == hungryCell)
		}
		if !alone {
			t.Errorf("grids = %+v, want a P1 grid of the one node %s", forecast.Grids, hungryCell)
		}

		lineOf := func(territory models.TerritoryID) engine.SupplyLineLayer {
			for _, line := range forecast.Lines {
				if line.Owner == "P1" && line.Army == territory {
					return line
				}
			}
			t.Fatalf("no P1 supply line for the army on %s: %+v", territory, forecast.Lines)
			return engine.SupplyLineLayer{}
		}
		fed := lineOf(demoArmyCell(t, state, "ZWF", "P1"))
		if fed.Need == 0 || fed.Missing != 0 || len(fed.Draws) == 0 {
			t.Errorf("fed army line = %+v, want a need fully drawn", fed)
		}
		hungry := lineOf(hungryCell)
		if hungry.Missing == 0 || len(hungry.Draws) == 0 {
			t.Errorf("hungry army line = %+v, want missing rations after drawing", hungry)
		}
		free := lineOf(demoArmyCell(t, state, "ZWN", "P1"))
		if free.Need != 0 || len(free.Draws) != 1 || free.Draws[0].Amount != 0 {
			t.Errorf("army without need line = %+v, want no need and a zero draw", free)
		}
	})
}

func TestWinterGridScenarioSplitsTheGrids(t *testing.T) {
	forgeDemoState(t, "winter-grid", func(state *models.GameState, balance assetgen.Balance) {
		fief := demoFief(t, state, "ZY1")
		capital, depot, village, mill, castle := fief[0], fief[1], fief[2], fief[3], fief[4]
		isolated := demoArmyCell(t, state, "ZYI", "P1")
		_, forecast := engine.ForecastSupplyWith(state, balance, nil, true)
		if forecast == nil || len(forecast.Lines) != 0 {
			t.Fatalf("winter forecast = %#v, want the grids and no supply line", forecast)
		}
		gridOf := func(node models.TerritoryID) int {
			for index, grid := range forecast.Grids {
				if grid.Owner == "P1" && slices.Contains(grid.Nodes, node) {
					return index
				}
			}
			return -1
		}
		main := gridOf(capital)
		if main < 0 || gridOf(depot) != main || gridOf(village) != main {
			t.Errorf("grids = %+v, want the capital, the depot %s and the village %s in one grid", forecast.Grids, depot, village)
		}
		if gridOf(castle) == main || gridOf(isolated) == main || gridOf(castle) == gridOf(isolated) {
			t.Errorf("grids = %+v, want the castle %s and the isolated village %s apart from the capital's grid and from each other", forecast.Grids, castle, isolated)
		}
		if !slicesContainsCut(forecast.Cuts, mill, "P1", "P2") {
			t.Errorf("cuts = %+v, want the mill %s cut by P2", forecast.Cuts, mill)
		}

		// The winter: the capital's grid repatriates and hands out, the others keep their stock (halved).
		resolution, err := engine.ResolveWinter(state, balance, nil)
		if err != nil {
			t.Fatalf("ResolveWinter: %v", err)
		}
		stocks := resolution.State.TerritoryStates
		if got := stocks[isolated].Resources; got != 8 {
			t.Errorf("isolated village %s stock = %d, want ceil(16/2) = 8: nothing repatriated from another grid", isolated, got)
		}
		if got := stocks[castle].Resources; got != 3 {
			t.Errorf("cut castle %s stock = %d, want ceil(5/2) = 3: nothing repatriated from a cut node", castle, got)
		}
		if got := stocks[village].Resources; got != 1 {
			t.Errorf("village %s stock = %d, want its reserve of 1, halved", village, got)
		}

		// The orders to try: the village of the capital's grid is fortified by the
		// stocks of that grid; the isolated village is recruited at and fortified by its own stock.
		preview, err := engine.PreviewOrders(state, balance, "P1", engine.OrdersInput{
			Winter: []engine.WinterSubmission{{Player: "P1", Lines: "C C " + string(village) + "\nR T " + string(isolated) + "\nC C " + string(isolated)}},
		})
		if err != nil {
			t.Fatalf("PreviewOrders: %v", err)
		}
		if len(preview.Winter) != 3 {
			t.Fatalf("winter lines = %#v, want the three tries", preview.Winter)
		}
		for index, line := range preview.Winter {
			if !line.Applied || line.Cost == 0 {
				t.Fatalf("line %d = %#v, want it applied and paid", index+1, line)
			}
			for _, debit := range line.Debits {
				ownGrid := debit.Territory == isolated
				if (index == 0) == ownGrid || debit.Territory == castle {
					t.Errorf("line %d debits = %v, want the capital's grid for line 1, and the stock of %s alone for the others (never the cut castle %s)", index+1, line.Debits, isolated, castle)
				}
			}
		}
	})
}

func TestDemoFinishedScenario(t *testing.T) {
	forgeDemoState(t, "finished", func(state *models.GameState, balance assetgen.Balance) {
		if !engine.GameFinished(state, balance) {
			t.Fatal("the game is not finished")
		}
		outcome := engine.ResolveVictory(state, balance)
		if !slices.Equal(outcome.Major, []models.PlayerID{"P1"}) {
			t.Errorf("major winners = %v, want P1 alone", outcome.Major)
		}
	})
}

func TestGiftScenarioHoldsFullHandsAndTokens(t *testing.T) {
	forgeDemoState(t, "gift", func(state *models.GameState, balance assetgen.Balance) {
		for _, player := range []models.PlayerID{"P1", "P2", "P3"} {
			bonus, noble := len(state.SpecialDeck.Hands[player]), len(state.NobleDeck.Hands[player])
			if bonus != 2 || noble != 1 || bonus+noble != balance.SpecialOrders.HandLimit {
				t.Errorf("%s holds %d bonus and %d noble cards, want a full hand of 2 + 1", player, bonus, noble)
			}
		}
		for _, player := range state.Players {
			if engine.EmbassyTokensOf(state, balance, player.ID) < 1 {
				t.Errorf("%s holds no embassy token", player.ID)
			}
		}
	})
}
