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
	// stake is the sacrifice wagered on the attack, already cut to the army
	// size (specs/sacrifice.md); capped marks a stake that was cut.
	stake  int
	capped bool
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
	// recipientPlayer is empty when nobody receives: a neutral army or an
	// uncontrolled node.
	recipientPlayer models.PlayerID
	// path runs from the sender to the target (inclusive), over the control
	// of the start of the turn. A destination in range always has a route.
	path []models.TerritoryID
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
	record.invalidate(badWeatherReason)
}

func (ctx *resolutionContext) enumerateOrder(record *orderRecord, army models.Army) {
	order := record.order
	if order.Type == models.OrderTypeManeuver {
		ctx.enumerateManeuver(record, army)
		return
	}
	if blockedRegion, blocked := ctx.weatherBlock(order); blocked {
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
		stake := order.Stake
		if stake > 0 && !ctx.commandedByFreeNoble(army) {
			record.invalidate("sacrifice_no_noble")
			return
		}
		capped := stake > army.Size
		stake = min(stake, army.Size)
		targetID := order.TargetIDs[0]
		ctx.attacks[army.ID] = &attackIntent{armyID: army.ID, source: army.TerritoryID, target: targetID, size: army.Size, stake: stake, capped: capped}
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
		intent, reason, _ := ctx.assessTransfer(army.OwnerID, army.TerritoryID, order.TargetIDs[0])
		if reason != "" {
			record.invalidate(reason)
			return
		}
		intent.armyID = army.ID
		intent.path = ctx.transferRoute(intent.sourceID, intent.targetID, army.OwnerID)
		ctx.transfers[army.ID] = &intent
	}
}

// weatherBlock tells whether bad weather stops the order, and in which region.
// A tunnel played from the origin to a territory lets the order reach it
// whatever the weather on either side. The supported attack of an offensive
// support (`S ZZZ - YYY`) is no concern of the supporter, but its origin ZZZ
// under bad weather stops the support unless a tunnel authorizes ZZZ A YYY.
func (ctx *resolutionContext) weatherBlock(order models.Order) (models.TerritoryID, bool) {
	position := order.PositionID
	if len(order.TargetIDs) > 0 && (order.Type == models.OrderTypeAttack || order.Type == models.OrderTypeSupport) {
		destination := order.TargetIDs[len(order.TargetIDs)-1]
		if !ctx.crossable(position, destination) {
			return ctx.weatherRegion(position, destination), true
		}
		if len(order.TargetIDs) == 2 {
			origin := order.TargetIDs[0]
			if ctx.underBadWeather(origin) && !ctx.tunneled(origin, destination) {
				return regionForTerritory(ctx, origin), true
			}
		}
		return "", false
	}
	if ctx.underBadWeather(position) || ctx.badWeatherTarget(order.TargetIDs) {
		blocked := regionForTerritory(ctx, position)
		if !ctx.underBadWeather(position) {
			blocked = regionForTerritory(ctx, order.TargetIDs[0])
		}
		return blocked, true
	}
	return "", false
}

// weatherRegion is the region of the bad weather that stops an order from
// source to target: the source's when it is under it, else the target's.
func (ctx *resolutionContext) weatherRegion(source, target models.TerritoryID) models.TerritoryID {
	if ctx.underBadWeather(source) {
		return regionForTerritory(ctx, source)
	}
	return regionForTerritory(ctx, target)
}

func (ctx *resolutionContext) badWeatherTarget(targets []models.TerritoryID) bool {
	for _, targetID := range targets {
		if ctx.underBadWeather(targetID) {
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

// badWeatherReason is the reason of an order the bad weather held back: the
// order is retried the next turn.
const badWeatherReason = "bad_weather"
