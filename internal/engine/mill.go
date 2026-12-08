package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

// millProduction is one mill's computed production and its single
// beneficiary this turn (see #195): reused by supply resolution, by the
// upgrade payment sources, and by the mill production forecast, so all three
// agree on exactly one destination per mill.
type millProduction struct {
	millID           models.TerritoryID
	ownerID          *models.PlayerID
	infrastructureID models.InfraID
	level            int
	destinationID    models.TerritoryID
	// fiefCapitalID is the capital of the mill owner's fief holding the mill,
	// read with the rest of the snapshot, before a famine auto-pillage can
	// dissolve the fief.
	fiefCapitalID models.TerritoryID
	tithed        int // part diverted to the tithing players of its bishopric
	production    int // base mill production, 0 when suppressed by bad weather
	bonus         int // fair-weather bonus, equal to level when it applies
	suppressed    int // production lost to bad weather, equal to level when it applies
}

// total is the mill's harvest-and-weather-adjusted production actually
// credited to its destination this turn.
func (mill millProduction) total() int {
	return mill.production + mill.bonus
}

// computeMillProduction lists every mill's production and single destination
// this turn, sorted by the mill's own trigram. It is a pure read of ctx
// (weather regions, infrastructure, control) and never mutates state. Every
// mill produces: an uncontrolled one (outside every fief and capital, with no
// player army on it) stocks its production on its own territory, like a
// neutral village (#470).
func computeMillProduction(ctx *resolutionContext) []millProduction {
	var mills []millProduction
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		infrastructure := ctx.infrastructureAt(territoryID)
		if infrastructure == nil || infrastructure.Type != models.InfraTypeMill {
			continue
		}
		production, bonus, suppressed := millWeatherProduction(ctx, territoryID, infrastructure.Level)
		rawProduction, rawBonus, _ := millRawProduction(ctx, territoryID, infrastructure.Level)
		var fiefCapitalID models.TerritoryID
		if owner := controllerPointer(ctx.controllerNow, territoryID); owner != nil {
			if fief := ctx.territoryFief(*owner, territoryID); fief != nil {
				fiefCapitalID = fief.CapitalTerritoryID
			}
		}
		mills = append(mills, millProduction{
			fiefCapitalID:    fiefCapitalID,
			millID:           territoryID,
			ownerID:          controllerPointer(ctx.controllerNow, territoryID),
			infrastructureID: infrastructure.ID,
			level:            infrastructure.Level,
			destinationID:    millRecipient(ctx, territoryID),
			production:       production,
			bonus:            bonus,
			suppressed:       suppressed,
			tithed:           rawProduction + rawBonus - production - bonus,
		})
	}
	return mills
}

// millWeatherProduction applies the weather calamity and bonus cards to one
// mill's level-based production: bad weather suppresses it entirely, fair
// weather doubles it (see #191). It returns the parts a sourceProductionParts
// accumulates: mill (renamed production here), bonus, and suppressed.
func millWeatherProduction(ctx *resolutionContext, millID models.TerritoryID, level int) (production, bonus, suppressed int) {
	production, bonus, suppressed = millRawProduction(ctx, millID, level)
	region := regionForTerritory(ctx, millID)
	// A tithed bishopric's mills hand their production to the capitals of the
	// tithing players, who collect it as capital production (tithe.go).
	diverted := ctx.titheDiversion(region, production+bonus)
	fromBonus := min(bonus, diverted)
	bonus -= fromBonus
	production -= diverted - fromBonus
	return production, bonus, suppressed
}

// millRawProduction is a mill's weather-adjusted production before any tithe
// diversion.
func millRawProduction(ctx *resolutionContext, millID models.TerritoryID, level int) (production, bonus, suppressed int) {
	region := regionForTerritory(ctx, millID)
	if ctx.badWeatherRegions[region] {
		return 0, 0, level * ctx.balance.MillProduction
	}
	production = level * ctx.balance.MillProduction
	if ctx.fairWeatherRegions[region] {
		bonus = production
	}
	return production, bonus, 0
}

// millRecipient is the single infrastructure credited by one mill's
// production (economie.md, "Moulin"): the nearest village, else the nearest
// castle, within supply_range steps of the mill and under the same allegiance
// as the mill (a controlled mill feeds an infrastructure of the same
// controller, a neutral mill a neutral one), else the mill's own territory.
func millRecipient(ctx *resolutionContext, millID models.TerritoryID) models.TerritoryID {
	return millRecipientIn(ctx, millID, ctx.controllerNow)
}

// millRecipientIn is millRecipient on the control read by view: the winter
// upgrade payment reads the start-of-winter control, the ravitaillement the
// current one. A village always beats a castle, however far; ruins are never
// destinations (except a fief's capital castle, see hasActiveSettlement). The
// path never crosses a cell held by an army of another allegiance, but may end
// on such a cell: the stock it receives there belongs to the occupant. Ties
// break on the ascending trigram.
func millRecipientIn(ctx *resolutionContext, millID models.TerritoryID, view controlView) models.TerritoryID {
	millOwner, millControlled := view(millID)
	foreign := func(territoryID models.TerritoryID) bool {
		army := ctx.currentArmyAt(territoryID)
		if army == nil {
			return false
		}
		if millControlled {
			return army.OwnerID != millOwner
		}
		return army.OwnerID != models.NeutralPlayerID
	}
	sameAllegiance := func(territoryID models.TerritoryID) bool {
		owner, controlled := view(territoryID)
		return controlled == millControlled && (!controlled || owner == millOwner)
	}
	var best *millCandidate
	reached := map[models.TerritoryID]int{millID: 0}
	queue := []models.TerritoryID{millID}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		distance := reached[current]
		if distance == ctx.balance.SupplyRange {
			continue
		}
		for _, neighborID := range ctx.sortedNeighbors(current) {
			if _, visited := reached[neighborID]; visited {
				continue
			}
			reached[neighborID] = distance + 1
			if infra := ctx.infrastructureAt(neighborID); infra != nil && ctx.hasActiveSettlement(neighborID) && sameAllegiance(neighborID) {
				candidate := &millCandidate{territoryID: neighborID, village: infra.Type == models.InfraTypeVillage, distance: distance + 1}
				if best == nil || candidate.beats(best) {
					best = candidate
				}
			}
			if !foreign(neighborID) {
				queue = append(queue, neighborID)
			}
		}
	}
	if best == nil {
		return millID
	}
	return best.territoryID
}

// millCandidate is a village or castle a mill could feed.
type millCandidate struct {
	territoryID models.TerritoryID
	village     bool
	distance    int
}

// beats orders candidates: a village over a castle, then the nearer, then the
// lower trigram.
func (candidate *millCandidate) beats(other *millCandidate) bool {
	if candidate.village != other.village {
		return candidate.village
	}
	if candidate.distance != other.distance {
		return candidate.distance < other.distance
	}
	return candidate.territoryID < other.territoryID
}

// controllerPointer is the controller of territoryID in view, nil when nobody
// controls it.
func controllerPointer(view controlView, territoryID models.TerritoryID) *models.PlayerID {
	controller, controlled := view(territoryID)
	if !controlled {
		return nil
	}
	return &controller
}
