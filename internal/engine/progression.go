package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

func progressChainsAndControl(ctx *resolutionContext) {
	for _, armyID := range sortedArmyMap(ctx.records) {
		record := ctx.records[armyID]
		if record.outcome == "" {
			record.invalidate("unresolved_order")
		}
		before, after, progression := ctx.progressRecord(record)
		record.progression = progression
		ctx.events = append(ctx.events, Event{
			Type:        EventTypeOrderOutcome,
			Phase:       5,
			ArmyID:      record.armyID,
			ChainID:     record.chainID,
			OrderID:     record.order.ID,
			OrderType:   record.order.Type,
			Outcome:     record.outcome,
			Reason:      record.reason,
			Progression: progression,
			SourceID:    record.order.PositionID,
			TargetID:    firstOrderTarget(record.order),
		})
		ctx.events = append(ctx.events, Event{
			Type:        EventTypeChainProgression,
			Phase:       5,
			ArmyID:      record.armyID,
			ChainID:     record.chainID,
			OrderID:     record.order.ID,
			Outcome:     record.outcome,
			Progression: progression,
			IndexBefore: before,
			IndexAfter:  after,
		})
	}
	updateTerritorialControl(ctx)
}

func firstOrderTarget(order models.Order) models.TerritoryID {
	if len(order.TargetIDs) == 0 {
		return ""
	}
	return order.TargetIDs[0]
}

func (ctx *resolutionContext) progressRecord(record *orderRecord) (int, int, Progression) {
	chain := ctx.chainsByID[record.chainID]
	if chain == nil {
		return 0, 0, ProgressionBroken
	}
	before := chain.CurrentIndex
	if record.destroyed {
		ctx.removeChain(record.chainID)
		return before, before, ProgressionBroken
	}
	if record.fused {
		ctx.removeChain(record.chainID)
		return before, len(chain.Orders), ProgressionConsumed
	}
	if record.order.Type == models.OrderTypeTransfer {
		if record.outcome == OutcomeFailure && record.reason == "insufficient_resources" {
			if record.order.Liaison == models.LiaisonModeLoop {
				return before, before, ProgressionRetried
			}
			return ctx.advanceChain(record.chainID, before)
		}
	}

	switch record.outcome {
	case OutcomeSuccess:
		if record.order.Liaison == models.LiaisonModeLoop && ctx.loopStaysOnOrder(record) {
			return before, before, ProgressionRetried
		}
		return ctx.advanceChain(record.chainID, before)
	case OutcomeFailure:
		if record.order.Liaison == models.LiaisonModeLoop {
			return before, before, ProgressionRetried
		}
		ctx.removeChain(record.chainID)
		return before, before, ProgressionBroken
	case OutcomeInvalid:
		// Bad weather is a temporary circumstance, not a player error: the
		// chain pauses on the same order and re-attempts it next season.
		if record.reason == badWeatherReason {
			return before, before, ProgressionRetried
		}
		ctx.removeChain(record.chainID)
		return before, before, ProgressionBroken
	default:
		ctx.removeChain(record.chainID)
		return before, before, ProgressionBroken
	}
}

func (ctx *resolutionContext) advanceChain(chainID models.ChainID, before int) (int, int, Progression) {
	chain := ctx.chainsByID[chainID]
	if chain == nil {
		return before, before, ProgressionBroken
	}
	chain.CurrentIndex++
	after := chain.CurrentIndex
	if after >= len(chain.Orders) {
		ctx.removeChain(chainID)
		return before, after, ProgressionConsumed
	}
	return before, after, ProgressionAdvanced
}

func (ctx *resolutionContext) removeChain(chainID models.ChainID) {
	chains := make([]models.Chain, 0, len(ctx.state.Chains)-1)
	for _, chain := range ctx.state.Chains {
		if chain.ID != chainID {
			chains = append(chains, chain)
		}
	}
	ctx.state.Chains = chains
	for index := range ctx.state.Armies {
		army := &ctx.state.Armies[index]
		if army.ChainID != nil && *army.ChainID == chainID {
			army.ChainID = nil
		}
	}
	ctx.rebuildIndexes()
}

// detachDroppedChains clears the chain of every army that followed one of the
// dropped chains, in the live armies and in the start-of-turn snapshot that
// dislodged armies are rebuilt from.
func (ctx *resolutionContext) detachDroppedChains(dropped map[models.ChainID]bool) {
	if len(dropped) == 0 {
		return
	}
	for index := range ctx.state.Armies {
		if chainID := ctx.state.Armies[index].ChainID; chainID != nil && dropped[*chainID] {
			ctx.state.Armies[index].ChainID = nil
		}
	}
	for armyID, army := range ctx.startArmiesByID {
		if army.ChainID != nil && dropped[*army.ChainID] {
			army.ChainID = nil
			ctx.startArmiesByID[armyID] = army
		}
	}
}

func (ctx *resolutionContext) freezeLoopSupport(armyID models.ArmyID) bool {
	support := ctx.supports[armyID]
	if support == nil {
		return false
	}
	if support.offensive {
		// The support only succeeds with the attack it backs: while that attack
		// does not happen, or does not succeed, the loop waits on the same order.
		// With no army left on the supported territory there is nothing to wait
		// for, and the chain moves on.
		if support.targetArmyID == "" {
			return false
		}
		attack := ctx.attacks[support.targetArmyID]
		if attack == nil || attack.target != support.destinationID {
			return true
		}
		record := ctx.records[attack.armyID]
		return record == nil || record.outcome != OutcomeSuccess
	}
	return ctx.supportedArmyOnTarget(support)
}

// updateTerritorialControl runs the two deterministic passes titres.md
// describes: control, then occupation. A fief makes control transitive
// (titres.md "Contrôle et occupation"): a non-capital member stays controlled
// by the fief's owner regardless of which army stops on it, and only the
// capital's capture transfers the whole fief (captureFiefCapital).
// Both passes iterate armies sorted by ID, which is also a stable per-army,
// per-territory order since exactly one army can occupy a territory.
//
// Control is derived from fiefs, capitals and armies, so the first pass does
// not write a controller: it walks a working copy of the start-of-resolution
// control to find which stops change it, and applies the consequences that
// are stored (a captured capital designation is cleared, a captured fief
// changes hands) with their control_changed events. Once both passes are done,
// what no longer has a controller is reported as abandoned.
func updateTerritorialControl(ctx *resolutionContext) {
	control := make(map[models.TerritoryID]models.PlayerID, len(ctx.startControl))
	for territoryID, controller := range ctx.startControl {
		control[territoryID] = controller
	}
	startOwnerAt := make(map[models.TerritoryID]models.PlayerID, len(ctx.startArmyAtTerritory))
	for territoryID, armyID := range ctx.startArmyAtTerritory {
		startOwnerAt[territoryID] = ctx.startArmiesByID[armyID].OwnerID
	}
	startFiefOwnerAt := make(map[models.FiefID]models.PlayerID, len(ctx.state.Fiefs))
	for _, fief := range ctx.state.Fiefs {
		startFiefOwnerAt[fief.ID] = fief.OwnerID
	}
	// fiefAt indexes every fief by each of its member territories once, up
	// front: neither pass appends to or removes from ctx.state.Fiefs (only
	// captureFiefCapital mutates a fief's OwnerID/HolderNobleID in
	// place), so the *models.Fief pointers below stay valid and up to date
	// across both passes instead of each re-scanning all fiefs per army.
	fiefAt := make(map[models.TerritoryID]*models.Fief, len(ctx.state.Fiefs))
	for i := range ctx.state.Fiefs {
		fief := &ctx.state.Fiefs[i]
		for _, member := range fief.Territories {
			fiefAt[member] = fief
		}
	}

	// Pass 1: control. A non-capital fief member never changes controller under
	// a visiting army: it is occupied, not conquered. A fief capital changes
	// hands only for an army with a free noble (or the exile's owner's army).
	for _, armyID := range sortedArmyMap(ctx.armiesByID) {
		army := ctx.armiesByID[armyID]
		if army.OwnerID == models.NeutralPlayerID {
			// Rebel armies occupy territory without administering it: control
			// stays with the previous owner until an army of a player stops.
			continue
		}
		fief := fiefAt[army.TerritoryID]
		if fief != nil && fief.CapitalTerritoryID != army.TerritoryID && fief.OwnerID != army.OwnerID {
			continue
		}
		if fief != nil && fief.CapitalTerritoryID == army.TerritoryID {
			// A fief capital is controlled by the fief's owner as it stands now,
			// which a claim settled earlier this turn may have changed: only an
			// army able to conquer or restore the fief takes it, any other one
			// occupies it.
			previousOwnerID := fief.OwnerID
			if !ctx.captureFiefCapital(fief, army, control) {
				continue
			}
			control[army.TerritoryID] = army.OwnerID
			ctx.clearCapitalOnControlLoss(previousOwnerID, army.TerritoryID)
			ctx.events = append(ctx.events, Event{
				Type:            EventTypeControlChanged,
				Phase:           5,
				TerritoryID:     army.TerritoryID,
				PreviousOwnerID: previousOwnerID,
				OwnerID:         army.OwnerID,
			})
			continue
		}
		previousOwnerID, controlled := control[army.TerritoryID]
		if controlled && previousOwnerID == army.OwnerID {
			continue
		}
		ownerID := army.OwnerID
		control[army.TerritoryID] = ownerID
		ctx.clearCapitalOnControlLoss(previousOwnerID, army.TerritoryID)
		ctx.events = append(ctx.events, Event{
			Type:            EventTypeControlChanged,
			Phase:           5,
			TerritoryID:     army.TerritoryID,
			PreviousOwnerID: previousOwnerID,
			OwnerID:         ownerID,
		})
	}

	// Pass 2: occupation. Any army (including a NEUTRAL revolt) stationed on
	// a fief member, capital included, whose owner differs from the fief's
	// owner occupies it against its controller (a capital an army conquered
	// this turn belongs to that army's owner, hence is not occupied). Report it once, the turn it
	// starts: a garrison that merely stays under an unchanged controller does
	// not repeat the event. A controller that changed this same turn (the
	// capital just fell, per pass 1's captureFiefCapital) always
	// reports its now-occupied members, even to an army that was already
	// sitting there under the previous controller.
	for _, armyID := range sortedArmyMap(ctx.armiesByID) {
		army := ctx.armiesByID[armyID]
		fief := fiefAt[army.TerritoryID]
		if fief == nil || fief.OwnerID == army.OwnerID {
			continue
		}
		startOwnerID, armyWasPresent := startOwnerAt[army.TerritoryID]
		// A fief that changed hands before this pass (a claim settled earlier in
		// the turn) counts as a new controller too: startControl predates it.
		controllerUnchanged := startFiefOwnerAt[fief.ID] == fief.OwnerID && ctx.startControl[army.TerritoryID] == fief.OwnerID
		if armyWasPresent && startOwnerID == army.OwnerID && controllerUnchanged {
			continue
		}
		reason := ""
		if fief.CapitalTerritoryID == army.TerritoryID {
			reason = "capital"
		}
		ctx.events = append(ctx.events, Event{
			Type:           EventTypeFiefMemberOccupied,
			Phase:          5,
			ArmyID:         army.ID,
			TerritoryID:    army.TerritoryID,
			DestinationID:  fief.CapitalTerritoryID,
			FiefID:         fief.ID,
			FiefTitle:      fief.Title,
			OwnerID:        fief.OwnerID,
			CaptorPlayerID: army.OwnerID,
			Reason:         reason,
		})
	}

	// A fief dissolved this same turn (its capital's castle pillaged) already
	// lost its membership above, in removeInfrastructureWithStock, before
	// either pass ran: a former member without a fresh army of its own is
	// reported here, with every other territory left without a controller
	// (#215).
	ctx.emitAbandonedControl(control)
}

func (ctx *resolutionContext) clearCapitalOnControlLoss(previousOwnerID models.PlayerID, territoryID models.TerritoryID) {
	if previousOwnerID == "" {
		return
	}
	for index := range ctx.state.Players {
		player := &ctx.state.Players[index]
		if player.ID != previousOwnerID || player.CapitalCastleID == nil {
			continue
		}
		infrastructure := ctx.infrastructuresByID[*player.CapitalCastleID]
		if infrastructure != nil && infrastructure.TerritoryID == territoryID {
			player.CapitalCastleID = nil
		}
	}
}

// loopStaysOnOrder reports whether a loop whose order just succeeded stays on
// it for the next season. Each order has its own condition for being done; a
// loop moves on as soon as it holds no more.
func (ctx *resolutionContext) loopStaysOnOrder(record *orderRecord) bool {
	switch record.order.Type {
	case models.OrderTypeSupport:
		return ctx.freezeLoopSupport(record.armyID)
	case models.OrderTypeTransfer:
		// Stock is left at the source.
		state, exists := ctx.state.TerritoryStates[record.order.PositionID]
		return exists && state.Resources > 0
	case models.OrderTypePillage:
		// Something is left to pillage. The order's position is where the army
		// stands: an order that does not match it is invalidated beforehand.
		infrastructure := ctx.infrastructureAt(record.order.PositionID)
		return infrastructure != nil && infrastructure.IsPillageable()
	}
	return false
}
