package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

// enumerateRevoltAttacks turns every revolt played on a held territory into an
// attack of that territory on itself, by a NEUTRAL rebel army of the summed
// rolls and without any support. It then fights with the other attacks of the
// turn in the adjudicator: its holder may leave, may be defended, and an attack
// on its territory cuts the supports given from it. The rebels that win join
// the board (executeNormalMovements); the holder they dislodge and the rebels
// that fail retreat under the standard rules (executeRetreats).
func enumerateRevoltAttacks(ctx *resolutionContext) {
	for _, territoryID := range sortedTerritoryMap(ctx.pendingRevoltSizes) {
		size := ctx.pendingRevoltSizes[territoryID]
		if ctx.startArmyAt(territoryID) == nil {
			placeRevoltArmy(ctx, territoryID, size)
			continue
		}
		rebels := models.Army{ID: ctx.allocateArmyID(), OwnerID: models.NeutralPlayerID, TerritoryID: territoryID, Size: size}
		// Not in state.Armies nor in the territory index: the rebels exist for
		// the adjudicator alone, and the holder remains the army of the cell.
		ctx.startArmiesByID[rebels.ID] = rebels
		ctx.attacks[rebels.ID] = &attackIntent{armyID: rebels.ID, source: territoryID, target: territoryID, size: size}
		ctx.attackedTerritories[territoryID] = true
		ctx.revoltRebels[rebels.ID] = territoryID
	}
	ctx.pendingRevoltSizes = make(map[models.TerritoryID]int)
}

// isRebel reports whether the army is a rebel army of this turn's revolts.
func (ctx *resolutionContext) isRebel(armyID models.ArmyID) bool {
	_, rebel := ctx.revoltRebels[armyID]
	return rebel
}

// tookTerritory reports whether the rebel army won the fight for its territory.
func (ctx *resolutionContext) tookTerritory(rebelID models.ArmyID) bool {
	return ctx.contest.results[ctx.revoltRebels[rebelID]].winnerID == rebelID
}

// victoriousRebels lists the rebel armies that took the territory they
// attacked: they join the board with the other armies that moved.
func (ctx *resolutionContext) victoriousRebels() []models.Army {
	var winners []models.Army
	for _, rebelID := range sortedArmyMap(ctx.revoltRebels) {
		if ctx.tookTerritory(rebelID) {
			winners = append(winners, ctx.startArmiesByID[rebelID])
		}
	}
	return winners
}

// dislodgeBeatenRebels sends the rebel armies that did not take their territory
// to the retreat planner like any other beaten army: they cannot stay on a cell
// still held by its holder. Neutral armies carry no nobles and no attacker
// beat them, so they have neither riders nor an attacker origin.
func (ctx *resolutionContext) dislodgeBeatenRebels() {
	for _, rebelID := range sortedArmyMap(ctx.revoltRebels) {
		if ctx.tookTerritory(rebelID) {
			continue
		}
		ctx.dislodged[rebelID] = &dislodgedArmy{
			army:     ctx.startArmiesByID[rebelID],
			originID: ctx.revoltRebels[rebelID],
		}
	}
}
