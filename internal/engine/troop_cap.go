package engine

import (
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// The troop cap (specs/plafond-troupes.md) bounds the troops a player keeps:
//
//	cap = nobles x per_noble + controlled territories x per_territory + guard
//
// It is derived from the state on demand, never stored. A total above the cap
// blocks recruitment; the troops in excess are marked at the start of winter,
// the winter orders can lift the marks (a higher cap, a lower total) and the
// marks left at the end of winter vanish.

// unreachableDistance ranks an army that no supply grid, fief capital or house
// capital reaches: the farthest of all.
const unreachableDistance = 1 << 30

// TroopCap is the number of troops playerID may keep in state: a share per noble
// (a noble in a dungeon is not counted, a hostage is, for its own house), a
// share per territory held through a fief or the capital, a bonus per fief by
// rank, and the guard bonus of the king, the queen
// and the pope when the house owns them and they are out of the dungeon.
func TroopCap(state *models.GameState, balance assetgen.TroopCapBalance, playerID models.PlayerID) int {
	capacity := 0
	for _, noble := range state.Nobles {
		if noble.OwnerID == playerID && noble.Status != models.NobleStatusDungeon {
			capacity += balance.PerNoble
		}
	}
	capacity += balance.PerTerritory * len(anchoredTerritories(state, playerID))
	for _, fief := range state.Fiefs {
		if fief.OwnerID == playerID {
			capacity += balance.FiefRank.ForTitle(fief.Title)
		}
	}
	return capacity + troopGuardBonus(state, balance, playerID)
}

// anchoredTerritories lists the territories playerID controls through a fief or
// through its capital castle, occupied or not. A cell held only by an army is
// not counted: the army that holds it may vanish, and the cap would fall with
// it. This is what lets a founded or annexed fief raise the cap.
func anchoredTerritories(state *models.GameState, playerID models.PlayerID) map[models.TerritoryID]bool {
	anchored := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		if fief.OwnerID != playerID {
			continue
		}
		for _, territoryID := range fief.Territories {
			anchored[territoryID] = true
		}
	}
	for _, player := range state.Players {
		if player.ID != playerID || player.CapitalCastleID == nil {
			continue
		}
		for _, infrastructure := range state.Infrastructures {
			if infrastructure.ID == *player.CapitalCastleID {
				anchored[infrastructure.TerritoryID] = true
			}
		}
	}
	return anchored
}

// troopGuardBonus is the royal and papal guard of playerID: the sum of its
// guards.
func troopGuardBonus(state *models.GameState, balance assetgen.TroopCapBalance, playerID models.PlayerID) int {
	bonus := 0
	for _, guard := range troopGuards(state, balance, playerID) {
		bonus += guard.Amount
	}
	return bonus
}

// troopGuards lists the guards of playerID. A regent cumulates the queen's and
// the king's guard; a dowager queen without the regency has none; a noble in a
// dungeon loses the bonus with its share.
func troopGuards(state *models.GameState, balance assetgen.TroopCapBalance, playerID models.PlayerID) []TroopCapGuard {
	var guards []TroopCapGuard
	free := func(id *models.NobleID) (models.Noble, bool) {
		if id == nil {
			return models.Noble{}, false
		}
		for _, noble := range state.Nobles {
			if noble.ID == *id {
				return noble, noble.OwnerID == playerID && noble.Status != models.NobleStatusDungeon
			}
		}
		return models.Noble{}, false
	}
	if noble, ok := free(state.King); ok {
		guards = append(guards, TroopCapGuard{Kind: TroopGuardKing, Noble: noble.Code, Amount: balance.KingGuard})
	}
	if noble, ok := free(state.Pope); ok {
		guards = append(guards, TroopCapGuard{Kind: TroopGuardPope, Noble: noble.Code, Amount: balance.PapalGuard})
	}
	if noble, ok := free(state.Queen); ok {
		regent, regency := state.Regent()
		if regency && regent.ID == *state.Queen {
			guards = append(guards, TroopCapGuard{Kind: TroopGuardRegent, Noble: noble.Code, Amount: balance.KingGuard + balance.QueenGuard})
		} else if !state.IsDowagerQueen(*state.Queen) {
			guards = append(guards, TroopCapGuard{Kind: TroopGuardQueen, Noble: noble.Code, Amount: balance.QueenGuard})
		}
	}
	return guards
}

// troopTotal is the number of troops of playerID, in every army.
func troopTotal(state *models.GameState, playerID models.PlayerID) int {
	total := 0
	for _, army := range state.Armies {
		if army.OwnerID == playerID {
			total += army.Size
		}
	}
	return total
}

// troopExcess is how many troops of playerID exceed its cap.
func (ctx *resolutionContext) troopExcess(playerID models.PlayerID) int {
	return troopTotal(ctx.state, playerID) - TroopCap(ctx.state, ctx.balance.TroopCap, playerID)
}

// armyLedByNoble reports whether a free noble of the army's owner stands on its
// territory: such an army is only touched as a last resort.
func (ctx *resolutionContext) armyLedByNoble(army *models.Army) bool {
	for _, noble := range ctx.state.Nobles {
		if noble.OwnerID == army.OwnerID && noble.Status == models.NobleStatusFree && noble.LocationID == army.TerritoryID {
			return true
		}
	}
	return false
}

// demobilizationOrder lists the armies of playerID in the order their troops
// are marked (specs/plafond-troupes.md § Choix des troupes marquées): the armies
// without a noble first, then the armies led by a noble; in each group the
// farthest from the supply grid first, then from the capital of their fief, then
// from the capital of the house, and the trigram of the territory last.
func (ctx *resolutionContext) demobilizationOrder(playerID models.PlayerID) []*models.Army {
	fresh := ctx.computeDemobilizationOrder(playerID)
	frozen, isFrozen := ctx.demobilization[playerID]
	if !isFrozen {
		return fresh
	}
	// The frozen list first (an army that no longer exists drops out), then the
	// armies born during the winter, in their own order.
	byID := make(map[models.ArmyID]*models.Army, len(fresh))
	for _, army := range fresh {
		byID[army.ID] = army
	}
	ordered := make([]*models.Army, 0, len(fresh))
	for _, armyID := range frozen {
		if army := byID[armyID]; army != nil {
			ordered = append(ordered, army)
			delete(byID, armyID)
		}
	}
	for _, army := range fresh {
		if byID[army.ID] != nil {
			ordered = append(ordered, army)
		}
	}
	return ordered
}

// freezeDemobilization records the order of every house at the opening of winter.
func (ctx *resolutionContext) freezeDemobilization() {
	ctx.demobilization = make(map[models.PlayerID][]models.ArmyID, len(ctx.state.Players))
	for _, player := range ctx.state.Players {
		armies := ctx.computeDemobilizationOrder(player.ID)
		ids := make([]models.ArmyID, len(armies))
		for index, army := range armies {
			ids[index] = army.ID
		}
		ctx.demobilization[player.ID] = ids
	}
}

func (ctx *resolutionContext) computeDemobilizationOrder(playerID models.PlayerID) []*models.Army {
	ranked := ctx.rankArmies(playerID)
	ordered := make([]*models.Army, len(ranked))
	for index, entry := range ranked {
		ordered[index] = entry.army
	}
	return ordered
}

// armyRank is an army of a house with the keys that place it in the
// demobilization order: led by a noble, then the distances (in steps, or
// unreachableDistance) to the supply grid, to the capital of its fief and to
// the capital of the house.
type armyRank struct {
	army              *models.Army
	led               bool
	grid, fief, house int
}

// rankArmies lists the armies of playerID in demobilization order, from the
// state of the context.
func (ctx *resolutionContext) rankArmies(playerID models.PlayerID) []armyRank {
	gridDistance := ctx.gridDistances(playerID)
	houseDistances := map[models.TerritoryID]int(nil)
	if capitalID, _, hasCapital := ctx.capitalTerritory(playerID); hasCapital {
		houseDistances = ctx.winterDistances(capitalID)
	}
	fiefDistances := make(map[models.TerritoryID]map[models.TerritoryID]int)

	var armies []armyRank
	for index := range ctx.state.Armies {
		army := &ctx.state.Armies[index]
		if army.OwnerID != playerID {
			continue
		}
		entry := armyRank{army: army, led: ctx.armyLedByNoble(army), grid: unreachableDistance, fief: unreachableDistance, house: unreachableDistance}
		if distance, reached := gridDistance[army.TerritoryID]; reached {
			entry.grid = distance
		}
		if fief := ctx.fiefContaining(army.TerritoryID); fief != nil {
			distances, memoized := fiefDistances[fief.CapitalTerritoryID]
			if !memoized {
				distances = ctx.winterDistances(fief.CapitalTerritoryID)
				fiefDistances[fief.CapitalTerritoryID] = distances
			}
			if distance, reached := distances[army.TerritoryID]; reached {
				entry.fief = distance
			}
		}
		if distance, reached := houseDistances[army.TerritoryID]; reached {
			entry.house = distance
		}
		armies = append(armies, entry)
	}
	sort.Slice(armies, func(i, j int) bool {
		a, b := armies[i], armies[j]
		switch {
		case a.led != b.led:
			return !a.led
		case a.grid != b.grid:
			return a.grid > b.grid
		case a.fief != b.fief:
			return a.fief > b.fief
		case a.house != b.house:
			return a.house > b.house
		}
		return a.army.TerritoryID < b.army.TerritoryID
	})
	return armies
}

// gridDistances is the number of steps from the nearest node of a supply grid of
// playerID to every territory, over the support graph, without crossing a cell
// held by an army of another owner. A territory missing from the result is out
// of reach of every grid (or the house has none).
func (ctx *resolutionContext) gridDistances(playerID models.PlayerID) map[models.TerritoryID]int {
	distance := make(map[models.TerritoryID]int)
	var queue []models.TerritoryID
	for _, grid := range ctx.playerGrids(playerID, ctx.controllerNow) {
		for _, nodeID := range grid.nodes {
			distance[nodeID] = 0
			queue = append(queue, nodeID)
		}
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, neighborID := range ctx.sortedNeighbors(current) {
			if _, seen := distance[neighborID]; seen {
				continue
			}
			if army := ctx.currentArmyAt(neighborID); army != nil && army.OwnerID != playerID {
				continue
			}
			distance[neighborID] = distance[current] + 1
			queue = append(queue, neighborID)
		}
	}
	return distance
}

// troopMark is the troops of one army marked for demobilization.
type troopMark struct {
	armyID models.ArmyID
	count  int
}

// markedTroops spreads excess troops over the armies of playerID in
// demobilization order: every troop of an army is marked before the next army is
// touched, the last one may be marked in part, and an army led by a noble keeps
// one troop. The marks come in that order.
func (ctx *resolutionContext) markedTroops(playerID models.PlayerID, excess int) []troopMark {
	var marks []troopMark
	for _, army := range ctx.demobilizationOrder(playerID) {
		if excess <= 0 {
			break
		}
		available := army.Size
		if ctx.armyLedByNoble(army) {
			available--
		}
		if available <= 0 {
			continue
		}
		taken := min(available, excess)
		marks = append(marks, troopMark{armyID: army.ID, count: taken})
		excess -= taken
	}
	return marks
}

// removeTroops takes count troops out of an army, which disappears when none is
// left.
func (ctx *resolutionContext) removeTroops(army *models.Army, count int) {
	army.Size -= count
	if army.Size > 0 {
		return
	}
	territoryID := army.TerritoryID
	ctx.removeArmy(army.ID)
	if state, exists := ctx.state.TerritoryStates[territoryID]; exists {
		state.Army = nil
		ctx.state.TerritoryStates[territoryID] = state
	}
}

// disbandTroopsInExcess is the end of winter: the troops still in excess of each
// cap vanish, without turning neutral.
func (ctx *resolutionContext) disbandTroopsInExcess() {
	for _, player := range ctx.state.Players {
		excess := ctx.troopExcess(player.ID)
		if excess <= 0 {
			continue
		}
		// Armies are looked up by id: removing one shifts the others in the slice.
		for _, mark := range ctx.markedTroops(player.ID, excess) {
			army, count := ctx.armiesByID[mark.armyID], mark.count
			event := Event{
				Type:        EventTypeTroopsDisbanded,
				Phase:       winterPhase,
				OwnerID:     player.ID,
				ArmyID:      army.ID,
				TerritoryID: army.TerritoryID,
				Troops:      count,
				SizeBefore:  army.Size,
				SizeAfter:   army.Size - count,
			}
			ctx.removeTroops(army, count)
			ctx.events = append(ctx.events, event)
		}
	}
}

// demobilizeTroopOrder is D T XXX: one troop of the army of XXX is dismissed,
// without refund. Orders resolve in the order of the sheet, so a dismissal can
// precede a recruitment elsewhere.
type demobilizeTroopOrder struct{ order models.WinterOrder }

func (order demobilizeTroopOrder) Apply(ctx *ExecutionContext) {
	resolution := ctx.resolution
	playerID := ctx.playerID
	winterOrder := order.order
	if !resolution.territoryExists(winterOrder.TerritoryID) {
		resolution.rejectWinterOrder(playerID, winterOrder, "unknown_territory")
		return
	}
	army := resolution.currentArmyAt(winterOrder.TerritoryID)
	if army == nil || army.OwnerID != playerID {
		resolution.rejectWinterOrder(playerID, winterOrder, "no_army_to_demobilize")
		return
	}
	// A free noble is never left without an army: the last troop stays.
	if army.Size == 1 && resolution.armyLedByNoble(army) {
		resolution.rejectWinterOrder(playerID, winterOrder, "noble_army_last_troop")
		return
	}
	event := Event{
		Type:        EventTypeTroopsDemobilized,
		Phase:       winterPhase,
		OwnerID:     playerID,
		OrderID:     winterOrder.ID,
		ArmyID:      army.ID,
		TerritoryID: winterOrder.TerritoryID,
		Troops:      1,
		SizeBefore:  army.Size,
		SizeAfter:   army.Size - 1,
	}
	resolution.removeTroops(army, 1)
	resolution.events = append(resolution.events, event)
}

// TroopCapStatus is the troop cap of one player: Cap, Total and, in winter,
// the troops Marked for demobilization, by the territory of their army (an
// army is alone on its territory).
type TroopCapStatus struct {
	Cap    int                        `json:"cap"`
	Total  int                        `json:"total"`
	Marked map[models.TerritoryID]int `json:"marked,omitempty"`
	// Breakdown and Armies, in winter, explain the cap term by term and list
	// the armies that would be demobilized in the order of the frozen list: the
	// card of the winter sheet shows them before any order is drafted.
	Breakdown *TroopCapBreakdown   `json:"breakdown,omitempty"`
	Armies    []TroopCapMarkedArmy `json:"armies,omitempty"`
}

// TroopCapStatuses reports the cap and the total of every player and, in
// winter, the troops marked at the start of the season. The state is not
// modified.
func TroopCapStatuses(state *models.GameState, balance assetgen.Balance) map[models.PlayerID]TroopCapStatus {
	statuses := make(map[models.PlayerID]TroopCapStatus, len(state.Players))
	var ctx *resolutionContext
	for _, player := range state.Players {
		status := TroopCapStatus{
			Cap:   TroopCap(state, balance.TroopCap, player.ID),
			Total: troopTotal(state, player.ID),
		}
		if state.Season == models.SeasonWinter {
			breakdown := TroopCapBreakdownOf(state, balance.TroopCap, player.ID)
			status.Breakdown = &breakdown
			status.Armies = []TroopCapMarkedArmy{}
			if excess := status.Total - status.Cap; excess > 0 {
				if ctx == nil {
					ctx = newResolutionContext(cloneGameState(state), balance)
				}
				status.Marked = make(map[models.TerritoryID]int)
				ranks := ctx.armyRanks(player.ID)
				for _, mark := range ctx.markedTroops(player.ID, excess) {
					army := ctx.armiesByID[mark.armyID]
					status.Marked[army.TerritoryID] = mark.count
					status.Armies = append(status.Armies, describeMarkedArmy(ranks, army.ID, army.TerritoryID, mark.count, army.Size, army.Size-mark.count))
				}
			}
		}
		statuses[player.ID] = status
	}
	return statuses
}

// Kinds of guard of the cap breakdown.
const (
	TroopGuardKing   = "king"
	TroopGuardQueen  = "queen"
	TroopGuardRegent = "regent" // a regent queen: the queen's guard and the king's
	TroopGuardPope   = "pope"
)

// TroopCapNoble is a noble that counts in the cap.
type TroopCapNoble struct {
	Code   string             `json:"code"`
	Status models.NobleStatus `json:"status"`
}

// TroopCapFiefRank is the rank bonus of a fief.
type TroopCapFiefRank struct {
	Fief    models.FiefID      `json:"fief"`
	Capital models.TerritoryID `json:"capital"`
	Title   models.FiefTitle   `json:"title"`
	Bonus   int                `json:"bonus"`
}

// TroopCapGuard is the guard of a king, a queen or a pope owned by the house.
type TroopCapGuard struct {
	Kind   string `json:"kind"`
	Noble  string `json:"noble"`
	Amount int    `json:"amount"`
}

// TroopCapBreakdown is the cap of a house term by term: Total is TroopCap.
type TroopCapBreakdown struct {
	// Nobles count PerNoble each (free and hostage); Excluded are in a dungeon
	// and count for nobody.
	Nobles   []TroopCapNoble `json:"nobles"`
	Excluded []string        `json:"excluded,omitempty"`
	PerNoble int             `json:"perNoble"`
	// Territories are the cells held through a fief or the capital castle,
	// PerTerritory each.
	Territories  []models.TerritoryID `json:"territories"`
	PerTerritory int                  `json:"perTerritory"`
	Ranks        []TroopCapFiefRank   `json:"ranks,omitempty"`
	Guards       []TroopCapGuard      `json:"guards,omitempty"`
	Total        int                  `json:"total"`
}

// TroopCapBreakdownOf explains TroopCap(state, balance, playerID) term by term.
func TroopCapBreakdownOf(state *models.GameState, balance assetgen.TroopCapBalance, playerID models.PlayerID) TroopCapBreakdown {
	breakdown := TroopCapBreakdown{
		Nobles:       []TroopCapNoble{},
		Territories:  []models.TerritoryID{},
		PerNoble:     balance.PerNoble,
		PerTerritory: balance.PerTerritory,
	}
	for _, noble := range state.Nobles {
		if noble.OwnerID != playerID {
			continue
		}
		if noble.Status == models.NobleStatusDungeon {
			breakdown.Excluded = append(breakdown.Excluded, noble.Code)
			continue
		}
		breakdown.Nobles = append(breakdown.Nobles, TroopCapNoble{Code: noble.Code, Status: noble.Status})
	}
	for territoryID := range anchoredTerritories(state, playerID) {
		breakdown.Territories = append(breakdown.Territories, territoryID)
	}
	sort.Slice(breakdown.Territories, func(i, j int) bool { return breakdown.Territories[i] < breakdown.Territories[j] })
	for _, fief := range state.Fiefs {
		if fief.OwnerID == playerID {
			breakdown.Ranks = append(breakdown.Ranks, TroopCapFiefRank{Fief: fief.ID, Capital: fief.CapitalTerritoryID, Title: fief.Title, Bonus: balance.FiefRank.ForTitle(fief.Title)})
		}
	}
	breakdown.Guards = troopGuards(state, balance, playerID)
	breakdown.Total = balance.PerNoble*len(breakdown.Nobles) + balance.PerTerritory*len(breakdown.Territories)
	for _, rank := range breakdown.Ranks {
		breakdown.Total += rank.Bonus
	}
	for _, guard := range breakdown.Guards {
		breakdown.Total += guard.Amount
	}
	return breakdown
}

// TroopCapMarkedArmy is an army the end of winter would demobilize, with why it
// comes at this place of the list. A distance is nil when nothing reaches the
// army (no grid, no fief, no capital): the farthest of all.
type TroopCapMarkedArmy struct {
	Territory models.TerritoryID `json:"territory"`
	Marked    int                `json:"marked"`
	Size      int                `json:"size"`
	// Led is true when a free noble of the house stands on the army: it is
	// touched only after the armies without a noble, and keeps one troop.
	Led bool `json:"led,omitempty"`
	// Partial is true when troops of the army stay.
	Partial bool `json:"partial,omitempty"`
	// Born is true for an army raised during winter: the list frozen at its
	// opening does not rank it, so it comes last and has no distances.
	Born  bool `json:"born,omitempty"`
	Grid  *int `json:"grid"`
	Fief  *int `json:"fief"`
	House *int `json:"house"`
}

// troopCapMarkedArmies describes the troops the disband events of a house take,
// in the order of the frozen list. start is the context of the state at the
// opening of winter, where the list was ranked.
func troopCapMarkedArmies(start *resolutionContext, playerID models.PlayerID, events []Event) []TroopCapMarkedArmy {
	ranks := start.armyRanks(playerID)
	armies := []TroopCapMarkedArmy{}
	for _, event := range events {
		if event.Type != EventTypeTroopsDisbanded || event.OwnerID != playerID {
			continue
		}
		armies = append(armies, describeMarkedArmy(ranks, event.ArmyID, event.TerritoryID, event.Troops, event.SizeBefore, event.SizeAfter))
	}
	return armies
}

// armyRanks indexes the demobilization ranking of playerID by army.
func (ctx *resolutionContext) armyRanks(playerID models.PlayerID) map[models.ArmyID]armyRank {
	ranks := make(map[models.ArmyID]armyRank)
	for _, rank := range ctx.rankArmies(playerID) {
		ranks[rank.army.ID] = rank
	}
	return ranks
}

// describeMarkedArmy is the entry of an army that loses marked troops, from a
// size before to a size after; an army the ranking does not know was raised
// during winter.
func describeMarkedArmy(ranks map[models.ArmyID]armyRank, armyID models.ArmyID, territoryID models.TerritoryID, marked, sizeBefore, sizeAfter int) TroopCapMarkedArmy {
	entry := TroopCapMarkedArmy{Territory: territoryID, Marked: marked, Size: sizeBefore, Partial: sizeAfter > 0}
	rank, ok := ranks[armyID]
	if !ok {
		entry.Born = true
		return entry
	}
	distance := func(steps int) *int {
		if steps >= unreachableDistance {
			return nil
		}
		return &steps
	}
	entry.Led, entry.Grid, entry.Fief, entry.House = rank.led, distance(rank.grid), distance(rank.fief), distance(rank.house)
	return entry
}
