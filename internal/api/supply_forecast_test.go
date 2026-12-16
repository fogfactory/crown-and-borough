package api

import (
	"encoding/json"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// countForecasts counts the replays of the supply phase until the test ends.
func countForecasts(t *testing.T) *int {
	t.Helper()
	count := 0
	original := forecastSupplyFn
	forecastSupplyFn = func(state *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder, withLayers bool) (map[models.PlayerID]engine.FamineRiskForecast, *engine.SupplyGridForecast) {
		count++
		return original(state, balance, deckOrders, withLayers)
	}
	t.Cleanup(func() { forecastSupplyFn = original })
	return &count
}

func forecastTestState() *models.GameState {
	state := models.NewGameState()
	state.Season = models.SeasonSummer
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	return state
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(data)
}

func TestSharedForecastIsComputedOnceForEveryViewer(t *testing.T) {
	state := forecastTestState()
	balance := assetgen.Balance{}
	count := countForecasts(t)

	forecast := ForecastSupply(state, balance)
	viewers := []models.PlayerID{"P1", "P2", models.SpectatorViewer}
	shared := make([]string, len(viewers))
	for index, viewer := range viewers {
		shared[index] = mustJSON(t, ProjectStateForPlayerWith(state, viewer, balance, forecast))
	}
	if *count != 1 {
		t.Fatalf("forecasts for %d viewers = %d, want 1", len(viewers), *count)
	}
	for index, viewer := range viewers {
		if alone := mustJSON(t, ProjectStateForPlayer(state, viewer, balance)); alone != shared[index] {
			t.Errorf("viewer %q: shared forecast changes the projection", viewer)
		}
	}
}

func TestViewerWithDeckOrdersGetsItsOwnForecast(t *testing.T) {
	state := forecastTestState()
	balance := assetgen.Balance{}
	count := countForecasts(t)
	viewer := models.PlayerID("P1")
	deckOrders := map[models.PlayerID][]models.DeckOrder{viewer: {{ID: "D1", Kind: models.CardKindFairWeather}}}

	projectStateForViewerWith(state, &viewer, balance, deckOrders)
	if *count != 1 {
		t.Fatalf("forecasts with deck orders = %d, want 1 of its own", *count)
	}
	projectStateForViewerWith(state, &viewer, balance, nil)
	if *count != 2 {
		t.Fatalf("forecasts after a card-free projection = %d, want 2", *count)
	}
}

func TestSupplyForecastCacheFollowsTheRevision(t *testing.T) {
	balance := assetgen.Balance{}
	count := countForecasts(t)
	cache := newSupplyForecastCache()
	snapshot := store.GameSnapshot{ID: "g1", Revision: 3, State: forecastTestState()}

	cache.get(snapshot, balance)
	cache.get(snapshot, balance)
	if *count != 1 {
		t.Fatalf("forecasts for one revision = %d, want 1", *count)
	}
	snapshot.Revision = 4
	cache.get(snapshot, balance)
	if *count != 2 {
		t.Fatalf("forecasts after a new revision = %d, want 2", *count)
	}
	other := store.GameSnapshot{ID: "g2", Revision: 4, State: forecastTestState()}
	cache.get(other, balance)
	if *count != 3 {
		t.Fatalf("forecasts for another game = %d, want 3", *count)
	}
	// Revision zero vouches for nothing: never cached.
	unnumbered := store.GameSnapshot{ID: "g3", State: forecastTestState()}
	cache.get(unnumbered, balance)
	cache.get(unnumbered, balance)
	if *count != 5 {
		t.Fatalf("forecasts for an unnumbered state = %d, want 5", *count)
	}
}

func TestSupplyForecastCacheIsBounded(t *testing.T) {
	cache := newSupplyForecastCache()
	for index := range supplyForecastCacheSize + 10 {
		cache.get(store.GameSnapshot{ID: store.GameID(string(rune('a'+index%26)) + string(rune('A'+index/26))), Revision: 1, State: forecastTestState()}, assetgen.Balance{})
	}
	if len(cache.items) != supplyForecastCacheSize || len(cache.order) != supplyForecastCacheSize {
		t.Fatalf("cache holds %d items, %d keys, want %d", len(cache.items), len(cache.order), supplyForecastCacheSize)
	}
}
