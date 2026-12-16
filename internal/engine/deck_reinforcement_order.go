package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

// reinforcementCardDefinition is the Reinforcement card (specs/ordres-speciaux.md
// § Renfort, #932): "P RF AAA" adds reinforcement_troops troops to the army
// standing on AAA, whoever owns it (a neutral army included). It costs no
// resource, may be played in any action season, and takes effect before the
// orders resolve, so the troops count in the turn's combats and movements.
type reinforcementCardDefinition struct{}

type reinforcementOrder struct {
	playerID models.PlayerID
	order    models.DeckOrder
}

func (reinforcementCardDefinition) Kind() models.CardKind { return models.CardKindReinforcement }

func (reinforcementCardDefinition) CanPlay(ctx *ExecutionContext, order models.DeckOrder) (bool, string) {
	if ctx.season == models.SeasonWinter {
		return false, "deck_order_out_of_season"
	}
	if ctx.resolution.currentArmyAt(order.TargetTerritoryID) == nil {
		return false, "reinforcement_no_army"
	}
	return true, ""
}

func (reinforcementCardDefinition) NewOrder(playerID models.PlayerID, order models.DeckOrder) ExecutableOrder {
	return reinforcementOrder{playerID: playerID, order: order}
}

func (order reinforcementOrder) Apply(ctx *ExecutionContext) {
	resolution := ctx.resolution
	if playable, reason := (reinforcementCardDefinition{}).CanPlay(ctx, order.order); !playable {
		resolution.rejectDeckOrderReason(order.playerID, order.order, reason)
		return
	}
	// The troop cap is ignored: troops above it are marked at the next winter.
	if !resolution.applyDeckCardOrder(order.playerID, order.order) {
		return
	}
	army := resolution.currentArmyAt(order.order.TargetTerritoryID)
	before := army.Size
	resolution.growArmy(army, resolution.balance.SpecialOrders.Effects.ReinforcementTroops)
	resolution.events = append(resolution.events, Event{
		Type: EventTypeReinforcement, Phase: phaseForSeason(resolution.state.Season), OwnerID: order.playerID,
		ArmyID: army.ID, TerritoryID: army.TerritoryID, CardKind: models.CardKindReinforcement,
		SizeBefore: before, SizeAfter: army.Size,
	})
}

// growArmy adds troops to an army and refreshes its start-of-turn copy, which
// the combats read.
func (ctx *resolutionContext) growArmy(army *models.Army, troops int) {
	army.Size += troops
	start := ctx.startArmiesByID[army.ID]
	start.Size = army.Size
	ctx.startArmiesByID[army.ID] = start
}
