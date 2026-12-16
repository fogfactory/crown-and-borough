package engine

import (
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// WinterAids lists, for one viewer, the winter orders that can possibly succeed
// on the winter snapshot, so the client offers only possible orders and prices
// them. It reads no order and nothing private to another player.
type WinterAids struct {
	// Excommunicable are the nobles the viewer's pope could excommunicate;
	// empty unless the viewer owns an active pope.
	Excommunicable []ExcommunicationTarget `json:"excommunicable"`
	// Liftable are the nobles under a papal excommunication the viewer's pope
	// can lift.
	Liftable []models.NobleCode `json:"liftable"`
	// BuyableCardinals are the viewer's bishops that can be promoted by purchase.
	BuyableCardinals []models.NobleCode `json:"buyableCardinals"`
	CardinalCost     int                `json:"cardinalCost"`
	// Inquirers are the viewer's cardinals and pope able to order an inquiry;
	// InquiryCosts is the R an inquiry costs, per noble.
	Inquirers    []models.NobleCode       `json:"inquirers"`
	InquiryCosts map[models.NobleCode]int `json:"inquiryCosts"`
	// TrialJudges are the viewer's cardinals able to back a J order: each
	// J line of the sheet is carried by one of them.
	TrialJudges []models.NobleCode `json:"trialJudges"`
	// Dissolvable are the active marriages the viewer can ask the dissolution
	// of: all of them for the viewer's pope, else those of the viewer's nobles.
	Dissolvable []DissolvableMarriage `json:"dissolvable"`
	// FiefSites are the groups of territories a fief can be founded on.
	FiefSites            []FiefSite `json:"fiefSites"`
	FiefCostPerTerritory int        `json:"fiefCostPerTerritory"`
	// OwnFiefs are the viewer's fiefs with a titulaire, with what T X and T R
	// can do for each; the two costs are the per-territory prices of those
	// orders.
	OwnFiefs              []FiefAid `json:"ownFiefs"`
	AnnexCostPerTerritory int       `json:"annexCostPerTerritory"`
	RankCostPerTerritory  int       `json:"rankCostPerTerritory"`
	// SplitSites are the fiefs of the viewer a split T F could cut a group from, with
	// the cost per detached territory.
	SplitSites            []SplitSite `json:"splitSites"`
	SplitCostPerTerritory int         `json:"splitCostPerTerritory"`
	// Rituals are the ladies of the viewer that can order a ritual, with the
	// region (seed village) the calamity would fall on.
	Rituals []RitualOption `json:"rituals"`
	// Royal is set when the viewer holds the royal powers this winter, as the
	// player of the king or of the regent.
	Royal *RoyalAid `json:"royal,omitempty"`
}

// RoyalAid describes the royal orders (W X, W R, W F, W G) the viewer can
// issue: Issuer is the king or regent noble to name in them, OrdersPerWinter
// the number of orders of each type allowed this winter.
type RoyalAid struct {
	Issuer          models.NobleCode `json:"issuer"`
	OrdersPerWinter int              `json:"ordersPerWinter"`
}

// DissolvableMarriage is an active marriage an X D order can target; Noble is
// the spouse to name in the order (the viewer's own when it owns one).
type DissolvableMarriage struct {
	Noble  models.NobleCode `json:"noble"`
	Spouse models.NobleCode `json:"spouse"`
}

// RitualOption is a Witch, an Enchantress or an Astrologue able to perform a
// ritual (D S, D E or D A).
type RitualOption struct {
	Noble   models.NobleCode   `json:"noble"`
	Dignity models.Dignity     `json:"dignity"`
	Region  models.TerritoryID `json:"region"`
}

// ExcommunicationTarget is a noble the pope can excommunicate. Blocker is the
// papal excommunicated noble of the same player whose lifting must come first
// (one excommunicated at a time per opposing player), empty when none.
type ExcommunicationTarget struct {
	Code    models.NobleCode `json:"code"`
	Blocker models.NobleCode `json:"blocker,omitempty"`
}

// FiefAid describes what the viewer can do to one of their fiefs this winter.
// Annexable are the territories a T X could take without a royal accord (free
// of any fief, next to the fief, held by an army of the viewer alone);
// NextTitle is the title a T R would confer, empty when the fief cannot rise
// (already a duchy, or the titulaire blocked by the line of succession, or
// the title already raised in the draft by the client).
type FiefAid struct {
	Capital     models.TerritoryID   `json:"capital"`
	Holder      models.NobleCode     `json:"holder"`
	Title       models.FiefTitle     `json:"title"`
	Territories []models.TerritoryID `json:"territories"`
	Annexable   []models.TerritoryID `json:"annexable"`
	NextTitle   models.FiefTitle     `json:"nextTitle,omitempty"`
	RankCost    int                  `json:"rankCost"`
}

// FiefSite is a connected group of territories the viewer controls, free of
// fiefs and of foreign armies, that holds at least three territories and a
// castle. Edges are the support borders (plain borders and marshes) inside the group.
type FiefSite struct {
	Territories []models.TerritoryID `json:"territories"`
	Castles     []models.TerritoryID `json:"castles"`
	Edges       []FiefEdge           `json:"edges"`
}

// SplitSite describes the territories a split T F can detach from one fief of the
// viewer: every member but the fief's capital, free of foreign armies, with
// the live castles among them (the possible new capitals) and the crossable
// borders between them. Title is the origin fief's title: the detached group
// must rank strictly below it.
type SplitSite struct {
	Capital models.TerritoryID `json:"capital"`
	Title   models.FiefTitle   `json:"title"`
	// MaxGroup is the largest group a T F can detach: ranking strictly below
	// Title while leaving the fief at least FiefMinTerritories.
	MaxGroup    int                  `json:"maxGroup"`
	Territories []models.TerritoryID `json:"territories"`
	Castles     []models.TerritoryID `json:"castles"`
	Edges       []FiefEdge           `json:"edges"`
}

// FiefEdge is a support border (plain or marsh) between two territories of a fief site, with
// From < To. It is an object rather than a pair because the Firestore views
// that carry winter aids cannot hold nested arrays.
type FiefEdge struct {
	From models.TerritoryID `json:"from"`
	To   models.TerritoryID `json:"to"`
}

// ForecastWinterAids returns the aids of the viewer; nil outside the winter
// sheet (the candidacy turn has none).
func ForecastWinterAids(state *models.GameState, balance assetgen.Balance, viewer models.PlayerID) *WinterAids {
	if state == nil || state.Phase() != models.TurnPhaseWinter {
		return nil
	}
	ctx := newResolutionContext(cloneGameState(state), balance)
	aids := &WinterAids{
		Excommunicable:        []ExcommunicationTarget{},
		Liftable:              []models.NobleCode{},
		BuyableCardinals:      []models.NobleCode{},
		CardinalCost:          balance.Religion.CardinalCost,
		Inquirers:             []models.NobleCode{},
		InquiryCosts:          map[models.NobleCode]int{},
		TrialJudges:           []models.NobleCode{},
		Dissolvable:           []DissolvableMarriage{},
		FiefSites:             []FiefSite{},
		FiefCostPerTerritory:  balance.Costs.FiefPerTerritory,
		OwnFiefs:              []FiefAid{},
		AnnexCostPerTerritory: balance.Costs.AnnexPerTerritory,
		RankCostPerTerritory:  balance.Costs.RankPerTerritory,
		SplitSites:            []SplitSite{},
		SplitCostPerTerritory: balance.Costs.SplitPerTerritory,
		Rituals:               []RitualOption{},
	}
	ctx.papalAids(viewer, aids)
	ctx.cardinalAids(viewer, aids)
	ctx.inquiryAids(viewer, aids)
	ctx.dissolutionAids(viewer, aids)
	ctx.fiefAids(viewer, aids)
	ctx.ownFiefAids(viewer, aids)
	ctx.splitAids(viewer, aids)
	ctx.ritualAids(viewer, aids)
	ctx.royalAids(viewer, aids)
	return aids
}

func (ctx *resolutionContext) papalAids(viewer models.PlayerID, aids *WinterAids) {
	pope := ctx.activePope(viewer)
	if pope == nil {
		return
	}
	for i := range ctx.state.Nobles {
		noble := &ctx.state.Nobles[i]
		if noble.ID == pope.ID {
			continue
		}
		excommunication, excommunicated := ctx.state.ExcommunicationOf(noble.ID)
		if excommunicated {
			if excommunication.Reason == models.ExcommunicationPapal {
				aids.Liftable = append(aids.Liftable, models.NobleCode(noble.Code))
			}
			continue
		}
		target := ExcommunicationTarget{Code: models.NobleCode(noble.Code)}
		if noble.OwnerID != viewer {
			for _, existing := range ctx.state.Excommunications {
				holder := ctx.noblesByID[existing.Noble]
				if existing.Reason == models.ExcommunicationPapal && holder != nil && holder.OwnerID == noble.OwnerID {
					target.Blocker = models.NobleCode(holder.Code)
					break
				}
			}
		}
		aids.Excommunicable = append(aids.Excommunicable, target)
	}
}

func (ctx *resolutionContext) cardinalAids(viewer models.PlayerID, aids *WinterAids) {
	if PurchasedCardinals(ctx.state) >= CardinalPurchaseCap(ctx.state, ctx.balance) {
		return
	}
	for i := range ctx.state.Nobles {
		noble := &ctx.state.Nobles[i]
		if noble.OwnerID == viewer && ctx.state.IsBishop(noble.ID) && !ctx.state.IsCardinal(noble.ID) {
			aids.BuyableCardinals = append(aids.BuyableCardinals, models.NobleCode(noble.Code))
		}
	}
}

func (ctx *resolutionContext) inquiryAids(viewer models.PlayerID, aids *WinterAids) {
	for _, removed := range ctx.state.RemovedNobles {
		aids.InquiryCosts[models.NobleCode(removed.Code)] = max(removed.InquiryCost, ctx.balance.Religion.InquiryCost.Untitled)
	}
	for i := range ctx.state.Nobles {
		noble := &ctx.state.Nobles[i]
		code := models.NobleCode(noble.Code)
		aids.InquiryCosts[code] = InquiryCost(ctx.state, ctx.balance.Religion.InquiryCost, noble.ID)
		if noble.OwnerID == viewer && ctx.canInquire(noble.ID) {
			aids.Inquirers = append(aids.Inquirers, code)
		}
		if noble.OwnerID == viewer && ctx.state.IsCardinal(noble.ID) && ctx.state.VotingReligiousTitle(noble.ID) != models.ReligiousTitleNone {
			aids.TrialJudges = append(aids.TrialJudges, code)
		}
	}
}

// fiefAids groups the territories a fief could be founded on into connected
// sites, ignoring those the conditions of T F exclude (not controlled, already
// in a fief, occupied by another army).
func (ctx *resolutionContext) fiefAids(viewer models.PlayerID, aids *WinterAids) {
	eligible := map[models.TerritoryID]bool{}
	for _, territory := range ctx.state.Territories {
		id := territory.ID
		if ctx.controlsTerritory(viewer, id) &&
			ctx.fiefContaining(id) == nil &&
			!ctx.occupiedAgainstStartController(id, ctx.currentArmyAt(id)) {
			eligible[id] = true
		}
	}
	ids := make([]models.TerritoryID, 0, len(eligible))
	for id := range eligible {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	visited := map[models.TerritoryID]bool{}
	for _, start := range ids {
		if visited[start] {
			continue
		}
		site := FiefSite{Territories: []models.TerritoryID{}, Castles: []models.TerritoryID{}, Edges: []FiefEdge{}}
		visited[start] = true
		queue := []models.TerritoryID{start}
		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]
			site.Territories = append(site.Territories, current)
			if infrastructure := ctx.infrastructureAt(current); infrastructure != nil && infrastructure.IsLiveCastle() {
				site.Castles = append(site.Castles, current)
			}
			for _, neighbor := range ctx.sortedNeighbors(current) {
				if !eligible[neighbor] {
					continue
				}
				if current < neighbor {
					site.Edges = append(site.Edges, FiefEdge{From: current, To: neighbor})
				}
				if !visited[neighbor] {
					visited[neighbor] = true
					queue = append(queue, neighbor)
				}
			}
		}
		sort.Slice(site.Territories, func(i, j int) bool { return site.Territories[i] < site.Territories[j] })
		sort.Slice(site.Castles, func(i, j int) bool { return site.Castles[i] < site.Castles[j] })
		if len(site.Territories) >= models.FiefMinTerritories && len(site.Castles) > 0 {
			aids.FiefSites = append(aids.FiefSites, site)
		}
	}
}

// ownFiefAids lists the viewer's fiefs that have a titulaire, with the free
// territories they could annex and the next title they could reach.
func (ctx *resolutionContext) ownFiefAids(viewer models.PlayerID, aids *WinterAids) {
	for i := range ctx.state.Fiefs {
		fief := &ctx.state.Fiefs[i]
		if fief.OwnerID != viewer || fief.HolderNobleID == nil {
			continue
		}
		holder := ctx.noblesByID[*fief.HolderNobleID]
		if holder == nil {
			continue
		}
		aid := FiefAid{
			Capital:     fief.CapitalTerritoryID,
			Holder:      models.NobleCode(holder.Code),
			Title:       fief.Title,
			Territories: append([]models.TerritoryID(nil), fief.Territories...),
			Annexable:   []models.TerritoryID{},
			RankCost:    ctx.balance.Costs.RankPerTerritory * len(fief.Territories),
		}
		for _, territory := range ctx.state.Territories {
			id := territory.ID
			if ctx.fiefContaining(id) != nil || !fiefAdjacentTo(ctx, fief, id) {
				continue
			}
			if army := ctx.currentArmyAt(id); army != nil && army.OwnerID == viewer {
				aid.Annexable = append(aid.Annexable, id)
			}
		}
		if next, ok := fief.Title.Next(); ok && ctx.state.CanReceiveTitle(holder.ID, next) {
			aid.NextTitle = next
		}
		aids.OwnFiefs = append(aids.OwnFiefs, aid)
	}
}

func (ctx *resolutionContext) royalAids(viewer models.PlayerID, aids *WinterAids) {
	issuer, reigns := ctx.state.RoyalIssuer()
	if !reigns || issuer.OwnerID != viewer {
		return
	}
	aids.Royal = &RoyalAid{Issuer: models.NobleCode(issuer.Code), OrdersPerWinter: ctx.balance.Royal.OrdersPerWinter}
}

func (ctx *resolutionContext) ritualAids(viewer models.PlayerID, aids *WinterAids) {
	for i := range ctx.state.Nobles {
		noble := &ctx.state.Nobles[i]
		if noble.OwnerID != viewer {
			continue
		}
		if region := regionForTerritory(ctx, noble.LocationID); region != "" {
			for _, dignity := range noble.RitualDignities() {
				aids.Rituals = append(aids.Rituals, RitualOption{Noble: models.NobleCode(noble.Code), Dignity: dignity, Region: region})
			}
		}
	}
}

func (ctx *resolutionContext) dissolutionAids(viewer models.PlayerID, aids *WinterAids) {
	pope := ctx.activePope(viewer) != nil
	for _, marriage := range ctx.state.Marriages {
		if !marriage.Active(ctx.state) {
			continue
		}
		a, b := ctx.noblesByID[marriage.NobleA], ctx.noblesByID[marriage.NobleB]
		switch {
		case a.OwnerID == viewer:
		case b.OwnerID == viewer:
			a, b = b, a
		case !pope:
			continue
		}
		aids.Dissolvable = append(aids.Dissolvable, DissolvableMarriage{Noble: models.NobleCode(a.Code), Spouse: models.NobleCode(b.Code)})
	}
}

// splitAids lists the viewer's fiefs a split T F can cut: a title above barony and
// room for a new fief of at least three territories next to the three the
// origin keeps.
func (ctx *resolutionContext) splitAids(viewer models.PlayerID, aids *WinterAids) {
	for i := range ctx.state.Fiefs {
		fief := &ctx.state.Fiefs[i]
		if fief.OwnerID != viewer {
			continue
		}
		site := SplitSite{
			Capital: fief.CapitalTerritoryID, Title: fief.Title,
			Territories: []models.TerritoryID{}, Castles: []models.TerritoryID{}, Edges: []FiefEdge{},
		}
		for size := models.FiefMinTerritories; size <= len(fief.Territories)-models.FiefMinTerritories; size++ {
			if title, _ := models.FiefTitleForSize(size); title.Rank() < fief.Title.Rank() {
				site.MaxGroup = size
			}
		}
		if site.MaxGroup == 0 {
			continue
		}
		for _, id := range fief.Territories {
			if id == fief.CapitalTerritoryID || ctx.occupiedAgainstStartController(id, ctx.currentArmyAt(id)) {
				continue
			}
			site.Territories = append(site.Territories, id)
			if infrastructure := ctx.infrastructureAt(id); infrastructure != nil && infrastructure.IsLiveCastle() {
				site.Castles = append(site.Castles, id)
			}
		}
		if len(site.Castles) == 0 {
			continue
		}
		eligible := make(map[models.TerritoryID]bool, len(site.Territories))
		for _, id := range site.Territories {
			eligible[id] = true
		}
		for _, id := range site.Territories {
			for _, neighbor := range ctx.sortedNeighbors(id) {
				if eligible[neighbor] && id < neighbor {
					site.Edges = append(site.Edges, FiefEdge{From: id, To: neighbor})
				}
			}
		}
		sort.Slice(site.Territories, func(a, b int) bool { return site.Territories[a] < site.Territories[b] })
		sort.Slice(site.Castles, func(a, b int) bool { return site.Castles[a] < site.Castles[b] })
		aids.SplitSites = append(aids.SplitSites, site)
	}
}
