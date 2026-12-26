package engine

import (
	"fmt"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// NobleCountOf returns the living nobles of the house: free, hostage or held in
// a dungeon. Dead and removed nobles are no longer in state.Nobles.
func NobleCountOf(state *models.GameState, playerID models.PlayerID) int {
	count := 0
	for _, noble := range state.Nobles {
		if noble.OwnerID == playerID {
			count++
		}
	}
	return count
}

// NobleLimitOf is the house's current noble cap: the base balance value
// raised by the bonus of every noble of the house, whatever its status or
// marriage (each bastard adds one), then clamped to the balance maximum.
func NobleLimitOf(state *models.GameState, balance assetgen.Balance, playerID models.PlayerID) int {
	limit := balance.NobleLimit
	for _, noble := range state.Nobles {
		if noble.OwnerID == playerID {
			limit += noble.NobleLimitBonus()
		}
	}
	return min(limit, balance.NobleLimitMax)
}

// recruitNobleOrder is R N XXX YYY [EON]: it plays the noble card XXX from the
// player's hand to make the noble appear on the castle or village YYY
// (specs/succession.md § Deck de nobles). It costs no R. With EON the card
// is a lady and the D'Éon card is played with her: the noble appears
// under a male identity, and only her owner learns who hides behind it
// (specs/dames.md § D'Éon).
type recruitNobleOrder struct{ order models.WinterOrder }

func (order recruitNobleOrder) Apply(ctx *ExecutionContext) {
	resolution := ctx.resolution
	playerID := ctx.playerID
	winterOrder := order.order
	if !resolution.territoryExists(winterOrder.TerritoryID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "unknown_territory")
		return
	}
	if !resolution.controlsTerritory(playerID, winterOrder.TerritoryID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "territory_not_controlled")
		return
	}
	if !resolution.hasSettlement(winterOrder.TerritoryID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "noble_requires_settlement")
		return
	}
	army := resolution.currentArmyAt(winterOrder.TerritoryID)
	if army == nil || army.OwnerID != playerID {
		resolution.rejectWinterOrder(playerID, winterOrder, "noble_requires_owned_army")
		return
	}
	if NobleCountOf(resolution.state, playerID) >= NobleLimitOf(resolution.state, resolution.balance, playerID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "noble_limit_reached")
		return
	}
	card, handIndex, inHand := resolution.state.NobleDeck.HandCard(playerID, models.NobleCardKindNoble, winterOrder.CardCode)
	if !inHand {
		resolution.rejectWinterOrder(playerID, winterOrder, "card_not_in_hand")
		return
	}
	eonIndex, poolIndex := -1, -1
	fromReserve := false
	if winterOrder.Eon {
		if card.Sex != models.SexFemale {
			resolution.rejectWinterOrder(playerID, winterOrder, "dignity_female_only")
			return
		}
		if _, eonIndex, inHand = resolution.state.NobleDeck.HandCard(playerID, models.NobleCardKindDignity, models.DignityEonCardCode); !inHand {
			resolution.rejectWinterOrder(playerID, winterOrder, "card_not_in_hand")
			return
		}
		fromReserve = resolution.hasReservedMaleCard()
		if !fromReserve {
			if poolIndex = resolution.firstFreeMaleName(); poolIndex < 0 {
				resolution.rejectWinterOrder(playerID, winterOrder, "no_free_name")
				return
			}
		}
	}
	territory := resolution.territoriesByID[winterOrder.TerritoryID]
	noble := models.Noble{
		ID:               nextNobleID(resolution.state.Nobles, resolution.state.RemovedNobles),
		Code:             card.Code,
		Name:             fmt.Sprintf("%s de %s", card.Name, territory.Name),
		Sex:              card.Sex,
		OwnerID:          playerID,
		LocationID:       winterOrder.TerritoryID,
		Status:           models.NobleStatusFree,
		LastEmissionTurn: 0,
		PlacedTurn:       resolution.state.Turn,
	}
	resolution.consumeNobleCard(playerID, handIndex, noble.ID)
	if winterOrder.Eon {
		// The lady's card left the hand first: the dignity card slid down.
		if eonIndex > handIndex {
			eonIndex--
		}
		resolution.consumeNobleCard(playerID, eonIndex, noble.ID)
		identity := resolution.takeMaleIdentity(fromReserve, poolIndex, noble.ID)
		noble.SecretCode, noble.SecretName, noble.SecretSex = noble.Code, noble.Name, noble.Sex
		noble.Code = identity.Code
		noble.Name = fmt.Sprintf("%s de %s", identity.Name, territory.Name)
		noble.Sex = models.SexMale
		noble.Dignities = []models.Dignity{models.DignityDEon}
	}
	resolution.state.Nobles = append(resolution.state.Nobles, noble)
	resolution.rebuildIndexes()
	// The public event only shows the noble as it appears: nothing tells that
	// a dignity or a lady is involved.
	resolution.events = append(resolution.events, Event{
		Type:        EventTypeRecruit,
		Phase:       phaseForSeason(resolution.state.Season),
		OwnerID:     playerID,
		OrderID:     winterOrder.ID,
		TerritoryID: winterOrder.TerritoryID,
		NobleID:     noble.ID,
		NobleCode:   models.NobleCode(noble.Code),
		NobleName:   resolution.state.NobleDisplayName(noble),
	})
	if winterOrder.Eon {
		orderCopy := winterOrder
		resolution.events = append(resolution.events, Event{
			Type:        EventTypeEonIdentity,
			Phase:       phaseForSeason(resolution.state.Season),
			OwnerID:     playerID,
			OrderID:     winterOrder.ID,
			TerritoryID: winterOrder.TerritoryID,
			NobleID:     noble.ID,
			NobleCode:   models.NobleCode(noble.Code),
			NobleName:   resolution.state.NobleDisplayName(noble),
			SecretCode:  models.NobleCode(noble.SecretCode),
			SecretName:  noble.SecretName,
			Dignity:     models.DignityDEon,
			WinterOrder: &orderCopy,
		})
	}
}
