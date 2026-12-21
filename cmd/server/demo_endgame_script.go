//go:build demo

package main

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// The story of the endgame demo, year by year (the orders are the houses' own;
// the stages only set the scene):
//
//	setup  a church (P1's pope, P2's cardinal, three bishops), a lady for P2, P3
//	       and P4, the vacant bishopric of P2's capital held by a P2 army
//	year 1 the four houses found a barony, P1/P2 and P3/P4 marry, a bastard and
//	       a hidden Spy are made, a bishop of the capital's region is elected
//	year 2 a staged assault on P3's capital fails (stake, hostage), a slaughter
//	       fight, P1 annexes, rises a title and founds a second fief, the pope
//	       dissolves its marriage, a claim is laid, the second bishop and the
//	       king are elected
//	year 3 P1 conquers P2's capital, remarries, P3 founds a fief with its heir
//	year 4 an assassination ends the alliance of P1; a new lord arrives for P2
//	year 5 the Justice card executes the commissioner; P4 gives a fief to its
//	       hostage and P2 one to its new lord
//	year 6 the widowed king marries a lady of P2: the head alliance of P1 and
//	       P2; the pope is murdered
//	year 8 the lord of P2 marries the lady of P4 (an influence marriage), P3
//	       sends a bishop as a hostage to P4 and cedes its hostage to P2: the
//	       houses of P1 and P2 win together
//
// The wanderers (the commanders and their armies) fight on their own all game.
//
// The cast: every house has a commander who leads its strikers.
var commanders = map[models.PlayerID]string{"P1": "RAI", "P2": "GIL", "P3": "ARN", "P4": "ISE"}

// commanderCode is the noble who leads the strikers of a house: its commander
// while he lives free, else its first free man without a church title.
func commanderCode(state *models.GameState, player models.PlayerID) string {
	if noble := nobleByCode(state, commanders[player]); noble != nil && noble.Status == models.NobleStatusFree {
		return noble.Code
	}
	var codes []string
	for _, noble := range state.Nobles {
		if noble.OwnerID == player && noble.Sex == models.SexMale && noble.Status == models.NobleStatusFree && !state.IsBishop(noble.ID) && !state.IsCardinal(noble.ID) && !state.IsPope(noble.ID) {
			codes = append(codes, noble.Code)
		}
	}
	sort.Strings(codes)
	if len(codes) == 0 {
		return ""
	}
	return codes[0]
}

func nobleByCode(state *models.GameState, code string) *models.Noble {
	for index := range state.Nobles {
		if state.Nobles[index].Code == code {
			return &state.Nobles[index]
		}
	}
	return nil
}

func addNoble(state *models.GameState, code, name string, sex models.Sex, owner models.PlayerID, at models.TerritoryID) models.NobleID {
	id := models.NobleID(fmt.Sprintf("NZ%d", len(state.Nobles)+len(state.RemovedNobles)+1))
	state.Nobles = append(state.Nobles, models.Noble{ID: id, Code: code, Name: name, Sex: sex, OwnerID: owner, LocationID: at, Status: models.NobleStatusFree})
	return id
}

// giveHand adds noble-deck cards to a house's hand (the cards are unique).
func giveHand(state *models.GameState, owner models.PlayerID, cards ...models.NobleCard) {
	for _, card := range cards {
		card.ID = models.NobleCardID(fmt.Sprintf("KZ%d", len(state.NobleDeck.Cards)+1))
		state.NobleDeck.Cards = append(state.NobleDeck.Cards, card)
		state.NobleDeck.Hands[owner] = append(state.NobleDeck.Hands[owner], card.ID)
	}
}

func dignityCard(code string, dignity models.Dignity) models.NobleCard {
	return models.NobleCard{Kind: models.NobleCardKindDignity, Code: code, Dignity: dignity}
}

func claimCard() models.NobleCard {
	return models.NobleCard{Kind: models.NobleCardKindClaim, Code: models.ClaimCardCode}
}

// clearHands empties the hands of every house, so a stage can deal exactly the
// cards its orders play (the hand holds three cards at most).
func clearHands(state *models.GameState) {
	if state.NobleDeck != nil {
		for _, player := range houses(state) {
			state.NobleDeck.Discard = append(state.NobleDeck.Discard, state.NobleDeck.Hands[player]...)
			state.NobleDeck.Hands[player] = nil
		}
	}
	if state.SpecialDeck != nil {
		for _, player := range houses(state) {
			state.SpecialDeck.DrawPile = append(state.SpecialDeck.DrawPile, state.SpecialDeck.Hands[player]...)
			state.SpecialDeck.Hands[player] = nil
		}
	}
}

// topUpStocks fills every settlement a house controls, so the winter orders are paid.
func topUpStocks(state *models.GameState) {
	for _, infrastructure := range state.Infrastructures {
		if !infrastructure.IsSettlement() {
			continue
		}
		if _, controlled := state.TerritoryController(infrastructure.TerritoryID); controlled {
			territoryState := state.TerritoryStates[infrastructure.TerritoryID]
			territoryState.Resources = 40
			state.TerritoryStates[infrastructure.TerritoryID] = territoryState
		}
	}
}

// trimStocks keeps the stocks low before a winter, enough for the orders of the
// capitals: the stock lost to the winter conservation is what founds the
// villages of the prosperity rule, which a real game does only now and then.
func trimStocks(state *models.GameState, year int) {
	capitals := map[models.TerritoryID]bool{}
	for _, player := range state.Players {
		capitals[playerCapitalTerritory(state, player.ID)] = true
	}
	for _, fief := range state.Fiefs {
		capitals[fief.CapitalTerritoryID] = true
	}
	keep := func(capital bool) int {
		if capital && year == 2 {
			return 12 // the year of the big spending: a title raised, a fief founded, an annexation
		}
		if capital {
			return 8
		}
		return 2
	}
	for id, territoryState := range state.TerritoryStates {
		if territoryState.Resources > keep(capitals[id]) {
			territoryState.Resources = keep(capitals[id])
			state.TerritoryStates[id] = territoryState
		}
	}
}

// park makes sure the house has an army on the territory (a one-troop one when
// nobody stands there); it fails when another house holds the cell.
func park(state *models.GameState, player models.PlayerID, id models.TerritoryID, size int) {
	if army := armyAt(state, id); army != nil {
		if army.OwnerID == player && army.Size < size {
			army.Size = size
		}
		return
	}
	demoPlaceArmy(state, "ZP", player, id, size)
}

// endgameSeed is the seed the script is written for: it names the cells of
// the map it stages.
const endgameSeed = "endgame-demo"

func stageSetup(state *models.GameState) error {
	if state.Seed != endgameSeed {
		return fmt.Errorf("the endgame demo is scripted for the seed %q (it names cells of that map), not %q", endgameSeed, state.Seed)
	}
	pending, busy = map[models.PlayerID]sheet{}, map[string]bool{}
	usedCells, extraFiefs = map[models.TerritoryID]bool{}, map[models.PlayerID][]models.TerritoryID{}
	assassin = ""
	if len(state.Regions) < 5 {
		return fmt.Errorf("the map has %d regions, the endgame demo needs 5", len(state.Regions))
	}
	home := map[models.PlayerID]models.TerritoryID{}
	for _, player := range state.Players {
		home[player.ID] = playerCapitalTerritory(state, player.ID)
	}
	// The newcomers stay with a garrison, away from the commander's army that roams.
	garrison := func(player models.PlayerID) models.TerritoryID {
		for _, army := range state.Armies {
			if army.OwnerID == player && army.TerritoryID != home[player] {
				return army.TerritoryID
			}
		}
		return home[player]
	}
	pope := addNoble(state, "ZPA", "Urbain", models.SexMale, "P1", garrison("P1"))
	cardinal := addNoble(state, "ZCA", "Anselme", models.SexMale, "P2", garrison("P2"))
	addNoble(state, "ZMA", "Mahaut", models.SexFemale, "P3", garrison("P3"))
	addNoble(state, "ZBE", "Béatrice", models.SexFemale, "P2", garrison("P2"))
	addNoble(state, "ZAL", "Aliénor", models.SexFemale, "P4", garrison("P4"))
	bishop := nobleByCode(state, "THI").ID
	byName := func(name string) models.RegionID {
		for _, region := range state.Regions {
			if string(region.Seed) == name {
				return region.ID
			}
		}
		return ""
	}
	state.Bishops = []models.Bishop{{Region: byName("BTS"), Noble: pope}, {Region: byName("HLP"), Noble: cardinal}, {Region: byName("HTV"), Noble: bishop}}
	// Three cardinals: two remain to hold a conclave once the pope is murdered.
	state.Cardinals = []models.NobleID{pope, cardinal, bishop}
	state.Pope = &pope
	// P2 holds the village of the vacant bishopric of its capital: the election opens.
	park(state, "P2", "LGP", 1)
	park(state, "P4", "VBS", 1)
	return nil
}

// pending holds the orders of the set pieces staged for the turn about to be
// played, by house; busy names the nobles they use, whom the strikers leave alone.
var (
	pending   = map[models.PlayerID]sheet{}
	busy      = map[string]bool{}
	usedCells = map[models.TerritoryID]bool{}
	// assassin is the P3 noble who commissioned the year 4 murder, whom the Justice card executes.
	assassin string
	// extraFiefs are the groups the houses will found in the coming winter.
	extraFiefs = map[models.PlayerID][]models.TerritoryID{}
)

func queueChain(player models.PlayerID, code, text string) {
	entry := pending[player]
	entry.chains = append(entry.chains, engine.ChainSubmission{Player: player, Noble: models.NobleCode(code), Text: code + "\n" + text})
	pending[player] = entry
	busy[code] = true
}

func queueSpecial(player models.PlayerID, text string) {
	entry := pending[player]
	entry.special = append(entry.special, text)
	pending[player] = entry
}

// vacantPair finds two adjacent territories nobody holds and no house calls
// home, away from the used ones: the field of a staged battle.
func vacantPair(state *models.GameState) (models.TerritoryID, models.TerritoryID, bool) {
	ids := make([]models.TerritoryID, 0, len(state.Territories))
	for _, territory := range state.Territories {
		ids = append(ids, territory.ID)
	}
	sort.Slice(ids, func(a, b int) bool { return ids[a] < ids[b] })
	free := func(id models.TerritoryID) bool {
		_, inFief := state.FiefOwnerAt(id)
		return !usedCells[id] && !inFief && demoVacant(state, id) && state.TerritoryStates[id].Infrastructures == nil
	}
	for _, id := range ids {
		if !free(id) {
			continue
		}
		for _, other := range territoryOf(state, id).Neighbors(models.ReachAttack) {
			if free(other) {
				return id, other, true
			}
		}
	}
	return "", "", false
}

// deploy sends a noble and a fresh army of the house to a cell, which the
// set pieces use as the field of a staged battle.
func deploy(state *models.GameState, player models.PlayerID, code string, id models.TerritoryID, size int) {
	if noble := nobleByCode(state, code); noble != nil {
		noble.LocationID = id
	}
	demoClearTerritory(state, id)
	demoPlaceArmy(state, "ZD", player, id, size)
	usedCells[id] = true
}

func stageTurn(state *models.GameState) error {
	pending, busy = map[models.PlayerID]sheet{}, map[string]bool{}
	// The larders are refilled before the spring and summer fights; the autumn stocks
	// follow the harvests, so the charts of resources move, and the winter stocks are
	// kept low (see trimStocks).
	if state.Season != models.SeasonAutumn && state.Phase() != models.TurnPhaseWinter {
		topUpStocks(state)
	}
	year, season := state.Year(), state.Season
	switch state.Phase() {
	case models.TurnPhaseWinter:
		trimStocks(state, year)
		clearHands(state)
		stageWinter(state, year)
	case models.TurnPhaseRegular:
		return stageAction(state, year, season)
	}
	return nil
}

func stageAction(state *models.GameState, year int, season models.Season) error {
	switch {
	case year == 2 && season == models.SeasonSpring:
		// P4's noble throws his two troops, all staked, at P3's capital and its noble: the
		// attack fails, the army is wiped out and the noble taken hostage.
		capital := playerCapitalTerritory(state, "P3")
		if army := armyAt(state, capital); army != nil {
			army.Size = 5
		}
		if noble := nobleByCode(state, "ARN"); noble != nil {
			noble.LocationID = capital
			busy["ARN"] = true
		}
		for _, id := range territoryOf(state, capital).Neighbors(models.ReachAttack) {
			if _, inFief := state.FiefOwnerAt(id); !inFief && demoVacant(state, id) {
				deploy(state, "P4", "ISE", id, 2)
				queueChain("P4", "ISE", fmt.Sprintf("%s A %s 2", id, capital))
				break
			}
		}
	case year == 2 && season == models.SeasonAutumn:
		park(state, "P1", "ORM", 1)
		group, err := stageGroup(state, "P1", []models.TerritoryID{"RVT", "BLM"}, "ZC1")
		if err != nil {
			return err
		}
		extraFiefs["P1"] = group
		if group, err = stageGroup(state, "P2", []models.TerritoryID{"VGV", "CPN"}, "ZC2"); err != nil {
			return err
		}
		extraFiefs["P2"] = group
	case year == 3 && season == models.SeasonSpring:
		// A strong P1 army with its commander stands next to the capital of P2 and takes it.
		capital := playerCapitalTerritory(state, "P2")
		for _, id := range territoryOf(state, capital).Neighbors(models.ReachAttack) {
			if _, inFief := state.FiefOwnerAt(id); !inFief && demoVacant(state, id) {
				if noble := nobleByCode(state, "RAI"); noble != nil && noble.Status == models.NobleStatusFree {
					deploy(state, "P1", "RAI", id, 5)
					queueChain("P1", "RAI", fmt.Sprintf("%s A %s", id, capital))
				}
				break
			}
		}
	case year == 3 && season == models.SeasonSummer:
		// A second assault on the capital of P3, thrown back too.
		capital := playerCapitalTerritory(state, "P3")
		for _, id := range territoryOf(state, capital).Neighbors(models.ReachAttack) {
			if _, inFief := state.FiefOwnerAt(id); !inFief && demoVacant(state, id) {
				if noble := nobleByCode(state, "THI"); noble != nil && noble.Status == models.NobleStatusFree {
					deploy(state, "P4", "THI", id, 1)
					queueChain("P4", "THI", fmt.Sprintf("%s A %s", id, capital))
				}
				break
			}
		}
	case year == 5 && season == models.SeasonAutumn:
		// The ground of two fiefs: one for a new lord of P2, one for P4's hostage.
		for _, player := range []models.PlayerID{"P2", "P4"} {
			group, err := stageGroupNear(state, player, armyCell(state, player), models.InfraID("ZC"+string(player)))
			if err != nil {
				return err
			}
			extraFiefs[player] = group
		}
	case year == 3 && season == models.SeasonAutumn:
		group, err := stageGroup(state, "P3", []models.TerritoryID{"BLP", "LUP"}, "ZC3")
		if err != nil {
			return err
		}
		extraFiefs["P3"] = group
	case year == 4 && season == models.SeasonSummer:
		// A lord of P1 taxes his fief: its income doubles for the season.
		for _, fief := range state.Fiefs {
			if fief.OwnerID != "P1" || fief.HolderNobleID == nil {
				continue
			}
			for _, noble := range state.Nobles {
				if noble.ID == *fief.HolderNobleID && noble.OwnerID == "P1" {
					giveSpecialCards(state, "P1", models.CardKindSeigneurialTax)
					queueSpecial("P1", fmt.Sprintf("P TX %s %s", noble.Code, fief.CapitalTerritoryID))
					return nil
				}
			}
		}
	case year == 2 && season == models.SeasonSummer:
		park(state, "P4", "VER", 1) // the village of the vacant bishopric of P4's capital opens an election
		// A close fight where P2 plays two Slaughter cards.
		from, to, ok := vacantPair(state)
		if !ok {
			return fmt.Errorf("no field for the slaughter")
		}
		giveSpecialCards(state, "P2", models.CardKindSlaughter, models.CardKindSlaughter)
		deploy(state, "P2", "GIL", from, 3)
		demoPlaceArmy(state, "ZD", "P1", to, 4)
		usedCells[to] = true
		queueChain("P2", "GIL", fmt.Sprintf("%s A %s 1", from, to))
		queueSpecial("P2", fmt.Sprintf("P BO %s %s", from, to))
		queueSpecial("P2", fmt.Sprintf("P BO %s %s", from, to))
	}
	return nil
}

// stageGroup forges the ground of a new fief for a house: a castle on a bare
// cell near the seeds and an army on it and on two more cells the fief takes.
func stageGroup(state *models.GameState, player models.PlayerID, seeds []models.TerritoryID, castle models.InfraID) ([]models.TerritoryID, error) {
	taken := func(id models.TerritoryID) bool {
		_, inFief := state.FiefOwnerAt(id)
		for _, other := range state.Players {
			if playerCapitalTerritory(state, other.ID) == id {
				return true
			}
		}
		if army := armyAt(state, id); army != nil && army.OwnerID != player {
			return true
		}
		return inFief || usedCells[id]
	}
	seen := map[models.TerritoryID]bool{}
	queue := slices.Clone(seeds)
	var capital models.TerritoryID
	var order []models.TerritoryID
	for len(queue) > 0 && len(order) < 12 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		if !taken(id) {
			order = append(order, id)
			if capital == "" && state.TerritoryStates[id].Infrastructures == nil {
				capital = id
			}
		}
		neighbours := territoryOf(state, id).Neighbors(models.ReachSupport)
		sort.Slice(neighbours, func(a, b int) bool { return neighbours[a] < neighbours[b] })
		queue = append(queue, neighbours...)
	}
	if capital == "" {
		return nil, fmt.Errorf("no bare cell for a castle near %v", seeds)
	}
	group := []models.TerritoryID{capital}
	reachable := map[models.TerritoryID]bool{capital: true}
	for grew := true; grew && len(group) < models.FiefMinTerritories; {
		grew = false
		for _, id := range order {
			if reachable[id] {
				continue
			}
			for _, link := range territoryOf(state, id).Neighbors(models.ReachSupport) {
				if reachable[link] {
					reachable[id] = true
					group = append(group, id)
					grew = true
					break
				}
			}
			if len(group) == models.FiefMinTerritories {
				break
			}
		}
	}
	if len(group) < models.FiefMinTerritories {
		return nil, fmt.Errorf("no room for a fief near %v", seeds)
	}
	demoBuild(state, castle, models.InfraTypeCastle, 1, capital)
	for _, id := range group {
		park(state, player, id, 1)
		usedCells[id] = true
	}
	return group, nil
}

// stageGroupNear forges the ground of a fief on the first cell, from the start
// outwards, where stageGroup finds the room (the map is crowded by then).
func stageGroupNear(state *models.GameState, player models.PlayerID, start models.TerritoryID, castle models.InfraID) ([]models.TerritoryID, error) {
	seen := map[models.TerritoryID]bool{start: true}
	queue := []models.TerritoryID{start}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if group, err := stageGroup(state, player, []models.TerritoryID{id}, castle); err == nil {
			return group, nil
		}
		neighbours := territoryOf(state, id).Neighbors(models.ReachSupport)
		sort.Slice(neighbours, func(a, b int) bool { return neighbours[a] < neighbours[b] })
		for _, next := range neighbours {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return nil, fmt.Errorf("no room for a fief of %s near %s", player, start)
}

func stageWinter(state *models.GameState, year int) {
	switch year {
	case 1:
		giveHand(state, "P1", dignityCard(models.DignitySpyCardCode, models.DignitySpy))
		giveHand(state, "P4", dignityCard(models.DignityBastardCardCode, models.DignityBastard))
	case 2:
		giveHand(state, "P3", models.NobleCard{Kind: models.NobleCardKindNoble, Code: "ZHE", Name: "Hector", Sex: models.SexMale}, claimCard())
		giveHand(state, "P4", dignityCard(models.DignityEnchantressCardCode, models.DignityEnchantress))
	case 4:
		giveSpecialCards(state, "P3", models.CardKindAssassination)
		// A new lord of P2, who will hold a fief and marry.
		addNoble(state, "ZGU", "Guérin", models.SexMale, "P2", armyCell(state, "P2"))
	case 5:
		giveSpecialCards(state, "P4", models.CardKindJustice)
	case 6:
		giveSpecialCards(state, "P3", models.CardKindAssassination)
	}
}

// armyCell is the cell of the first army of the house, in the order of the territories.
func armyCell(state *models.GameState, player models.PlayerID) models.TerritoryID {
	var cells []models.TerritoryID
	for _, army := range state.Armies {
		if army.OwnerID == player {
			cells = append(cells, army.TerritoryID)
		}
	}
	sort.Slice(cells, func(a, b int) bool { return cells[a] < cells[b] })
	if len(cells) == 0 {
		return ""
	}
	return cells[0]
}

func houses(state *models.GameState) []models.PlayerID {
	ids := make([]models.PlayerID, 0, len(state.Players))
	for _, player := range state.Players {
		ids = append(ids, player.ID)
	}
	return ids
}

func armyAt(state *models.GameState, id models.TerritoryID) *models.Army {
	for index := range state.Armies {
		if state.Armies[index].TerritoryID == id {
			return &state.Armies[index]
		}
	}
	return nil
}

// strikers are the armies of a house led by a free noble standing on them,
// each with its noble.
func strikers(state *models.GameState, player models.PlayerID) (armies []models.Army, nobles []models.Noble) {
	taken := map[models.NobleID]bool{}
	list := append([]models.Army(nil), state.Armies...)
	sort.Slice(list, func(a, b int) bool { return list[a].ID < list[b].ID })
	for _, army := range list {
		if army.OwnerID != player {
			continue
		}
		for _, noble := range state.Nobles {
			if noble.OwnerID == player && noble.Status == models.NobleStatusFree && noble.LocationID == army.TerritoryID && !taken[noble.ID] && noble.Code == commanderCode(state, player) && !busy[noble.Code] {
				taken[noble.ID] = true
				armies = append(armies, army)
				nobles = append(nobles, noble)
				break
			}
		}
	}
	return armies, nobles
}

// strength is what an army weighs in a defence: troops, plus one for a noble.
func strength(state *models.GameState, army *models.Army) int {
	if army == nil {
		return 0
	}
	size := army.Size
	for _, noble := range state.Nobles {
		if noble.LocationID == army.TerritoryID && noble.OwnerID == army.OwnerID && noble.Status == models.NobleStatusFree {
			return size + 1
		}
	}
	return size
}

func territoryOf(state *models.GameState, id models.TerritoryID) models.Territory {
	for _, territory := range state.Territories {
		if territory.ID == id {
			return territory
		}
	}
	return models.Territory{}
}

// withinRange keeps the strikers within reach of their larders: three steps
// from the capital of the house.
func withinRange(state *models.GameState, player models.PlayerID, target models.TerritoryID) bool {
	start := playerCapitalTerritory(state, player)
	seen := map[models.TerritoryID]int{start: 0}
	queue := []models.TerritoryID{start}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if id == target {
			return true
		}
		if seen[id] == 3 {
			continue
		}
		for _, next := range territoryOf(state, id).Neighbors(models.ReachSupport) {
			if _, known := seen[next]; !known {
				seen[next] = seen[id] + 1
				queue = append(queue, next)
			}
		}
	}
	return false
}

// attacks sends every striker of the house at the neighbour it beats the most
// clearly, preferring its enemies' armies; a close fight carries a stake.
func attacks(state *models.GameState, player models.PlayerID) []engine.ChainSubmission {
	var chains []engine.ChainSubmission
	armies, nobles := strikers(state, player)
	for index, army := range armies {
		here := army.TerritoryID
		weight := strength(state, &army)
		type option struct {
			target  models.TerritoryID
			defence int
		}
		var options []option
		neighbours := territoryOf(state, here).Neighbors(models.ReachAttack)
		sort.Slice(neighbours, func(a, b int) bool { return neighbours[a] < neighbours[b] })
		for _, id := range neighbours {
			if owner, controlled := state.TerritoryController(id); controlled && owner == player {
				continue
			}
			if _, inFief := state.FiefOwnerAt(id); inFief || !withinRange(state, player, id) {
				continue
			}
			defender := armyAt(state, id)
			if defender != nil && defender.OwnerID == player {
				continue
			}
			options = append(options, option{id, strength(state, defender)})
		}
		if len(options) == 0 {
			continue
		}
		// Prefer an enemy army it can beat, then an empty cell; a stronger army is left alone.
		class := func(o option) int {
			switch {
			case o.defence == 0:
				return 8
			case o.defence <= weight:
				return 8
			}
			return 8
		}
		sort.SliceStable(options, func(a, b int) bool {
			if class(options[a]) != class(options[b]) {
				return class(options[a]) < class(options[b])
			}
			return options[a].defence < options[b].defence
		})
		pick := options[0]
		if class(pick) == 2 {
			continue
		}
		text := fmt.Sprintf("%s A %s", here, pick.target)
		if army.Size >= 2 && pick.defence >= weight-1 && pick.defence > 0 {
			text += " 1"
		}
		chains = append(chains, engine.ChainSubmission{Player: player, Noble: models.NobleCode(nobles[index].Code), Text: fmt.Sprintf("%s\n%s", nobles[index].Code, text)})
	}
	return chains
}

func planTurn(state *models.GameState) map[models.PlayerID]sheet {
	plan := map[models.PlayerID]sheet{}
	for _, player := range houses(state) {
		switch state.Phase() {
		case models.TurnPhaseCandidacy:
			plan[player] = sheet{winter: candidacyLines(state, player)}
		case models.TurnPhaseWinter:
			plan[player] = sheet{winter: winterLines(state, player)}
		default:
			entry := pending[player]
			entry.chains = append(entry.chains, attacks(state, player)...)
			plan[player] = entry
		}
	}
	return plan
}

// candidate is the noble a house puts forward in an election: a free, unmarried man
// with no church title or bastard card, with a fief when the throne is at stake.
func candidate(state *models.GameState, player models.PlayerID, king bool) string {
	var codes []string
	for _, noble := range state.Nobles {
		if noble.OwnerID != player || noble.Sex != models.SexMale || noble.Status != models.NobleStatusFree {
			continue
		}
		if _, married := state.MarriageOf(noble.ID); married && !king || state.IsBishop(noble.ID) || state.IsCardinal(noble.ID) || state.IsPope(noble.ID) || slices.Contains(noble.Dignities, models.DignityBastard) {
			continue
		}
		if king && state.HighestHeldFief(noble.ID) == nil {
			continue
		}
		codes = append(codes, noble.Code)
	}
	sort.Strings(codes)
	if len(codes) == 0 {
		return ""
	}
	return codes[0]
}

// clergyCandidate is a free bishop or cardinal of the house, who can stand at the conclave.
func clergyCandidate(state *models.GameState, player models.PlayerID) string {
	var codes []string
	for _, noble := range state.Nobles {
		if noble.OwnerID == player && noble.Status == models.NobleStatusFree && (state.IsBishop(noble.ID) || state.IsCardinal(noble.ID)) && !state.IsPope(noble.ID) {
			codes = append(codes, noble.Code)
		}
	}
	sort.Strings(codes)
	if len(codes) == 0 {
		return ""
	}
	return codes[0]
}

func candidacyLines(state *models.GameState, player models.PlayerID) []string {
	var lines []string
	for _, election := range state.ElectionCall.Elections {
		switch election.Kind {
		case models.ElectionBishop:
			for _, region := range state.Regions {
				if region.ID != election.Region {
					continue
				}
				if code := candidate(state, player, false); code != "" && player != "P1" {
					lines = append(lines, fmt.Sprintf("K E %s %s", code, region.Seed))
				}
			}
		case models.ElectionPope:
			if code := clergyCandidate(state, player); code != "" && player != "P1" {
				lines = append(lines, "K P "+code)
			}
		case models.ElectionKing:
			// The kingmaker's rival stands too.
			if code := candidate(state, player, true); code != "" && (player == "P1" || player == "P3") {
				lines = append(lines, fmt.Sprintf("K R %s", code))
			}
		}
	}
	return lines
}

// votes casts the ballots of the winter: each house backs the candidate of the
// next house in the order (its own when none else stands).
func votes(state *models.GameState, player models.PlayerID) []string {
	var lines []string
	ranked := func(kind models.ElectionKind, region models.RegionID) []models.Candidacy {
		var list []models.Candidacy
		for _, candidacy := range state.Candidacies {
			if candidacy.Kind == kind && candidacy.Region == region {
				list = append(list, candidacy)
			}
		}
		return list
	}
	if state.ElectionCall == nil {
		return nil
	}
	for _, election := range state.ElectionCall.Elections {
		list := ranked(election.Kind, election.Region)
		if len(list) == 0 {
			continue
		}
		pick := list[0]
		for _, candidacy := range list {
			if election.Kind == models.ElectionPope {
				break // the cardinals must agree for an absolute majority
			}
			if candidacy.PlayerID != player && (election.Kind == models.ElectionKing && candidacy.PlayerID == "P1" || election.Kind != models.ElectionKing && candidacy.PlayerID > player) {
				pick = candidacy
				break
			}
		}
		code := ""
		for _, noble := range state.Nobles {
			if noble.ID == pick.NobleID {
				code = noble.Code
			}
		}
		switch election.Kind {
		case models.ElectionPope:
			lines = append(lines, "V P "+code)
		case models.ElectionKing:
			lines = append(lines, "V R "+code)
		case models.ElectionBishop:
			for _, region := range state.Regions {
				if region.ID == election.Region {
					lines = append(lines, fmt.Sprintf("V E %s %s", code, region.Seed))
				}
			}
		}
	}
	return lines
}

func fiefLine(holder string, cells ...models.TerritoryID) string {
	parts := []string{"T F", holder}
	for _, cell := range cells {
		parts = append(parts, string(cell))
	}
	return strings.Join(parts, " ")
}

// holderCode is the noble who holds the fief of a capital.
func holderCode(state *models.GameState, capital models.TerritoryID) string {
	if fief := state.FiefByCapital(capital); fief != nil && fief.HolderNobleID != nil {
		for _, noble := range state.Nobles {
			if noble.ID == *fief.HolderNobleID {
				return noble.Code
			}
		}
	}
	return ""
}

// spouseOf is the code of the noble married to the given one, if any.
func spouseOf(state *models.GameState, code string) string {
	noble := nobleByCode(state, code)
	if noble == nil {
		return ""
	}
	marriage, married := state.MarriageOf(noble.ID)
	if !married {
		return ""
	}
	other := marriage.NobleA
	if other == noble.ID {
		other = marriage.NobleB
	}
	for _, candidate := range state.Nobles {
		if candidate.ID == other {
			return candidate.Code
		}
	}
	return ""
}

// bride is a free unmarried lady of another house for the remarriage of RAI.
func bride(state *models.GameState) *models.Noble {
	var found []*models.Noble
	for index := range state.Nobles {
		noble := &state.Nobles[index]
		if noble.OwnerID == "P1" || noble.Code == "HES" || noble.Sex != models.SexFemale || noble.Status != models.NobleStatusFree {
			continue
		}
		if _, married := state.MarriageOf(noble.ID); !married && !state.IsBishop(noble.ID) && (noble.Code == "ZBE" || len(found) == 0) {
			found = append(found, noble)
		}
	}
	if len(found) == 0 {
		return nil
	}
	return found[len(found)-1]
}

func winterLines(state *models.GameState, player models.PlayerID) []string {
	var lines []string
	add := func(format string, args ...any) { lines = append(lines, fmt.Sprintf(format, args...)) }
	alive := func(codes ...string) bool {
		for _, code := range codes {
			if nobleByCode(state, code) == nil {
				return false
			}
		}
		return true
	}
	home := playerCapitalTerritory(state, player)
	switch state.Year() {
	case 1:
		switch player {
		case "P1":
			add("%s", fiefLine("RAI", "BLM", "RCE", "RVT"))
			add("M N RAI HES")
			add("D N RAD ESP")
			add("R T BLM")
		case "P2":
			add("%s", fiefLine("GIL", "CPN", "ORE", "VGV"))
			add("M N HES RAI")
			add("R T CPN")
		case "P3":
			add("%s", fiefLine("ARN", "LUP", "BLP", "PSE"))
			add("M N ARN ZAL")
			add("R T LUP")
		case "P4":
			add("%s", fiefLine("ZAL", "TCL", "BOC", "VBS"))
			add("M N ZAL ARN")
			add("D N THI BAS")
			add("R T TCL")
		}
	case 2:
		switch player {
		case "P1":
			add("X D RAI")
			add("T X RAI BLM ORM")
			add("T R RAI BLM")
			if group := extraFiefs[player]; len(group) == 3 && alive("RAI") {
				lines = append(lines, fiefLine("RAI", group...))
			}
		case "P2":
			if group := extraFiefs[player]; len(group) == 3 && alive("GIL") {
				lines = append(lines, fiefLine("GIL", group...))
			}
		case "P3":
			add("R N ZHE LUP")
			add("C N ZHE ZAL")
		case "P4":
			add("D N ZAL ENC")
		}
	case 3:
		if group := extraFiefs[player]; player == "P3" && len(group) == 3 {
			holder := "ZHE"
			if !alive(holder) {
				holder = "ARN"
			}
			lines = append(lines, fiefLine(holder, group...))
		}
		if bride := bride(state); bride != nil && alive("RAI") {
			if player == "P1" {
				add("M N RAI %s", bride.Code)
			} else if player == bride.OwnerID {
				add("M N %s RAI", bride.Code)
			}
		}
		if fief := state.FiefByCapital(home); player == "P2" && fief != nil && alive("GIL") && holderCode(state, home) == "GIL" {
			add("T R GIL %s", home)
		}
	case 4:
		// The assassin strikes the wife of P1's head: the alliance ends, P1 stands alone.
		// The plague may have taken ARN: any free P3 man commissions it.
		if assassin = commanderCode(state, "P3"); player == "P3" && assassin != "" {
			victim := "HES"
			if spouse := spouseOf(state, "RAI"); spouse != "" {
				victim = spouse
			}
			if alive(victim) {
				add("P AS %s %s", assassin, victim)
			}
		}
	case 5:
		if player == "P4" && assassin != "" && alive(assassin) {
			add("P JU %s", assassin)
		}
		// P4 gives a fief to Isembert, the hostage of P3, who counts it for his captor.
		if group := extraFiefs[player]; player == "P4" && len(group) == 3 && alive("ISE") {
			lines = append(lines, fiefLine("ISE", group...))
		}
		if group := extraFiefs[player]; player == "P2" && len(group) == 3 && alive("ZGU") {
			lines = append(lines, fiefLine("ZGU", group...))
		}
	case 6:
		// The king, a widower, marries again: a lady of P2 (the head alliance of P1 and P2).
		if alive("RAI", "HES") && spouseOf(state, "RAI") == "" {
			if player == "P1" {
				add("M N RAI HES")
			} else if player == "P2" {
				add("M N HES RAI")
			}
		}
		// The pope is murdered: the conclave meets the winter after.
		if player == "P3" && alive("ZPA") && commanderCode(state, "P3") != "" {
			add("P AS %s ZPA", commanderCode(state, "P3"))
		}
	case 8:
		// An influence marriage between the lord of P2 and the lady of P4; P3 sends its titled
		// bishop as a hostage to an army of P4 and cedes its hostage, now a lord, to an army of P2.
		if alive("ZGU", "ZAL") && spouseOf(state, "ZGU") == "" && spouseOf(state, "ZAL") == "" {
			if player == "P2" {
				add("M N ZGU ZAL")
			} else if player == "P4" {
				add("M N ZAL ZGU")
			}
		}
		if noble := nobleByCode(state, "RNI"); player == "P3" && noble != nil && noble.Status == models.NobleStatusFree {
			if cell := armyCell(state, "P4"); cell != "" {
				add("H N RNI %s", cell)
			}
		}
		if noble := nobleByCode(state, "ISE"); player == "P3" && noble != nil && noble.Status == models.NobleStatusHostage {
			if cell := armyCell(state, "P2"); cell != "" {
				add("H N ISE %s", cell)
			}
		}
	}
	return append(lines, votes(state, player)...)
}
