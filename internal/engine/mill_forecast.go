package engine

import (
	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// ForecastMillIncome computes, for every player, the normal village and mill production
// they will receive on the next action turn, including the calamity already
// scheduled for the current season (like ForecastIncome/ForecastFamineRisk)
// but never a bonus card still to be played.
// Each mill credits exactly one destination (see millRecipient), so this sums
// exactly the production the player's own villages, settlements and
// self-supplied mills will receive. Like every
// ravitaillement forecast, it assumes nothing moves before resolution: mill
// control and occupancy are evaluated on the current, pre-order state, even
// though ravitaillement itself resolves on post-movement, post-combat
// positions (#208). Ravitaillement never happens in winter, so a winter
// state always forecasts nil.
func ForecastMillIncome(state *models.GameState, balance assetgen.Balance) map[models.PlayerID]int {
	return ForecastMillIncomeWith(state, balance, nil)
}

// ForecastMillIncomeWith is ForecastMillIncome projected with the regional bonus cards the viewer
// drafted (see newForecastContext).
func ForecastMillIncomeWith(state *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder) map[models.PlayerID]int {
	if state == nil || state.Season == models.SeasonWinter {
		return nil
	}
	ctx := newForecastContext(state, balance, deckOrders)
	totals := make(map[models.PlayerID]int, len(ctx.state.Players))
	for _, mill := range computeMillProduction(ctx) {
		if owner, controlled := ctx.controllerNow(mill.destinationID); controlled && !ctx.occupiedAgainstController(mill.destinationID, ctx.currentArmyAt(mill.destinationID)) {
			totals[owner] += mill.total()
		}
	}
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		if !ctx.hasInfrastructure(territoryID, models.InfraTypeVillage) {
			continue
		}
		if owner, controlled := ctx.controllerNow(territoryID); controlled && !ctx.occupiedAgainstController(territoryID, ctx.currentArmyAt(territoryID)) {
			totals[owner] += villageWeatherParts(ctx, territoryID).total()
		}
	}
	for _, ownerID := range sortedPlayerIDs(ctx.state.Players) {
		if capital, _, ok := ctx.capitalTerritory(ownerID); ok {
			totals[ownerID] += ctx.titheProductionAtCapital(capital)
		}
	}
	return totals
}

// MillProductionForecast is one mill's projected harvest-and-weather-adjusted
// production and its single destination, for the territory detail panel's
// mill line (see #195's millRecipient).
type MillProductionForecast struct {
	Production  int
	Destination models.TerritoryID
}

// ForecastMillProduction computes, for every mill, the normal production and
// single destination it will credit on the next action turn, including the
// scheduled calamity (like ForecastMillIncome).
// An uncontrolled mill is forecast on itself (#470, see millRecipient). Like
// every ravitaillement forecast, it assumes nothing moves before
// resolution (#208). Ravitaillement never happens in winter, so a winter
// state always forecasts nil.
func ForecastMillProduction(state *models.GameState, balance assetgen.Balance) map[models.TerritoryID]MillProductionForecast {
	return ForecastMillProductionWith(state, balance, nil)
}

// ForecastMillProductionWith is ForecastMillProduction projected with the regional bonus cards the viewer
// drafted (see newForecastContext).
func ForecastMillProductionWith(state *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder) map[models.TerritoryID]MillProductionForecast {
	if state == nil || state.Season == models.SeasonWinter {
		return nil
	}
	ctx := newForecastContext(state, balance, deckOrders)
	forecasts := make(map[models.TerritoryID]MillProductionForecast)
	for _, mill := range computeMillProduction(ctx) {
		forecasts[mill.millID] = MillProductionForecast{Production: mill.total(), Destination: mill.destinationID}
	}
	return forecasts
}
