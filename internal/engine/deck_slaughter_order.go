package engine

import (
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// SlaughterVoidReason marks a slaughter event whose card hit nobody: its attack
// did not take place, or it had no adversary to strike.
const SlaughterVoidReason = "slaughter_void"

// SlaughterDestroyReason is the army_destroyed reason of an adversary the
// slaughter reduced to zero.
const SlaughterDestroyReason = "slaughter"

// slaughterCardDefinition is the slaughter card (specs/boucherie.md, #930):
// "P BO AAA BBB" designates the attack from AAA to BBB, the player's own plan
// or the possible attack of another player's army. When the sacrifices are
// settled (settleSacrifices), every adversary of the attack loses troops. The
// card is consumed when it is played, with no stake or noble required.
type slaughterCardDefinition struct{}

type slaughterOrder struct {
	playerID models.PlayerID
	order    models.DeckOrder
}

func (slaughterCardDefinition) Kind() models.CardKind { return models.CardKindSlaughter }

func (slaughterCardDefinition) CanPlay(ctx *ExecutionContext, order models.DeckOrder) (bool, string) {
	if ctx.season == models.SeasonWinter {
		return false, "deck_order_out_of_season"
	}
	if !ctx.resolution.designatedAttackPossible(ctx.playerID, order.SourceTerritoryID, order.TargetTerritoryID) {
		return false, "slaughter_no_attack"
	}
	return true, ""
}

func (slaughterCardDefinition) NewOrder(playerID models.PlayerID, order models.DeckOrder) ExecutableOrder {
	return slaughterOrder{playerID: playerID, order: order}
}

func (order slaughterOrder) Apply(ctx *ExecutionContext) {
	if applicable, reason := (slaughterCardDefinition{}).CanPlay(ctx, order.order); !applicable {
		ctx.resolution.rejectDeckOrderReason(order.playerID, order.order, reason)
		return
	}
	if !ctx.resolution.applyDeckCardOrder(order.playerID, order.order) {
		return
	}
	ctx.resolution.pendingSlaughters = append(ctx.resolution.pendingSlaughters, deckOrderIntent{playerID: order.playerID, order: order.order})
}

// applyPendingSlaughters matches each slaughter card with the attack intents
// enumerated for the turn. An attack that did not materialize (a canceled or
// invalid order) leaves the card consumed with no effect.
func applyPendingSlaughters(ctx *resolutionContext) {
	for _, pending := range ctx.pendingSlaughters {
		if army := ctx.designatedAttacker(pending.order); army != nil {
			ctx.slaughterAttacks[army.ID] = append(ctx.slaughterAttacks[army.ID], pending)
			continue
		}
		ctx.events = append(ctx.events, ctx.attackCardEvent(EventTypeSlaughter, models.CardKindSlaughter, pending, SlaughterVoidReason))
	}
}

// voidSlaughters reports every card of a slaughter that hit nobody.
func (ctx *resolutionContext) voidSlaughters(cards []deckOrderIntent) {
	for _, card := range cards {
		ctx.events = append(ctx.events, ctx.attackCardEvent(EventTypeSlaughter, models.CardKindSlaughter, card, SlaughterVoidReason))
	}
}

// slaughterLoss is what every adversary of an attack loses: max(1, L) troops
// when the attack wins, max(1, ⌊L/2⌋) when it fails, L being the sacrifice loss
// of the attacking army, plus one troop per card beyond the first.
func slaughterLoss(victory bool, sacrificeLoss, cards int) int {
	base := max(1, sacrificeLoss/2)
	if victory {
		base = max(1, sacrificeLoss)
	}
	return base + cards - 1
}

// slaughterRuin is an adversary army the slaughter reduced to zero, with who
// holds its nobles.
type slaughterRuin struct {
	armyID models.ArmyID
	// captorID is the attacking army; once it is wiped out by its sacrifice
	// nobody captures the nobles of the ruin, which die.
	captorID      models.ArmyID
	captorOwnerID models.PlayerID
	// refuge is where the nobles of the ruin stand: the origin of the attack,
	// where the attacker leaves from (they ride with it when it wins).
	refuge models.TerritoryID
	target models.TerritoryID
}

// applySlaughters deducts the slaughter losses of every attack that carries
// cards, once the sacrifice losses are known and applied, and returns the
// adversaries wiped out. victory and the sacrifice losses are read before any
// army disappears.
func (ctx *resolutionContext) applySlaughters(losses map[models.ArmyID]int) []slaughterRuin {
	var ruins []slaughterRuin
	for _, armyID := range sortedArmyMap(ctx.slaughterAttacks) {
		cards := ctx.slaughterAttacks[armyID]
		attack, attacker := ctx.attacks[armyID], ctx.armiesByID[armyID]
		if attack == nil || attacker == nil {
			ctx.voidSlaughters(cards)
			continue
		}
		victory := ctx.contest.active[armyID] && ctx.contest.results[attack.target].winnerID == armyID
		loss := slaughterLoss(victory, losses[armyID], len(cards))
		struck := false
		for _, adversaryID := range ctx.slaughterAdversaries(armyID, attack.target) {
			adversary := ctx.armiesByID[adversaryID]
			if adversary == nil || adversary.OwnerID == attacker.OwnerID || adversary.Size == 0 {
				continue
			}
			struck = true
			before := adversary.Size
			adversary.Size -= min(loss, before)
			if displaced := ctx.dislodged[adversary.ID]; displaced != nil {
				displaced.army.Size = adversary.Size
			}
			event := ctx.attackCardEvent(EventTypeSlaughter, models.CardKindSlaughter, cards[0], "")
			event.ArmyID, event.PreviousOwnerID = adversary.ID, adversary.OwnerID
			event.Troops, event.SizeBefore, event.SizeAfter, event.Cards = before-adversary.Size, before, adversary.Size, len(cards)
			ctx.events = append(ctx.events, event)
			if adversary.Size == 0 {
				ruins = append(ruins, slaughterRuin{
					armyID: adversary.ID, captorID: armyID, captorOwnerID: attacker.OwnerID,
					refuge: attack.source, target: attack.target,
				})
			}
		}
		if !struck {
			ctx.voidSlaughters(cards)
		}
	}
	return ruins
}

// slaughterAdversaries lists the armies a slaughter on the attack of armyID
// strikes: the challengers of the target cell and the defending army of a
// head-to-head, which wins into the origin of the attack and so no longer
// challenges the target.
func (ctx *resolutionContext) slaughterAdversaries(armyID models.ArmyID, target models.TerritoryID) []models.ArmyID {
	var ids []models.ArmyID
	for _, contender := range ctx.contest.results[target].contenders {
		if contender.ArmyID != "" && contender.ArmyID != armyID {
			ids = append(ids, contender.ArmyID)
		}
	}
	if defender := ctx.startArmyAt(target); defender != nil {
		if opposing := ctx.attacks[defender.ID]; opposing != nil && opposing.target == ctx.attacks[armyID].source && !slices.Contains(ids, defender.ID) {
			ids = append(ids, defender.ID)
		}
	}
	return ids
}

// destroySlaughtered removes the adversaries the slaughter wiped out: they do not
// retreat, and their free nobles are captured by the attacking army, or die
// when it disappeared in the same resolution.
func (ctx *resolutionContext) destroySlaughtered(ruins []slaughterRuin) {
	for _, ruin := range ruins {
		army := ctx.armiesByID[ruin.armyID]
		if army == nil {
			continue
		}
		if record := ctx.records[ruin.armyID]; record != nil {
			record.destroyed = true
		}
		ctx.events = append(ctx.events, Event{
			Type: EventTypeArmyDestroyed, Phase: 4, ArmyID: ruin.armyID, TerritoryID: army.TerritoryID,
			AttackerOriginID: ruin.refuge, TargetID: ruin.target, Reason: SlaughterDestroyReason,
		})
		if attack := ctx.attacks[ruin.armyID]; attack != nil {
			// An attacker that never enters its target dislodges nobody.
			for dislodgedID, displaced := range ctx.dislodged {
				if displaced.originID == attack.target && displaced.attackerOriginID == attack.source {
					delete(ctx.dislodged, dislodgedID)
				}
			}
		}
		delete(ctx.attacks, ruin.armyID)
		delete(ctx.dislodged, ruin.armyID)
		ownerID, territoryID := army.OwnerID, army.TerritoryID
		nobles := ctx.noblesAt(territoryID)
		ctx.removeArmy(ruin.armyID)
		if ctx.armiesByID[ruin.captorID] == nil {
			ctx.killFreeNobles(ownerID, territoryID, models.DeathCauseSlaughter)
			continue
		}
		for _, nobleID := range nobles {
			if noble := ctx.noblesByID[nobleID]; noble != nil && noble.OwnerID == ownerID && noble.Status == models.NobleStatusFree {
				ctx.captureNoble(noble, ruin.captorOwnerID, ruin.captorID, ruin.refuge)
			}
		}
	}
}
