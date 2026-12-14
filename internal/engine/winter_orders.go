package engine

import (
	"math/rand/v2"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

type ExecutableOrder interface {
	Apply(*ExecutionContext)
}

type ExecutionContext struct {
	resolution   *resolutionContext
	playerID     models.PlayerID
	season       models.Season
	firstNameRNG *rand.Rand
}

type winterOrderFactory func(models.WinterOrder) ExecutableOrder

var winterOrderFactories = map[models.WinterOrderType]winterOrderFactory{
	models.WinterOrderTypeRecruitNoble:        func(order models.WinterOrder) ExecutableOrder { return recruitNobleOrder{order: order} },
	models.WinterOrderTypeRecruitTroop:        func(order models.WinterOrder) ExecutableOrder { return recruitTroopOrder{order: order} },
	models.WinterOrderTypeDemobilizeTroop:     func(order models.WinterOrder) ExecutableOrder { return demobilizeTroopOrder{order: order} },
	models.WinterOrderTypeBuild:               func(order models.WinterOrder) ExecutableOrder { return buildOrder{order: order} },
	models.WinterOrderTypeElectCapital:        func(order models.WinterOrder) ExecutableOrder { return electCapitalOrder{order: order} },
	models.WinterOrderTypeTransferNoble:       func(order models.WinterOrder) ExecutableOrder { return transferNobleOrder{order: order} },
	models.WinterOrderTypeHostage:             func(order models.WinterOrder) ExecutableOrder { return hostageOrder{order: order} },
	models.WinterOrderTypeDungeon:             func(order models.WinterOrder) ExecutableOrder { return dungeonOrder{order: order} },
	models.WinterOrderTypeTransfer:            func(order models.WinterOrder) ExecutableOrder { return transferOrder{order: order} },
	models.WinterOrderTypeFoundFief:           func(order models.WinterOrder) ExecutableOrder { return foundFiefOrder{order: order} },
	models.WinterOrderTypeAssignFief:          func(order models.WinterOrder) ExecutableOrder { return assignFiefOrder{order: order} },
	models.WinterOrderTypeAnnexTerritory:      func(order models.WinterOrder) ExecutableOrder { return annexTerritoryOrder{order: order} },
	models.WinterOrderTypeChangeRank:          func(order models.WinterOrder) ExecutableOrder { return changeRankOrder{order: order} },
	models.WinterOrderTypeMarriage:            func(order models.WinterOrder) ExecutableOrder { return marriageOrder{order: order} },
	models.WinterOrderTypeDrawNoble:           func(order models.WinterOrder) ExecutableOrder { return drawNobleOrder{order: order} },
	models.WinterOrderTypeDignity:             func(order models.WinterOrder) ExecutableOrder { return dignityOrder{order: order} },
	models.WinterOrderTypeClaim:               func(order models.WinterOrder) ExecutableOrder { return claimOrder{order: order} },
	models.WinterOrderTypeCandidacy:           func(order models.WinterOrder) ExecutableOrder { return electionOrderEntry{order: order} },
	models.WinterOrderTypeVote:                func(order models.WinterOrder) ExecutableOrder { return electionOrderEntry{order: order} },
	models.WinterOrderTypeRitual:              func(order models.WinterOrder) ExecutableOrder { return ritualOrder{order: order} },
	models.WinterOrderTypeExcommunicate:       func(order models.WinterOrder) ExecutableOrder { return papalOrderEntry{} },
	models.WinterOrderTypeLiftExcommunication: func(order models.WinterOrder) ExecutableOrder { return papalOrderEntry{} },
	models.WinterOrderTypeBuyCardinal:         func(order models.WinterOrder) ExecutableOrder { return buyCardinalOrder{order: order} },
	models.WinterOrderTypeDissolveMarriage:    func(order models.WinterOrder) ExecutableOrder { return dissolutionOrderEntry{} },
	models.WinterOrderTypeInquiry:             func(order models.WinterOrder) ExecutableOrder { return inquiryOrderEntry{} },
	models.WinterOrderTypeTrial:               func(order models.WinterOrder) ExecutableOrder { return trialOrderEntry{} },
	models.WinterOrderTypeRoyalAnnex:          func(order models.WinterOrder) ExecutableOrder { return royalOrder{order: order} },
	models.WinterOrderTypeRoyalRank:           func(order models.WinterOrder) ExecutableOrder { return royalOrder{order: order} },
	models.WinterOrderTypeRoyalFound:          func(order models.WinterOrder) ExecutableOrder { return royalOrder{order: order} },
	models.WinterOrderTypeRoyalGrant:          func(order models.WinterOrder) ExecutableOrder { return royalOrder{order: order} },
	models.WinterOrderTypeRenounceClaim:       func(order models.WinterOrder) ExecutableOrder { return renounceClaimOrder{order: order} },
	models.WinterOrderTypeRenounceTitle:       func(order models.WinterOrder) ExecutableOrder { return renounceTitleOrder{order: order} },
	models.WinterOrderTypeDiscardNoble:        func(order models.WinterOrder) ExecutableOrder { return discardNobleCardOrder{order: order} },
}

func newExecutableWinterOrder(order models.WinterOrder) ExecutableOrder {
	factory := winterOrderFactories[order.Type]
	if factory == nil {
		return nil
	}
	return factory(order)
}

func executeWinterOrder(ctx *resolutionContext, playerID models.PlayerID, order models.WinterOrder, firstNameRNG *rand.Rand) {
	executable := newExecutableWinterOrder(order)
	if executable == nil {
		ctx.rejectWinterOrder(playerID, order, "invalid_winter_order")
		return
	}
	executable.Apply(&ExecutionContext{
		resolution:   ctx,
		playerID:     playerID,
		season:       ctx.state.Season,
		firstNameRNG: firstNameRNG,
	})
	// An order that rebuilds the indexes drops the grids by itself; annexing or
	// founding a fief does not, and changes them too: the next order rereads them.
	ctx.winterGridCache = nil
}
