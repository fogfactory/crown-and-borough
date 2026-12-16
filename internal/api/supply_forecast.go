package api

import (
	"sync"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// supplyForecastCacheSize bounds the cached forecasts, one per game; the
// oldest is evicted when full.
const supplyForecastCacheSize = 64

// forecastSupplyFn replays the supply phase; a variable so tests can count the
// replays.
var forecastSupplyFn = engine.ForecastSupplyWith

// SupplyForecast is the supply replay of a state: the famine risk of each
// player and the supply layers of the map. Without drafted special cards it
// does not depend on who looks at the state, so the projections of every
// viewer of one revision share it. It is read-only once computed.
type SupplyForecast struct {
	famineRisk map[models.PlayerID]engine.FamineRiskForecast
	grid       *engine.SupplyGridForecast
}

// ForecastSupply replays the supply phase of state once, without drafted
// special cards, for ProjectStateForPlayerWith.
func ForecastSupply(state *models.GameState, balance assetgen.Balance) SupplyForecast {
	return forecastSupplyWith(state, balance, nil)
}

func forecastSupplyWith(state *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder) SupplyForecast {
	famine, grid := forecastSupplyFn(state, balance, deckOrders, true)
	return SupplyForecast{famineRisk: famine, grid: grid}
}

// supplyForecastCache keeps the latest card-free forecast of each game, keyed
// by the revision (and turn and season, as a guard) of the state it was
// computed from. A state of revision zero is never cached: only a store that
// numbers its revisions vouches that the state did not change under one.
type supplyForecastCache struct {
	mu    sync.Mutex
	items map[store.GameID]supplyForecastEntry
	order []store.GameID // keys of items, oldest first
}

type supplyForecastEntry struct {
	revision store.Revision
	turn     int
	season   models.Season
	forecast SupplyForecast
}

func newSupplyForecastCache() *supplyForecastCache {
	return &supplyForecastCache{items: make(map[store.GameID]supplyForecastEntry)}
}

// get returns the forecast of the snapshot state, computing it when the game
// has none cached for this revision.
func (c *supplyForecastCache) get(snapshot store.GameSnapshot, balance assetgen.Balance) SupplyForecast {
	state := snapshot.State
	if snapshot.Revision == 0 || state == nil {
		return ForecastSupply(state, balance)
	}
	c.mu.Lock()
	entry, ok := c.items[snapshot.ID]
	c.mu.Unlock()
	if ok && entry.revision == snapshot.Revision && entry.turn == state.Turn && entry.season == state.Season {
		return entry.forecast
	}
	forecast := ForecastSupply(state, balance)
	c.mu.Lock()
	defer c.mu.Unlock()
	if current, ok := c.items[snapshot.ID]; ok {
		// Never replace a newer revision with a slower, older request.
		if current.revision > snapshot.Revision {
			return forecast
		}
	} else {
		if len(c.order) >= supplyForecastCacheSize {
			delete(c.items, c.order[0])
			c.order = c.order[1:]
		}
		c.order = append(c.order, snapshot.ID)
	}
	c.items[snapshot.ID] = supplyForecastEntry{revision: snapshot.Revision, turn: state.Turn, season: state.Season, forecast: forecast}
	return forecast
}

// projectForViewer is the state of the snapshot projected for viewerID, its
// supply forecast shared between the viewers of the same revision.
func (h *GamesHandler) projectForViewer(snapshot store.GameSnapshot, viewerID models.PlayerID) StateView {
	forecast := h.supplyForecasts.get(snapshot, h.balance)
	return projectStateWithForecast(snapshot.State, &viewerID, h.balance, nil, forecast)
}
