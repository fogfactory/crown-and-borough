package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

type foundFiefOrder struct{ order models.WinterOrder }

// Apply constitutes a fief (T F, titres.md, #194). Every control below runs
// before any payment, so a rejected order never spends resources.
func (order foundFiefOrder) Apply(ctx *ExecutionContext) {
	resolution := ctx.resolution
	playerID := ctx.playerID
	winterOrder := order.order

	nobleID, exists := resolution.noblesByCode[winterOrder.NobleCode]
	if !exists {
		resolution.rejectWinterOrder(playerID, winterOrder, "unknown_noble")
		return
	}
	noble := resolution.noblesByID[nobleID]
	if noble == nil || noble.OwnerID != playerID {
		resolution.rejectWinterOrder(playerID, winterOrder, "fief_holder_not_owned")
		return
	}

	territories := winterOrder.TerritoryIDs
	seen := make(map[models.TerritoryID]bool, len(territories))
	for _, territoryID := range territories {
		if seen[territoryID] {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "fief_duplicate_territory", territoryID)
			return
		}
		seen[territoryID] = true
	}
	if len(territories) < models.FiefMinTerritories {
		resolution.rejectWinterOrder(playerID, winterOrder, "fief_too_small")
		return
	}
	title, ok := models.FiefTitleForSize(len(territories))
	if !ok {
		resolution.rejectWinterOrder(playerID, winterOrder, "fief_too_small")
		return
	}

	// A group whose capital already belongs to a fief detaches it from that
	// fief (titres.md § Scission d'un fief) instead of founding a new one.
	if resolution.territoryExists(territories[0]) {
		if origin := resolution.fiefContaining(territories[0]); origin != nil {
			splitFief(ctx, winterOrder, noble, title, origin)
			return
		}
	}

	for _, territoryID := range territories {
		if !resolution.territoryExists(territoryID) {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "unknown_territory", territoryID)
			return
		}
		if !resolution.controlsTerritory(playerID, territoryID) {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "territory_not_controlled", territoryID)
			return
		}
		if resolution.fiefContaining(territoryID) != nil {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "fief_territory_already_in_fief", territoryID)
			return
		}
		// Other castles than the capital's are tolerated in the group; only an
		// enemy or neutral (revolt) army stationed there blocks constitution.
		if resolution.occupiedAgainstStartController(territoryID, resolution.currentArmyAt(territoryID)) {
			resolution.rejectWinterOrderAt(playerID, winterOrder, "fief_territory_occupied_by_other_player", territoryID)
			return
		}
	}

	capitalID := territories[0]
	if !requireLiveCastle(resolution, playerID, winterOrder, capitalID) {
		return
	}
	if !fiefGroupContiguous(resolution, territories) {
		resolution.rejectWinterOrder(playerID, winterOrder, "fief_not_contiguous")
		return
	}

	if !resolution.state.CanReceiveTitle(nobleID, title) {
		resolution.rejectWinterOrder(playerID, winterOrder, "succession_rank_blocked")
		return
	}

	// A royal W F on the capital pays the constitution (politique.md § Octroi
	// gratuit de fief).
	cost := resolution.balance.Costs.FiefPerTerritory * len(territories)
	if resolution.hasFoundAccord(capitalID) {
		cost = 0
	}
	spent, debits, paid := resolution.payWinterCost(playerID, capitalID, cost)
	if !paid {
		resolution.rejectWinterOrder(playerID, winterOrder, "insufficient_resources")
		return
	}

	resolution.constituteFief(EventTypeFiefFounded, playerID, winterOrder, nobleID, noble, title, territories, spent, debits)
}

// constituteFief appends the new fief (capital first in territories) held by
// noble and records its event; shared by a founding and a split.
func (ctx *resolutionContext) constituteFief(eventType EventType, playerID models.PlayerID, order models.WinterOrder, nobleID models.NobleID, noble *models.Noble, title models.FiefTitle, territories []models.TerritoryID, spent int, debits []StockDebit) {
	holderNobleID := nobleID
	fief := models.Fief{
		ID:                 nextFiefID(ctx.state.Fiefs),
		Title:              title,
		CapitalTerritoryID: territories[0],
		Territories:        append([]models.TerritoryID(nil), territories...),
		OwnerID:            playerID,
		HolderNobleID:      &holderNobleID,
	}
	ctx.state.Fiefs = append(ctx.state.Fiefs, fief)
	ctx.events = append(ctx.events, Event{
		Type:            eventType,
		Phase:           winterPhase,
		OwnerID:         playerID,
		OrderID:         order.ID,
		TerritoryID:     fief.CapitalTerritoryID,
		FiefID:          fief.ID,
		FiefTitle:       fief.Title,
		FiefTerritories: fief.Territories,
		NobleID:         nobleID,
		NobleCode:       models.NobleCode(noble.Code),
		NobleName:       ctx.state.NobleDisplayName(*noble),
		ResourceSpent:   spent,
		Debits:          debits,
	})
}

// fiefGroupContiguous reports whether every territory of the group is
// reachable from the others across plain borders and marshes without leaving
// the group: a fief does not span a lake.
func fiefGroupContiguous(ctx *resolutionContext, territories []models.TerritoryID) bool {
	if len(territories) == 0 {
		return true
	}
	inGroup := make(map[models.TerritoryID]bool, len(territories))
	for _, territoryID := range territories {
		inGroup[territoryID] = true
	}
	visited := map[models.TerritoryID]bool{territories[0]: true}
	queue := []models.TerritoryID{territories[0]}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighborID := range ctx.sortedNeighbors(current) {
			if !inGroup[neighborID] || visited[neighborID] {
				continue
			}
			visited[neighborID] = true
			queue = append(queue, neighborID)
		}
	}
	return len(visited) == len(inGroup)
}

// requireLiveCastle rejects the order unless capitalID holds a standing castle
// (T F capital, founded or split off). It reports whether the order may go on.
func requireLiveCastle(ctx *resolutionContext, playerID models.PlayerID, order models.WinterOrder, capitalID models.TerritoryID) bool {
	infrastructure := ctx.infrastructureAt(capitalID)
	if infrastructure == nil || infrastructure.Type != models.InfraTypeCastle {
		ctx.rejectWinterOrder(playerID, order, "fief_capital_requires_castle")
		return false
	}
	if infrastructure.Ruined {
		ctx.rejectWinterOrder(playerID, order, "fief_capital_ruined")
		return false
	}
	if ctx.castlesBuilt[capitalID] {
		ctx.rejectWinterOrder(playerID, order, "fief_capital_built_this_winter")
		return false
	}
	return true
}
