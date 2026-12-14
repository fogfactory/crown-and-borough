package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

// Sacrifice (specs/sacrifice.md): an attack led by a free noble may wager
// troops. The stake adds to the attack force (adjudicator.attackForce); once
// the combat is settled, a failed attack loses the whole stake and a won one
// only what the victory needed.

// commandedByFreeNoble reports whether a free noble of the army owner stands
// with the army.
func (ctx *resolutionContext) commandedByFreeNoble(army models.Army) bool {
	for _, nobleID := range ctx.noblesAt(army.TerritoryID) {
		noble := ctx.noblesByID[nobleID]
		if noble != nil && noble.OwnerID == army.OwnerID && noble.Status == models.NobleStatusFree {
			return true
		}
	}
	return false
}

// strongestOpposition is the force an attack had to beat: the army or
// fortification on its destination, its head-to-head opponent and every other
// attack on the destination; -1 when nothing opposed it.
func (adj *adjudicator) strongestOpposition(armyID models.ArmyID) int {
	ctx := adj.ctx
	attack := ctx.attacks[armyID]
	defender := ctx.startArmyAt(attack.target)
	opposition := -1
	if defender != nil && adj.headToHead(armyID) {
		opposition = adj.attackForce(defender.ID)
	}
	if defender != nil && !adj.moves(defender.ID) {
		opposition = max(opposition, adj.holdStrengthAgainst(*defender, armyID))
	} else if bonus := ctx.fortificationBonus(attack.target); bonus > 0 && !ctx.tunneledAttacks[armyID] && !ctx.castleOwnedByAllAttackers(attack.target) {
		opposition = max(opposition, bonus)
	}
	for _, otherID := range adj.attacksByTarget[attack.target] {
		if otherID != armyID && !adj.retiredGhost(otherID) {
			opposition = max(opposition, adj.attackForce(otherID))
		}
	}
	return opposition
}

// sacrificeLoss is the troops an attack costs its army: the whole stake when
// the attack fails, the part needed to beat the opposition when it wins.
func (adj *adjudicator) sacrificeLoss(armyID models.ArmyID) int {
	stake := adj.ctx.attacks[armyID].stake
	if !adj.moves(armyID) {
		return stake
	}
	needed := adj.strongestOpposition(armyID) + 1 - (adj.attackForce(armyID) - stake)
	return min(stake, max(0, needed))
}

// settleSacrifices deducts the losses of every stake, then the losses of the
// slaughter cards (specs/boucherie.md, settled with the sacrifices, before the
// retreats), then removes the armies they wiped out. A noble of a sacrificed
// army is captured by the army it attacked when that one holds and has a
// noble, and dies otherwise.
func (ctx *resolutionContext) settleSacrifices(adj *adjudicator) {
	losses := make(map[models.ArmyID]int)
	for _, armyID := range sortedArmyMap(ctx.attacks) {
		if ctx.attacks[armyID].stake > 0 {
			losses[armyID] = adj.sacrificeLoss(armyID)
		}
	}
	var wiped []models.ArmyID
	for _, armyID := range sortedArmyMap(losses) {
		attack, loss := ctx.attacks[armyID], losses[armyID]
		army := ctx.armiesByID[armyID]
		before := army.Size
		army.Size -= loss
		if displaced := ctx.dislodged[armyID]; displaced != nil {
			displaced.army.Size = army.Size
		}
		if loss == 0 && !attack.capped {
			continue
		}
		reason := ""
		if attack.capped {
			reason = "capped"
		}
		ctx.events = append(ctx.events, Event{
			Type: EventTypeSacrifice, Phase: 4, ArmyID: armyID, OwnerID: army.OwnerID,
			TerritoryID: attack.source, TargetID: attack.target, Troops: loss,
			SizeBefore: before, SizeAfter: army.Size, Reason: reason,
		})
		if army.Size == 0 {
			wiped = append(wiped, armyID)
		}
	}
	ruins := ctx.applySlaughters(losses)
	for _, armyID := range wiped {
		ctx.wipeOutSacrificedArmy(adj, armyID)
	}
	ctx.destroySlaughtered(ruins)
}

func (ctx *resolutionContext) wipeOutSacrificedArmy(adj *adjudicator, armyID models.ArmyID) {
	attack := ctx.attacks[armyID]
	ownerID := ctx.armiesByID[armyID].OwnerID
	var captorID models.ArmyID
	if held := ctx.startArmyAt(attack.target); held != nil && !adj.dislodged(held.ID) && !adj.moves(held.ID) && ctx.commandedByFreeNoble(*held) {
		captorID = held.ID
	}
	if record := ctx.records[armyID]; record != nil {
		record.destroyed = true
	}
	ctx.events = append(ctx.events, Event{
		Type: EventTypeArmyDestroyed, Phase: 4, ArmyID: armyID, TerritoryID: attack.source,
		TargetID: attack.target, Reason: "sacrifice",
	})
	delete(ctx.attacks, armyID)
	delete(ctx.dislodged, armyID)
	nobles := ctx.noblesAt(attack.source)
	ctx.removeArmy(armyID)
	if captorID == "" {
		ctx.killFreeNobles(ownerID, attack.source, models.DeathCauseSacrifice)
		return
	}
	captor := ctx.armiesByID[captorID]
	for _, nobleID := range nobles {
		if noble := ctx.noblesByID[nobleID]; noble != nil && noble.OwnerID == ownerID && noble.Status == models.NobleStatusFree {
			ctx.captureAmbushed(noble, captor, attack.target)
		}
	}
}
