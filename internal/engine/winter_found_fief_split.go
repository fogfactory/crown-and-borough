package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

// splitFief detaches the group of a T F order from origin, the fief holding
// its capital, to constitute a new fief at a lower cost (titres.md § Scission
// d'un fief). The group size, duplicates, noble ownership and title were
// checked by the caller; every control below runs before the payment, so a
// rejected order never spends resources, and it reads the current state so
// several splits can follow one another in the same winter.
func splitFief(ctx *ExecutionContext, winterOrder models.WinterOrder, noble *models.Noble, title models.FiefTitle, origin *models.Fief) {
	resolution := ctx.resolution
	nobleID := noble.ID
	playerID := ctx.playerID
	territories := winterOrder.TerritoryIDs
	capitalID := territories[0]
	if origin.OwnerID != playerID {
		resolution.rejectWinterOrder(playerID, winterOrder, "fief_not_owned")
		return
	}
	seen := make(map[models.TerritoryID]bool, len(territories))
	for _, territoryID := range territories {
		seen[territoryID] = true
	}

	for _, territoryID := range territories {
		if !resolution.territoryExists(territoryID) {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "unknown_territory", territoryID)
			return
		}
		if resolution.fiefContaining(territoryID) != origin {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "split_not_same_fief", territoryID)
			return
		}
		if territoryID == origin.CapitalTerritoryID {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "split_origin_capital", territoryID)
			return
		}
		if resolution.occupiedAgainstStartController(territoryID, resolution.currentArmyAt(territoryID)) {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "fief_territory_occupied_by_other_player", territoryID)
			return
		}
	}

	if !requireLiveCastle(resolution, playerID, winterOrder, capitalID) {
		return
	}
	if !fiefGroupContiguous(resolution, territories) {
		resolution.rejectWinterOrder(playerID, winterOrder, "fief_not_contiguous")
		return
	}
	// The new fief must rank strictly below the one it leaves.
	if title.Rank() >= origin.Title.Rank() {
		resolution.rejectWinterOrder(playerID, winterOrder, "split_title_not_lower")
		return
	}
	remaining := territoriesWithout(origin.Territories, seen)
	if !fiefGroupContiguous(resolution, remaining) || len(remaining) < models.FiefMinTerritories {
		resolution.rejectWinterOrder(playerID, winterOrder, "split_origin_too_small")
		return
	}
	if !resolution.state.CanReceiveTitle(nobleID, title) {
		resolution.rejectWinterOrder(playerID, winterOrder, "succession_rank_blocked")
		return
	}

	cost := resolution.balance.Costs.SplitPerTerritory * len(territories)
	spent, debits, paid := resolution.payWinterCost(playerID, capitalID, cost)
	if !paid {
		resolution.rejectWinterOrder(playerID, winterOrder, "insufficient_resources")
		return
	}

	origin.Territories = remaining
	resolution.constituteFief(EventTypeFiefSplit, playerID, winterOrder, nobleID, noble, title, territories, spent, debits)
}

// territoriesWithout returns the territories not in removed, in order.
func territoriesWithout(territories []models.TerritoryID, removed map[models.TerritoryID]bool) []models.TerritoryID {
	kept := make([]models.TerritoryID, 0, len(territories))
	for _, territoryID := range territories {
		if !removed[territoryID] {
			kept = append(kept, territoryID)
		}
	}
	return kept
}
