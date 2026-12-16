package engine

import (
	"slices"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// IncomeKind tells the two direct revenues apart: the seigneurial rent of a
// fief's territories and the occupation income of an occupied territory
// (economie.md "Rente seigneuriale et revenu d'occupation").
type IncomeKind string

const (
	IncomeKindRent       IncomeKind = "rent"
	IncomeKindOccupation IncomeKind = "occupation"
)

// incomeGroup is the report grouping of direct income inside one destination:
// one line per fief for the rent, and one line per region for the occupation
// income (region is empty for a fief line).
type incomeGroup struct {
	fief   models.FiefID
	region models.TerritoryID
}

// territoryIncomeReport aggregates one player's direct income by
// (destination, incomeGroup) for the turn report: one line per fief for the
// rent, and one per region for the occupation income. Occupation destinations
// differ per territory only when the player controls no valid capital: each
// territory then finds its own closest controlled castle or village (see
// territoryIncomeDestination).
type territoryIncomeReport struct {
	ownerID       models.PlayerID
	group         incomeGroup
	kind          IncomeKind
	members       []models.TerritoryID
	destinationID models.TerritoryID
	fiefTitle     models.FiefTitle
	territories   int
	villages      int
	villageIncome []IncomeVillage
	// territoryAmount is the part of base+bonus the territories bring, villages apart.
	territoryAmount int
	base            int
	bonus           int
	suppressed      int
	lost            bool
	// lostRents are the territories of a fief whose rent is lost to an
	// occupation, with the amount each would have paid.
	lostRents []IncomeLoss
}

// TerritoryIncomeForecast is one territory's projected direct income and its
// destination, for the front's per-territory "rapporte X R à YYY" line.
// Amount is the harvest-adjusted credited amount (0 when suppressed);
// Destination is empty when the income would be lost. Beneficiary is the
// player who receives it, which is not the territory's controller when the
// territory is occupied against it.
type TerritoryIncomeForecast struct {
	Amount      int
	Destination models.TerritoryID
	Beneficiary models.PlayerID
	Kind        IncomeKind
}

// territoryRevenue is what one territory brings, or would bring, this turn.
type territoryRevenue struct {
	kind        IncomeKind
	beneficiary models.PlayerID
	fief        *models.Fief
	// base is the amount before harvest and tax.
	base  int
	taxed bool
	// lost marks a rent a fief territory does not pay because it, or its
	// fief's capital, is occupied against the fief's holder.
	lost bool
	// unmanned marks an occupation without a noble of the occupier: no income.
	unmanned bool
	// villageLevel is the level of the village on the territory, 0 when none
	// (or a ruin): it earns the village bonus.
	villageLevel int
}

// territoryRevenues classifies the direct income of one territory on the
// current control and occupation: the seigneurial rent of a fief member (lost
// when the territory or the fief's capital is occupied against the fief's
// holder), and the occupation income of the army standing on it (a noble of
// the occupier must be present, except on the occupier's own capital outside a
// fief; a territory of the occupier's own fief pays rent instead). It is the
// single seam computeTerritoryIncome, the royal tax supplement and the famine
// forecast share.
func (ctx *resolutionContext) territoryRevenues(territoryID models.TerritoryID) []territoryRevenue {
	army := ctx.currentArmyAt(territoryID)
	villageLevel := 0
	if infrastructure := ctx.infrastructureAt(territoryID); infrastructure != nil && infrastructure.Type == models.InfraTypeVillage {
		villageLevel = infrastructure.Level
	}
	villageBonus := 0
	if villageLevel > 0 {
		villageBonus = ctx.balance.VillageBonus
	}
	var revenues []territoryRevenue
	fief := ctx.fiefContaining(territoryID)
	if fief != nil {
		holder := fief.OwnerID
		capitalArmy := ctx.currentArmyAt(fief.CapitalTerritoryID)
		occupied := army != nil && army.OwnerID != holder
		capitalOccupied := capitalArmy != nil && capitalArmy.OwnerID != holder
		base := ctx.balance.SeigneurialRent + villageBonus
		if territoryID == fief.CapitalTerritoryID {
			base += ctx.balance.FiefCapitalBonus
		}
		revenues = append(revenues, territoryRevenue{
			kind: IncomeKindRent, beneficiary: holder, fief: fief, base: base, villageLevel: villageLevel,
			taxed: ctx.taxedFiefsThisTurn[fief.ID] && ctx.taxedFiefOwnerAtApply[fief.ID] == holder,
			lost:  occupied || capitalOccupied,
		})
		if occupied && army.OwnerID != models.NeutralPlayerID {
			revenues = append(revenues, ctx.occupationRevenue(territoryID, army.OwnerID, villageLevel, true))
		}
		return revenues
	}
	capitalOwner, isCapital := ctx.capitalOwnerAt(territoryID)
	switch {
	case army != nil && army.OwnerID == models.NeutralPlayerID:
	case army != nil:
		ownCapital := isCapital && capitalOwner == army.OwnerID
		revenues = append(revenues, ctx.occupationRevenue(territoryID, army.OwnerID, villageLevel, !ownCapital))
	case isCapital:
		revenues = append(revenues, ctx.occupationRevenue(territoryID, capitalOwner, villageLevel, false))
	}
	return revenues
}

func (ctx *resolutionContext) occupationRevenue(territoryID models.TerritoryID, playerID models.PlayerID, villageLevel int, nobleRequired bool) territoryRevenue {
	base := ctx.balance.OccupationIncome
	if villageLevel > 0 {
		base += ctx.balance.VillageBonus
	}
	return territoryRevenue{
		kind: IncomeKindOccupation, beneficiary: playerID, villageLevel: villageLevel,
		base:     base,
		unmanned: nobleRequired && !ctx.hasFreeNoble(playerID, territoryID),
	}
}

// hasFreeNoble reports whether a free noble of playerID stands on territoryID.
func (ctx *resolutionContext) hasFreeNoble(playerID models.PlayerID, territoryID models.TerritoryID) bool {
	for _, noble := range ctx.state.Nobles {
		if noble.OwnerID == playerID && noble.LocationID == territoryID && noble.Status == models.NobleStatusFree {
			return true
		}
	}
	return false
}

// revenueAmount is the harvest-adjusted, taxed amount a revenue would credit,
// whether or not it is actually paid.
func (ctx *resolutionContext) revenueAmount(territoryID models.TerritoryID, base int, taxed bool) sourceProductionParts {
	parts := harvestAdjustedParts(ctx, territoryID, base)
	if taxed {
		parts.base *= 2
		parts.bonus *= 2
	}
	return parts
}

// revenueParts is what a revenue credits: zero for a lost rent or an unmanned
// occupation.
func (ctx *resolutionContext) revenueParts(territoryID models.TerritoryID, revenue territoryRevenue) sourceProductionParts {
	if revenue.lost || revenue.unmanned {
		return sourceProductionParts{}
	}
	return ctx.revenueAmount(territoryID, revenue.base, revenue.taxed)
}

// resolveTerritoryIncome credits every territory's direct income (rent and
// occupation income) to its destination first within the end-of-turn
// ravitaillement block resolveSupply runs (#208), before rations and mill
// production, on the post-combat, post-movement, post-control state: a
// territory captured earlier this same turn already credits its new holder.
// It is never called in winter (see ResolveWinter, and Resolve's guard against
// winter states). Income bypasses the supply network entirely, so it cannot be
// intercepted; the harvest calamity and bonus apply in the income-producing
// territory's own region.
func resolveTerritoryIncome(ctx *resolutionContext) {
	reports, _ := computeTerritoryIncome(ctx)
	creditTerritoryIncome(ctx, reports)
	emitTerritoryIncomeEvents(ctx, reports)
	resolveRoyalIncome(ctx)
}

// computeTerritoryIncome computes, but does not credit, every territory's
// harvest-adjusted direct income, both grouped by (beneficiary, destination,
// group) for the turn report and individually per territory for the front's
// forecast. It is the seam both ForecastIncome and ForecastTerritoryIncome
// reuse to project income without touching state.
func computeTerritoryIncome(ctx *resolutionContext) (map[models.PlayerID]map[models.TerritoryID]map[incomeGroup]*territoryIncomeReport, map[models.TerritoryID]TerritoryIncomeForecast) {
	reports := make(map[models.PlayerID]map[models.TerritoryID]map[incomeGroup]*territoryIncomeReport)
	perTerritory := make(map[models.TerritoryID]TerritoryIncomeForecast)
	for _, territoryID := range sortedStateTerritoryIDs(ctx) {
		for _, revenue := range ctx.territoryRevenues(territoryID) {
			if revenue.unmanned {
				// An occupation without a noble brings nothing and is not reported.
				continue
			}
			parts := ctx.revenueParts(territoryID, revenue)
			fief := revenue.fief
			var destinationID models.TerritoryID
			group := incomeGroup{}
			if revenue.kind == IncomeKindRent {
				destinationID = fief.CapitalTerritoryID
				group.fief = fief.ID
			} else {
				destinationID = ctx.territoryIncomeDestination(revenue.beneficiary, territoryID)
				group.region = regionForTerritory(ctx, territoryID)
			}
			ownerID := revenue.beneficiary
			if reports[ownerID] == nil {
				reports[ownerID] = make(map[models.TerritoryID]map[incomeGroup]*territoryIncomeReport)
			}
			if reports[ownerID][destinationID] == nil {
				reports[ownerID][destinationID] = make(map[incomeGroup]*territoryIncomeReport)
			}
			report, exists := reports[ownerID][destinationID][group]
			if !exists {
				report = &territoryIncomeReport{
					ownerID: ownerID, destinationID: destinationID, group: group, kind: revenue.kind,
					lost: destinationID == "",
				}
				if fief != nil {
					report.fiefTitle = fief.Title
					// A copy: the report must not alias the live fief.
					report.members = slices.Clone(fief.Territories)
				}
				reports[ownerID][destinationID][group] = report
			}
			if revenue.lost {
				report.lostRents = append(report.lostRents, IncomeLoss{
					Territory: territoryID, Amount: ctx.revenueAmount(territoryID, revenue.base, revenue.taxed).total(),
				})
				if _, ok := perTerritory[territoryID]; !ok {
					perTerritory[territoryID] = TerritoryIncomeForecast{Beneficiary: ownerID, Kind: revenue.kind}
				}
				continue
			}
			perTerritory[territoryID] = TerritoryIncomeForecast{
				Amount: parts.total(), Destination: destinationID, Beneficiary: ownerID, Kind: revenue.kind,
			}
			report.territories++
			villageAmount := 0
			if revenue.villageLevel > 0 {
				report.villages++
				// The village bonus's own part of parts, adjusted and taxed the same way.
				villageAmount = ctx.revenueAmount(territoryID, ctx.balance.VillageBonus, revenue.taxed).total()
				report.villageIncome = append(report.villageIncome, IncomeVillage{
					Territory: territoryID, Level: revenue.villageLevel, Amount: villageAmount,
				})
			}
			report.territoryAmount += parts.base + parts.bonus - villageAmount
			report.base += parts.base
			report.bonus += parts.bonus
			report.suppressed += parts.suppressed
		}
	}
	return reports, perTerritory
}

func creditTerritoryIncome(ctx *resolutionContext, reports map[models.PlayerID]map[models.TerritoryID]map[incomeGroup]*territoryIncomeReport) {
	for _, ownerID := range sortedPlayerIDs(ctx.state.Players) {
		for _, destinationID := range sortedTerritoryMap(reports[ownerID]) {
			for _, group := range sortedIncomeGroups(reports[ownerID][destinationID]) {
				report := reports[ownerID][destinationID][group]
				amount := report.base + report.bonus
				if destinationID == "" || amount == 0 {
					continue
				}
				state := ctx.state.TerritoryStates[destinationID]
				state.Resources += amount
				ctx.state.TerritoryStates[destinationID] = state
			}
		}
	}
}

func emitTerritoryIncomeEvents(ctx *resolutionContext, reports map[models.PlayerID]map[models.TerritoryID]map[incomeGroup]*territoryIncomeReport) {
	for _, ownerID := range sortedPlayerIDs(ctx.state.Players) {
		for _, destinationID := range sortedTerritoryMap(reports[ownerID]) {
			for _, group := range sortedIncomeGroups(reports[ownerID][destinationID]) {
				report := reports[ownerID][destinationID][group]
				ctx.events = append(ctx.events, Event{
					Type:                 EventTypeIncome,
					Phase:                6,
					OwnerID:              ownerID,
					DestinationID:        destinationID,
					IncomeKind:           report.kind,
					FiefID:               report.group.fief,
					FiefTitle:            report.fiefTitle,
					RegionSeed:           report.group.region,
					FiefTerritories:      report.members,
					TerritoryCount:       report.territories,
					VillageCount:         report.villages,
					IncomeVillages:       report.villageIncome,
					TerritoryAmount:      report.territoryAmount,
					BaseProduction:       report.base,
					BonusProduction:      report.bonus,
					SuppressedProduction: report.suppressed,
					Production:           report.base + report.bonus,
					LostRents:            report.lostRents,
					Lost:                 report.lost,
					StockAfter:           ctx.destinationStock(destinationID),
					Season:               ctx.state.Season,
					Year:                 ctx.state.Year(),
				})
			}
		}
	}
}

// sortedIncomeGroups returns the keys of a map[incomeGroup]V in deterministic
// order, empty id (income routed outside any fief) sorting first.
func sortedIncomeGroups[V any](values map[incomeGroup]V) []incomeGroup {
	groups := make([]incomeGroup, 0, len(values))
	for group := range values {
		groups = append(groups, group)
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].fief != groups[j].fief {
			return groups[i].fief < groups[j].fief
		}
		return groups[i].region < groups[j].region
	})
	return groups
}

func (ctx *resolutionContext) destinationStock(destinationID models.TerritoryID) int {
	if destinationID == "" {
		return 0
	}
	return ctx.state.TerritoryStates[destinationID].Resources
}

// harvestAdjustedParts splits a base amount produced by territoryID into its
// harvest-adjusted parts: suppressed entirely under a bad harvest, doubled
// (as a bonus) under an abundant harvest, unaffected otherwise.
func harvestAdjustedParts(ctx *resolutionContext, territoryID models.TerritoryID, base int) sourceProductionParts {
	region := regionForTerritory(ctx, territoryID)
	switch {
	case ctx.famineRegions[region]:
		return sourceProductionParts{suppressed: base}
	case ctx.goodHarvestRegions[region]:
		return sourceProductionParts{base: base, bonus: base}
	default:
		return sourceProductionParts{base: base}
	}
}

// territoryFief returns the fief territoryID belongs to when it is owned by
// ownerID (its capital included), or nil otherwise.
func (ctx *resolutionContext) territoryFief(ownerID models.PlayerID, territoryID models.TerritoryID) *models.Fief {
	fief := ctx.fiefContaining(territoryID)
	if fief == nil || fief.OwnerID != ownerID {
		return nil
	}
	return fief
}

// territoryIncomeDestination is the credited target of one territory's
// occupation income: the beneficiary's own capital when it is valid, else the
// closest controlled castle, else the closest controlled village (BFS over
// support borders (plain borders and marshes), trigram tie-break), else none
// when the income is lost. A fief's rent never goes through it: it always
// goes to the fief's capital.
func (ctx *resolutionContext) territoryIncomeDestination(ownerID models.PlayerID, territoryID models.TerritoryID) models.TerritoryID {
	if capitalTerritoryID, _, hasCapital := ctx.capitalTerritory(ownerID); hasCapital {
		return capitalTerritoryID
	}
	if castleID := ctx.closestControlledTerritory(territoryID, ownerID, ctx.controllerNow, func(candidateID models.TerritoryID) bool {
		return ctx.hasInfrastructure(candidateID, models.InfraTypeCastle) && ctx.hasActiveSettlement(candidateID)
	}); castleID != "" {
		return castleID
	}
	return ctx.closestControlledTerritory(territoryID, ownerID, ctx.controllerNow, func(candidateID models.TerritoryID) bool {
		return ctx.hasInfrastructure(candidateID, models.InfraTypeVillage) && ctx.hasActiveSettlement(candidateID)
	})
}

// ForecastIncome computes the normal territory income each player would
// receive on the next action turn, including the calamity already scheduled
// for the current season (announced to every player) but never a bonus card
// still to be played. It runs the same resolveTerritoryIncome
// computation used during resolution, on a throwaway clone, so it never
// mutates state and always matches the actual resolution logic; it assumes
// nothing moves before resolution, since income now credits after captures
// (#208) but this projection can only see the current, pre-order control.
func ForecastIncome(state *models.GameState, balance assetgen.Balance) []Event {
	if state == nil {
		return nil
	}
	ctx := newForecastContext(state, balance, nil)
	resolveTerritoryIncome(ctx)
	return append([]Event(nil), ctx.events...)
}

// ForecastTerritoryIncome computes each territory's normal projected
// direct income (rent or occupation income) and destination, including the scheduled calamity like
// ForecastIncome, for the territory detail panel's "rapporte X R à
// YYY" line. It performs no mutation, and like ForecastIncome assumes
// nothing moves before resolution.
func ForecastTerritoryIncome(state *models.GameState, balance assetgen.Balance) map[models.TerritoryID]TerritoryIncomeForecast {
	return ForecastTerritoryIncomeWith(state, balance, nil)
}

// ForecastTerritoryIncomeWith is ForecastTerritoryIncome projected with the regional bonus cards the viewer
// drafted (see newForecastContext).
func ForecastTerritoryIncomeWith(state *models.GameState, balance assetgen.Balance, deckOrders map[models.PlayerID][]models.DeckOrder) map[models.TerritoryID]TerritoryIncomeForecast {
	if state == nil {
		return nil
	}
	ctx := newForecastContext(state, balance, deckOrders)
	_, perTerritory := computeTerritoryIncome(ctx)
	return perTerritory
}
