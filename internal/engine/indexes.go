package engine

import (
	"fmt"
	"slices"
	"sort"
	"strconv"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// pendingGift is a winter G credit waiting for the end of the transfer pass.
type pendingGift struct {
	targetID models.TerritoryID
	amount   int
}

type resolutionContext struct {
	state   *models.GameState
	balance assetgen.Balance

	armiesByID      map[models.ArmyID]*models.Army
	armyAtTerritory map[models.TerritoryID]models.ArmyID
	chainsByID      map[models.ChainID]*models.Chain
	territoriesByID map[models.TerritoryID]*models.Territory
	// territoryIDs and neighborsByID memoize sortedStateTerritoryIDs and
	// sortedNeighbors: the territories and their borders never change while a
	// context lives.
	territoryIDs     []models.TerritoryID
	neighborsByID    map[models.TerritoryID][]models.TerritoryID
	noblesByID       map[models.NobleID]*models.Noble
	noblesByCode     map[models.NobleCode]models.NobleID
	pendingMarriages []pendingMarriage
	// pendingGifts holds the winter G credits of the transfer pass: they land
	// once every G has been debited, so a gift cannot be passed on and the
	// result does not depend on the order of the orders.
	pendingGifts []pendingGift
	// demobilization is the order in which each player's armies are marked for
	// the troop cap, frozen when the winter opens so that the end of winter
	// removes the troops the map showed (specs/plafond-troupes.md).
	demobilization map[models.PlayerID][]models.ArmyID
	// elections is the registry of the elections open when the winter began;
	// electionOrders holds the candidacies and votes of the sheets until the
	// election stage; pendingTitles holds the titles won, conferred at the
	// investiture (specs/hiver.md).
	elections      []*election
	electionOrders []electionOrder
	pendingTitles  []pendingTitle
	// pendingCardinals holds the bishops promoted to cardinal this winter,
	// by purchase or by card, titled at the investiture.
	pendingCardinals []pendingCardinal
	// cardinalBids holds the bids filed by N C orders; they are ranked right
	// after the gifts, before the other management orders
	// (resolveCardinalBids).
	cardinalBids []cardinalBid
	// winterTrials holds the two-cardinal trials filed at stage 3 and judged
	// at the very end of the winter.
	winterTrials []winterTrial
	// winterEventPlays holds the assassination and justice cards played on
	// the winter sheets: the card is consumed at the start of stage 8, the death is applied at stage 9, after the trial verdicts.
	winterEventPlays []deckOrderIntent
	// castlesBuilt holds the territories where a castle was built or rebuilt
	// during this winter: it cannot be the capital of a fief before the next one.
	castlesBuilt map[models.TerritoryID]bool
	// nobleDraws holds the players who already drew a noble card this turn
	// (one draw per player per turn, specs/succession.md § Deck de nobles).
	nobleDraws map[models.PlayerID]bool
	// rituals holds the Witch and Enchantress rituals ordered this winter, in
	// order, applied while the calamities of next year are drawn.
	rituals             []*pendingRitual
	infrastructuresByID map[models.InfraID]*models.Infrastructure

	startArmiesByID      map[models.ArmyID]models.Army
	startArmyAtTerritory map[models.TerritoryID]models.ArmyID
	startNoblesByID      map[models.NobleID]models.Noble
	famished             map[models.ArmyID]bool
	// startControl is the control the previous resolution left behind, frozen
	// when the context is created (see controllerAtStart in occupation.go).
	startControl map[models.TerritoryID]models.PlayerID
	// settledControl is the control phase 5 settled, frozen at the start of the
	// end-of-turn ravitaillement: a famine auto-pillage there can dissolve a
	// fief, and what it unanchors is reported as abandoned at the very end of
	// the resolution, while the supply reports themselves keep reading the
	// control the turn settled on (see snapshotControlNow).
	settledControl map[models.TerritoryID]models.PlayerID

	// modifiers holds the flat force bonuses of a combat simulation, by army;
	// nil in a real resolution.
	modifiers map[models.ArmyID]ArmyModifier

	records             map[models.ArmyID]*orderRecord
	attacks             map[models.ArmyID]*attackIntent
	transfers           map[models.ArmyID]*transferIntent
	maneuvers           map[models.ArmyID]*maneuverIntent
	supports            map[models.ArmyID]*supportIntent
	attackedTerritories map[models.TerritoryID]bool
	contest             contestState
	dislodged           map[models.ArmyID]*dislodgedArmy
	events              []Event
	deckIntents         []deckOrderIntent
	// forecast marks a disposable projection context: resolveSeasonEffects then
	// only sets the weather flags, without the plague, taxes or revolts.
	forecast            bool
	specialReshuffles   int
	badWeatherRegions   map[models.TerritoryID]bool
	famineRegions       map[models.TerritoryID]bool
	fairWeatherRegions  map[models.TerritoryID]bool
	goodHarvestRegions  map[models.TerritoryID]bool
	plagueDeaths        []models.Noble
	plagueStruckArmies  map[models.ArmyID]bool
	plagueRolledNobles  map[models.NobleID]bool
	supplyRations       map[models.TerritoryID]rationProductionParts
	supplySources       map[models.TerritoryID]sourceProductionParts
	supplyStockBefore   map[models.TerritoryID]int
	supplyStockConsumed map[models.TerritoryID]int
	supplyConsumption   map[models.ArmyID]*consumptionDetail
	poolRations         map[models.TerritoryID]map[models.TerritoryID]int
	pendingRevoltSizes  map[models.TerritoryID]int
	// revoltRebels maps each rebel army fighting a held territory this turn to
	// that territory (enumerateRevoltAttacks).
	revoltRebels map[models.ArmyID]models.TerritoryID
	// armyRevoltRolls sums, per starving army, the revolt rolls played on it
	// this turn: every card is resolved together by resolveArmyRevolts.
	armyRevoltRolls map[models.ArmyID]int
	// pendingTunnels holds the tunnel cards played on an attack, matched with
	// the attack intents once they are enumerated (applyPendingTunnels);
	// tunneledAttacks then holds the attacking armies whose attack ignores the
	// fortifications of its target.
	pendingTunnels  []deckOrderIntent
	tunneledAttacks map[models.ArmyID]bool
	// pendingAmbushes holds the ambush cards played on an attack, matched with
	// the attack intents like the tunnels; ambushAttacks then holds, by
	// attacking army, the ambush it carries (settled by settleAmbushes once the
	// retreats are known).
	pendingAmbushes []deckOrderIntent
	ambushAttacks   map[models.ArmyID]deckOrderIntent
	// pendingSlaughters and slaughterAttacks are the same for the slaughter
	// cards, but an attack may carry several (settled by applySlaughters with
	// the sacrifices).
	pendingSlaughters []deckOrderIntent
	slaughterAttacks  map[models.ArmyID][]deckOrderIntent
	// taxedFiefsThisTurn holds the fiefs whose seigneurial tax successfully
	// applied this turn (first play only, titres.md "Taxe seigneuriale"): it
	// doubles their territory income (income.go) and widens revolt
	// eligibility (deck_revolt_order.go) for the turn, on top of the
	// persisted state.TaxedFiefs window from the previous turn.
	taxedFiefsThisTurn map[models.FiefID]bool
	// pendingTaxWindowFiefs is populated only while validating a whole deck
	// order submission (validateActionDeckOrders): it lets a revolt order see
	// a tax order co-submitted this same turn for the same fief before
	// either has actually been applied, so the submission is not rejected
	// outright for a combination that resolveSeasonEffects will honor.
	pendingTaxWindowFiefs map[models.FiefID]bool
	// tithesThisTurn holds, per bishopric seed, the players whose tithe
	// applied this turn (religieux.md "Dîme"): they share the bishopric's
	// mill production (tithe.go) and its territories are open to Révolte.
	// pendingTitheRegions plays the role of pendingTaxWindowFiefs for tithes.
	tithesThisTurn      map[models.TerritoryID][]models.PlayerID
	pendingTitheRegions map[models.TerritoryID]bool
	// taxedFiefOwnerAtApply records, for every fief taxedFiefsThisTurn flags,
	// which player applied the tax (always that fief's owner at apply time,
	// applySeigneurialTax): income.go compares it to the fief's owner once
	// income is credited, after captures, to cancel the doubling for a fief
	// whose capital changed hands this same turn (#208) rather than crediting
	// a stale doubling to the wrong income line.
	taxedFiefOwnerAtApply map[models.FiefID]models.PlayerID
	// royalTaxedFiefs holds the fiefs the king's royal tax applied to this
	// turn (titres.md "Taxe seigneuriale"), with the player who receives the
	// supplement. A fief taxed by its lord the same turn is never in it.
	royalTaxedFiefs map[models.FiefID]models.PlayerID
	// royalAccords are the royal authorizations granted this winter, read by
	// the annexation and rank-change orders (royal_accord.go).
	royalAccords royalAccords
	// honouredHeirs holds the heirs of a claim who received a fief or the crown
	// since the last settleClaimsOfDead: their claim ends as honoured.
	honouredHeirs map[models.NobleID]bool
	// rankChangedFiefs holds the fiefs whose title a T R order already raised
	// this winter.
	rankChangedFiefs map[models.FiefID]bool
	// winterSheets are the winter orders of the sheets being resolved, read by
	// the royal orders to find the order they authorize (winter_royal_orders.go).
	winterSheets map[models.PlayerID][]models.WinterOrder
	// transferRanks caches the node ranks of each owner for transfer routes.
	transferRanks map[models.PlayerID]map[models.TerritoryID]int
	// winterGridCache holds the grids of each player (and the cells each one
	// reaches) for the winter orders of one sheet line; executeWinterOrder drops
	// it after every order, which may build, annex or recruit.
	winterGridCache map[models.PlayerID]*winterGridEntry
	// royalOrdersIssued counts the royal orders accepted this winter, by type.
	royalOrdersIssued map[models.WinterOrderType]int
}

func newResolutionContext(state *models.GameState, balance assetgen.Balance) *resolutionContext {
	ctx := &resolutionContext{
		state:                 state,
		balance:               balance,
		startArmiesByID:       make(map[models.ArmyID]models.Army, len(state.Armies)),
		startArmyAtTerritory:  make(map[models.TerritoryID]models.ArmyID, len(state.Armies)),
		startNoblesByID:       make(map[models.NobleID]models.Noble, len(state.Nobles)),
		famished:              make(map[models.ArmyID]bool),
		startControl:          state.TerritoryControllers(),
		records:               make(map[models.ArmyID]*orderRecord),
		attacks:               make(map[models.ArmyID]*attackIntent),
		transfers:             make(map[models.ArmyID]*transferIntent),
		maneuvers:             make(map[models.ArmyID]*maneuverIntent),
		supports:              make(map[models.ArmyID]*supportIntent),
		attackedTerritories:   make(map[models.TerritoryID]bool),
		dislodged:             make(map[models.ArmyID]*dislodgedArmy),
		badWeatherRegions:     make(map[models.TerritoryID]bool),
		famineRegions:         make(map[models.TerritoryID]bool),
		supplyRations:         make(map[models.TerritoryID]rationProductionParts),
		supplySources:         make(map[models.TerritoryID]sourceProductionParts),
		supplyStockBefore:     make(map[models.TerritoryID]int),
		supplyStockConsumed:   make(map[models.TerritoryID]int),
		supplyConsumption:     make(map[models.ArmyID]*consumptionDetail),
		poolRations:           make(map[models.TerritoryID]map[models.TerritoryID]int),
		pendingRevoltSizes:    make(map[models.TerritoryID]int),
		revoltRebels:          make(map[models.ArmyID]models.TerritoryID),
		armyRevoltRolls:       make(map[models.ArmyID]int),
		tunneledAttacks:       make(map[models.ArmyID]bool),
		ambushAttacks:         make(map[models.ArmyID]deckOrderIntent),
		slaughterAttacks:      make(map[models.ArmyID][]deckOrderIntent),
		taxedFiefsThisTurn:    make(map[models.FiefID]bool),
		pendingTaxWindowFiefs: make(map[models.FiefID]bool),
		taxedFiefOwnerAtApply: make(map[models.FiefID]models.PlayerID),
		royalTaxedFiefs:       make(map[models.FiefID]models.PlayerID),
		rankChangedFiefs:      make(map[models.FiefID]bool),
		royalOrdersIssued:     make(map[models.WinterOrderType]int),
		tithesThisTurn:        make(map[models.TerritoryID][]models.PlayerID),
		pendingTitheRegions:   make(map[models.TerritoryID]bool),
	}
	for _, noble := range state.Nobles {
		ctx.startNoblesByID[noble.ID] = noble
	}
	for _, army := range state.Armies {
		copyArmy := army
		if army.ChainID != nil {
			chainID := *army.ChainID
			copyArmy.ChainID = &chainID
		}
		ctx.startArmiesByID[army.ID] = copyArmy
		ctx.startArmyAtTerritory[army.TerritoryID] = army.ID
		if army.Starving {
			// Seeded from last turn's ravitaillement (models.Army.Starving),
			// not recomputed here: resolveSupply now resolves at the end of
			// this same turn, so every same-turn reader of ctx.famished
			// (attack force, support, noble bonus, transfer) needs the
			// penalty this army already carried in, not one this turn has not
			// resolved yet (#208).
			ctx.famished[army.ID] = true
		}
	}
	ctx.rebuildIndexes()
	return ctx
}

func (ctx *resolutionContext) rebuildIndexes() {
	// The winter grids read the armies and the infrastructures just rebuilt.
	ctx.winterGridCache = nil
	ctx.armiesByID = make(map[models.ArmyID]*models.Army, len(ctx.state.Armies))
	ctx.armyAtTerritory = make(map[models.TerritoryID]models.ArmyID, len(ctx.state.Armies))
	for i := range ctx.state.Armies {
		army := &ctx.state.Armies[i]
		ctx.armiesByID[army.ID] = army
		ctx.armyAtTerritory[army.TerritoryID] = army.ID
	}
	ctx.chainsByID = make(map[models.ChainID]*models.Chain, len(ctx.state.Chains))
	for i := range ctx.state.Chains {
		chain := &ctx.state.Chains[i]
		ctx.chainsByID[chain.ID] = chain
	}
	ctx.territoriesByID = make(map[models.TerritoryID]*models.Territory, len(ctx.state.Territories))
	for i := range ctx.state.Territories {
		territory := &ctx.state.Territories[i]
		ctx.territoriesByID[territory.ID] = territory
	}
	ctx.noblesByID = make(map[models.NobleID]*models.Noble, len(ctx.state.Nobles))
	ctx.noblesByCode = make(map[models.NobleCode]models.NobleID, len(ctx.state.Nobles))
	for i := range ctx.state.Nobles {
		noble := &ctx.state.Nobles[i]
		ctx.noblesByID[noble.ID] = noble
		ctx.noblesByCode[models.NobleCode(noble.Code)] = noble.ID
	}
	ctx.infrastructuresByID = make(map[models.InfraID]*models.Infrastructure, len(ctx.state.Infrastructures))
	for i := range ctx.state.Infrastructures {
		infrastructure := &ctx.state.Infrastructures[i]
		ctx.infrastructuresByID[infrastructure.ID] = infrastructure
	}
}

func (ctx *resolutionContext) startArmyAt(territoryID models.TerritoryID) *models.Army {
	armyID, exists := ctx.startArmyAtTerritory[territoryID]
	if !exists {
		return nil
	}
	army := ctx.startArmiesByID[armyID]
	return &army
}

func (ctx *resolutionContext) currentArmyAt(territoryID models.TerritoryID) *models.Army {
	armyID, exists := ctx.armyAtTerritory[territoryID]
	if !exists {
		return nil
	}
	return ctx.armiesByID[armyID]
}

// crosses reports whether the reach goes from sourceID to targetID.
func (ctx *resolutionContext) crosses(reach models.BorderReach, sourceID, targetID models.TerritoryID) bool {
	territory := ctx.territoriesByID[sourceID]
	return territory != nil && territory.Crosses(reach, targetID)
}

// sortedNeighbors lists the territories reachable across a plain border or a
// marsh, in ascending trigram order: the neighbors of every rule except the
// manoeuvre order (retreats, supply, distances, mills, prosperity, recruitment,
// fiefs). Only the manoeuvre order crosses a lake. The slice is shared: callers
// must not modify it.
func (ctx *resolutionContext) sortedNeighbors(territoryID models.TerritoryID) []models.TerritoryID {
	if neighbors, memoized := ctx.neighborsByID[territoryID]; memoized {
		return neighbors
	}
	territory := ctx.territoriesByID[territoryID]
	if territory == nil {
		return nil
	}
	neighbors := territory.Neighbors(models.ReachSupport)
	slices.Sort(neighbors)
	if ctx.neighborsByID == nil {
		ctx.neighborsByID = make(map[models.TerritoryID][]models.TerritoryID)
	}
	ctx.neighborsByID[territoryID] = neighbors
	return neighbors
}

func (ctx *resolutionContext) hasInfrastructure(territoryID models.TerritoryID, kind models.InfraType) bool {
	state := ctx.state.TerritoryStates[territoryID]
	if state.Infrastructures == nil {
		return false
	}
	infrastructure := ctx.infrastructuresByID[*state.Infrastructures]
	return infrastructure != nil && infrastructure.Type == kind
}

func (ctx *resolutionContext) hasCastle(territoryID models.TerritoryID) bool {
	return ctx.hasInfrastructure(territoryID, models.InfraTypeCastle)
}

// hasLiveCastle reports whether territoryID carries a castle that is not a
// ruin: only such a castle offers a defensive bonus or a refuge.
func (ctx *resolutionContext) hasLiveCastle(territoryID models.TerritoryID) bool {
	infrastructure := ctx.infrastructureAt(territoryID)
	return infrastructure != nil && infrastructure.IsLiveCastle()
}

// hasFortifiedVillage reports whether territoryID carries a fortified
// village (#193). Kept narrow and separate from hasCastle: a fortified
// village must not block retreat destinations like a real castle
// (movement.go) and must not switch to the castle stock cap at winter
// repatriation (winter.go) -- only fortificationBonus should treat the two
// alike.
func (ctx *resolutionContext) hasFortifiedVillage(territoryID models.TerritoryID) bool {
	state := ctx.state.TerritoryStates[territoryID]
	if state.Infrastructures == nil {
		return false
	}
	infrastructure := ctx.infrastructuresByID[*state.Infrastructures]
	return infrastructure != nil && infrastructure.Type == models.InfraTypeVillage && infrastructure.Fortified
}

// villageProduction is the R per action turn the village on territoryID
// yields before any harvest effect: village_production per level (the stock a village produces, distinct from the flat village_bonus of rent and occupation income), so nothing for
// a level-0 village or a territory without a village.
func (ctx *resolutionContext) villageProduction(territoryID models.TerritoryID) int {
	infrastructure := ctx.infrastructureAt(territoryID)
	if infrastructure == nil || infrastructure.Type != models.InfraTypeVillage {
		return 0
	}
	return infrastructure.Level * ctx.balance.VillageProduction
}

func (ctx *resolutionContext) rebuildOccupancy() error {
	for territoryID, state := range ctx.state.TerritoryStates {
		state.Army = nil
		ctx.state.TerritoryStates[territoryID] = state
	}
	sort.Slice(ctx.state.Armies, func(i, j int) bool {
		return lessArmyID(ctx.state.Armies[i].ID, ctx.state.Armies[j].ID)
	})
	seen := make(map[models.TerritoryID]bool, len(ctx.state.Armies))
	for _, army := range ctx.state.Armies {
		if seen[army.TerritoryID] {
			return fmt.Errorf("engine: multiple armies occupy territory %q", army.TerritoryID)
		}
		state, exists := ctx.state.TerritoryStates[army.TerritoryID]
		if !exists {
			return fmt.Errorf("engine: army %q occupies unknown territory %q", army.ID, army.TerritoryID)
		}
		armyID := army.ID
		state.Army = &armyID
		ctx.state.TerritoryStates[army.TerritoryID] = state
		seen[army.TerritoryID] = true
	}
	ctx.rebuildIndexes()
	return nil
}

func (ctx *resolutionContext) removeInfrastructure(infrastructureID models.InfraID) {
	ctx.removeInfrastructureWithStock(infrastructureID, false)
}

func (ctx *resolutionContext) removeInfrastructurePreservingStock(infrastructureID models.InfraID) {
	ctx.removeInfrastructureWithStock(infrastructureID, true)
}

func (ctx *resolutionContext) removeInfrastructureWithStock(infrastructureID models.InfraID, preserveStock bool) {
	infrastructure := ctx.infrastructuresByID[infrastructureID]
	if infrastructure == nil {
		return
	}
	if infrastructure.Type == models.InfraTypeCastle {
		ctx.clearCapitalCastle(infrastructureID)
		// Losing a fief capital's castle dissolves the fief immediately,
		// regardless of why the castle disappeared (titres.md).
		ctx.dissolveFiefOnCapitalCastleLoss(infrastructure.TerritoryID)
	}
	filtered := make([]models.Infrastructure, 0, len(ctx.state.Infrastructures)-1)
	for _, candidate := range ctx.state.Infrastructures {
		if candidate.ID != infrastructureID {
			filtered = append(filtered, candidate)
		}
	}
	ctx.state.Infrastructures = filtered
	state := ctx.state.TerritoryStates[infrastructure.TerritoryID]
	if state.Infrastructures != nil && *state.Infrastructures == infrastructureID {
		state.Infrastructures = nil
	}
	if !preserveStock && infrastructure.IsSettlement() {
		state.Resources = 0
	}
	ctx.state.TerritoryStates[infrastructure.TerritoryID] = state
	ctx.rebuildIndexes()
}

// pillageInfrastructure degrades the infrastructure a pillage reaches instead
// of destroying it: a mill loses a level (and disappears at level 1), a
// fortified village loses its wall, a village loses a level (down to a level-0
// ruin), a castle becomes a ruin and any other infrastructure disappears.
// A castle or village that stops being a supply source hands its stock over
// as loot, returned for the caller to credit; a castle that is the capital of
// a fief stays one and keeps its stock. effect says what became of it.
func (ctx *resolutionContext) pillageInfrastructure(infrastructureID models.InfraID) (looted int, effect PillageEffect) {
	infrastructure := ctx.infrastructuresByID[infrastructureID]
	if infrastructure == nil {
		return 0, ""
	}
	switch infrastructure.Type {
	case models.InfraTypeMill:
		if infrastructure.Level > 1 {
			infrastructure.Level--
			return 0, PillageEffectDowngraded
		}
		ctx.removeInfrastructure(infrastructureID)
		return 0, PillageEffectDestroyed
	case models.InfraTypeVillage:
		effect = PillageEffectUnfortified
		if infrastructure.Fortified {
			infrastructure.Fortified = false
		} else {
			infrastructure.Level--
			effect = PillageEffectDowngraded
		}
		if !infrastructure.IsRuined() {
			return 0, effect
		}
		// A village that just fell into ruin hands its stock over as loot.
		if effect == PillageEffectDowngraded {
			effect = PillageEffectRuined
		}
		return ctx.takeStock(infrastructure.TerritoryID), effect
	case models.InfraTypeCastle:
		infrastructure.Ruined = true
		if ctx.state.IsFiefCapital(infrastructure.TerritoryID) {
			return 0, PillageEffectRuined
		}
		ctx.clearCapitalCastle(infrastructureID)
		return ctx.takeStock(infrastructure.TerritoryID), PillageEffectRuined
	}
	ctx.removeInfrastructure(infrastructureID)
	return 0, PillageEffectDestroyed
}

// clearCapitalCastle drops the capital designation of the castle from every
// player.
func (ctx *resolutionContext) clearCapitalCastle(infrastructureID models.InfraID) {
	for index := range ctx.state.Players {
		player := &ctx.state.Players[index]
		if player.CapitalCastleID != nil && *player.CapitalCastleID == infrastructureID {
			player.CapitalCastleID = nil
		}
	}
}

// takeStock empties the stock of territoryID and returns it.
func (ctx *resolutionContext) takeStock(territoryID models.TerritoryID) int {
	state := ctx.state.TerritoryStates[territoryID]
	stock := state.Resources
	state.Resources = 0
	ctx.state.TerritoryStates[territoryID] = state
	return stock
}

func (ctx *resolutionContext) allocateArmyID() models.ArmyID {
	id := models.ArmyID(fmt.Sprintf("A%d", ctx.state.NextArmyID))
	ctx.state.NextArmyID++
	return id
}

func (ctx *resolutionContext) noblesAt(territoryID models.TerritoryID) []models.NobleID {
	nobles := make([]models.NobleID, 0)
	for _, noble := range ctx.state.Nobles {
		if noble.LocationID == territoryID {
			nobles = append(nobles, noble.ID)
		}
	}
	sortNobleIDs(nobles)
	return nobles
}

func (ctx *resolutionContext) moveNobles(nobleIDs []models.NobleID, destinationID models.TerritoryID, armyID models.ArmyID) {
	for _, nobleID := range nobleIDs {
		noble := ctx.noblesByID[nobleID]
		if noble == nil || noble.LocationID == destinationID {
			continue
		}
		sourceID := noble.LocationID
		noble.LocationID = destinationID
		ctx.events = append(ctx.events, Event{
			Type:          EventTypeNobleMovement,
			Phase:         4,
			ArmyID:        armyID,
			NobleID:       nobleID,
			SourceID:      sourceID,
			DestinationID: destinationID,
		})
	}
}

func sortArmyIDs(ids []models.ArmyID) {
	sort.Slice(ids, func(i, j int) bool { return lessArmyID(ids[i], ids[j]) })
}

func lessArmyID(left, right models.ArmyID) bool {
	leftSequence, leftNumeric := armySequence(left)
	rightSequence, rightNumeric := armySequence(right)
	if leftNumeric && rightNumeric {
		if leftSequence != rightSequence {
			return leftSequence < rightSequence
		}
		return left < right
	}
	if leftNumeric != rightNumeric {
		return leftNumeric
	}
	return left < right
}

func armySequence(id models.ArmyID) (int, bool) {
	value := string(id)
	if len(value) < 2 || value[0] != 'A' {
		return 0, false
	}
	sequence, err := strconv.Atoi(value[1:])
	if err != nil || sequence < 1 {
		return 0, false
	}
	return sequence, true
}

func sortTerritoryIDs(ids []models.TerritoryID) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}

func sortNobleIDs(ids []models.NobleID) {
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
}

func sortedArmyMap[V any](values map[models.ArmyID]V) []models.ArmyID {
	ids := make([]models.ArmyID, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sortArmyIDs(ids)
	return ids
}

func sortedTerritoryMap[V any](values map[models.TerritoryID]V) []models.TerritoryID {
	ids := make([]models.TerritoryID, 0, len(values))
	for id := range values {
		ids = append(ids, id)
	}
	sortTerritoryIDs(ids)
	return ids
}
