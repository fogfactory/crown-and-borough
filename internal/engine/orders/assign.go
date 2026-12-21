package orders

import (
	"fmt"

	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// AssignChain checks the reception conditions of the current turn and
// atomically replaces the receiving army's chain. The chain must already have
// passed ParseChain and ValidateChain without error: reception does not
// validate it again. Any reception error leaves the state, its chain ID
// counter, and the emitter's capacity unchanged.
func AssignChain(game *models.GameState, chain models.Chain) error {
	if game == nil {
		return assignmentError(ErrInvalidChain, i18n.AssignmentGameNil)
	}
	if err := game.Validate(); err != nil {
		return assignmentError(ErrInvalidChain, i18n.AssignmentInvalidState, err)
	}
	if len(chain.Orders) == 0 {
		return assignmentError(ErrInvalidChain, i18n.AssignmentChainValidation, "empty chain")
	}

	indexes := indexGame(game)
	noble := indexes.noblesByID[chain.NobleID]
	if noble == nil {
		return assignmentError(ErrInvalidChain, i18n.AssignmentNobleUnknown, nobleReference(indexes, chain.NobleID))
	}
	if noble.Status == models.NobleStatusDungeon {
		return assignmentError(ErrNoblePrisoner, i18n.AssignmentNobleDungeon, nobleReference(indexes, noble.ID))
	}
	if noble.LastEmissionTurn == game.Turn {
		return assignmentError(ErrEmissionCapacity, i18n.AssignmentEmissionCapacity, nobleReference(indexes, noble.ID), game.Turn)
	}

	positionID := chain.Orders[0].PositionID
	army := armyAtTerritory(game, indexes, positionID)
	if army == nil {
		return assignmentError(ErrNoArmyOnPosition, i18n.AssignmentNoArmy, territoryReference(indexes, positionID))
	}
	if err := receivingArmyOwnershipError(indexes, positionID, army, noble.OwnerID); err != nil {
		return err
	}

	if err := attachChain(game, army, chain); err != nil {
		return err
	}
	noble.LastEmissionTurn = game.Turn
	return nil
}

// AssignChainToArmy gives chain to the army standing on its first order's
// position, whatever noble commands it: the combat simulator orders armies, not
// nobles. The chain must already name a noble that exists (chain.NobleID, the
// stand-in the state needs), whose emission capacity is left untouched. ownerID
// is the house that must own the army.
func AssignChainToArmy(game *models.GameState, chain models.Chain, ownerID models.PlayerID) error {
	if game == nil {
		return assignmentError(ErrInvalidChain, i18n.AssignmentGameNil)
	}
	if err := game.Validate(); err != nil {
		return assignmentError(ErrInvalidChain, i18n.AssignmentInvalidState, err)
	}
	if len(chain.Orders) == 0 {
		return assignmentError(ErrInvalidChain, i18n.AssignmentChainValidation, "empty chain")
	}
	indexes := indexGame(game)
	positionID := chain.Orders[0].PositionID
	army := armyAtTerritory(game, indexes, positionID)
	if army == nil {
		return assignmentError(ErrNoArmyOnPosition, i18n.AssignmentNoArmy, territoryReference(indexes, positionID))
	}
	if err := receivingArmyOwnershipError(indexes, positionID, army, ownerID); err != nil {
		return err
	}
	return attachChain(game, army, chain)
}

// attachChain replaces the chain of army by a copy of chain. Its callers
// checked the noble and the army; only the chain identifier can still clash.
func attachChain(game *models.GameState, army *models.Army, chain models.Chain) error {
	received := cloneChain(chain)
	receivedID := models.ChainID(fmt.Sprintf("C%d", game.NextChainID))
	for _, existing := range game.Chains {
		if existing.ID == receivedID {
			return assignmentError(ErrInvalidChain, i18n.AssignmentChainIDInUse, receivedID)
		}
	}
	received.ID = receivedID
	received.ArmyID = army.ID
	received.CurrentIndex = 0
	received.EmittedTurn = game.Turn
	for i := range received.Orders {
		received.Orders[i].ArmyID = army.ID
		received.Orders[i].Line = 0
	}

	replacement := make([]models.Chain, 0, len(game.Chains)+1)
	if army.ChainID != nil {
		for _, existing := range game.Chains {
			if existing.ID != *army.ChainID {
				replacement = append(replacement, existing)
			}
		}
	} else {
		replacement = append(replacement, game.Chains...)
	}
	replacement = append(replacement, received)

	game.Chains = replacement
	game.NextChainID++
	army.ChainID = &receivedID
	return nil
}
