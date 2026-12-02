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
