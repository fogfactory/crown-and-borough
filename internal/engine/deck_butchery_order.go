package engine

import (
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// ButcheryVoidReason marks a butchery event whose card hit nobody: its attack
// did not take place, or it had no adversary to strike.
const ButcheryVoidReason = "butchery_void"

// ButcheryDestroyReason is the army_destroyed reason of an adversary the
// butchery reduced to zero.
const ButcheryDestroyReason = "butchery"

// butcheryCardDefinition is the butchery card (specs/boucherie.md, #930):
// "P BO AAA BBB" designates the attack from AAA to BBB, the player's own plan
// or the possible attack of another player's army. When the sacrifices are
// settled (settleSacrifices), every adversary of the attack loses troops. The
// card is consumed when it is played, with no stake or noble required.
type butcheryCardDefinition struct{}

type butcheryOrder struct {
	playerID models.PlayerID
	order    models.DeckOrder
}

func (butcheryCardDefinition) Kind() models.CardKind { return models.CardKindButchery }

func (butcheryCardDefinition) CanPlay(ctx *ExecutionContext, order models.DeckOrder) (bool, string) {
	if ctx.season == models.SeasonWinter {
		return false, "deck_order_out_of_season"
	}
	if !ctx.resolution.designatedAttackPossible(ctx.playerID, order.SourceTerritoryID, order.TargetTerritoryID) {
		return false, "butchery_no_attack"
	}
	return true, ""
}

func (butcheryCardDefinition) NewOrder(playerID models.PlayerID, order models.DeckOrder) ExecutableOrder {
	return butcheryOrder{playerID: playerID, order: order}
}

func (order butcheryOrder) Apply(ctx *ExecutionContext) {
	if applicable, reason := (butcheryCardDefinition{}).CanPlay(ctx, order.order); !applicable {
		ctx.resolution.rejectDeckOrderReason(order.playerID, order.order, reason)
		return
	}
	if !ctx.resolution.applyDeckCardOrder(order.playerID, order.order) {
		return
	}
	ctx.resolution.pendingButcheries = append(ctx.resolution.pendingButcheries, deckOrderIntent{playerID: order.playerID, order: order.order})
}

// applyPendingButcheries matches each butchery card with the attack intents
// enumerated for the turn. An attack that did not materialize (a canceled or
// invalid order) leaves the card consumed with no effect.
func applyPendingButcheries(ctx *resolutionContext) {
	for _, pending := range ctx.pendingButcheries {
		if army := ctx.designatedAttacker(pending.order); army != nil {
			ctx.butcheryAttacks[army.ID] = append(ctx.butcheryAttacks[army.ID], pending)
			continue
		}
		ctx.events = append(ctx.events, ctx.attackCardEvent(EventTypeButchery, models.CardKindButchery, pending, ButcheryVoidReason))
	}
}

// voidButcheries reports every card of a butchery that hit nobody.
func (ctx *resolutionContext) voidButcheries(cards []deckOrderIntent) {
	for _, card := range cards {
		ctx.events = append(ctx.events, ctx.attackCardEvent(EventTypeButchery, models.CardKindButchery, card, ButcheryVoidReason))
	}
}

// butcheryLoss is what every adversary of an attack loses: max(1, L) troops
// when the attack wins, max(1, ⌊L/2⌋) when it fails, L being the sacrifice loss
// of the attacking army, plus one troop per card beyond the first.
func butcheryLoss(victory bool, sacrificeLoss, cards int) int {
	base := max(1, sacrificeLoss/2)
	if victory {
		base = max(1, sacrificeLoss)
	}
	return base + cards - 1
}

// butcheryRuin is an adversary army the butchery reduced to zero, with who
// holds its nobles.
type butcheryRuin struct {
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

// applyButcheries deducts the butchery losses of every attack that carries
// cards, once the sacrifice losses are known and applied, and returns the
// adversaries wiped out. victory and the sacrifice losses are read before any
// army disappears.
func (ctx *resolutionContext) applyButcheries(losses map[models.ArmyID]int) []butcheryRuin {
	var ruins []butcheryRuin
	for _, armyID := range sortedArmyMap(ctx.butcheryAttacks) {
		cards := ctx.butcheryAttacks[armyID]
		attack, attacker := ctx.attacks[armyID], ctx.armiesByID[armyID]
		if attack == nil || attacker == nil {
			ctx.voidButcheries(cards)
			continue
		}
		victory := ctx.contest.active[armyID] && ctx.contest.results[attack.target].winnerID == armyID
		loss := butcheryLoss(victory, losses[armyID], len(cards))
		struck := false
		for _, adversaryID := range ctx.butcheryAdversaries(armyID, attack.target) {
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
			event := ctx.attackCardEvent(EventTypeButchery, models.CardKindButchery, cards[0], "")
			event.ArmyID, event.PreviousOwnerID = adversary.ID, adversary.OwnerID
			event.Troops, event.SizeBefore, event.SizeAfter, event.Cards = before-adversary.Size, before, adversary.Size, len(cards)
			ctx.events = append(ctx.events, event)
			if adversary.Size == 0 {
				ruins = append(ruins, butcheryRuin{
					armyID: adversary.ID, captorID: armyID, captorOwnerID: attacker.OwnerID,
					refuge: attack.source, target: attack.target,
				})
			}
		}
		if !struck {
			ctx.voidButcheries(cards)
		}
	}
	return ruins
}

// butcheryAdversaries lists the armies a butchery on the attack of armyID
// strikes: the challengers of the target cell and the defending army of a
// head-to-head, which wins into the origin of the attack and so no longer
// challenges the target.
func (ctx *resolutionContext) butcheryAdversaries(armyID models.ArmyID, target models.TerritoryID) []models.ArmyID {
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

// destroyButchered removes the adversaries the butchery wiped out: they do not
// retreat, and their free nobles are captured by the attacking army, or die
// when it disappeared in the same resolution.
func (ctx *resolutionContext) destroyButchered(ruins []butcheryRuin) {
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
			AttackerOriginID: ruin.refuge, TargetID: ruin.target, Reason: ButcheryDestroyReason,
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
			ctx.killFreeNobles(ownerID, territoryID, models.DeathCauseButchery)
			continue
		}
		for _, nobleID := range nobles {
			if noble := ctx.noblesByID[nobleID]; noble != nil && noble.OwnerID == ownerID && noble.Status == models.NobleStatusFree {
				ctx.captureNoble(noble, ruin.captorOwnerID, ruin.captorID, ruin.refuge)
			}
		}
	}
}
