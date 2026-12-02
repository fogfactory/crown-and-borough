package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func resolveSeasonEffects(ctx *resolutionContext) {
	calamities := currentSeasonCalamities(ctx)
	active := make(map[models.TerritoryID]map[models.CardKind]bool)
	for _, calamity := range calamities {
		if active[calamity.RegionSeed] == nil {
			active[calamity.RegionSeed] = make(map[models.CardKind]bool)
		}
		active[calamity.RegionSeed][calamity.Kind] = true
	}
	ctx.badWeatherRegions = make(map[models.TerritoryID]bool)
	ctx.famineRegions = make(map[models.TerritoryID]bool)
	ctx.fairWeatherRegions = make(map[models.TerritoryID]bool)
	ctx.goodHarvestRegions = make(map[models.TerritoryID]bool)
	bonusEffects := make(map[models.TerritoryID]map[models.CardKind]bool)
	intents := append([]deckOrderIntent(nil), ctx.deckIntents...)
	sort.SliceStable(intents, func(i, j int) bool {
		if intents[i].order.RegionSeed != intents[j].order.RegionSeed {
			return intents[i].order.RegionSeed < intents[j].order.RegionSeed
		}
		if intents[i].order.Kind != intents[j].order.Kind {
			return intents[i].order.Kind < intents[j].order.Kind
		}
		if intents[i].playerID != intents[j].playerID {
			return intents[i].playerID < intents[j].playerID
		}
		return intents[i].order.ID < intents[j].order.ID
	})
	played := make(map[models.TerritoryID]map[models.CardKind]int)
	for _, intent := range intents {
		if !intent.order.Kind.IsRegionalBonus() {
			continue
		}
		seed := intent.order.RegionSeed
		if played[seed] == nil {
			played[seed] = make(map[models.CardKind]int)
		}
		played[seed][intent.order.Kind]++
	}
	for _, intent := range intents {
		if !intent.order.Kind.IsRegionalBonus() {
			continue
		}
		seed := intent.order.RegionSeed
		kind := intent.order.Kind
		count := played[seed][kind]
		if count == 0 {
			continue
		}
		played[seed][kind] = 0
		// One regional bonus applies per (region, kind) at most, after the
		// first card has consumed its matching calamity if one is active.
		canceledKind, cancels := kind.CanceledCalamity()
		if cancels && active[seed][canceledKind] {
			delete(active[seed], canceledKind)
			ctx.events = append(ctx.events, Event{Type: EventTypeCalamityCanceled, Phase: phaseForSeason(ctx.state.Season), CardKind: canceledKind, RegionSeed: seed, Season: ctx.state.Season, Year: ctx.state.Year()})
		} else {
			cancels = false
		}
		if !cancels || count > 1 {
			switch kind {
			case models.CardKindFairWeather:
				ctx.fairWeatherRegions[seed] = true
			case models.CardKindAbundantHarvest:
				ctx.goodHarvestRegions[seed] = true
			}
			if bonusEffects[seed] == nil {
				bonusEffects[seed] = make(map[models.CardKind]bool)
			}
			bonusEffects[seed][kind] = true
			ctx.events = append(ctx.events, Event{Type: EventTypeBonusEffect, Phase: phaseForSeason(ctx.state.Season), CardKind: kind, RegionSeed: seed, Season: ctx.state.Season, Year: ctx.state.Year()})
		}
	}
	for _, calamity := range calamities {
		if active[calamity.RegionSeed][calamity.Kind] {
			ctx.events = append(ctx.events, Event{Type: EventTypeCalamityApplied, Phase: phaseForSeason(ctx.state.Season), CardKind: calamity.Kind, RegionSeed: calamity.RegionSeed, Season: calamity.Season, Year: calamity.Year})
			switch calamity.Kind {
			case models.CardKindBadWeather:
				ctx.badWeatherRegions[calamity.RegionSeed] = true
			case models.CardKindFamine:
				ctx.famineRegions[calamity.RegionSeed] = true
			case models.CardKindPlague:
				if !ctx.forecast {
					applyPlague(ctx, calamity.RegionSeed)
				}
			}
		}
	}
	activeEffects := make(map[models.TerritoryID]map[models.CardKind]bool)
	for regionSeed, kinds := range active {
		activeEffects[regionSeed] = make(map[models.CardKind]bool, len(kinds))
		for kind := range kinds {
			activeEffects[regionSeed][kind] = true
		}
	}
	for regionSeed, kinds := range bonusEffects {
		if activeEffects[regionSeed] == nil {
			activeEffects[regionSeed] = make(map[models.CardKind]bool)
		}
		for kind := range kinds {
			activeEffects[regionSeed][kind] = true
		}
	}
	regionSeeds := make([]models.TerritoryID, 0, len(activeEffects))
	for regionSeed := range activeEffects {
		regionSeeds = append(regionSeeds, regionSeed)
	}
	sort.Slice(regionSeeds, func(i, j int) bool { return regionSeeds[i] < regionSeeds[j] })
	ctx.state.ActiveRegionEffects = []models.ActiveRegionEffect{}
	for _, regionSeed := range regionSeeds {
		kinds := make([]models.CardKind, 0, len(activeEffects[regionSeed]))
		for kind := range activeEffects[regionSeed] {
			kinds = append(kinds, kind)
		}
		sort.Slice(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })
		for _, kind := range kinds {
			ctx.state.ActiveRegionEffects = append(ctx.state.ActiveRegionEffects, models.ActiveRegionEffect{
				Kind: kind, RegionSeed: regionSeed, Season: ctx.state.Season, Year: ctx.state.Year(),
			})
		}
	}
	if ctx.forecast {
		return
	}
	// Tax cards are applied before revolt cards: applyRevolt below must be
	// able to see a fief taxed earlier in this very same turn
	// (titres.md "Taxe seigneuriale").
	ctx.state.TaxedFiefs = pruneTaxedFiefs(ctx.state.TaxedFiefs, ctx.state.Turn)
	ctx.state.TrialRevoltWindows = pruneTrialRevoltWindows(ctx.state.TrialRevoltWindows, ctx.state.Turn)
	ctx.state.TithedRegions = pruneTithedRegions(ctx.state.TithedRegions, ctx.state.Turn)
	applyTithes(ctx, intents)
	// Royal taxes come last: the lord's own tax has priority on a fief
	// whatever the order of the submissions.
	var royalTaxes []deckOrderIntent
	for _, intent := range intents {
		if intent.order.Kind != models.CardKindSeigneurialTax || ctx.isTitheOrder(intent.order) {
			continue
		}
		if ctx.isRoyalTax(intent.playerID, intent.order) {
			royalTaxes = append(royalTaxes, intent)
			continue
		}
		applySeigneurialTax(ctx, intent.playerID, intent.order)
	}
	for _, intent := range royalTaxes {
		applyRoyalTax(ctx, intent.playerID, intent.order)
	}
	for _, intent := range intents {
		if intent.order.Kind == models.CardKindRevolt {
			applyRevolt(ctx, intent.order.TargetTerritoryID, intent.order.ID, intent.playerID)
		}
	}
	resolveArmyRevolts(ctx)
	resolvePlagueMortality(ctx)
	emitFamineLosses(ctx)
	emitBadWeatherLosses(ctx)
}

// emitFamineLosses reports what the bad harvest calamity suppresses: one
// regional summary with the territory income and terrain rations lost,
// followed by one detail line per controlled territory (income) or neutral
// village (its own production) producing nothing.
func emitFamineLosses(ctx *resolutionContext) {
	for _, seed := range sortedRegionFlags(ctx.famineRegions) {
		productionLost := 0
		rationsLost := 0
		details := make([]Event, 0)
		for _, territoryID := range regionTerritories(ctx, seed) {
			if territory := ctx.territoriesByID[territoryID]; territory != nil {
				rationsLost += ctx.balance.RationTerrain[territory.Terrain]
			}
			_, controlled := ctx.controllerAtStart(territoryID)
			var lost int
			var infrastructureType models.InfraType
			switch {
			case controlled:
				lost = ctx.balance.TerritoryIncome + ctx.villageProduction(territoryID)
				if infrastructure := ctx.infrastructureAt(territoryID); infrastructure != nil {
					infrastructureType = infrastructure.Type
				}
			case ctx.hasInfrastructure(territoryID, models.InfraTypeVillage):
				lost = ctx.villageProduction(territoryID)
				infrastructureType = models.InfraTypeVillage
			default:
				continue
			}
			if lost == 0 {
				continue
			}
			productionLost += lost
			details = append(details, Event{
				Type: EventTypeFamineLoss, Phase: phaseForSeason(ctx.state.Season),
				CardKind: models.CardKindFamine, RegionSeed: seed, TerritoryID: territoryID,
				InfrastructureType: infrastructureType, Production: lost,
				Season: ctx.state.Season, Year: ctx.state.Year(),
			})
		}
		if productionLost == 0 && rationsLost == 0 {
			continue
		}
		ctx.events = append(ctx.events, Event{
			Type: EventTypeFamineLoss, Phase: phaseForSeason(ctx.state.Season),
			CardKind: models.CardKindFamine, RegionSeed: seed,
			Production: productionLost, RationsLost: rationsLost,
			Season: ctx.state.Season, Year: ctx.state.Year(),
		})
		ctx.events = append(ctx.events, details...)
	}
}

// emitBadWeatherLosses reports the mill production the bad weather calamity
// suppresses: one regional summary followed by one detail line per mill.
func emitBadWeatherLosses(ctx *resolutionContext) {
	for _, seed := range sortedRegionFlags(ctx.badWeatherRegions) {
		productionLost := 0
		details := make([]Event, 0)
		for _, territoryID := range regionTerritories(ctx, seed) {
			infrastructure := ctx.infrastructureAt(territoryID)
			if infrastructure == nil || infrastructure.Type != models.InfraTypeMill {
				continue
			}
			productionLost += infrastructure.Level
			details = append(details, Event{
				Type: EventTypeBadWeatherLoss, Phase: phaseForSeason(ctx.state.Season),
				CardKind: models.CardKindBadWeather, RegionSeed: seed, TerritoryID: territoryID,
				InfrastructureType: models.InfraTypeMill, Level: infrastructure.Level,
				Production: infrastructure.Level, Season: ctx.state.Season, Year: ctx.state.Year(),
			})
		}
		if productionLost == 0 {
			continue
		}
		ctx.events = append(ctx.events, Event{
			Type: EventTypeBadWeatherLoss, Phase: phaseForSeason(ctx.state.Season),
			CardKind: models.CardKindBadWeather, RegionSeed: seed, Production: productionLost,
			Season: ctx.state.Season, Year: ctx.state.Year(),
		})
		ctx.events = append(ctx.events, details...)
	}
}

func sortedRegionFlags(flags map[models.TerritoryID]bool) []models.TerritoryID {
	seeds := make([]models.TerritoryID, 0, len(flags))
	for seed, active := range flags {
		if active {
			seeds = append(seeds, seed)
		}
	}
	sort.Slice(seeds, func(i, j int) bool { return seeds[i] < seeds[j] })
	return seeds
}

func copyTerritoryFlags(source map[models.TerritoryID]bool) map[models.TerritoryID]bool {
	copy := make(map[models.TerritoryID]bool, len(source))
	for territoryID, value := range source {
		copy[territoryID] = value
	}
	return copy
}

func currentSeasonCalamities(ctx *resolutionContext) []models.Calamity {
	augury, exists := ctx.state.Auguries[ctx.state.Year()]
	if !exists {
		return nil
	}
	result := make([]models.Calamity, 0)
	for _, calamity := range augury.Calamities {
		if calamity.Season == ctx.state.Season {
			result = append(result, calamity)
		}
	}
	return result
}

func regionForTerritory(ctx *resolutionContext, territoryID models.TerritoryID) models.TerritoryID {
	for _, region := range ctx.state.Regions {
		if containsTerritory(region.Territories, territoryID) {
			return region.Seed
		}
	}
	return ""
}

func containsTerritory(territories []models.TerritoryID, target models.TerritoryID) bool {
	for _, territoryID := range territories {
		if territoryID == target {
			return true
		}
	}
	return false
}

func applyPlague(ctx *resolutionContext, regionSeed models.TerritoryID) {
	divisor := ctx.balance.SpecialOrders.Effects.PlagueArmyDivisor
	if divisor < 1 {
		return
	}
	for _, territoryID := range regionTerritories(ctx, regionSeed) {
		army := ctx.currentArmyAt(territoryID)
		if army == nil || plagueProtected(ctx, army.OwnerID, territoryID) {
			continue
		}
		before := army.Size
		army.Size = max(1, (army.Size+divisor-1)/divisor)
		ctx.startArmiesByID[army.ID] = *army
		ctx.markPlagueStruckArmy(army.ID)
		ctx.events = append(ctx.events, Event{Type: EventTypeCalamityApplied, Phase: phaseForSeason(ctx.state.Season), CardKind: models.CardKindPlague, RegionSeed: regionSeed, ArmyID: army.ID, OwnerID: army.OwnerID, SizeBefore: before, SizeAfter: army.Size, Season: ctx.state.Season, Year: ctx.state.Year()})
	}
}

// applySeigneurialTax consumes one seigneurial tax card on its target fief's
// capital. The first successful play on a given fief this turn doubles the
// fief's territorial income (income.go, applied later this same Resolve
// call) and opens Révolte on every territory of the fief for this turn and
// the next (fief.go, checked by applyRevolt). Ownership is re-checked
// defensively even though CanPlay already validated it: deck orders resolve
// before movement, so nothing can invalidate it within the same turn.
// A second tax on the same fief the same turn does not stack: it is
// consumed with no effect (titres.md "Taxe seigneuriale").
func applySeigneurialTax(ctx *resolutionContext, playerID models.PlayerID, order models.DeckOrder) {
	fief := ctx.fiefByCapital(order.TargetTerritoryID)
	if fief == nil || fief.OwnerID != playerID {
		ctx.events = append(ctx.events, Event{
			Type: EventTypeRejected, Phase: phaseForSeason(ctx.state.Season),
			OwnerID: playerID, OrderID: order.ID, Reason: "seigneurial_tax_requires_fief_owner",
		})
		return
	}
	if ctx.taxedFiefsThisTurn[fief.ID] {
		ctx.events = append(ctx.events, Event{
			Type: EventTypeCardCanceled, Phase: phaseForSeason(ctx.state.Season),
			CardKind: models.CardKindSeigneurialTax, TerritoryID: fief.CapitalTerritoryID,
			FiefID: fief.ID, FiefTitle: fief.Title, OwnerID: playerID,
			Reason: "seigneurial_tax_already_applied", Season: ctx.state.Season, Year: ctx.state.Year(),
		})
		return
	}
	ctx.taxedFiefsThisTurn[fief.ID] = true
	ctx.taxedFiefOwnerAtApply[fief.ID] = playerID
	ctx.state.TaxedFiefs = append(ctx.state.TaxedFiefs, models.TaxedFief{FiefID: fief.ID, Turn: ctx.state.Turn})
	ctx.events = append(ctx.events, Event{
		Type: EventTypeBonusEffect, Phase: phaseForSeason(ctx.state.Season),
		CardKind: models.CardKindSeigneurialTax, TerritoryID: fief.CapitalTerritoryID,
		RegionSeed: fief.CapitalTerritoryID, FiefID: fief.ID, FiefTitle: fief.Title, OwnerID: playerID,
		Season: ctx.state.Season, Year: ctx.state.Year(),
	})
}

// applyRoyalTax consumes one royal tax card (titres.md "Taxe seigneuriale"):
// the king's tax on a fief his lord did not tax this turn. The fief keeps its
// base income; the same amount again is created for the king's player
// (income.go). A second royal tax on the same fief is consumed without effect.
func applyRoyalTax(ctx *resolutionContext, playerID models.PlayerID, order models.DeckOrder) {
	fief := ctx.fiefByCapital(order.TargetTerritoryID)
	if fief == nil { // isRoyalTax found it a moment ago
		return
	}
	reason := ""
	switch {
	case ctx.taxedFiefsThisTurn[fief.ID]:
		reason = "royal_tax_fief_already_taxed"
	case ctx.royalTaxedFiefs[fief.ID] != "":
		reason = "seigneurial_tax_already_applied"
	}
	if reason != "" {
		ctx.events = append(ctx.events, Event{
			Type: EventTypeCardCanceled, Phase: phaseForSeason(ctx.state.Season),
			CardKind: models.CardKindSeigneurialTax, TerritoryID: fief.CapitalTerritoryID,
			FiefID: fief.ID, FiefTitle: fief.Title, OwnerID: playerID,
			Reason: reason, Season: ctx.state.Season, Year: ctx.state.Year(),
		})
		return
	}
	ctx.royalTaxedFiefs[fief.ID] = playerID
	ctx.state.TaxedFiefs = append(ctx.state.TaxedFiefs, models.TaxedFief{FiefID: fief.ID, Turn: ctx.state.Turn})
	ctx.events = append(ctx.events, Event{
		Type: EventTypeBonusEffect, Phase: phaseForSeason(ctx.state.Season),
		CardKind: models.CardKindSeigneurialTax, TerritoryID: fief.CapitalTerritoryID,
		RegionSeed: fief.CapitalTerritoryID, FiefID: fief.ID, FiefTitle: fief.Title, OwnerID: playerID,
		Reason: "royal_tax", Season: ctx.state.Season, Year: ctx.state.Year(),
	})
}

// isRoyalTax reports whether a tax order played by playerID is a royal tax:
// its issuer is the king (or the regent) and the targeted fief is not one he
// holds himself, in which case it is an ordinary seigneurial tax.
func (ctx *resolutionContext) isRoyalTax(playerID models.PlayerID, order models.DeckOrder) bool {
	if order.TargetNobleID == "" {
		return false
	}
	issuer, ok := ctx.state.RoyalIssuer()
	if !ok || issuer.ID != order.TargetNobleID || issuer.OwnerID != playerID {
		return false
	}
	fief := ctx.fiefByCapital(order.TargetTerritoryID)
	if fief == nil {
		return false
	}
	ownsIt := fief.OwnerID == playerID && (fief.HolderNobleID == nil || *fief.HolderNobleID == issuer.ID)
	return !ownsIt
}

// applyRevolt consumes one revolt card on the target territory. On a starving
// army it only adds its roll to the ones resolveArmyRevolts sums. Otherwise it
// rolls for reinforcements and adds them to the common neutral army building
// there, or defers the fight to the post-movement revolt pass while the
// territory is held by a player army. A revolt whose famine has been canceled
// in the meantime, and whose territory's fief was not taxed this turn or the
// previous one either, is annulled with the card (titres.md "Taxe
// seigneuriale").
func applyRevolt(ctx *resolutionContext, targetTerritory models.TerritoryID, orderID models.OrderID, playerID models.PlayerID) {
	if targetTerritory == "" {
		return
	}
	// A starving army takes the card ahead of any territorial condition: its
	// roll joins the others played on it, resolved together afterwards.
	if army := ctx.starvingArmyAt(targetTerritory); army != nil {
		ctx.armyRevoltRolls[army.ID] += ctx.rollRevoltSize(orderID)
		return
	}
	regionSeed := regionForTerritory(ctx, targetTerritory)
	if !ctx.famineRegions[regionSeed] && !ctx.revoltEligibleByTax(targetTerritory) && !ctx.revoltEligibleByTrial(targetTerritory) {
		// Neither condition holds any more at apply time (a countered famine,
		// or no tax window on the territory's fief): the card returns to its
		// player's hand and the annulment is credited to them.
		ctx.events = append(ctx.events, Event{
			Type: EventTypeCardCanceled, Phase: phaseForSeason(ctx.state.Season),
			CardKind: models.CardKindRevolt, RegionSeed: regionSeed, TerritoryID: targetTerritory,
			OwnerID: playerID, Season: ctx.state.Season, Year: ctx.state.Year(),
		})
		ctx.restoreDeckCard(playerID, models.CardKindRevolt)
		return
	}
	roll := ctx.rollRevoltSize(orderID)
	army := ctx.currentArmyAt(targetTerritory)
	if army != nil && army.OwnerID != models.NeutralPlayerID {
		ctx.pendingRevoltSizes[targetTerritory] += roll
		ctx.events = append(ctx.events, Event{Type: EventTypeNeutralArmy, Phase: phaseForSeason(ctx.state.Season), CardKind: models.CardKindRevolt, RegionSeed: regionForTerritory(ctx, targetTerritory), TerritoryID: targetTerritory, Troops: roll, Season: ctx.state.Season, Year: ctx.state.Year()})
		return
	}
	if army != nil {
		army.Size += roll
		ctx.startArmiesByID[army.ID] = *army
	} else {
		placeRevoltArmy(ctx, targetTerritory, roll)
	}
	ctx.events = append(ctx.events, Event{Type: EventTypeNeutralArmy, Phase: phaseForSeason(ctx.state.Season), CardKind: models.CardKindRevolt, RegionSeed: regionForTerritory(ctx, targetTerritory), TerritoryID: targetTerritory, Troops: roll, Season: ctx.state.Season, Year: ctx.state.Year()})
}

// rollRevoltSize draws the rebel reinforcement for one revolt card between the
// balance bounds, deterministically per played order.
func (ctx *resolutionContext) rollRevoltSize(orderID models.OrderID) int {
	minSize := ctx.balance.SpecialOrders.Effects.RevoltArmyMinSize
	maxSize := ctx.balance.SpecialOrders.Effects.RevoltArmyMaxSize
	if minSize < 1 {
		minSize = 1
	}
	if maxSize < minSize {
		maxSize = minSize
	}
	size := minSize
	if maxSize > minSize {
		size += newRevoltRNG(ctx.state.Seed, ctx.state.Turn, orderID).IntN(maxSize - minSize + 1)
	}
	return size
}

func placeRevoltArmy(ctx *resolutionContext, territoryID models.TerritoryID, size int) {
	army := models.Army{ID: ctx.allocateArmyID(), OwnerID: models.NeutralPlayerID, TerritoryID: territoryID, Size: size}
	ctx.state.Armies = append(ctx.state.Armies, army)
	ctx.startArmiesByID[army.ID] = army
	ctx.rebuildIndexes()
}

// resolveRevoltCombats resolves the deferred revolts against the armies that
// still hold their target territories once every movement is settled. A
// winning rebellion dislodges the holder with the standard retreat rules; a
// losing or tied rebellion is crushed without leaving an army behind.
func resolveRevoltCombats(ctx *resolutionContext) {
	if len(ctx.pendingRevoltSizes) == 0 {
		return
	}
	for _, territoryID := range sortedTerritoryMap(ctx.pendingRevoltSizes) {
		rebelForce := ctx.pendingRevoltSizes[territoryID]
		occupant := ctx.currentArmyAt(territoryID)
		if occupant == nil {
			placeRevoltArmy(ctx, territoryID, rebelForce)
			ctx.events = append(ctx.events, Event{Type: EventTypeNeutralArmy, Phase: 4, CardKind: models.CardKindRevolt, RegionSeed: regionForTerritory(ctx, territoryID), TerritoryID: territoryID, Troops: rebelForce, Season: ctx.state.Season, Year: ctx.state.Year()})
			continue
		}
		resolveRevoltCombat(ctx, territoryID, rebelForce, occupant)
	}
	ctx.pendingRevoltSizes = make(map[models.TerritoryID]int)
}

func resolveRevoltCombat(ctx *resolutionContext, territoryID models.TerritoryID, rebelForce int, occupant *models.Army) {
	fortificationBonus := ctx.fortificationBonus(territoryID)
	defense := occupant.Size + nobleCommandBonus(ctx, *occupant) + fortificationBonus
	rebels := CombatContender{OwnerID: models.NeutralPlayerID, Force: rebelForce}
	defenders := CombatContender{ArmyID: occupant.ID, OwnerID: occupant.OwnerID, Force: defense, NobleBonus: nobleCommandBonus(ctx, *occupant), Defender: true}
	result := contestResult{
		territoryID: territoryID,
		defenderID:  occupant.ID,
		baseDefense: defense - nobleCommandBonus(ctx, *occupant),
		defense:     defense,
		castleBonus: fortificationBonus,
		contenders:  []CombatContender{rebels, defenders},
	}
	if rebelForce > defense {
		rebel := placeRevoltArmyForCombat(ctx, territoryID, rebelForce)
		result.winnerID = rebel.ID
		result.dislodgedArmyID = occupant.ID
		result.attackerOriginID = territoryID
		ctx.events = append(ctx.events, Event{
			Type:            EventTypeCombat,
			Phase:           4,
			TerritoryID:     territoryID,
			BaseDefense:     result.baseDefense,
			Defense:         defense,
			CastleBonus:     result.castleBonus,
			Contenders:      []CombatContender{rebels, defenders},
			WinnerArmyID:    rebel.ID,
			DislodgedArmyID: occupant.ID,
			Reason:          "attack_wins",
		})
		ctx.dislodgeRevoltOccupant(territoryID, occupant)
	} else {
		rebel := placeRevoltArmyForCombat(ctx, territoryID, rebelForce)
		if rebelForce == defense {
			result.standoff = true
		}
		ctx.events = append(ctx.events, Event{
			Type:        EventTypeCombat,
			Phase:       4,
			TerritoryID: territoryID,
			BaseDefense: result.baseDefense,
			Defense:     defense,
			CastleBonus: result.castleBonus,
			Contenders:  []CombatContender{rebels, defenders},
			Reason:      "defense_holds",
		})
		// A crushed rebellion still retreats like any defeated army instead of
		// vanishing on the spot.
		ctx.retreatRebelArmy(rebel, territoryID)
	}
}

// placeRevoltArmyForCombat adds the rebels next to the holder they fight.
// Appending may move the army list, so the indexes are rebuilt: a pointer taken
// from them afterwards (a retreat host, for one) must address the live list or
// its writes are lost.
func placeRevoltArmyForCombat(ctx *resolutionContext, territoryID models.TerritoryID, size int) *models.Army {
	army := models.Army{ID: ctx.allocateArmyID(), OwnerID: models.NeutralPlayerID, TerritoryID: territoryID, Size: size}
	ctx.state.Armies = append(ctx.state.Armies, army)
	ctx.startArmiesByID[army.ID] = army
	ctx.rebuildIndexes()
	return &army
}

// retreatRebelArmy moves a crushed rebel army to an adjacent territory with
// the standard retreat priorities; a rebellion with nowhere to go is
// destroyed. Neutral armies carry no nobles.
func (ctx *resolutionContext) retreatRebelArmy(rebel *models.Army, territoryID models.TerritoryID) {
	displaced := &dislodgedArmy{
		army:             *rebel,
		originID:         territoryID,
		attackerOriginID: territoryID,
	}
	buckets := ctx.classifyRetreatDestinations(displaced)
	destination := models.TerritoryID("")
	kind := ""
	for _, candidateID := range buckets.controlledEmpty {
		if ctx.currentArmyAt(candidateID) == nil {
			destination = candidateID
			kind = RetreatDestinationControlledEmpty
			break
		}
	}
	if destination == "" {
		for _, candidateID := range buckets.emptyOther {
			if ctx.currentArmyAt(candidateID) == nil {
				destination = candidateID
				kind = RetreatDestinationEmpty
				break
			}
		}
	}
	if destination == "" && len(buckets.friendlyArmies) > 0 {
		hostID := buckets.friendlyArmies[0]
		host := ctx.armiesByID[hostID]
		if host != nil {
			n := rebel.Size
			troopsMerged := 1
			if n > 1 {
				troopsMerged = n - 1
			}
			host.Size += troopsMerged
			ctx.events = append(ctx.events, Event{
				Type:             EventTypeRetreat,
				Phase:            4,
				ArmyID:           rebel.ID,
				SourceID:         territoryID,
				DestinationID:    host.TerritoryID,
				AttackerOriginID: territoryID,
				DestinationKind:  RetreatDestinationFriendlyArmy,
				HostArmyID:       host.ID,
				TroopsMerged:     troopsMerged,
				Outcome:          OutcomeSuccess,
			})
			ctx.removeRevoltArmy(territoryID, rebel)
			return
		}
	}
	if destination == "" {
		ctx.removeRevoltArmy(territoryID, rebel)
		ctx.events = append(ctx.events, Event{
			Type:             EventTypeArmyDestroyed,
			Phase:            4,
			ArmyID:           rebel.ID,
			TerritoryID:      territoryID,
			AttackerOriginID: territoryID,
			Reason:           "no_retreat_destination",
		})
		ctx.rebuildIndexes()
		return
	}
	ctx.removeRevoltArmy(territoryID, rebel)
	army := *rebel
	army.TerritoryID = destination
	ctx.state.Armies = append(ctx.state.Armies, army)
	// The retreated army must be visible to the revolts still to resolve, or
	// they would stack a second army on its cell.
	ctx.rebuildIndexes()
	ctx.events = append(ctx.events, Event{
		Type:             EventTypeRetreat,
		Phase:            4,
		ArmyID:           army.ID,
		SourceID:         territoryID,
		DestinationID:    destination,
		AttackerOriginID: territoryID,
		DestinationKind:  kind,
		Outcome:          OutcomeSuccess,
	})
}

// dislodgeRevoltOccupant removes the defeated holder from the territory and
// applies the standard retreat priorities; a holder with no retreat is
// destroyed and its nobles are captured by the rebels.
func (ctx *resolutionContext) dislodgeRevoltOccupant(territoryID models.TerritoryID, occupant *models.Army) {
	displaced := &dislodgedArmy{
		army:             *occupant,
		originID:         territoryID,
		attackerOriginID: territoryID,
		nobleIDs:         append([]models.NobleID(nil), ctx.noblesAt(territoryID)...),
	}
	buckets := ctx.classifyRetreatDestinations(displaced)
	destination := models.TerritoryID("")
	kind := ""
	for _, candidateID := range buckets.controlledEmpty {
		if ctx.currentArmyAt(candidateID) == nil {
			destination = candidateID
			kind = RetreatDestinationControlledEmpty
			break
		}
	}
	if destination == "" {
		for _, candidateID := range buckets.emptyOther {
			if ctx.currentArmyAt(candidateID) == nil {
				destination = candidateID
				kind = RetreatDestinationEmpty
				break
			}
		}
	}
	if destination == "" && len(buckets.friendlyArmies) > 0 {
		hostID := buckets.friendlyArmies[0]
		host := ctx.armiesByID[hostID]
		if host != nil {
			n := occupant.Size
			troopsMerged := 1
			troopsLost := 0
			if n > 1 {
				troopsMerged = n - 1
				troopsLost = 1
			}
			host.Size += troopsMerged
			ctx.moveNobles(displaced.nobleIDs, host.TerritoryID, host.ID)
			ctx.events = append(ctx.events, Event{
				Type:             EventTypeRetreat,
				Phase:            4,
				ArmyID:           occupant.ID,
				SourceID:         territoryID,
				DestinationID:    host.TerritoryID,
				AttackerOriginID: territoryID,
				DestinationKind:  RetreatDestinationFriendlyArmy,
				HostArmyID:       host.ID,
				TroopsMerged:     troopsMerged,
				TroopsLost:       troopsLost,
				Outcome:          OutcomeSuccess,
			})
			ctx.dropRevoltOccupantChain(occupant)
			ctx.removeRevoltArmy(territoryID, occupant)
			return
		}
	}
	if destination == "" {
		ctx.destroyRevoltOccupant(territoryID, occupant, displaced)
		return
	}
	ctx.removeRevoltArmy(territoryID, occupant)
	army := *occupant
	army.TerritoryID = destination
	ctx.state.Armies = append(ctx.state.Armies, army)
	// The retreated army must be visible to the revolts still to resolve, or
	// they would stack a second army on its cell.
	ctx.rebuildIndexes()
	ctx.moveNobles(displaced.nobleIDs, destination, army.ID)
	ctx.events = append(ctx.events, Event{
		Type:             EventTypeRetreat,
		Phase:            4,
		ArmyID:           army.ID,
		SourceID:         territoryID,
		DestinationID:    destination,
		AttackerOriginID: territoryID,
		DestinationKind:  kind,
		Outcome:          OutcomeSuccess,
	})
}

func (ctx *resolutionContext) removeRevoltArmy(territoryID models.TerritoryID, occupant *models.Army) {
	remaining := make([]models.Army, 0, len(ctx.state.Armies)-1)
	for _, army := range ctx.state.Armies {
		if army.ID != occupant.ID {
			remaining = append(remaining, army)
			continue
		}
		// Keep the displaced army out of the live list; its retreat copy was
		// appended by the caller.
	}
	ctx.state.Armies = remaining
	delete(ctx.startArmiesByID, occupant.ID)
	ctx.rebuildIndexes()
}

// dropRevoltOccupantChain drops the command chain of a defeated holder that
// leaves the board (merged into a friendly army or destroyed): the chain must
// not point at an army that no longer exists.
func (ctx *resolutionContext) dropRevoltOccupantChain(occupant *models.Army) {
	if occupant.ChainID != nil {
		ctx.removeChain(*occupant.ChainID)
	}
}

func (ctx *resolutionContext) destroyRevoltOccupant(territoryID models.TerritoryID, occupant *models.Army, displaced *dislodgedArmy) {
	ctx.dropRevoltOccupantChain(occupant)
	remaining := make([]models.Army, 0, len(ctx.state.Armies)-1)
	for _, army := range ctx.state.Armies {
		if army.ID != occupant.ID {
			remaining = append(remaining, army)
		}
	}
	ctx.state.Armies = remaining
	delete(ctx.startArmiesByID, occupant.ID)
	ctx.events = append(ctx.events, Event{
		Type:             EventTypeArmyDestroyed,
		Phase:            4,
		ArmyID:           occupant.ID,
		TerritoryID:      territoryID,
		AttackerOriginID: territoryID,
		Reason:           "no_retreat_destination",
	})
	ctx.captureNoblesAfterDestruction(&retreatPlan{dislodged: displaced})
	ctx.rebuildIndexes()
}

func regionTerritories(ctx *resolutionContext, seed models.TerritoryID) []models.TerritoryID {
	for _, region := range ctx.state.Regions {
		if region.Seed == seed {
			return append([]models.TerritoryID(nil), region.Territories...)
		}
	}
	return nil
}

func newRevoltRNG(seed string, turn int, orderID models.OrderID) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|revolt|%d|%s", seed, turn, orderID)))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}

func (ctx *resolutionContext) markPlagueStruckArmy(armyID models.ArmyID) {
	if ctx.plagueStruckArmies == nil {
		ctx.plagueStruckArmies = make(map[models.ArmyID]bool)
	}
	ctx.plagueStruckArmies[armyID] = true
}

func plagueRegionSet(ctx *resolutionContext) map[models.TerritoryID]bool {
	plagueRegions := make(map[models.TerritoryID]bool)
	for _, calamity := range currentSeasonCalamities(ctx) {
		if calamity.Kind == models.CardKindPlague {
			plagueRegions[calamity.RegionSeed] = true
		}
	}
	return plagueRegions
}

// applyArrivalPlague strikes, once movements and retreats are settled, the
// armies and nobles that ended the turn in a plague region without having been
// struck at its start. An army or noble is struck at most once per turn.
func applyArrivalPlague(ctx *resolutionContext) {
	plagueRegions := plagueRegionSet(ctx)
	if len(plagueRegions) == 0 {
		return
	}
	if divisor := ctx.balance.SpecialOrders.Effects.PlagueArmyDivisor; divisor >= 1 {
		for index := range ctx.state.Armies {
			army := &ctx.state.Armies[index]
			region := regionForTerritory(ctx, army.TerritoryID)
			if !plagueRegions[region] || ctx.plagueStruckArmies[army.ID] || plagueProtected(ctx, army.OwnerID, army.TerritoryID) {
				continue
			}
			before := army.Size
			army.Size = max(1, (army.Size+divisor-1)/divisor)
			ctx.markPlagueStruckArmy(army.ID)
			ctx.events = append(ctx.events, Event{Type: EventTypeCalamityApplied, Phase: phaseForSeason(ctx.state.Season), CardKind: models.CardKindPlague, RegionSeed: region, ArmyID: army.ID, OwnerID: army.OwnerID, SizeBefore: before, SizeAfter: army.Size, Season: ctx.state.Season, Year: ctx.state.Year()})
		}
	}
	candidates := make(map[models.NobleID]models.Noble)
	for _, noble := range ctx.state.Nobles {
		candidates[noble.ID] = noble
	}
	resolvePlagueMortalityFor(ctx, plagueRegions, candidates)
}

func resolvePlagueMortality(ctx *resolutionContext) {
	resolvePlagueMortalityFor(ctx, plagueRegionSet(ctx), ctx.startNoblesByID)
}

// resolvePlagueMortalityFor rolls the plague against the candidate nobles
// standing in a plague region, skipping any noble already rolled this turn.
func resolvePlagueMortalityFor(ctx *resolutionContext, plagueRegions map[models.TerritoryID]bool, candidates map[models.NobleID]models.Noble) {
	mortality := ctx.balance.SpecialOrders.Effects.PlagueNobleMortalityPercentage
	if mortality <= 0 || len(candidates) == 0 || len(plagueRegions) == 0 {
		return
	}
	if ctx.plagueRolledNobles == nil {
		ctx.plagueRolledNobles = make(map[models.NobleID]bool)
	}
	dead := make(map[models.NobleID]bool)
	nobleIDs := make([]models.NobleID, 0, len(candidates))
	for nobleID := range candidates {
		nobleIDs = append(nobleIDs, nobleID)
	}
	sort.Slice(nobleIDs, func(i, j int) bool { return nobleIDs[i] < nobleIDs[j] })
	for _, nobleID := range nobleIDs {
		startNoble := candidates[nobleID]
		region := regionForTerritory(ctx, startNoble.LocationID)
		if ctx.plagueRolledNobles[nobleID] || !plagueRegions[region] || plagueProtected(ctx, startNoble.OwnerID, startNoble.LocationID) {
			continue
		}
		ctx.plagueRolledNobles[nobleID] = true
		if newPlagueRNG(ctx.state.Seed, ctx.state.Turn, nobleID).IntN(100) < mortality {
			dead[nobleID] = true
			ctx.plagueDeaths = append(ctx.plagueDeaths, startNoble)
			ctx.events = append(ctx.events, Event{Type: EventTypePlagueDeath, Phase: phaseForSeason(ctx.state.Season), RegionSeed: region, NobleID: nobleID, NobleCode: models.NobleCode(startNoble.Code), NobleName: ctx.state.NobleDisplayName(startNoble), TerritoryID: startNoble.LocationID, Season: ctx.state.Season, Year: ctx.state.Year()})
		} else {
			ctx.events = append(ctx.events, Event{Type: EventTypePlagueSurvived, Phase: phaseForSeason(ctx.state.Season), RegionSeed: region, NobleID: nobleID, NobleCode: models.NobleCode(startNoble.Code), NobleName: ctx.state.NobleDisplayName(startNoble), TerritoryID: startNoble.LocationID, Season: ctx.state.Season, Year: ctx.state.Year()})
		}
	}
	if len(dead) == 0 {
		return
	}
	inquiryCosts := make(map[models.NobleID]int, len(dead))
	for id := range dead {
		inquiryCosts[id] = InquiryCost(ctx.state, ctx.balance.Religion.InquiryCost, id)
	}
	remainingNobles := ctx.state.Nobles[:0]
	for _, noble := range ctx.state.Nobles {
		if !dead[noble.ID] {
			remainingNobles = append(remainingNobles, noble)
		}
	}
	ctx.state.Nobles = remainingNobles
	removedChains := make(map[models.ChainID]bool)
	remainingChains := ctx.state.Chains[:0]
	for _, noble := range ctx.plagueDeaths {
		ctx.releaseNobleCards(noble)
		ctx.state.RemovedNobles = append(ctx.state.RemovedNobles, models.RemovedNoble{
			ID:      noble.ID,
			Code:    noble.Code,
			Name:    noble.Name,
			Sex:     noble.Sex,
			OwnerID: noble.OwnerID,
			Cause:   models.DeathCauseNatural,
			Turn:    ctx.state.Turn,

			InquiryCost: inquiryCosts[noble.ID],
		})
	}
	for _, chain := range ctx.state.Chains {
		if !dead[chain.NobleID] {
			remainingChains = append(remainingChains, chain)
			continue
		}
		startNoble := ctx.startNoblesByID[chain.NobleID]
		if startNoble.LastEmissionTurn == ctx.state.Turn {
			removedChains[chain.ID] = true
			continue
		}
		remainingChains = append(remainingChains, chain)
	}
	ctx.state.Chains = remainingChains
	for index := range ctx.state.Armies {
		if ctx.state.Armies[index].ChainID != nil && removedChains[*ctx.state.Armies[index].ChainID] {
			ctx.state.Armies[index].ChainID = nil
		}
	}
	ctx.rebuildIndexes()
	ctx.settleAfterDeaths()
}

func newPlagueRNG(seed string, turn int, nobleID models.NobleID) *rand.Rand {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s|plague-noble|%d|%s", seed, turn, nobleID)))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}
