package engine

import (
	"github.com/fogfactory/crown-and-borough/internal/models"
)

type orderRecord struct {
	armyID      models.ArmyID
	chainID     models.ChainID
	order       models.Order
	outcome     Outcome
	reason      string
	progression Progression
	destroyed   bool
	fused       bool
}

type attackIntent struct {
	armyID models.ArmyID
	source models.TerritoryID
	target models.TerritoryID
	size   int
}

type supportIntent struct {
	armyID        models.ArmyID
	source        models.TerritoryID
	targetArmyID  models.ArmyID
	targetID      models.TerritoryID
	destinationID models.TerritoryID
	offensive     bool
	applies       bool
}

type transferIntent struct {
	armyID          models.ArmyID
	sourceID        models.TerritoryID
	targetID        models.TerritoryID
	recipientArmyID models.ArmyID
	recipientPlayer models.PlayerID
}

func enumerateIntentions(ctx *resolutionContext) {
	armyIDs := make([]models.ArmyID, 0, len(ctx.startArmiesByID))
	for armyID := range ctx.startArmiesByID {
		armyIDs = append(armyIDs, armyID)
	}
	sortArmyIDs(armyIDs)
	for _, armyID := range armyIDs {
		army := ctx.startArmiesByID[armyID]
		if army.ChainID == nil {
			continue
		}
		chain := ctx.chainsByID[*army.ChainID]
		if chain == nil || chain.CurrentIndex < 0 || chain.CurrentIndex >= len(chain.Orders) {
			continue
		}
		record := &orderRecord{
			armyID:  army.ID,
			chainID: chain.ID,
			order:   chain.Orders[chain.CurrentIndex],
		}
		ctx.records[army.ID] = record
		if record.order.PositionID != army.TerritoryID {
			record.fail("position_mismatch")
			continue
		}
		ctx.enumerateOrder(record, army)
	}
}

// emitBadWeatherBlocked reports one army whose order could not run because of
// the bad weather calamity, for the season-effects section of the report.
func (ctx *resolutionContext) emitBadWeatherBlocked(army models.Army, order models.Order, regionSeed models.TerritoryID) {
	ctx.events = append(ctx.events, Event{
		Type:        EventTypeBadWeatherBlocked,
		Phase:       phaseForSeason(ctx.state.Season),
		ArmyID:      army.ID,
		OwnerID:     army.OwnerID,
		RegionSeed:  regionSeed,
		TerritoryID: army.TerritoryID,
		TargetID:    firstOrderTarget(order),
		Season:      ctx.state.Season,
		Year:        ctx.state.Year(),
	})
}

// blockForBadWeather voids the order of an army that bad weather stops in
// region.
func (ctx *resolutionContext) blockForBadWeather(record *orderRecord, army models.Army, region models.TerritoryID) {
	ctx.emitBadWeatherBlocked(army, record.order, region)
	record.invalidate("bad_weather")
}

func (ctx *resolutionContext) enumerateOrder(record *orderRecord, army models.Army) {
	order := record.order
	sourceAffected := ctx.badWeatherRegions[regionForTerritory(ctx, army.TerritoryID)]
	if order.Type == models.OrderTypeManeuver {
		ctx.enumerateManeuver(record, army, sourceAffected)
		return
	}
	if sourceAffected || ctx.badWeatherTarget(order.TargetIDs) {
		blockedRegion := regionForTerritory(ctx, army.TerritoryID)
		if !sourceAffected {
			blockedRegion = regionForTerritory(ctx, order.TargetIDs[0])
		}
		ctx.blockForBadWeather(record, army, blockedRegion)
		return
	}
	switch order.Type {
	case models.OrderTypeAttack:
		if ctx.famished[army.ID] {
			// A famished army only defends: it cannot take the offensive.
			record.invalidate("famished_attacker")
			return
		}
		targetID := order.TargetIDs[0]
		ctx.attacks[army.ID] = &attackIntent{armyID: army.ID, source: army.TerritoryID, target: targetID, size: army.Size}
		ctx.attackedTerritories[targetID] = true
	case models.OrderTypeSupport:
		// Supports are computed from the stored order once every intention
		// is known.
	case models.OrderTypePillage:
		if infrastructure := ctx.infrastructureAt(army.TerritoryID); infrastructure == nil {
			record.pillageNothing("no_infrastructure")
		} else if !infrastructure.IsPillageable() {
			record.pillageNothing("ruined_infrastructure")
		}
	case models.OrderTypeTransfer:
		targetID := order.TargetIDs[0]
		if !controlledBy(ctx.controllerAtStart, army.OwnerID, army.TerritoryID) {
			record.invalidate("transfer_source_not_controlled")
			return
		}
		intent := &transferIntent{armyID: army.ID, sourceID: army.TerritoryID, targetID: targetID}
		if targetArmy := ctx.startArmyAt(targetID); targetArmy != nil {
			if targetArmy.OwnerID == army.OwnerID || !PlayerAlive(ctx.state, targetArmy.OwnerID) {
				record.invalidate("invalid_transfer_destination")
				return
			}
			if ctx.occupiedAgainstStartController(targetID, targetArmy) {
				// The recipient army only occupies its own territory (e.g. a
				// fief member it does not own): it cannot be handed resources
				// through it (titres.md).
				record.invalidate("transfer_target_occupied")
				return
			}
			intent.recipientArmyID = targetArmy.ID
			intent.recipientPlayer = targetArmy.OwnerID
		} else {
			targetControllerID, targetControlled := ctx.controllerAtStart(targetID)
			if !targetControlled || targetControllerID == army.OwnerID || !PlayerAlive(ctx.state, targetControllerID) || !ctx.hasActiveSettlement(targetID) {
				record.invalidate("invalid_transfer_destination")
				return
			}
			intent.recipientPlayer = targetControllerID
		}
		reachable := transferNetwork(ctx, army.TerritoryID, army.OwnerID, targetID)
		if _, reachable := reachable[targetID]; !reachable {
			record.invalidate("transfer_path_blocked")
			return
		}
		ctx.transfers[army.ID] = intent
	}
}

func (ctx *resolutionContext) badWeatherTarget(targets []models.TerritoryID) bool {
	for _, targetID := range targets {
		if ctx.badWeatherRegions[regionForTerritory(ctx, targetID)] {
			return true
		}
	}
	return false
}

func (record *orderRecord) fail(reason string) {
	record.outcome = OutcomeFailure
	record.reason = reason
}

// reasonNothingToPillage is the success reason of a looping pillage that found
// nothing left to pillage; progressRecord advances the chain on it.
const reasonNothingToPillage = "nothing_to_pillage"

// pillageNothing handles a pillage with nothing left to pillage: a single
// order is invalid, while a looping one has run its course and ends without
// error so that the chain moves on.
func (record *orderRecord) pillageNothing(reason string) {
	if record.order.Liaison == models.LiaisonModeLoop {
		record.outcome = OutcomeSuccess
		record.reason = reasonNothingToPillage
		return
	}
	record.invalidate(reason)
}

func (record *orderRecord) invalidate(reason string) {
	record.outcome = OutcomeInvalid
	record.reason = reason
}
