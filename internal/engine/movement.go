package engine

import (
	"fmt"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

const (
	RetreatDestinationControlledEmpty = "controlled_empty"
	RetreatDestinationEmpty           = "empty"
	RetreatDestinationFriendlyArmy    = "friendly_army"
)

type retreatPlan struct {
	dislodged       *dislodgedArmy
	destinationID   models.TerritoryID
	hostArmyID      models.ArmyID
	destinationKind string
	destroyReason   string
	// mergedInto is set when the plan joins another army of the same owner
	// that retreats to the same empty territory.
	mergedInto *retreatPlan
}

func executeMovementsAndRetreats(ctx *resolutionContext) error {
	riders := startingRiders(ctx)
	for _, armyID := range sortedArmyMap(ctx.dislodged) {
		displaced := ctx.dislodged[armyID]
		displaced.nobleIDs = append([]models.NobleID(nil), riders[armyID]...)
	}
	if err := executeNormalMovements(ctx, riders); err != nil {
		return err
	}
	if err := ctx.rebuildOccupancy(); err != nil {
		return err
	}
	executeLocalOrders(ctx)
	if err := executeRetreats(ctx); err != nil {
		return err
	}
	return applyManeuvers(ctx)
}

func startingRiders(ctx *resolutionContext) map[models.ArmyID][]models.NobleID {
	riders := make(map[models.ArmyID][]models.NobleID, len(ctx.startArmiesByID))
	for _, armyID := range sortedArmyMap(ctx.startArmiesByID) {
		if ctx.isRebel(armyID) {
			continue
		}
		army := ctx.startArmiesByID[armyID]
		riders[armyID] = ctx.noblesAt(army.TerritoryID)
	}
	return riders
}

func executeNormalMovements(ctx *resolutionContext, riders map[models.ArmyID][]models.NobleID) error {
	live := make(map[models.ArmyID]models.Army, len(ctx.state.Armies))
	for _, army := range ctx.state.Armies {
		if ctx.dislodged[army.ID] != nil {
			continue
		}
		live[army.ID] = army
	}
	for _, rebels := range ctx.victoriousRebels() {
		live[rebels.ID] = rebels
	}
	for _, armyID := range sortedArmyMap(ctx.attacks) {
		record := ctx.records[armyID]
		if record == nil || record.outcome != OutcomeSuccess {
			continue
		}
		attack := ctx.attacks[armyID]
		army, exists := live[armyID]
		if !exists {
			return fmtMissingArmy(armyID)
		}
		army.TerritoryID = attack.target
		live[armyID] = army
		ctx.moveNobles(riders[armyID], attack.target, armyID)
		ctx.events = append(ctx.events, Event{
			Type:          EventTypeMovement,
			Phase:         4,
			ArmyID:        armyID,
			SourceID:      attack.source,
			DestinationID: attack.target,
			OrderType:     models.OrderTypeAttack,
			Outcome:       OutcomeSuccess,
		})
	}
	ctx.state.Armies = armiesFromMap(live)
	return nil
}

// rebindChain points a chain, and each of its orders, at another army.
func rebindChain(chain *models.Chain, armyID models.ArmyID) {
	chain.ArmyID = armyID
	for index := range chain.Orders {
		chain.Orders[index].ArmyID = armyID
	}
}

func armiesFromMap(armies map[models.ArmyID]models.Army) []models.Army {
	ids := sortedArmyMap(armies)
	result := make([]models.Army, 0, len(ids))
	for _, armyID := range ids {
		result = append(result, armies[armyID])
	}
	return result
}

func executeLocalOrders(ctx *resolutionContext) {
	for _, armyID := range sortedArmyMap(ctx.records) {
		record := ctx.records[armyID]
		if record.outcome != "" {
			continue
		}
		army := ctx.armiesByID[armyID]
		if army == nil {
			record.fail("army_destroyed")
			continue
		}
		switch record.order.Type {
		case models.OrderTypeManeuver:
			// Applied by applyManeuvers once the retreats are settled.
		case models.OrderTypeSupport:
			support := ctx.supports[armyID]
			record.outcome = OutcomeSuccess
			switch {
			case support == nil || !support.applies:
				record.reason = "support_void"
			case ctx.contest.cuts[armyID]:
				record.reason = "support_cut"
			default:
				record.reason = "support_applied"
			}
		case models.OrderTypePillage:
			ctx.executePillage(record, army)
		case models.OrderTypeTransfer:
			ctx.executeTransfer(record, army)
		default:
			record.invalidate("unresolved_order")
		}
	}
}

// supportedArmyOnTarget reports whether the army a defensive support targets
// still stands on the supported territory.
func (ctx *resolutionContext) supportedArmyOnTarget(support *supportIntent) bool {
	army := ctx.armiesByID[support.targetArmyID]
	return army != nil && army.TerritoryID == support.targetID
}

func (ctx *resolutionContext) executeTransfer(record *orderRecord, army *models.Army) {
	intent := ctx.transfers[army.ID]
	if intent == nil {
		record.invalidate("invalid_transfer_destination")
		return
	}
	if ctx.famished[army.ID] {
		record.fail("famished_sender")
		return
	}
	if record.order.Amount > armyCost(army.Size, ctx.balance.CostBase) {
		record.invalidate("transfer_over_capacity")
		return
	}
	sourceState := ctx.state.TerritoryStates[intent.sourceID]
	if sourceState.Resources == 0 {
		record.fail("insufficient_resources")
		return
	}
	amount := record.order.Amount
	partial := false
	if sourceState.Resources < amount {
		if record.order.Liaison != models.LiaisonModeLoop {
			record.fail("insufficient_resources")
			return
		}
		amount = sourceState.Resources
		partial = true
	}
	sourceState.Resources -= amount
	ctx.state.TerritoryStates[intent.sourceID] = sourceState
	targetState := ctx.state.TerritoryStates[intent.targetID]
	targetState.Resources += amount
	ctx.state.TerritoryStates[intent.targetID] = targetState
	record.outcome = OutcomeSuccess
	record.reason = "transferred"
	if partial {
		record.reason = "transferred_partially"
	}
	ctx.events = append(ctx.events, Event{
		Type:           EventTypeTransfer,
		Phase:          4,
		ArmyID:         army.ID,
		OtherArmyID:    intent.recipientArmyID,
		ChainID:        record.chainID,
		OrderID:        record.order.ID,
		OrderType:      record.order.Type,
		OwnerID:        army.OwnerID,
		SourceID:       intent.sourceID,
		TargetID:       intent.targetID,
		ResourceAmount: amount,
		Partial:        partial,
		Outcome:        OutcomeSuccess,
		Reason:         record.reason,
	})
}

// pillageReason is the order outcome reason of a pillage: "pillaged" when the
// infrastructure disappeared, a specific one when it was only degraded.
func pillageReason(effect PillageEffect) string {
	switch effect {
	case PillageEffectDowngraded:
		return "pillaged_downgraded"
	case PillageEffectUnfortified:
		return "pillaged_unfortified"
	case PillageEffectRuined:
		return "pillaged_ruined"
	}
	return "pillaged"
}

func (ctx *resolutionContext) executePillage(record *orderRecord, army *models.Army) {
	state := ctx.state.TerritoryStates[army.TerritoryID]
	if state.Infrastructures == nil {
		record.pillageNothing("no_infrastructure")
		return
	}
	infrastructureID := *state.Infrastructures
	infrastructure := ctx.infrastructuresByID[infrastructureID]
	if infrastructure == nil {
		record.invalidate("unknown_infrastructure")
		return
	}
	if !infrastructure.IsPillageable() {
		record.pillageNothing("ruined_infrastructure")
		return
	}
	infrastructureType := infrastructure.Type
	looted, effect := ctx.pillageInfrastructure(infrastructureID)
	credit := ctx.balance.PillageBonus + looted
	creditTerritoryID := ctx.creditNearestSettlement(army.TerritoryID, army.OwnerID, ctx.controllerAtStart, credit)
	if creditTerritoryID == "" {
		credit = 0
	}
	record.outcome = OutcomeSuccess
	record.reason = pillageReason(effect)
	ctx.events = append(ctx.events, Event{
		Type:               EventTypePillage,
		Phase:              4,
		ArmyID:             army.ID,
		TerritoryID:        army.TerritoryID,
		InfrastructureID:   infrastructureID,
		InfrastructureType: infrastructureType,
		PillageEffect:      effect,
		ResourceCredit:     credit,
		CreditTerritoryID:  creditTerritoryID,
		Outcome:            OutcomeSuccess,
	})
}

// creditNearestSettlement adds amount to the stock of the controlled
// settlement closest to startID and returns it, or "" when the owner has none
// (nothing is credited then).
func (ctx *resolutionContext) creditNearestSettlement(startID models.TerritoryID, ownerID models.PlayerID, view controlView, amount int) models.TerritoryID {
	creditTerritoryID := ctx.closestControlledSettlement(startID, ownerID, view)
	if creditTerritoryID == "" {
		return ""
	}
	creditState := ctx.state.TerritoryStates[creditTerritoryID]
	creditState.Resources += amount
	ctx.state.TerritoryStates[creditTerritoryID] = creditState
	return creditTerritoryID
}

func (ctx *resolutionContext) closestControlledSettlement(startID models.TerritoryID, ownerID models.PlayerID, view controlView) models.TerritoryID {
	return ctx.closestControlledTerritory(startID, ownerID, view, func(candidateID models.TerritoryID) bool {
		return ctx.hasActiveSettlement(candidateID)
	})
}

// closestControlledTerritory does a level-by-level BFS over support borders (plain borders and marshes)
// from startID, returning the closest territory controlled by ownerID in view
// that satisfies match, with a trigram tie-break among equidistant candidates. It
// returns "" when none is reachable.
func (ctx *resolutionContext) closestControlledTerritory(startID models.TerritoryID, ownerID models.PlayerID, view controlView, match func(models.TerritoryID) bool) models.TerritoryID {
	type queueItem struct {
		territoryID models.TerritoryID
		distance    int
	}
	queue := []queueItem{{territoryID: startID}}
	visited := map[models.TerritoryID]bool{startID: true}
	for len(queue) > 0 {
		distance := queue[0].distance
		level := make([]queueItem, 0)
		for len(queue) > 0 && queue[0].distance == distance {
			level = append(level, queue[0])
			queue = queue[1:]
		}
		candidates := make([]models.TerritoryID, 0)
		for _, item := range level {
			if controlledBy(view, ownerID, item.territoryID) && match(item.territoryID) {
				candidates = append(candidates, item.territoryID)
			}
		}
		if len(candidates) > 0 {
			sort.Slice(candidates, func(i, j int) bool {
				return candidates[i] < candidates[j]
			})
			return candidates[0]
		}
		for _, item := range level {
			for _, neighborID := range ctx.sortedNeighbors(item.territoryID) {
				if !visited[neighborID] {
					visited[neighborID] = true
					queue = append(queue, queueItem{territoryID: neighborID, distance: distance + 1})
				}
			}
		}
	}
	return ""
}

func (ctx *resolutionContext) distanceToClosestControlledSettlement(startID models.TerritoryID, ownerID models.PlayerID) int {
	if startID == "" {
		return 999999
	}
	type queueItem struct {
		territoryID models.TerritoryID
		distance    int
	}
	queue := []queueItem{{territoryID: startID, distance: 0}}
	visited := map[models.TerritoryID]bool{startID: true}
	for len(queue) > 0 {
		item := queue[0]
		queue = queue[1:]
		if controlledBy(ctx.controllerAtStart, ownerID, item.territoryID) && ctx.hasActiveSettlement(item.territoryID) {
			return item.distance
		}
		for _, neighborID := range ctx.sortedNeighbors(item.territoryID) {
			if !visited[neighborID] {
				visited[neighborID] = true
				queue = append(queue, queueItem{territoryID: neighborID, distance: item.distance + 1})
			}
		}
	}
	return 999999
}

type retreatCandidateBuckets struct {
	controlledEmpty []models.TerritoryID
	emptyOther      []models.TerritoryID
	friendlyArmies  []models.ArmyID
}

func (ctx *resolutionContext) classifyRetreatDestinations(displaced *dislodgedArmy) retreatCandidateBuckets {
	owner := displaced.army.OwnerID
	var buckets retreatCandidateBuckets

	for _, territoryID := range ctx.sortedNeighbors(displaced.originID) {
		if territoryID == displaced.attackerOriginID {
			continue
		}

		army := ctx.currentArmyAt(territoryID)
		if army != nil {
			if army.OwnerID == owner && ctx.dislodged[army.ID] == nil {
				buckets.friendlyArmies = append(buckets.friendlyArmies, army.ID)
			}
			continue
		}

		// Bucket 1: empty and anchored to the retreating army's owner: one of
		// its own fiefs' members, or its own capital (#215). A territory the
		// owner merely happened to control positionally, including one it
		// just vacated this same turn, is not an anchor and falls through to
		// bucket 2 like any other empty cell.
		if controller, anchored := ctx.anchorOwner(territoryID); anchored && controller == owner {
			buckets.controlledEmpty = append(buckets.controlledEmpty, territoryID)
			continue
		}

		// Bucket 2: empty, not attacked this turn, and no active castle: a
		// castle anchored to anyone (fief or capital) still blocks a retreat
		// there, but an unanchored, unoccupied castle is inert, like the
		// absence of one (#215).
		// A ruined castle only keeps blocking as the capital of a fief.
		castleBlocks := ctx.hasCastle(territoryID) && ctx.territoryAnchored(territoryID) &&
			(ctx.hasLiveCastle(territoryID) || ctx.fiefByCapital(territoryID) != nil)
		if !castleBlocks && !ctx.attackedTerritories[territoryID] {
			buckets.emptyOther = append(buckets.emptyOther, territoryID)
		}
	}

	ctx.sortTerritoriesBySupplyAndLex(owner, buckets.controlledEmpty)
	ctx.sortTerritoriesBySupplyAndLex(owner, buckets.emptyOther)
	ctx.sortFriendlyHosts(owner, buckets.friendlyArmies)

	return buckets
}

func (ctx *resolutionContext) sortTerritoriesBySupplyAndLex(owner models.PlayerID, territories []models.TerritoryID) {
	sort.Slice(territories, func(i, j int) bool {
		distI := ctx.distanceToClosestControlledSettlement(territories[i], owner)
		distJ := ctx.distanceToClosestControlledSettlement(territories[j], owner)
		if distI != distJ {
			return distI < distJ
		}
		return territories[i] < territories[j]
	})
}

// sortFriendlyHosts orders the friendly armies a retreat can merge into:
// hosts that are not starving come before starving ones, then the smallest
// first, then the closest to a controlled settlement, then by trigram. The
// starving status is the one carried into this turn (ctx.famished): this
// turn's ravitaillement only resolves after retreats.
func (ctx *resolutionContext) sortFriendlyHosts(owner models.PlayerID, hostIDs []models.ArmyID) {
	sort.Slice(hostIDs, func(i, j int) bool {
		if starvedI, starvedJ := ctx.famished[hostIDs[i]], ctx.famished[hostIDs[j]]; starvedI != starvedJ {
			return !starvedI
		}
		hostI := ctx.armiesByID[hostIDs[i]]
		hostJ := ctx.armiesByID[hostIDs[j]]
		sizeI := 0
		sizeJ := 0
		var territoryI, territoryJ models.TerritoryID
		if hostI != nil {
			sizeI = hostI.Size
			territoryI = hostI.TerritoryID
		}
		if hostJ != nil {
			sizeJ = hostJ.Size
			territoryJ = hostJ.TerritoryID
		}
		if sizeI != sizeJ {
			return sizeI < sizeJ
		}
		distI := ctx.distanceToClosestControlledSettlement(territoryI, owner)
		distJ := ctx.distanceToClosestControlledSettlement(territoryJ, owner)
		if distI != distJ {
			return distI < distJ
		}
		return territoryI < territoryJ
	})
}

// friendlyMergeTroops is what an army of size n adds to a friendly army it
// merges into: n − 1 troops (one is lost), or 1 when n is 1.
func friendlyMergeTroops(n int) (merged, lost int) {
	if n > 1 {
		return n - 1, 1
	}
	return 1, 0
}

func executeRetreats(ctx *resolutionContext) error {
	type dislodgedEntry struct {
		armyID   models.ArmyID
		originID models.TerritoryID
	}
	entries := make([]dislodgedEntry, 0, len(ctx.dislodged))
	for armyID, displaced := range ctx.dislodged {
		entries = append(entries, dislodgedEntry{armyID: armyID, originID: displaced.originID})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].originID != entries[j].originID {
			return entries[i].originID < entries[j].originID
		}
		return lessArmyID(entries[i].armyID, entries[j].armyID)
	})

	plans := make(map[models.ArmyID]*retreatPlan, len(ctx.dislodged))
	claims := make(map[models.TerritoryID][]*retreatPlan)

	for _, entry := range entries {
		displaced := ctx.dislodged[entry.armyID]
		buckets := ctx.classifyRetreatDestinations(displaced)
		plan := &retreatPlan{dislodged: displaced}
		plans[entry.armyID] = plan

		found := false
		for _, candidateID := range buckets.controlledEmpty {
			if len(claims[candidateID]) == 0 {
				plan.destinationID = candidateID
				plan.destinationKind = RetreatDestinationControlledEmpty
				claims[candidateID] = append(claims[candidateID], plan)
				found = true
				break
			}
		}
		if found {
			continue
		}

		for _, candidateID := range buckets.emptyOther {
			if len(claims[candidateID]) == 0 {
				plan.destinationID = candidateID
				plan.destinationKind = RetreatDestinationEmpty
				claims[candidateID] = append(claims[candidateID], plan)
				found = true
				break
			}
		}
		if found {
			continue
		}

		if len(buckets.friendlyArmies) > 0 {
			hostID := buckets.friendlyArmies[0]
			host := ctx.armiesByID[hostID]
			plan.hostArmyID = hostID
			if host != nil {
				plan.destinationID = host.TerritoryID
			}
			plan.destinationKind = RetreatDestinationFriendlyArmy
			continue
		}

		if len(buckets.controlledEmpty) > 0 {
			plan.destinationID = buckets.controlledEmpty[0]
			claims[plan.destinationID] = append(claims[plan.destinationID], plan)
		} else if len(buckets.emptyOther) > 0 {
			plan.destinationID = buckets.emptyOther[0]
			claims[plan.destinationID] = append(claims[plan.destinationID], plan)
		} else {
			plan.destroyReason = "no_retreat_destination"
		}
	}

	for _, territoryID := range sortedTerritoryMap(claims) {
		group := claims[territoryID]
		if len(group) < 2 {
			continue
		}
		sameOwner := true
		for _, plan := range group[1:] {
			if plan.dislodged.army.OwnerID != group[0].dislodged.army.OwnerID {
				sameOwner = false
				break
			}
		}
		if !sameOwner {
			for _, plan := range group {
				plan.destroyReason = "retreat_collision"
			}
			continue
		}
		// Same owner: the first army (ascending origin trigram) takes the
		// territory and the others merge into it like into a friendly army.
		host := group[0]
		for _, plan := range group[1:] {
			merged, _ := friendlyMergeTroops(plan.dislodged.army.Size)
			host.dislodged.army.Size += merged
			plan.mergedInto = host
			plan.hostArmyID = host.dislodged.army.ID
			plan.destinationKind = RetreatDestinationFriendlyArmy
		}
	}

	// Retreating armies are appended only after every merge: an append may
	// reallocate ctx.state.Armies, leaving the pointers in ctx.armiesByID (and
	// so a friendly host) aimed at the old array, where a merge would be lost.
	var relocated []models.Army
	for _, entry := range entries {
		plan := plans[entry.armyID]
		if plan.destroyReason != "" {
			ctx.destroyDislodgedArmy(plan)
			continue
		}

		displacedArmy := plan.dislodged.army

		if plan.destinationKind == RetreatDestinationFriendlyArmy {
			hostID, hostTerritory := plan.hostArmyID, plan.destinationID
			troopsMerged, troopsLost := friendlyMergeTroops(displacedArmy.Size)
			if plan.mergedInto == nil {
				host := ctx.armiesByID[plan.hostArmyID]
				if host == nil {
					plan.destroyReason = "host_disappeared"
					ctx.destroyDislodgedArmy(plan)
					continue
				}
				host.Size += troopsMerged
				hostTerritory = host.TerritoryID
			}

			ctx.moveNobles(plan.dislodged.nobleIDs, hostTerritory, hostID)
			if record := ctx.records[displacedArmy.ID]; record != nil {
				record.fused = true
			}
			ctx.events = append(ctx.events, Event{
				Type:             EventTypeRetreat,
				Phase:            4,
				ArmyID:           displacedArmy.ID,
				SourceID:         plan.dislodged.originID,
				DestinationID:    hostTerritory,
				AttackerOriginID: plan.dislodged.attackerOriginID,
				DestinationKind:  RetreatDestinationFriendlyArmy,
				HostArmyID:       hostID,
				TroopsMerged:     troopsMerged,
				TroopsLost:       troopsLost,
				Outcome:          OutcomeSuccess,
			})
			continue
		}

		army := displacedArmy
		army.TerritoryID = plan.destinationID
		relocated = append(relocated, army)
		ctx.moveNobles(plan.dislodged.nobleIDs, plan.destinationID, army.ID)
		ctx.events = append(ctx.events, Event{
			Type:             EventTypeRetreat,
			Phase:            4,
			ArmyID:           army.ID,
			SourceID:         plan.dislodged.originID,
			DestinationID:    plan.destinationID,
			AttackerOriginID: plan.dislodged.attackerOriginID,
			DestinationKind:  plan.destinationKind,
			Outcome:          OutcomeSuccess,
		})
	}
	ctx.state.Armies = append(ctx.state.Armies, relocated...)

	if err := ctx.rebuildOccupancy(); err != nil {
		return err
	}
	for _, entry := range entries {
		plan := plans[entry.armyID]
		if plan.destroyReason != "" {
			ctx.captureNoblesAfterDestruction(plan)
		}
	}
	ctx.settleAmbushes(plans)
	return nil
}

func (ctx *resolutionContext) destroyDislodgedArmy(plan *retreatPlan) {
	army := plan.dislodged.army
	if record := ctx.records[army.ID]; record != nil {
		record.destroyed = true
	}
	ctx.events = append(ctx.events, Event{
		Type:             EventTypeArmyDestroyed,
		Phase:            4,
		ArmyID:           army.ID,
		TerritoryID:      plan.dislodged.originID,
		AttackerOriginID: plan.dislodged.attackerOriginID,
		Reason:           plan.destroyReason,
	})
}

func (ctx *resolutionContext) captureNoblesAfterDestruction(plan *retreatPlan) {
	occupier := ctx.currentArmyAt(plan.dislodged.originID)
	if occupier == nil {
		return
	}
	for _, nobleID := range plan.dislodged.nobleIDs {
		noble := ctx.noblesByID[nobleID]
		if noble == nil || noble.OwnerID == occupier.OwnerID {
			continue
		}
		previousStatus := noble.Status
		noble.Status = models.NobleStatusHostage
		if noble.CapturedToDungeon() {
			noble.Status = models.NobleStatusDungeon
		}
		ctx.events = append(ctx.events, Event{
			Type:           EventTypeCapture,
			Phase:          4,
			ArmyID:         occupier.ID,
			TerritoryID:    plan.dislodged.originID,
			NobleID:        noble.ID,
			PreviousStatus: previousStatus,
			Status:         noble.Status,
			CaptorPlayerID: occupier.OwnerID,
		})
		ctx.unmaskEon(noble, 4)
	}
}

func fmtMissingArmy(armyID models.ArmyID) error {
	return fmt.Errorf("engine: expected live army %q during movement", armyID)
}
