//go:build demo

package main

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// Forged-state scenarios of the hotseat demo (scripts/demo.sh <scenario>).
// A scenario edits the state of the freshly created game (4 players, seed
// crown-and-borough-dev by default); the store validates the result. Add one
// here when a feature needs a situation that takes many turns to reach.
// Scenarios never hard-code a territory trigram: they pick their cells on the
// map at forge time (demoFindChain and the other demo helpers), by role, and
// fail with an explicit error when the map has no such shape.
var demoScenarios = map[string]struct {
	description string
	apply       func(*models.GameState) error
}{
	"lake-crossing": {
		description: "the action scenario, plus a P1 army of three with a noble on a free territory L that borders a free territory H across a lake, and a P1 supporter army on a plain neighbor of L (the start prints the cells and the orders), to read the overlays: a maneuver across the lake (footprints, a boat, footprints), a defensive support and the struck-through total shield of a supported army that attacks",
		apply:       forgeLakeCrossing,
	},
	"frontiers": {
		description: "winter (see the winter scenario), plus a barony of P1 on a castle H with two plain neighbors, and one P1 army with a noble across a lake of H and one across a marsh of H, to check that a marsh carries an annexation to the barony while a lake does not, and that a recruitment on H with only the lake noble beside it is refused",
		apply:       forgeFrontiers,
	},
	"armies": {
		description: "winter, annexation scenario (a barony of P1 with its crown and trigram, three one-troop P1 armies on free territories) plus armies of 2, 4, 6, 9, 12 and 25 troops on free territories for P1 to P4, a P2 army occupying a barony member (greyed shield) and a P1 army on P1's own capital (shield kept), and four armies on territories where nobles stand",
		apply:       forgeArmies,
	},
	"winter": {
		description: "winter, P1 is pope with a bishop-astrologer, a Witch, cards in hand; P2 holds a cardinal and an excommunicated noble",
		apply:       forgeWinter,
	},
	"hand": {
		description: "spring (action scenario) where P1 holds a legal hand of two cards (a bonus card and a noble card): the hand and the deck counters of the order sheet as the player rules show them",
		apply:       forgeHand,
	},
	"troop-cap": {
		description: "winter (see the winter scenario) where P1 also holds a county and a marquisate (rank bonuses in the cap calculation), with eight troops added to every P1 army, far above the troop cap: the excess is marked on the map at the start of winter (armies far from the supply grid first, the armies led by a noble last, never dissolved) and the order sheet shows troops/cap. Try D T <territory> to dismiss one, R N to raise the cap, and watch the marks vanish at the end of winter",
		apply:       forgeTroopCap,
	},
	"finished": {
		description: "a game won by P1 on its duration, which holds two vacant baronies and the calendar stands past the last winter of a one-year game: the game is finished at the start, the chronicle of the realm opens by itself with P1 crowned, the other houses ranked below, and the finished strip reopens it",
		apply:       forgeFinished,
	},
	"election": {
		description: "winter (see the winter scenario), plus a vacant bishopric whose every village and castle is held by P1 or P2 (armies; bare territories stay neutral), with a free man of P1 and of P2 to run, while P3 and P4 own women only (nothing to seal for them in the candidacy turn): a bishop election opens, starting on the call to candidacies",
		apply:       forgeElection,
	},
	"king": {
		description: "winter (see the winter scenario), vacant throne, plus a baron of P1 (ZRA), P2 (ZRB) and P3 (ZRC) holding a barony each: the royal election opens (call to candidacies K R, then V R in winter), P1's pope and bishop and P2's cardinal can anoint",
		apply:       forgeKing,
	},
	"crown": {
		description: "winter (see the winter scenario): P2's excommunicated noble is the king, married to ZQU (P3), and holds a barony; claims on the couple: ZAN (P3, a woman) then ZGA (P3) on the king, ZPI (P2) on the queen. P1's pope and P2's cardinal can file the J trial that kills the king: the crown goes to ZPI, the barony to ZAN",
		apply:       forgeCrown,
	},
	"lineage": {
		description: "winter (see the winter scenario), four houses to try the lineage tree: P1 is married to P2 (twice, at different ranks), P3 and P4, an ended marriage joins P3 and P4, and four claims whose stems cross",
		apply:       forgeLineage,
	},
	"influence": {
		description: "winter (see the winter scenario), to check the influence marriage bonus: P1 holds one fief (ZIA, married to the king ZIC of P3: head marriage), P2 holds two fiefs (ZIB is married to P1's ZID, an influence marriage; ZIE is single), P3's king ZIC holds one fief. P1 gains the fiefs of ZIB only (1), not P2's whole house (2), and holds ZIE hostage (hostage bonus 1)",
		apply:       forgeInfluence,
	},
	"dissolution": {
		description: "winter (see the winter scenario), plus two marriages: ZEL (P1, the pope's house) with ZRO (P2), and ZCA (P2) with ZGU (P3); P1 can marry free nobles of P4",
		apply:       forgeDissolution,
	},
	"inquiry": {
		description: "winter (see the winter scenario), plus two ladies of P2 hiding a Witch and a Spy: P1's pope and P2's cardinal can investigate them",
		apply:       forgeInquiry,
	},
	"trial": {
		description: "winter (see the winter scenario): P1's pope (also a cardinal) and P2's cardinal can file the same J trial on P2's excommunicated noble",
		apply:       forgeWinter,
	},
	"annexation": {
		description: "winter (see the winter scenario), plus a barony of P1 held by its first noble, with three free territories next to it each held by a one-troop P1 army: try T X (annex) and T R (raise by one rank)",
		apply:       forgeAnnexation,
	},
	"split": {
		description: "winter (see the winter scenario), plus a duchy of P1 on 8 connected free or own territories around its capital castle, held by its first noble, with a second castle inside it and plenty of R, plus a free area of 3-4 connected territories held by P1 armies with a castle on one: try T F with origin New fief on the free area, or with the duchy as origin to split it (3 to 5 territories, never its capital)",
		apply:       forgeSplit,
	},
	"royal": {
		description: "winter, annexation scenario plus a king (ZRK, P1), a barony of P2 held by ZRB, and a vacant crown fief of P3, who has no noble left: try W X, W R, W F, W G as P1 with the matching T X / T R / T F / T A from P1 and P2",
		apply:       forgeRoyal,
	},
	"royal-tax": {
		description: "spring, P1's ZRK is the king and ZQN (P2) a dowager queen; one barony each for P1, P2, P3. P1 holds three Tax cards, P2 one: P TX ZRK <P2 or P3 fief capital> is a royal tax; with P2 taxing its own fief the same turn, the lord wins. The report shows the king's and queen's rent",
		apply:       forgeRoyalTax,
	},
	"appeasement": {
		description: "spring, P1 has a bishop, a cardinal and an abbess; rebel armies of 1 to 3 troops stand in their regions and elsewhere; P1 has plenty of R",
		apply:       forgeAppeasement,
	},
	"tithe": {
		description: "spring, P1 has a bishop and a cardinal (see the appeasement scenario) and two Tax cards: tithe orders on bishoprics",
		apply:       forgeTithe,
	},
	"assassination": {
		description: "winter (see the winter scenario), P1 holds two Assassination cards; P3's noble ZDE was already killed on the orders of P1's pope (lineage, inquiry on a dead noble); P1/P2 pope and cardinal can investigate",
		apply:       forgeAssassination,
	},
	"justice": {
		description: "winter (see the winter scenario), P1 holds two Justice cards; P3's noble ZDE was killed on the orders of P2's first noble (the commissioner, to try with P JU <code>); any other target is a failed, private justice; P1/P2 cardinals can also file a trial",
		apply:       forgeJustice,
	},
	"tunnel": {
		description: "spring, P1 holds a Tunnel card and an army (with its noble) next to P2's capital castle, exactly as strong as the fortified defense: it fails alone, wins with P SO <origin> - <target>; the report shows the defense faced",
		apply:       forgeTunnel,
	},
	"ambush": {
		description: "spring, P1 holds an Ambush card and an army (with its noble) stronger than the defense of P2's capital; the winning attack captures the first noble of P2's line of succession with P EM <origin> <target>",
		apply:       forgeAmbush,
	},
	"mills": {
		description: "autumn, an uncontrolled level-2 mill with 6 R of accumulated stock stands next to P1's capital, and a P1 army (with its noble) waits one step away: A <army> <mill> takes it, the army eats the stock, the mill feeds the capital, and the next winter pours the mill's conserved stock into the capital",
		apply:       forgeMills,
	},
	"villages": {
		description: "spring; the map's villages cycle through levels 0 (ruin), 1, 2 and 3",
		apply:       forgeVillages,
	},
	"pillage": {
		description: "spring; P1's barony F1 has its capital castle under a P1 army: P <army> pillages it (the castle falls into ruin, the fief and P1's capital stay). Three more P1 armies stand on a level-2 mill, a level-1 village and a fortified level-1 village (pillage degrades them), and free territories carry a ruined castle and a level-0 village (cannot be pillaged)",
		apply:       forgePillage,
	},
	"chains": {
		description: "spring, a line of free territories P0..P6 (printed at startup) with P1 armies: P0 (3 troops + noble) next to P1 (2 troops), to try an attack on an own army; and P4 (2 troops + noble): try the maneuver `P4 M P3/1 P5+` then `P5 A P6` (the chain follows the last group listed), `P4 M P3/1*<noble> P5+` with a noble assigned to a destination, or `(P4 M P3/1 P5+)` in a loop",
		apply:       forgeChains,
	},
	"usurpation": {
		description: "spring, P2's capital is the capital of a usurped barony: its first noble is the usurper and P1's first noble the exile. A P1 army, strong enough to win and with the exile, waits on a free territory next to it: A <origin> <capital> retakes the capital and restores the exile (no noble needed for that). The army without its noble (move the noble away) or an army of P3/P4 would only occupy the capital. P3's first noble claims the exile's titles (married to P3's second noble)",
		apply:       forgeUsurpation,
	},
	"claim": {
		description: "spring, P2's capital is the capital of a barony held by P2's first noble, married to a P1 noble (ZSP); P1's first noble claims its title and P1 holds two Assassination cards: kill the holder to see the claim pass the fief to the heir, or usurp it when a free noble of an army stands on the capital",
		apply:       forgeClaim,
	},
	"production": {
		description: "spring (see the action scenario), plus up to two mills (levels 2 and 1) under the armies of each house, a six-territory duchy for P1 with villages of several levels, and two six-troop armies next to it that the supply cannot feed: end the turn to read the Economy card with several houses, fiefs, regions and a famine",
		apply:       forgeProduction,
	},
	"combat": {
		description: "spring; the chains are already installed on a bare territory F with four free neighbors (printed at startup): a P1 army (2 troops + noble) attacks a two-troop P2 army on F, supported by a two-troop P1 army with a noble, while a two-troop P3 army with a noble supports F. A noble of P3 is a hostage of the attacking army: P1 reads the P3 chain and the map draws the three houses' orders",
		apply:       forgeCombat,
	},
	"combat-tie": {
		description: "spring; the tie of the combat scenario: F is empty, P1's armies (1 troop each, one supporting the other's attack on F) face a two-troop P2 army that attacks F too. No noble accompanies an army: both sides weigh 2 and nobody enters F",
		apply:       func(state *models.GameState) error { return forgeCombatWith(state, true) },
	},
	"supply": {
		description: "spring; P1 holds a three-territory barony in a row (capital, middle, village with a full stock) and two armies outside it, but a P2 army on the middle territory cuts the grid: the capital stock feeds the three-troop army and falls short of the five-troop one (see the Grid and Supply lines layers of the legend)",
		apply:       forgeSupply,
	},
	"world": {
		description: "spring; the winter's church (pope, bishop, cardinal) in a spring turn, a barony for P3 and one for P4, a P2 army on a territory of the P4 barony and one on a neutral territory, and every kind of infrastructure on free territories: the examples of \"The world\" in the player rules",
		apply:       forgeWorld,
	},
	"conquest": {
		description: "spring, P1's second noble commands a four-troop army two steps from a one-troop P2 army, through a free cell (the start prints the cells): order `A <free cell>` then `A <P2 cell>` to take it and read a conquest in the Movements section of the turn report",
		apply:       forgeConquest,
	},
	"support": {
		description: "spring; P1's armies on its capital (first noble), on a cell next to it, and on a third cell commanded by P1's second noble. The third cell touches two free cells that touch each other (the start prints them): `<third> S <free 1> - <free 2>` draws an offensive support (a tributary joining the first free cell to the second arrow); `<capital> S <neighbour>` draws a defensive one (a link ending in a shield on the neighbour)",
		apply:       forgeSupport,
	},
	"support-colors": {
		description: "spring; a P1 army of 3 on a free territory is supported by three neighbouring armies of P2, P3 and P4, one each. The nobles of P2, P3 and P4 are P1's hostages held by three other P1 armies and their chains are installed, so P1 knows them: the defensive supports show in three colours",
		apply:       forgeSupportColors,
	},
	"harvest": {
		description: "spring, a bad harvest hits the region of P1's capital this very season and P1 holds Abundant harvest and Fair weather: the treasury forecast shows the lost income, and drafting `P RA <region seed>` (the seed is in the upcoming calamities) cancels it",
		apply:       forgeHarvest,
	},
	"hostage": {
		description: "spring, a noble of P2 is held hostage by a P1 army: P2 gives the hostage orders, P1 (the holder) reads them in its report next to its own receptions",
		apply:       forgeHostage,
	},
	"occupation": {
		description: "spring; P1 holds a barony of three cells (its capital, a free cell, then a village) whose village (level 2, 3 R of stock) is occupied by a P2 army with a P2 noble: the occupant eats the stock and earns the occupation income at its capital, the rent of the village is lost to P1 (Economy card, supply lines layer)",
		apply:       forgeOccupation,
	},
	"grid-cut": {
		description: "spring; a marquisate of P1 laid along five cells from its capital (castle, supply depot, village, a level-2 mill, village; 4 R on the capital and 3 R on the last village) is split in two grids by a P2 army on the middle village. A P1 army two cells beyond the last village reaches only that side (its line to the capital's stock is cut), the mill feeds the last village, and a P1 transfer from the capital to an uncontrolled village three steps away by another route crosses a P3 army: select the capital, then that village as the transfer destination (the start prints both), to see the interception cross; toggle the grid and supply lines layers",
		apply:       forgeGridCut,
	},
	"winter-grid": {
		description: "winter (see the winter scenario), plus a marquisate of P1 along five cells from its capital (castle with 12 R, supply depot 5 R, village 6 R, mill 4 R, castle 5 R), a P2 army on the mill that cuts the last castle off the capital's grid, and an isolated P1 village (16 R) out of the supply range, a grid of its own with a free P1 noble next to it: end the winter to see the capital's grid repatriate and hand out its stocks while the cut castle and the isolated village keep theirs; try `C C <village>` (paid by the capital's grid, nearest stocks first), `R T <isolated village>` and `C C <isolated village>` (paid by the isolated village's own stock, never by the capital's grid) to see the `-X (Y)` icons, the estimate and the line detail lit on the map when hovered (the start prints the cells); toggle the grid layer",
		apply:       forgeWinterGrid,
	},
	"grid-wide": {
		description: "spring; a duchy and a county of P1 laid along ten cells from its capital (three castles, a supply depot, three villages of levels 1 to 3, two mills) face a marquisate of P2 whose grid touches theirs (inactive links between the houses). A P2 army with a noble on a P1 village cuts the grid; a P1 army without a noble holds a village of the marquisate and cuts the grid of P2; an isolated P1 village (a grid of one node) holds a five-troop army short of rations; two more P1 armies show the other supply lines (fed, no need); a bad harvest strikes the region of the hungry one: toggle the grid and supply lines layers and read the legend",
		apply:       forgeGridWide,
	},
	"sacrifice": {
		description: "spring; a three-troop P1 army led by a noble faces a four-troop P2 army and a nine-troop P2 army on two free neighbors (the start prints the cells): `X A Y 1` wins at the price of one troop, `X A Y 3` also costs one troop (only what the victory needed), `X A Z 2` fails and costs two troops, `X A Z 3` wipes the army out and captures or kills the noble",
		apply:       forgeSacrifice,
	},
	"slaughter": {
		description: "spring; the sacrifice situation (a three-troop P1 army led by a noble, a four-troop Y and a nine-troop Z P2 army on two free neighbors, the start prints the cells) and P1 holds Slaughter cards (two when the deck has them): `X A Y 1` wins at the price of one troop, and with `P BO X Y` the army of Y also loses one troop before it retreats; `X A Z` fails, and each `P BO X Z` costs the army of Z one troop more (one, then two); `X A Z 3` with `P BO X Z` wipes the attacker out, and the slaughter still strikes",
		apply:       forgeSlaughter,
	},
	"rumors": {
		description: "spring (action scenario) where every house holds bonus cards, P2 also holds a noble card, a Spy dignity card and two Bastard cards: end the turn and read the rumors of the report as each house (each hears about as many as there are houses, the calamity one always), the observer reads them all",
		apply:       forgeRumors,
	},
	"gift": {
		description: "spring (action scenario) where P1, P2 and P3 each hold a full hand of three cards (two bonus cards and a noble or dignity card) and every house holds embassy tokens (the start prints the cards and the orders): `G KIND P2` gives a card (a bonus card by its code, a noble-deck card by its `CCC` code) and spends a token, the receiver cannot refuse it; the circular gifts of P1 to P2, P2 to P3 and P3 to P1 keep every hand full, a second gift in the same turn or a card not held is refused",
		apply:       forgeGift,
	},
	"action": {
		description: "spring, P1 holds bonus cards (including a Reinforcement: P RF <territory> on any army); a famine is active, a bad weather is announced (one bent by a ritual)",
		apply:       forgeAction,
	},
}

func init() {
	demoRegistered = func(name string, memory *store.MemoryStore) error {
		if name == "endgame" {
			return playEndgame(memory)
		}
		scenario, known := demoScenarios[name]
		if !known {
			names := make([]string, 0, len(demoScenarios))
			for known := range demoScenarios {
				names = append(names, known)
			}
			sort.Strings(names)
			return fmt.Errorf("unknown scenario (have %v)", names)
		}
		var failure error
		if err := memory.Forge(func(state *models.GameState) { failure = scenario.apply(state) }); err != nil {
			return err
		}
		return failure
	}
	// POST /demo/forge/{id}/{scenario} applies a scenario to a started online
	// game (Firestore store). Demo builds only, never a production server.
	demoMountForge = func(mux *http.ServeMux, gameStore store.GameStore) {
		forger, ok := gameStore.(interface {
			Forge(context.Context, store.GameID, func(*models.GameState) error) error
		})
		if !ok {
			return
		}
		mux.HandleFunc("POST /demo/forge/{id}/{scenario}", func(w http.ResponseWriter, r *http.Request) {
			scenario, known := demoScenarios[r.PathValue("scenario")]
			if !known {
				http.Error(w, "unknown scenario", http.StatusNotFound)
				return
			}
			if err := forger.Forge(r.Context(), store.GameID(r.PathValue("id")), scenario.apply); err != nil {
				http.Error(w, err.Error(), http.StatusUnprocessableEntity)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
}

// ownedNobles returns the indexes of the nobles of a player, in state order.
func ownedNobles(state *models.GameState, player models.PlayerID) []int {
	var indexes []int
	for index, noble := range state.Nobles {
		if noble.OwnerID == player {
			indexes = append(indexes, index)
		}
	}
	return indexes
}

// giveSpecialCards moves the first card of each kind from the draw pile to the
// player's hand.
func giveSpecialCards(state *models.GameState, player models.PlayerID, kinds ...models.CardKind) {
	deck := state.SpecialDeck
	if deck == nil {
		return
	}
	for _, kind := range kinds {
		for _, card := range deck.Cards {
			if card.Kind != kind {
				continue
			}
			index := -1
			for position, id := range deck.DrawPile {
				if id == card.ID {
					index = position
					break
				}
			}
			if index < 0 {
				continue
			}
			deck.DrawPile = append(deck.DrawPile[:index], deck.DrawPile[index+1:]...)
			deck.Hands[player] = append(deck.Hands[player], card.ID)
			break
		}
	}
}

func giveNobleCards(state *models.GameState, player models.PlayerID, cards ...models.NobleCard) {
	if state.NobleDeck == nil {
		return
	}
	for index, card := range cards {
		card.ID = models.NobleCardID(fmt.Sprintf("KD%d", index+1))
		state.NobleDeck.Cards = append(state.NobleDeck.Cards, card)
		state.NobleDeck.Hands[player] = append(state.NobleDeck.Hands[player], card.ID)
	}
}

func forgeWinter(state *models.GameState) error {
	state.Season = models.SeasonWinter
	state.Turn = 4
	p1, p2 := ownedNobles(state, "P1"), ownedNobles(state, "P2")
	if len(p1) < 2 || len(p2) < 2 || len(state.Regions) < 3 {
		return fmt.Errorf("the base game lacks nobles or regions")
	}
	pope, bishop := state.Nobles[p1[0]].ID, state.Nobles[p1[1]].ID
	cardinal, excommunicated := state.Nobles[p2[0]].ID, state.Nobles[p2[1]].ID
	state.Bishops = []models.Bishop{
		{Region: state.Regions[0].ID, Noble: pope},
		{Region: state.Regions[1].ID, Noble: bishop},
		{Region: state.Regions[2].ID, Noble: cardinal},
	}
	state.Cardinals = []models.NobleID{pope, cardinal}
	state.Pope = &pope
	state.Excommunications = []models.Excommunication{{Noble: excommunicated, Reason: models.ExcommunicationPapal, By: pope}}
	// Church titles are male-only: the pope, the bishop, the cardinal and the
	// excommunicated noble are men. A lady astrologer and a Witch join P1's court.
	maleNames := []string{"Gilbert", "Aymeric", "Bertrand", "Thibaut"}
	for turn, id := range []models.NobleID{pope, bishop, cardinal, excommunicated} {
		for index := range state.Nobles {
			if state.Nobles[index].ID == id && state.Nobles[index].Sex != models.SexMale {
				state.Nobles[index].Sex = models.SexMale
				state.Nobles[index].Name = maleNames[turn]
			}
		}
	}
	state.Nobles = append(state.Nobles, models.Noble{
		ID: "N901", Code: "ZAS", Name: "Astrid", Sex: models.SexFemale, OwnerID: "P1",
		LocationID: state.Nobles[p1[1]].LocationID, Status: models.NobleStatusFree,
		Dignities: []models.Dignity{models.DignityAstrologer},
	})
	state.Nobles = append(state.Nobles, models.Noble{
		ID: "N900", Code: "ZOE", Name: "Zoé", Sex: models.SexFemale, OwnerID: "P1",
		LocationID: state.Nobles[p1[0]].LocationID, Status: models.NobleStatusFree,
		Dignities: []models.Dignity{models.DignityWitch},
	})
	// The winter orders (inquiry, cardinal purchase, fiefs) are paid in R.
	for territoryID, territoryState := range state.TerritoryStates {
		if owner, controlled := state.TerritoryController(territoryID); controlled && territoryState.Infrastructures != nil && (owner == "P1" || owner == "P2") {
			territoryState.Resources = 40
			state.TerritoryStates[territoryID] = territoryState
		}
	}
	giveSpecialCards(state, "P1", models.CardKindFairWeather, models.CardKindRevolt, models.CardKindSeigneurialTax)
	giveNobleCards(state, "P1",
		models.NobleCard{Kind: models.NobleCardKindNoble, Code: "ZAL", Name: "Albert", Sex: models.SexMale},
		models.NobleCard{Kind: models.NobleCardKindDignity, Code: models.DignityBastardCardCode, Dignity: models.DignityBastard},
	)
	return nil
}

// forgeElection opens a bishop election: the bishopless region with the fewest
// armies is cleared of them (they are disbanded) and has each of its villages and castles occupied by a one-troop army of
// P1 or P2 (alternating, unless a player already controls it), and a free man
// of each player is added to run. The game starts on the candidacy turn: `K E
// <noble> <seat>` files a candidacy, then `V E <noble> <seat>` votes in the
// winter that follows.
func forgeElection(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	// In the forged winter every region holds a bishop or an army: pick the
	// bishopless region with the fewest armies and disband them.
	armies := make(map[models.TerritoryID]int)
	for _, army := range state.Armies {
		armies[army.TerritoryID]++
	}
	var region *models.Region
	fewest := 0
	for index := range state.Regions {
		candidate := &state.Regions[index]
		if _, hasBishop := state.BishopOf(candidate.ID); hasBishop {
			continue
		}
		count := 0
		for _, id := range candidate.Territories {
			count += armies[id]
		}
		if region == nil || count < fewest {
			region, fewest = candidate, count
		}
	}
	if region == nil {
		return fmt.Errorf("no vacant region")
	}
	inRegion := make(map[models.TerritoryID]bool, len(region.Territories))
	for _, id := range region.Territories {
		inRegion[id] = true
	}
	kept := state.Armies[:0]
	for _, army := range state.Armies {
		if inRegion[army.TerritoryID] {
			territoryState := state.TerritoryStates[army.TerritoryID]
			territoryState.Army = nil
			state.TerritoryStates[army.TerritoryID] = territoryState
			continue
		}
		kept = append(kept, army)
	}
	state.Armies = kept
	players := []models.PlayerID{"P1", "P2"}
	settlements := make(map[models.TerritoryID]bool)
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.IsSettlement() {
			settlements[infrastructure.TerritoryID] = true
		}
	}
	bare := 0
	for index, id := range region.Territories {
		if !settlements[id] {
			// Bare territories stay neutral: only villages and castles open the election.
			bare++
			continue
		}
		if _, controlled := state.TerritoryController(id); controlled {
			continue
		}
		armyID := models.ArmyID(fmt.Sprintf("ZE%d", index+1))
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: players[index%2], TerritoryID: id, Size: 1})
		territoryState := state.TerritoryStates[id]
		territoryState.Army = &armyID
		state.TerritoryStates[id] = territoryState
	}
	state.NextArmyID += len(state.Armies)
	for index, candidate := range []struct{ id, code, name string }{{"N910", "ZEL", "Aldric"}, {"N911", "ZEM", "Bertrand"}} {
		state.Nobles = append(state.Nobles, models.Noble{
			ID: models.NobleID(candidate.id), Code: candidate.code, Name: candidate.name, Sex: models.SexMale,
			OwnerID: players[index], LocationID: state.Nobles[ownedNobles(state, players[index])[0]].LocationID,
			Status: models.NobleStatusFree,
		})
	}
	// P3 and P4 own women only: no noble of theirs can run for the bishopric,
	// so their sheets show "Nothing to seal" and the candidacy turn waits for
	// P1 and P2 only.
	for index := range state.Nobles {
		if owner := state.Nobles[index].OwnerID; owner == "P3" || owner == "P4" {
			state.Nobles[index].Sex = models.SexFemale
		}
	}
	callCandidacies(state)
	fmt.Printf("demo election: bishopric %s (seat %s) is vacant, every village and castle is held (%d bare territories left neutral); candidates ZEL (P1) and ZEM (P2), P3 and P4 have no eligible noble\n", region.ID, region.Seed, bare)
	return nil
}

// forgeAnnexation gives P1 a barony on its capital castle and two neighbours,
// held by the first noble of P1 (head of its line of succession), and puts a
// one-troop P1 army on up to three free territories next to the barony. The
// orders to try: `T X <noble> <capital> <territory>` and `T R <noble> <capital>`.
func forgeAnnexation(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	capitalID := playerCapitalTerritory(state, "P1")
	if capitalID == "" {
		return fmt.Errorf("P1 has no capital castle")
	}
	adjacencies := make(map[models.TerritoryID][]models.TerritoryID, len(state.Territories))
	for _, territory := range state.Territories {
		adjacencies[territory.ID] = territory.Neighbors(models.ReachAttack)
	}
	free := func(id models.TerritoryID) bool {
		_, controlled := state.TerritoryController(id)
		return !controlled && state.TerritoryStates[id].Army == nil
	}
	ownedByP1 := func(id models.TerritoryID) bool {
		owner, controlled := state.TerritoryController(id)
		return controlled && owner == "P1"
	}
	members := []models.TerritoryID{capitalID}
	for _, wantFree := range []bool{false, true} {
		for _, id := range adjacencies[capitalID] {
			if len(members) == models.FiefMinTerritories {
				break
			}
			if containsTerritory(members, id) || (!wantFree && !ownedByP1(id)) || (wantFree && !free(id)) {
				continue
			}
			members = append(members, id)
		}
	}
	if len(members) < models.FiefMinTerritories {
		return fmt.Errorf("no room for a barony around %s", capitalID)
	}
	holder := state.Nobles[ownedNobles(state, "P1")[0]].ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: capitalID,
		Territories: members, OwnerID: "P1", HolderNobleID: &holder,
	})
	var annexable []models.TerritoryID
	for _, member := range members {
		for _, id := range adjacencies[member] {
			if len(annexable) < 3 && !containsTerritory(members, id) && !containsTerritory(annexable, id) && free(id) {
				annexable = append(annexable, id)
			}
		}
	}
	for index, id := range annexable {
		armyID := models.ArmyID(fmt.Sprintf("ZX%d", index+1))
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P1", TerritoryID: id, Size: 1})
		territoryState := state.TerritoryStates[id]
		territoryState.Army = &armyID
		state.TerritoryStates[id] = territoryState
	}
	state.NextArmyID += len(annexable)
	fmt.Printf("demo annexation: barony %v (holder %s); annexable territories %v\n", members, state.Nobles[ownedNobles(state, "P1")[0]].Code, annexable)
	return nil
}

// forgeLakeCrossing is the action scenario with a P1 army and a noble on a
// free territory L whose lake border leads to another free territory, a second
// P1 army with the second P1 noble on a plain neighbor of L (the supporter), and
// a free plain neighbor T of L to attack.
func forgeLakeCrossing(state *models.GameState) error {
	if err := forgeAction(state); err != nil {
		return err
	}
	nobles := ownedNobles(state, "P1")
	if len(nobles) < 2 {
		return fmt.Errorf("the base game lacks two P1 nobles")
	}
	for _, origin := range state.Territories {
		if !isFreeTerritory(state, origin.ID) {
			continue
		}
		var lake models.TerritoryID
		var plains []models.TerritoryID
		for _, border := range origin.Borders {
			if !isFreeTerritory(state, border.ID) {
				continue
			}
			switch {
			case border.Kind == models.BorderLake && lake == "":
				lake = border.ID
			case border.Kind == models.BorderNone && len(plains) < 2:
				plains = append(plains, border.ID)
			}
		}
		if lake == "" || len(plains) < 2 {
			continue
		}
		demoPlaceArmy(state, "ZL", "P1", origin.ID, 3)
		demoPlaceArmy(state, "ZS", "P1", plains[0], 2)
		first, second := state.Nobles[nobles[0]], state.Nobles[nobles[1]]
		if err := demoMoveNoble(state, first.Code, origin.ID); err != nil {
			return err
		}
		if err := demoMoveNoble(state, second.Code, plains[0]); err != nil {
			return err
		}
		fmt.Printf("demo lake-crossing: army and noble %s on %s, lake towards %s: %s M %s\n", first.Code, origin.ID, lake, origin.ID, lake)
		fmt.Printf("demo lake-crossing: supporter and noble %s on %s: %s S %s, then %s A %s (the supported army attacks: its total shield is struck through)\n", second.Code, plains[0], plains[0], origin.ID, origin.ID, plains[1])
		return nil
	}
	return fmt.Errorf("no free territory with a lake border and two plain free neighbors")
}

// forgeFrontiers is the winter scenario with a castle on a free territory H
// that has a free neighbor across each kind of border: a barony of P1 on H and
// two plain neighbors, a P1 army (ZF1) across a lake of H holding the second
// P1 noble (the only one beside H), and a P1 army (ZF2) across a marsh of H.
func forgeFrontiers(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	for _, hub := range state.Territories {
		if !isFreeTerritory(state, hub.ID) {
			continue
		}
		var lake, marsh models.TerritoryID
		var plains []models.TerritoryID
		for _, border := range hub.Borders {
			if !isFreeTerritory(state, border.ID) {
				continue
			}
			switch {
			case border.Kind == models.BorderLake && lake == "":
				lake = border.ID
			case border.Kind == models.BorderMarsh && marsh == "":
				marsh = border.ID
			case border.Kind == models.BorderNone && len(plains) < 2:
				plains = append(plains, border.ID)
			}
		}
		if lake == "" || marsh == "" || len(plains) < 2 {
			continue
		}
		castleID := models.InfraID("ZFC")
		state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: castleID, Type: models.InfraTypeCastle, Level: 1, TerritoryID: hub.ID})
		hubState := state.TerritoryStates[hub.ID]
		hubState.Infrastructures = &castleID
		hubState.Resources = 40
		state.TerritoryStates[hub.ID] = hubState
		nobles := ownedNobles(state, "P1")
		if len(nobles) < 2 {
			return fmt.Errorf("the base game lacks two P1 nobles")
		}
		holder := state.Nobles[nobles[0]].ID
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID: "FF", Title: models.FiefTitleBarony, CapitalTerritoryID: hub.ID,
			Territories: []models.TerritoryID{hub.ID, plains[0], plains[1]}, OwnerID: "P1", HolderNobleID: &holder,
		})
		for index, id := range []models.TerritoryID{lake, marsh} {
			armyID := models.ArmyID(fmt.Sprintf("ZF%d", index+1))
			state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P1", TerritoryID: id, Size: 1})
			territoryState := state.TerritoryStates[id]
			territoryState.Army = &armyID
			state.TerritoryStates[id] = territoryState
		}
		state.NextArmyID += 2
		// The noble of the lake is the only one beside H; the others stay away.
		state.Nobles[nobles[1]].LocationID = lake
		fmt.Printf("demo frontiers: castle %s (barony with %v), lake %s with noble %s, marsh %s\n", hub.ID, plains, lake, state.Nobles[nobles[1]].Code, marsh)
		return nil
	}
	return fmt.Errorf("no free territory with a lake, a marsh and two plain neighbors")
}

// callCandidacies turns the winter state into the candidacy turn that precedes
// it: the open elections are called and the candidacies are still to declare.
func callCandidacies(state *models.GameState) {
	state.CandidacyTurns = 1
	state.ElectionCall = &models.ElectionCall{Turn: state.Turn, Elections: engine.OpenElectionKeys(state)}
}

// forgeKing leaves the throne vacant (no king in the base game) and gives P1,
// P2 and P3 a free baron each, holder of a barony built from three territories
// the player controls. With the winter titles that makes 6 voices, 3 of them
// from the clergy. The game starts on the candidacy turn: `K R <noble>` files
// a candidacy, then `V R <noble>` votes in the winter that follows.
func forgeKing(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	state.King = nil
	inFief := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		for _, id := range fief.Territories {
			inFief[id] = true
		}
	}
	barons := []struct {
		player   models.PlayerID
		id, code string
		name     string
	}{{"P1", "N920", "ZRA", "Aldric"}, {"P2", "N921", "ZRB", "Bertrand"}, {"P3", "N922", "ZRC", "Conrad"}}
	for _, baron := range barons {
		var group []models.TerritoryID
		for _, territory := range state.Territories {
			owner, controlled := state.TerritoryController(territory.ID)
			if controlled && owner == baron.player && !inFief[territory.ID] && len(group) < models.FiefMinTerritories {
				group = append(group, territory.ID)
			}
		}
		if len(group) < models.FiefMinTerritories {
			return fmt.Errorf("%s controls fewer than %d free territories", baron.player, models.FiefMinTerritories)
		}
		for _, id := range group {
			inFief[id] = true
		}
		holder := models.NobleID(baron.id)
		state.Nobles = append(state.Nobles, models.Noble{
			ID: holder, Code: baron.code, Name: baron.name, Sex: models.SexMale,
			OwnerID: baron.player, LocationID: state.Nobles[ownedNobles(state, baron.player)[0]].LocationID,
			Status: models.NobleStatusFree,
		})
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID: models.FiefID("FZK" + baron.code), Title: models.FiefTitleBarony, CapitalTerritoryID: group[0],
			Territories: group, OwnerID: baron.player, HolderNobleID: &holder,
		})
	}
	callCandidacies(state)
	fmt.Println("demo king: the throne is vacant; candidates ZRA (P1), ZRB (P2), ZRC (P3), or the pope and cardinal houses' nobles")
	return nil
}

// forgeCrown makes the excommunicated noble of P2 the king (an excommunicated
// king keeps the crown), gives him a barony and a queen of P3, and stakes three
// claims on the couple, each by a child of one of the spouses' houses: ZAN (P3,
// a woman) then ZGA (P3) on the king, ZPI (P2) on the queen. The order to try: `J <pope or cardinal> <king>` from both P1's
// pope and P2's cardinal. The trial is judged at the end of the winter; the
// king dies, the barony goes to ZAN (first claim on the king) and the crown to
// ZPI, the first heir who can reign (ZAN is a woman).
func forgeCrown(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	if len(state.Excommunications) == 0 {
		return fmt.Errorf("the winter scenario excommunicated nobody")
	}
	king := state.Excommunications[0].Noble
	state.King = &king
	location := state.Nobles[ownedNobles(state, "P1")[0]].LocationID
	for _, noble := range []struct {
		id, code, name, owner string
		sex                   models.Sex
	}{
		{"N930", "ZQU", "Quitterie", "P3", models.SexFemale},
		{"N931", "ZAN", "Anne", "P3", models.SexFemale},
		{"N932", "ZPI", "Pierre", "P2", models.SexMale},
		{"N933", "ZGA", "Gaspard", "P3", models.SexMale},
	} {
		state.Nobles = append(state.Nobles, models.Noble{
			ID: models.NobleID(noble.id), Code: noble.code, Name: noble.name, Sex: noble.sex,
			OwnerID: models.PlayerID(noble.owner), LocationID: location, Status: models.NobleStatusFree,
		})
	}
	state.Marriages = []models.Marriage{{NobleA: king, NobleB: "N930", Turn: 1}}
	queen := models.NobleID("N930")
	state.Queen = &queen
	state.Claims = []models.Claim{
		{Heir: "N931", Target: king, Spouse: "N930", Turn: 1},
		{Heir: "N932", Target: "N930", Spouse: king, Turn: 2},
		{Heir: "N933", Target: king, Spouse: "N930", Turn: 3},
	}
	inFief := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		for _, id := range fief.Territories {
			inFief[id] = true
		}
	}
	var group []models.TerritoryID
	for _, territory := range state.Territories {
		owner, controlled := state.TerritoryController(territory.ID)
		if controlled && owner == "P2" && !inFief[territory.ID] && len(group) < models.FiefMinTerritories {
			group = append(group, territory.ID)
		}
	}
	if len(group) < models.FiefMinTerritories {
		return fmt.Errorf("P2 controls fewer than %d free territories", models.FiefMinTerritories)
	}
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "FZKKING", Title: models.FiefTitleBarony, CapitalTerritoryID: group[0],
		Territories: group, OwnerID: "P2", HolderNobleID: &king,
	})
	fmt.Println("demo crown: the king is P2's excommunicated noble; try a J trial on him from P1's pope and P2's cardinal")
	return nil
}

// forgeRoyal makes a free noble of P1 (ZRK) the king, on top of the annexation
// scenario (P1 barony F1 with annexable territories), and adds a barony of P2
// held by ZRB and a crown fief: vacant, attached to P3 who has no noble left.
func forgeRoyal(state *models.GameState) error {
	if err := forgeAnnexation(state); err != nil {
		return err
	}
	location := state.Nobles[ownedNobles(state, "P1")[0]].LocationID
	for _, noble := range []struct {
		id, code, name, owner string
	}{{"N940", "ZRK", "Robert", "P1"}, {"N941", "ZRB", "Bertrand", "P2"}} {
		state.Nobles = append(state.Nobles, models.Noble{
			ID: models.NobleID(noble.id), Code: noble.code, Name: noble.name, Sex: models.SexMale,
			OwnerID: models.PlayerID(noble.owner), LocationID: location, Status: models.NobleStatusFree,
		})
	}
	king := models.NobleID("N940")
	state.King = &king
	inFief := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		for _, id := range fief.Territories {
			inFief[id] = true
		}
	}
	group := func(player models.PlayerID) ([]models.TerritoryID, error) {
		var members []models.TerritoryID
		for _, territory := range state.Territories {
			owner, controlled := state.TerritoryController(territory.ID)
			if controlled && owner == player && !inFief[territory.ID] && len(members) < models.FiefMinTerritories {
				members = append(members, territory.ID)
			}
		}
		if len(members) < models.FiefMinTerritories {
			return nil, fmt.Errorf("%s controls fewer than %d free territories", player, models.FiefMinTerritories)
		}
		for _, id := range members {
			inFief[id] = true
		}
		return members, nil
	}
	p2Members, err := group("P2")
	if err != nil {
		return err
	}
	holder := models.NobleID("N941")
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "FZKROYAL2", Title: models.FiefTitleBarony, CapitalTerritoryID: p2Members[0],
		Territories: p2Members, OwnerID: "P2", HolderNobleID: &holder,
	})
	// The crown fief gathers free territories next to nothing in particular:
	// three one-troop armies of P3 take them, and P3 has no noble left.
	remaining := state.Nobles[:0]
	for _, noble := range state.Nobles {
		if noble.OwnerID != "P3" {
			remaining = append(remaining, noble)
		}
	}
	state.Nobles = remaining
	var crownMembers []models.TerritoryID
	for _, territory := range state.Territories {
		if _, controlled := state.TerritoryController(territory.ID); controlled || inFief[territory.ID] ||
			state.TerritoryStates[territory.ID].Army != nil || len(crownMembers) == models.FiefMinTerritories {
			continue
		}
		armyID := models.ArmyID(fmt.Sprintf("ZC%d", len(crownMembers)+1))
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P3", TerritoryID: territory.ID, Size: 1})
		territoryState := state.TerritoryStates[territory.ID]
		territoryState.Army = &armyID
		state.TerritoryStates[territory.ID] = territoryState
		crownMembers = append(crownMembers, territory.ID)
	}
	if len(crownMembers) < models.FiefMinTerritories {
		return fmt.Errorf("not enough free territories for the crown fief")
	}
	state.NextArmyID += len(crownMembers)
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "FZKCROWN", Title: models.FiefTitleBarony, CapitalTerritoryID: crownMembers[0],
		Territories: crownMembers, OwnerID: "P3",
	})
	// A contested fief: the army standing on a member of P2's barony (never its
	// capital) belongs to P4.
	contested := p2Members[1]
	occupierID := state.TerritoryStates[contested].Army
	if occupierID == nil {
		return fmt.Errorf("no army on %s to contest the P2 barony", contested)
	}
	for index := range state.Armies {
		if state.Armies[index].ID == *occupierID {
			state.Armies[index].OwnerID = "P4"
		}
	}
	fmt.Printf("demo royal: king ZRK (P1); P2 barony %v (ZRB); crown fief %v; P4 occupies %s\n", p2Members, crownMembers, contested)
	return nil
}

// forgeLineage fills the four houses with nobles, marriages and claims to try
// the lineage tree. P1 is the hub: it is married twice to P2 (ZLA x ZMA and
// ZLB x ZMC, at different ranks of both houses), once to P3 (ZLC x ZNB) and
// once to P4 (ZLD x ZOA), so one of these marriages crosses a column whatever
// the order of the houses. An ended marriage joins P3 and P4 (ZNA x ZOB,
// dissolved). Each claim is staked by a noble of the spouse's house: ZMD (P2)
// on ZLA, ZLE (P1) on ZMC, ZNC (P3) on ZLC and ZOC (P4) on ZLD; two of them
// share the gap between P1 and P2 with stems that cross.
func forgeLineage(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	location := state.Nobles[ownedNobles(state, "P1")[0]].LocationID
	for _, noble := range []struct {
		id, code, name, owner string
		sex                   models.Sex
	}{
		{"N950", "ZLA", "Alix", "P1", models.SexFemale},
		{"N951", "ZLB", "Aliénor", "P1", models.SexFemale},
		{"N952", "ZLC", "Adélaïde", "P1", models.SexFemale},
		{"N953", "ZLD", "Aude", "P1", models.SexFemale},
		{"N954", "ZLE", "Aymeric", "P1", models.SexMale},
		{"N955", "ZMA", "Baudouin", "P2", models.SexMale},
		{"N956", "ZMC", "Bertrand", "P2", models.SexMale},
		{"N957", "ZMD", "Mathilde", "P2", models.SexFemale},
		{"N958", "ZNA", "Clovis", "P3", models.SexMale},
		{"N959", "ZNB", "Clotaire", "P3", models.SexMale},
		{"N960", "ZNC", "Clémence", "P3", models.SexFemale},
		{"N961", "ZOA", "Dagobert", "P4", models.SexMale},
		{"N962", "ZOB", "Denise", "P4", models.SexFemale},
		{"N963", "ZOC", "Didier", "P4", models.SexMale},
	} {
		state.Nobles = append(state.Nobles, models.Noble{
			ID: models.NobleID(noble.id), Code: noble.code, Name: noble.name, Sex: noble.sex,
			OwnerID: models.PlayerID(noble.owner), LocationID: location, Status: models.NobleStatusFree,
		})
	}
	state.Marriages = []models.Marriage{
		{NobleA: "N950", NobleB: "N955", Turn: 1},
		{NobleA: "N951", NobleB: "N956", Turn: 2},
		{NobleA: "N952", NobleB: "N959", Turn: 2},
		{NobleA: "N953", NobleB: "N961", Turn: 3},
		{NobleA: "N958", NobleB: "N962", Turn: 1, Dissolved: true, DissolvedTurn: 3},
	}
	state.Claims = []models.Claim{
		{Heir: "N957", Target: "N950", Spouse: "N955", Turn: 3},
		{Heir: "N954", Target: "N956", Spouse: "N951", Turn: 3},
		{Heir: "N960", Target: "N952", Spouse: "N959", Turn: 4},
		{Heir: "N963", Target: "N953", Spouse: "N961", Turn: 4},
	}
	fmt.Println("demo lineage: open the lineage window; P1 is married to P2 (twice), P3 and P4, P3-P4 ended, four claims")
	return nil
}

// forgeInfluence gives each house titled nobles and marriages to check the
// influence bonus, which counts the titles of the spouse only, not of the
// whole allied house.
func forgeInfluence(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	location := state.Nobles[ownedNobles(state, "P1")[0]].LocationID
	for _, noble := range []struct {
		id, code, name, owner string
		sex                   models.Sex
	}{
		{"N970", "ZIA", "Hermine", "P1", models.SexFemale},
		{"N971", "ZIB", "Isabeau", "P2", models.SexFemale},
		{"N972", "ZIC", "Charles", "P3", models.SexMale},
		{"N973", "ZID", "Gontran", "P1", models.SexMale},
		{"N974", "ZIE", "Jehan", "P2", models.SexMale},
	} {
		state.Nobles = append(state.Nobles, models.Noble{
			ID: models.NobleID(noble.id), Code: noble.code, Name: noble.name, Sex: noble.sex,
			OwnerID: models.PlayerID(noble.owner), LocationID: location, Status: models.NobleStatusFree,
		})
	}
	king := models.NobleID("N972")
	state.King = &king
	inFief := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		for _, id := range fief.Territories {
			inFief[id] = true
		}
	}
	found := func(id models.FiefID, player models.PlayerID, holder models.NobleID) error {
		var members []models.TerritoryID
		for _, territory := range state.Territories {
			owner, controlled := state.TerritoryController(territory.ID)
			if controlled && owner == player && !inFief[territory.ID] && len(members) < models.FiefMinTerritories {
				members = append(members, territory.ID)
			}
		}
		// Top up with free territories held by a one-troop army.
		for _, territory := range state.Territories {
			if len(members) >= models.FiefMinTerritories {
				break
			}
			if inFief[territory.ID] || containsTerritory(members, territory.ID) || !isFreeTerritory(state, territory.ID) {
				continue
			}
			armyID := models.ArmyID(fmt.Sprintf("ZI%d", state.NextArmyID))
			state.NextArmyID++
			state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: player, TerritoryID: territory.ID, Size: 1})
			territoryState := state.TerritoryStates[territory.ID]
			territoryState.Army = &armyID
			state.TerritoryStates[territory.ID] = territoryState
			members = append(members, territory.ID)
		}
		if len(members) < models.FiefMinTerritories {
			return fmt.Errorf("no room for fief %s of %s", id, player)
		}
		for _, member := range members {
			inFief[member] = true
		}
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID: id, Title: models.FiefTitleBarony, CapitalTerritoryID: members[0],
			Territories: members, OwnerID: player, HolderNobleID: &holder,
		})
		return nil
	}
	for _, fief := range []struct {
		id     models.FiefID
		player models.PlayerID
		holder models.NobleID
	}{
		{"FZIA1", "P1", "N970"},
		{"FZIB1", "P2", "N971"}, {"FZIE1", "P2", "N974"},
		{"FZIC1", "P3", "N972"},
	} {
		if err := found(fief.id, fief.player, fief.holder); err != nil {
			return err
		}
	}
	state.Marriages = []models.Marriage{
		{NobleA: "N970", NobleB: "N972", Turn: 1},
		{NobleA: "N973", NobleB: "N971", Turn: 2},
	}
	// P1 also holds P2's JEHAN (ZIE, holder of the second P2 fief) hostage: the
	// noble stands with P1's first noble, on a P1 army.
	for i := range state.Nobles {
		if state.Nobles[i].ID == "N974" {
			state.Nobles[i].Status = models.NobleStatusHostage
		}
	}
	fmt.Println("demo influence: P1 (ZIA, 1 fief) is married to the king ZIC (P3, head); P1's ZID is married to ZIB (P2, 1 of P2's 2 fiefs): P1 alliance bonus 1; P1 holds ZIE (P2, 1 fief) hostage: hostage bonus 1")
	return nil
}

func forgeDissolution(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	location := state.Nobles[ownedNobles(state, "P1")[0]].LocationID
	for _, noble := range []struct {
		id, code, name, owner string
		sex                   models.Sex
	}{
		{"N910", "ZEL", "Eléonore", "P1", models.SexFemale},
		{"N911", "ZRO", "Roland", "P2", models.SexMale},
		{"N912", "ZCA", "Catherine", "P2", models.SexFemale},
		{"N913", "ZGU", "Guibert", "P3", models.SexMale},
		{"N914", "ZAD", "Aldric", "P4", models.SexMale},
		{"N915", "ZLU", "Ludivine", "P1", models.SexFemale},
	} {
		state.Nobles = append(state.Nobles, models.Noble{
			ID: models.NobleID(noble.id), Code: noble.code, Name: noble.name, Sex: noble.sex,
			OwnerID: models.PlayerID(noble.owner), LocationID: location, Status: models.NobleStatusFree,
		})
	}
	state.Marriages = []models.Marriage{
		{NobleA: "N910", NobleB: "N911", Turn: 1},
		{NobleA: "N912", NobleB: "N913", Turn: 1},
	}
	return nil
}

func forgeInquiry(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	location := state.Nobles[ownedNobles(state, "P2")[0]].LocationID
	for _, lady := range []struct {
		id, code, name string
		dignity        models.Dignity
	}{
		{"N911", "ZMA", "Mabile", models.DignityWitch},
		{"N912", "ZIS", "Isabeau", models.DignitySpy},
	} {
		state.Nobles = append(state.Nobles, models.Noble{
			ID: models.NobleID(lady.id), Code: lady.code, Name: lady.name, Sex: models.SexFemale, OwnerID: "P2",
			LocationID: location, Status: models.NobleStatusFree, Dignities: []models.Dignity{lady.dignity},
		})
	}
	return nil
}

// forgeAssassination adds Assassination cards to P1's hand and a past
// assassination to the lineage: P3's ZDE died on the orders of P1's pope, so
// only P1 (who played the card) sees the link at once; P2, and P3 who owned
// ZDE, learn it with `Q <cardinal> ZDE` (or by investigating the pope). Try `P AS <free P1 noble> <P2/P3/P4 noble>`.
func forgeAssassination(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	pope := state.Nobles[ownedNobles(state, "P1")[0]].ID
	giveSpecialCards(state, "P1", models.CardKindAssassination, models.CardKindAssassination)
	state.RemovedNobles = append(state.RemovedNobles, models.RemovedNoble{
		ID: "N950", Code: "ZDE", Name: "Denis", Sex: models.SexMale, OwnerID: "P3",
		Cause: models.DeathCauseAssassination, Turn: 3, Commissioner: pope, Author: "P1",
	})
	return nil
}

// forgeJustice gives P1 two Justice cards and records a past assassination
// commissioned by P2's first noble: `P JU <that noble's code>` executes them
// (publicly), `P JU <any other code>` is consumed with no effect and only P1
// reads it. The winter sheet plays the card too.
func forgeJustice(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	commissioner := state.Nobles[ownedNobles(state, "P2")[0]].ID
	giveSpecialCards(state, "P1", models.CardKindJustice, models.CardKindJustice)
	state.RemovedNobles = append(state.RemovedNobles, models.RemovedNoble{
		ID: "N950", Code: "ZDE", Name: "Denis", Sex: models.SexMale, OwnerID: "P3",
		Cause: models.DeathCauseAssassination, Turn: 3, Commissioner: commissioner, Author: "P2",
	})
	return nil
}

// forgeTunnel puts a P1 army, with P1's first noble, on a free territory next
// to P2's capital castle, with exactly the force of the defense there
// (troops, castle bonus and the commanding noble). The attack then ties
// against the fortifications and wins when the Tunnel card ignores them. The
// orders to try, with the codes printed by the game:
//
//	A <origin> <target>          lost on its own (tie)
//	P SO <origin> - <target>     the same attack, tunneled
func forgeTunnel(state *models.GameState) error {
	capitalID := playerCapitalTerritory(state, "P2")
	p1 := ownedNobles(state, "P1")
	if capitalID == "" || len(p1) == 0 {
		return fmt.Errorf("the base game lacks a P2 capital or a P1 noble")
	}
	defense := 1 // castle bonus
	for _, army := range state.Armies {
		if army.TerritoryID == capitalID {
			defense += army.Size
		}
	}
	for _, noble := range state.Nobles {
		if noble.OwnerID == "P2" && noble.LocationID == capitalID && noble.Status == models.NobleStatusFree {
			defense++
			break
		}
	}
	var originID models.TerritoryID
	for _, territory := range state.Territories {
		if territory.ID != capitalID {
			continue
		}
		for _, id := range territory.Neighbors(models.ReachAttack) {
			if _, controlled := state.TerritoryController(id); !controlled && state.TerritoryStates[id].Army == nil && state.TerritoryStates[id].Infrastructures == nil {
				originID = id
				break
			}
		}
		// Every neighbor of a corner capital may hold an army: vacate the first.
		if originID == "" && len(territory.Neighbors(models.ReachAttack)) > 0 {
			originID = territory.Neighbors(models.ReachAttack)[0]
			demoClearTerritory(state, originID)
		}
	}
	if originID == "" {
		return fmt.Errorf("no territory next to %s", capitalID)
	}
	armyID := models.ArmyID("ZT1")
	state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P1", TerritoryID: originID, Size: defense - 1})
	territoryState := state.TerritoryStates[originID]
	territoryState.Army = &armyID
	state.TerritoryStates[originID] = territoryState
	state.NextArmyID++
	// A village with a large stock keeps the army supplied: a famished army
	// attacks with no force at all.
	state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: "ZTV", Type: models.InfraTypeVillage, Level: 1, TerritoryID: originID})
	villageID := models.InfraID("ZTV")
	territoryState = state.TerritoryStates[originID]
	territoryState.Infrastructures = &villageID
	territoryState.Resources = 40
	state.TerritoryStates[originID] = territoryState
	state.Nobles[p1[0]].LocationID = originID
	giveSpecialCards(state, "P1", models.CardKindTunnel)
	fmt.Printf("demo tunnel: P1 army of %d (+ noble) on %s attacks the P2 castle on %s (defense %d)\n", defense-1, originID, capitalID, defense)
	return nil
}

// forgeAmbush builds the tunnel situation with an attacking army that beats
// the defense of P2's capital outright, so that the defenders retreat with
// their nobles. The orders to try:
//
//	A <origin> <target>          the winning attack, no capture
//	P EM <origin> <target>       the same attack, with the ambush
func forgeAmbush(state *models.GameState) error {
	if err := forgeTunnel(state); err != nil {
		return err
	}
	for index := range state.Armies {
		if state.Armies[index].ID == "ZT1" {
			state.Armies[index].Size += 4
		}
	}
	giveSpecialCards(state, "P1", models.CardKindAmbush)
	return nil
}

// forgeSlaughter builds the sacrifice situation and gives P1 two Slaughter
// cards (specs/boucherie.md). The orders to try:
//
//	X A Y 1 / P BO X Y           the winning attack, with the slaughter
//	X A Z   / P BO X Z (twice)   the failing attack, with one or two cards
//	X A Z 3 / P BO X Z           the attacker wiped out by its sacrifice
func forgeSlaughter(state *models.GameState) error {
	if err := forgeSacrifice(state); err != nil {
		return err
	}
	giveSpecialCards(state, "P1", models.CardKindSlaughter, models.CardKindSlaughter)
	return nil
}

// forgeFinished ends the game on its duration: the calendar stands one turn
// past the last winter of a one-year game, and P1 holds two vacant baronies
// grown over its own and free territories, which no other house matches: P1 is
// crowned and the chronicle ranks the others below.
func forgeFinished(state *models.GameState) error {
	inFief := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		for _, id := range fief.Territories {
			inFief[id] = true
		}
	}
	var usable []models.TerritoryID
	for _, territory := range state.Territories {
		owner, controlled := state.TerritoryController(territory.ID)
		if !inFief[territory.ID] && (!controlled || owner == "P1") {
			usable = append(usable, territory.ID)
		}
	}
	const baronies = 2
	if len(usable) < baronies*models.FiefMinTerritories {
		return fmt.Errorf("P1 and the free territories lack room for %d baronies", baronies)
	}
	for index := 0; index < baronies; index++ {
		members := usable[index*models.FiefMinTerritories : (index+1)*models.FiefMinTerritories]
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID:                 models.FiefID(fmt.Sprintf("FZF%d", index+1)),
			Title:              models.FiefTitleBarony,
			CapitalTerritoryID: members[0],
			Territories:        slices.Clone(members),
			OwnerID:            "P1",
		})
	}
	state.YearCount = state.Year()
	state.Turn = state.YearCount*4 + state.CandidacyTurns + 1
	fmt.Printf("demo finished: P1 holds %d baronies at the end of a %d-year game\n", baronies, state.YearCount)
	return nil
}

// forgeTroopCap starts from the winter scenario, gives P1 a county and a
// marquisate on free territories (their rank bonus and territories show in the
// cap calculation) and fattens every P1 army by eight troops, so that P1 stands
// well above its troop cap (specs/plafond-troupes.md) when the winter opens.
func forgeTroopCap(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	taken := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		for _, id := range fief.Territories {
			taken[id] = true
		}
	}
	for index, size := range []int{4, 5} {
		chain, err := demoFindChain(state, models.ReachSupport, "troop-cap", fmt.Sprintf("%d free territories outside every fief", size), size, func(chain []models.TerritoryID) bool {
			last := chain[len(chain)-1]
			if taken[last] {
				return false
			}
			_, controlled := state.TerritoryController(last)
			return !controlled
		})
		if err != nil {
			return err
		}
		title, _ := models.FiefTitleForSize(size)
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID:                 models.FiefID(fmt.Sprintf("FTC%d", index+1)),
			Title:              title,
			CapitalTerritoryID: chain[0],
			Territories:        slices.Clone(chain),
			OwnerID:            "P1",
		})
		for _, id := range chain {
			taken[id] = true
		}
		fmt.Printf("demo troop-cap: P1 %s on %v\n", title, chain)
	}
	fattened := 0
	for index := range state.Armies {
		if state.Armies[index].OwnerID == "P1" {
			state.Armies[index].Size += 8
			fattened++
		}
	}
	if fattened == 0 {
		return fmt.Errorf("the base game lacks a P1 army")
	}
	fmt.Printf("demo troop-cap: %d P1 armies fattened by eight troops each\n", fattened)
	return nil
}

// forgeMills sets up an uncontrolled mill (specs/economie.md "Moulins"): one
// of P1's starting outposts next to its capital is vacated and carries a
// level-2 mill with an accumulated stock, and the outpost army (with P1's
// first noble) waits on a free territory next to it, in autumn so the
// following winter shows the stock reaching the capital. The order to try:
// A <army territory> <mill territory>.
func forgeMills(state *models.GameState) error {
	state.Season = models.SeasonAutumn
	state.Turn = 3
	p1 := ownedNobles(state, "P1")
	capitalID := playerCapitalTerritory(state, "P1")
	if len(p1) == 0 || capitalID == "" {
		return fmt.Errorf("the base game lacks a P1 noble or capital")
	}
	armyIndex, armyTerritoryID := -1, models.TerritoryID("")
	for index, army := range state.Armies {
		if army.OwnerID != "P1" || army.TerritoryID == capitalID || !isNeighbor(state, capitalID, army.TerritoryID) {
			continue
		}
		if candidate := freeNeighbor(state, army.TerritoryID, capitalID); candidate != "" {
			armyIndex, armyTerritoryID = index, candidate
			break
		}
	}
	if armyIndex < 0 {
		return fmt.Errorf("no P1 outpost next to %s with a free neighbor", capitalID)
	}
	army := &state.Armies[armyIndex]
	millID := army.TerritoryID
	infrastructureID := models.InfraID("ZMM")
	state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: infrastructureID, Type: models.InfraTypeMill, Level: 2, TerritoryID: millID})
	millState := state.TerritoryStates[millID]
	millState.Army = nil
	millState.Infrastructures = &infrastructureID
	millState.Resources = 6
	state.TerritoryStates[millID] = millState
	army.TerritoryID = armyTerritoryID
	army.Size = 4
	armyState := state.TerritoryStates[armyTerritoryID]
	armyState.Army = &army.ID
	state.TerritoryStates[armyTerritoryID] = armyState
	state.Nobles[p1[0]].LocationID = armyTerritoryID
	fmt.Printf("demo mills: uncontrolled mill on %s (6 R) next to P1's capital %s; P1 army on %s\n", millID, capitalID, armyTerritoryID)
	return nil
}

// demoPlaceArmy puts a new army of owner and size on territoryID (no
// infrastructure or noble is touched) and returns its id. The id is built from
// prefix and the army counter, so scenarios never collide.
func demoPlaceArmy(state *models.GameState, prefix string, owner models.PlayerID, territoryID models.TerritoryID, size int) models.ArmyID {
	armyID := models.ArmyID(fmt.Sprintf("%s%d", prefix, state.NextArmyID))
	state.NextArmyID++
	state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: owner, TerritoryID: territoryID, Size: size})
	territoryState := state.TerritoryStates[territoryID]
	territoryState.Army = &armyID
	state.TerritoryStates[territoryID] = territoryState
	return armyID
}

// demoBuild puts a new infrastructure on a bare territory.
func demoBuild(state *models.GameState, id models.InfraID, kind models.InfraType, level int, territoryID models.TerritoryID) {
	state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: id, Type: kind, Level: level, TerritoryID: territoryID})
	territoryState := state.TerritoryStates[territoryID]
	territoryState.Infrastructures = &id
	state.TerritoryStates[territoryID] = territoryState
}

// demoClearTerritory removes the army standing on territoryID, if any.
func demoClearTerritory(state *models.GameState, territoryID models.TerritoryID) {
	territoryState := state.TerritoryStates[territoryID]
	if territoryState.Army == nil {
		return
	}
	armyID := *territoryState.Army
	state.Armies = slices.DeleteFunc(state.Armies, func(army models.Army) bool { return army.ID == armyID })
	territoryState.Army = nil
	state.TerritoryStates[territoryID] = territoryState
}

// demoClearInfrastructure removes the infrastructure standing on territoryID,
// if any.
func demoClearInfrastructure(state *models.GameState, territoryID models.TerritoryID) {
	territoryState := state.TerritoryStates[territoryID]
	if territoryState.Infrastructures == nil {
		return
	}
	id := *territoryState.Infrastructures
	state.Infrastructures = slices.DeleteFunc(state.Infrastructures, func(infrastructure models.Infrastructure) bool { return infrastructure.ID == id })
	territoryState.Infrastructures = nil
	state.TerritoryStates[territoryID] = territoryState
}

// demoMoveNoble sends the noble with the given code to territoryID.
func demoMoveNoble(state *models.GameState, code string, territoryID models.TerritoryID) error {
	for index := range state.Nobles {
		if state.Nobles[index].Code == code {
			state.Nobles[index].LocationID = territoryID
			return nil
		}
	}
	return fmt.Errorf("the base game lacks the noble %s", code)
}

// demoVacant reports whether nobody controls territoryID and no army stands
// on it.
func demoVacant(state *models.GameState, territoryID models.TerritoryID) bool {
	_, controlled := state.TerritoryController(territoryID)
	return !controlled && state.TerritoryStates[territoryID].Army == nil
}

// demoSpare reports whether a scenario may take territoryID for itself:
// no fief or capital covers it and its only occupant, if any, is an army of
// P1 (the scenario removes it).
func demoSpare(state *models.GameState, territoryID models.TerritoryID) bool {
	if _, owned := state.FiefOwnerAt(territoryID); owned {
		return false
	}
	if _, owned := state.CapitalOwnerAt(territoryID); owned {
		return false
	}
	owner, controlled := state.TerritoryController(territoryID)
	return !controlled || owner == "P1"
}

// demoSpareBare is demoSpare with no infrastructure on the territory.
func demoSpareBare(state *models.GameState, territoryID models.TerritoryID) bool {
	return demoSpare(state, territoryID) && state.TerritoryStates[territoryID].Infrastructures == nil
}

// demoSpareVillage is demoSpare with a village or nothing on the territory.
func demoSpareVillage(state *models.GameState, territoryID models.TerritoryID) bool {
	return demoSpare(state, territoryID) && demoVillageOrBare(state, territoryID)
}

// demoVillageOrBare reports whether territoryID carries a village or nothing:
// the cells where a scenario can put a village of a chosen level.
func demoVillageOrBare(state *models.GameState, territoryID models.TerritoryID) bool {
	infraID := state.TerritoryStates[territoryID].Infrastructures
	if infraID == nil {
		return true
	}
	for _, infrastructure := range state.Infrastructures {
		if infrastructure.ID == *infraID {
			return infrastructure.Type == models.InfraTypeVillage
		}
	}
	return false
}

// demoEnsureVillage gives territoryID a village of the given level: the one it
// carries, or a new one (id) on a bare territory. The caller checked
// demoVillageOrBare.
func demoEnsureVillage(state *models.GameState, id models.InfraID, level int, territoryID models.TerritoryID) {
	if infraID := state.TerritoryStates[territoryID].Infrastructures; infraID != nil {
		for index := range state.Infrastructures {
			if state.Infrastructures[index].ID == *infraID {
				state.Infrastructures[index].Level = level
			}
		}
		return
	}
	demoBuild(state, id, models.InfraTypeVillage, level, territoryID)
}

// demoAdjacency is the adjacency of the map for a reach, neighbours sorted by
// id.
func demoAdjacency(state *models.GameState, reach models.BorderReach) map[models.TerritoryID][]models.TerritoryID {
	adjacency := make(map[models.TerritoryID][]models.TerritoryID, len(state.Territories))
	for _, territory := range state.Territories {
		neighbours := slices.Clone(territory.Neighbors(reach))
		slices.Sort(neighbours)
		adjacency[territory.ID] = neighbours
	}
	return adjacency
}

// demoFindChain picks, at forge time, the first chain of length adjacent
// territories (an induced path: no shortcut between two cells that are not
// consecutive) accepted by fits, so a scenario never hard-codes a stretch of
// the map. fits is called on every growing prefix (its last cell is the one
// being tried) and must cut the search as early as it can. The search is
// deterministic (starts and neighbours in id order) and fails with a clear
// error, naming the scenario and the shape, when the map has no such chain.
func demoFindChain(state *models.GameState, reach models.BorderReach, scenario, shape string, length int, fits func(chain []models.TerritoryID) bool) ([]models.TerritoryID, error) {
	adjacency := demoAdjacency(state, reach)
	starts := make([]models.TerritoryID, 0, len(adjacency))
	for id := range adjacency {
		starts = append(starts, id)
	}
	slices.Sort(starts)
	var extend func(chain []models.TerritoryID) []models.TerritoryID
	extend = func(chain []models.TerritoryID) []models.TerritoryID {
		if !fits(chain) {
			return nil
		}
		if len(chain) == length {
			return slices.Clone(chain)
		}
	candidates:
		for _, next := range adjacency[chain[len(chain)-1]] {
			for index, earlier := range chain {
				if earlier == next || (index < len(chain)-1 && slices.Contains(adjacency[next], earlier)) {
					continue candidates
				}
			}
			if found := extend(append(chain, next)); found != nil {
				return found
			}
		}
		return nil
	}
	for _, start := range starts {
		if found := extend([]models.TerritoryID{start}); found != nil {
			return found, nil
		}
	}
	return nil, fmt.Errorf("demo %s: this map has no chain of %d territories shaped as %s", scenario, length, shape)
}

// demoUniqueShortestPath reports whether the only shortest path from origin
// to target is distance steps long, so that a route computed by the engine is
// the chain the scenario picked.
func demoUniqueShortestPath(adjacency map[models.TerritoryID][]models.TerritoryID, origin, target models.TerritoryID, distance int) bool {
	depth := map[models.TerritoryID]int{origin: 0}
	paths := map[models.TerritoryID]int{origin: 1}
	queue := []models.TerritoryID{origin}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range adjacency[current] {
			if _, seen := depth[next]; !seen {
				depth[next] = depth[current] + 1
				queue = append(queue, next)
			}
			if depth[next] == depth[current]+1 {
				paths[next] += paths[current]
			}
		}
	}
	return depth[target] == distance && paths[target] == 1
}

// demoPlayerNoble is the index of the n-th noble of playerID in state order.
func demoPlayerNoble(state *models.GameState, playerID models.PlayerID, n int) (int, error) {
	owned := ownedNobles(state, playerID)
	if len(owned) <= n {
		return 0, fmt.Errorf("the base game lacks noble #%d of %s", n+1, playerID)
	}
	return owned[n], nil
}

// forgeOccupation is the spring game with a barony of P1 on a chain
// capital-vacant cell-village whose village (level 2) holds 3 R of stock and
// is occupied by a P2 army with a P2 noble: the occupant eats the stock and
// earns the occupation income, the rent of the village is lost to P1. The
// cells are picked on the map: the P1 capital, a free cell next to it, then a
// vacant village (or bare cell) next to that one.
func forgeOccupation(state *models.GameState) error {
	capital := playerCapitalTerritory(state, "P1")
	p1 := ownedNobles(state, "P1")
	if len(p1) == 0 || capital == "" {
		return fmt.Errorf("the base game lacks a P1 noble or its capital")
	}
	line, err := demoFindChain(state, models.ReachAttack, "occupation", "P1 capital, free cell, vacant village", 3, func(chain []models.TerritoryID) bool {
		last := chain[len(chain)-1]
		switch len(chain) {
		case 1:
			return last == capital
		case 2:
			return demoSpareBare(state, last)
		}
		return demoSpareVillage(state, last)
	})
	if err != nil {
		return err
	}
	for _, cell := range line[1:] {
		demoClearTerritory(state, cell)
	}
	village := line[2]
	holder := state.Nobles[p1[0]].ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "ZO1", Title: models.FiefTitleBarony, CapitalTerritoryID: capital,
		Territories: line, OwnerID: "P1", HolderNobleID: &holder,
	})
	demoEnsureVillage(state, "ZO1V", 2, village)
	occupant, err := demoPlayerNoble(state, "P2", 0)
	if err != nil {
		return err
	}
	demoPlaceArmy(state, "ZO", "P2", village, 2)
	state.Nobles[occupant].LocationID = village
	villageState := state.TerritoryStates[village]
	villageState.Resources = 3
	state.TerritoryStates[village] = villageState
	fmt.Printf("demo occupation: P2 army and noble %s on %s (3 R) in the barony %v of P1\n", state.Nobles[occupant].Code, village, line)
	return nil
}

// forgeGridCut is the spring game with a marquisate of P1 laid along five
// cells of a chain starting at its capital (castle, supply depot, village,
// mill, village): a P2 army on the third splits its grid in two. A P1 army two
// cells beyond the last one reaches only that side; the stock on the capital
// is within the range of the whole grid but cut. The mill feeds the last
// village, and a pending transfer of the capital army to an uncontrolled
// village three steps away by another route crosses a P3 army on the way.
// Every cell is picked on the map.
func forgeGridCut(state *models.GameState) error {
	capital := playerCapitalTerritory(state, "P1")
	p1 := ownedNobles(state, "P1")
	if len(p1) == 0 || capital == "" {
		return fmt.Errorf("the base game lacks a P1 noble or its capital")
	}
	adjacency := demoAdjacency(state, models.ReachSupport)
	// The transfer route is the only shortest path from the capital to its
	// destination and shares no cell with the grid, so that the interception is
	// the only crossing: it is looked for for each candidate grid.
	var route []models.TerritoryID
	findRoute := func(line []models.TerritoryID) bool {
		found, err := demoFindChain(state, models.ReachSupport, "grid-cut", "route", 4, func(chain []models.TerritoryID) bool {
			last := chain[len(chain)-1]
			if len(chain) == 1 {
				return last == capital
			}
			if slices.Contains(line, last) {
				return false
			}
			switch len(chain) {
			case 2:
				return demoSpare(state, last)
			case 3:
				return demoSpareBare(state, last)
			}
			return demoSpareVillage(state, last) && demoUniqueShortestPath(adjacency, capital, last, 3)
		})
		route = found
		return err == nil
	}
	line, err := demoFindChain(state, models.ReachSupport, "grid-cut", "P1 capital then six spare cells (villages allowed on the third and fifth), and a transfer route of three steps apart from them to a spare village", 7, func(chain []models.TerritoryID) bool {
		last := chain[len(chain)-1]
		switch len(chain) {
		case 1:
			return last == capital
		case 3, 5:
			return demoSpareVillage(state, last)
		case 7:
			return demoSpareBare(state, last) && findRoute(chain)
		}
		return demoSpareBare(state, last)
	})
	if err != nil {
		return err
	}
	nobleIndex := p1[0]
	state.Nobles[nobleIndex].LocationID = capital
	holder := state.Nobles[nobleIndex].ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "ZG1", Title: models.FiefTitleMarquisate, CapitalTerritoryID: capital,
		Territories: line[:5], OwnerID: "P1", HolderNobleID: &holder,
	})
	for _, cell := range append(slices.Clone(line[1:]), route[1:]...) {
		demoClearTerritory(state, cell)
	}
	demoBuild(state, "ZG1D", models.InfraTypeSupplyDepot, 1, line[1])
	demoEnsureVillage(state, "ZG1A", 1, line[2])
	demoBuild(state, "ZG1M", models.InfraTypeMill, 2, line[3])
	demoEnsureVillage(state, "ZG1B", 1, line[4])
	demoEnsureVillage(state, "ZG1C", 1, route[3])

	demoPlaceArmy(state, "ZG", "P2", line[2], 2)
	demoPlaceArmy(state, "ZG", "P1", line[6], 4)
	demoPlaceArmy(state, "ZG", "P3", route[2], 1)
	for territoryID, stock := range map[models.TerritoryID]int{capital: 4, line[4]: 3} {
		territoryState := state.TerritoryStates[territoryID]
		territoryState.Resources = stock
		state.TerritoryStates[territoryID] = territoryState
	}

	// The capital army carries a transfer to the village; the stock is on its own cell.
	senderID := state.TerritoryStates[capital].Army
	if senderID == nil {
		return fmt.Errorf("the base game lacks a P1 army on its capital")
	}
	chainID := models.ChainID(fmt.Sprintf("ZGC%d", state.NextChainID))
	state.NextChainID++
	state.Chains = append(state.Chains, models.Chain{
		ID: chainID, NobleID: holder, ArmyID: *senderID, EmittedTurn: state.Turn,
		Orders: []models.Order{{
			ID: "o1", Type: models.OrderTypeTransfer, ArmyID: *senderID, PositionID: capital,
			TargetIDs: []models.TerritoryID{route[3]}, Amount: 2,
			Liaison: models.LiaisonModeSingle,
		}},
	})
	for index := range state.Armies {
		if state.Armies[index].ID == *senderID {
			state.Armies[index].ChainID = &chainID
		}
	}
	fmt.Printf("demo grid-cut: P2 army on %s splits the marquisate %v; P1 army on %s; transfer %s -> %s crosses P3 on %s\n", line[2], line[:5], line[6], capital, route[3], route[2])
	return nil
}

// demoSideCell is the first cell next to one of anchors, in the order of
// anchors then by id, that is off the chain, free (no controller, army or
// infrastructure) and accepted by fits; "" when there is none.
func demoSideCell(state *models.GameState, adjacency map[models.TerritoryID][]models.TerritoryID, chain, anchors []models.TerritoryID, fits func(cell models.TerritoryID) bool) models.TerritoryID {
	for _, anchor := range anchors {
		for _, cell := range adjacency[anchor] {
			if !slices.Contains(chain, cell) && isFreeTerritory(state, cell) && fits(cell) {
				return cell
			}
		}
	}
	return ""
}

// forgeGridWide is the spring game with a duchy and a county of P1 along
// fifteen cells of a chain from its capital, then a marquisate of P2 that
// continues it: ten cells of P1 (castle, supply depot, village, mill,
// village, castle; castle, village, mill, bare cell) and five of P2, so that
// the last node of P1 touches the first of P2. A P2 army with a noble stands
// on the first village of P1 (it cuts the grid), a P1 army without noble on a
// village of the marquisate (it cuts the grid of P2). Three P1 armies show
// the three supply lines: well fed next to the county, short of rations on an
// isolated village (a grid of one node, out of the range of the others) and
// without need on plain terrain. A bad harvest strikes the region of the
// hungry army. Every cell is picked on the map.
func forgeGridWide(state *models.GameState) error {
	capital := playerCapitalTerritory(state, "P1")
	if capital == "" {
		return fmt.Errorf("the base game lacks a P1 capital")
	}
	dukeIndex, err := demoPlayerNoble(state, "P1", 0)
	if err != nil {
		return err
	}
	countIndex, err := demoPlayerNoble(state, "P1", 1)
	if err != nil {
		return err
	}
	cutterIndex, err := demoPlayerNoble(state, "P2", 0)
	if err != nil {
		return err
	}
	marquisIndex, err := demoPlayerNoble(state, "P2", 1)
	if err != nil {
		return err
	}
	// Cells of the chain: 0 capital; 1 supply depot; 2 village; 3 mill; 4
	// village; 5 castle (duchy); 6 castle; 7 village; 8 mill; 9 bare (county);
	// 10 castle; 11 village; 12 to 14 bare (marquisate).
	chain, err := demoFindChain(state, models.ReachSupport, "grid-wide", "P1 capital then fourteen spare cells", 15, func(chain []models.TerritoryID) bool {
		return len(chain) == 1 && chain[0] == capital || len(chain) > 1 && demoSpare(state, chain[len(chain)-1])
	})
	if err != nil {
		return err
	}
	for _, cell := range chain[1:] {
		demoClearTerritory(state, cell)
		demoClearInfrastructure(state, cell)
	}
	demoBuild(state, "ZW1D", models.InfraTypeSupplyDepot, 1, chain[1])
	demoBuild(state, "ZW1A", models.InfraTypeVillage, 1, chain[2])
	demoBuild(state, "ZW1M", models.InfraTypeMill, 2, chain[3])
	demoBuild(state, "ZW1B", models.InfraTypeVillage, 2, chain[4])
	demoBuild(state, "ZW1C", models.InfraTypeCastle, 1, chain[5])
	demoBuild(state, "ZW2C", models.InfraTypeCastle, 1, chain[6])
	demoBuild(state, "ZW2A", models.InfraTypeVillage, 3, chain[7])
	demoBuild(state, "ZW2M", models.InfraTypeMill, 1, chain[8])
	demoBuild(state, "ZW3C", models.InfraTypeCastle, 1, chain[10])
	demoBuild(state, "ZW3A", models.InfraTypeVillage, 2, chain[11])
	duke, count, marquis := state.Nobles[dukeIndex].ID, state.Nobles[countIndex].ID, state.Nobles[marquisIndex].ID
	state.Fiefs = append(state.Fiefs,
		models.Fief{ID: "ZW1", Title: models.FiefTitleDuchy, CapitalTerritoryID: capital, Territories: chain[:6], OwnerID: "P1", HolderNobleID: &duke},
		models.Fief{ID: "ZW2", Title: models.FiefTitleCounty, CapitalTerritoryID: chain[6], Territories: chain[6:10], OwnerID: "P1", HolderNobleID: &count},
		models.Fief{ID: "ZW3", Title: models.FiefTitleMarquisate, CapitalTerritoryID: chain[10], Territories: chain[10:], OwnerID: "P2", HolderNobleID: &marquis},
	)
	state.Nobles[dukeIndex].LocationID = capital
	state.Nobles[countIndex].LocationID = chain[6]
	state.Nobles[marquisIndex].LocationID = chain[10]
	state.Nobles[cutterIndex].LocationID = chain[2]
	for cell, stock := range map[models.TerritoryID]int{capital: 3, chain[1]: 1, chain[6]: 4, chain[7]: 2, chain[11]: 3} {
		territoryState := state.TerritoryStates[cell]
		territoryState.Resources = stock
		state.TerritoryStates[cell] = territoryState
	}
	demoPlaceArmy(state, "ZWC", "P2", chain[2], 2)
	demoPlaceArmy(state, "ZWO", "P1", chain[11], 2)

	adjacency := demoAdjacency(state, models.ReachSupport)
	terrains := make(map[models.TerritoryID]models.Terrain, len(state.Territories))
	for _, territory := range state.Territories {
		terrains[territory.ID] = territory.Terrain
	}
	regionOf := func(cell models.TerritoryID) models.TerritoryID {
		for _, region := range state.Regions {
			if containsTerritory(region.Territories, cell) {
				return region.Seed
			}
		}
		return ""
	}
	// An isolated village: the first free village (or bare cell) of the map, in
	// id order, out of the supply range of the chain (four steps or more). A P1
	// army holds it and no stock of the grids is in its reach: it is the hungry
	// one.
	depth := map[models.TerritoryID]int{}
	queue := slices.Clone(chain)
	for _, cell := range chain {
		depth[cell] = 0
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range adjacency[current] {
			if _, seen := depth[next]; !seen {
				depth[next] = depth[current] + 1
				queue = append(queue, next)
			}
		}
	}
	isolated := models.TerritoryID("")
	for _, territory := range state.Territories {
		cell := territory.ID
		if depth[cell] >= 4 && demoSpareVillage(state, cell) && demoVacant(state, cell) && (isolated == "" || cell < isolated) {
			isolated = cell
		}
	}
	if isolated == "" {
		return fmt.Errorf("demo grid-wide: no free village four steps or more from the chain")
	}
	demoEnsureVillage(state, "ZW4A", 2, isolated)

	var taken []models.TerritoryID
	side := func(role string, anchors []models.TerritoryID, fits func(cell models.TerritoryID) bool) (models.TerritoryID, error) {
		cell := demoSideCell(state, adjacency, chain, anchors, func(cell models.TerritoryID) bool { return !slices.Contains(taken, cell) && fits(cell) })
		if cell == "" {
			return "", fmt.Errorf("demo grid-wide: no free cell for the %s army next to %v", role, anchors)
		}
		taken = append(taken, cell)
		return cell, nil
	}
	fedCell, err := side("fed", chain[7:10], func(models.TerritoryID) bool { return true })
	if err != nil {
		return err
	}
	// The army without need stands on terrain that feeds one troop (plain
	// first); the bad harvest strikes the region of the hungry army, or the
	// first region that holds neither of the two other armies.
	freeAnchors := slices.Concat(chain[6:10], chain[:6])
	freeCell, err := side("no-need", freeAnchors, func(cell models.TerritoryID) bool { return terrains[cell] == models.TerrainPlain })
	if err != nil {
		if freeCell, err = side("no-need", freeAnchors, func(cell models.TerritoryID) bool { return terrains[cell] != models.TerrainMountain }); err != nil {
			return err
		}
	}
	famine := regionOf(isolated)
	if famine == regionOf(fedCell) || famine == regionOf(freeCell) {
		famine = ""
		for _, region := range state.Regions {
			if region.Seed != regionOf(fedCell) && region.Seed != regionOf(freeCell) {
				famine = region.Seed
				break
			}
		}
	}
	if famine == "" {
		return fmt.Errorf("demo grid-wide: the map has no region for the bad harvest")
	}
	demoPlaceArmy(state, "ZWF", "P1", fedCell, 4)
	demoPlaceArmy(state, "ZWH", "P1", isolated, 5)
	demoPlaceArmy(state, "ZWN", "P1", freeCell, 1)

	year := state.Year()
	state.Auguries[year] = models.YearAugury{
		Year:       year,
		Capacities: map[models.Season]int{models.SeasonSpring: 1, models.SeasonSummer: 1, models.SeasonAutumn: 1},
		Calamities: []models.Calamity{{CardID: "ZWF", Kind: models.CardKindFamine, Year: year, Season: state.Season, RegionSeed: famine}},
	}
	if state.SpecialDeck != nil {
		state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "ZWF", Kind: models.CardKindFamine})
	}
	engine.SeedRegionEffects(state)
	fmt.Printf("demo grid-wide: duchy %v, county %v of P1, marquisate %v of P2; P2 army on %s, P1 army on %s; armies fed %s, short %s (isolated village), without need %s; bad harvest on region %s\n", chain[:6], chain[6:10], chain[10:], chain[2], chain[11], fedCell, isolated, freeCell, famine)
	return nil
}

// forgeWinterGrid is the winter scenario with a marquisate of P1 along five
// cells of a chain from its capital (capital castle 12 R, supply depot 5 R,
// village 6 R, mill 4 R, castle 5 R), a P2 army on the mill, which cuts the last
// castle off the capital, and an isolated P1 village (16 R) beyond supply_range,
// a grid of its own, with a free P1 noble on it. Every cell is picked on the map.
func forgeWinterGrid(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	capital := playerCapitalTerritory(state, "P1")
	if capital == "" {
		return fmt.Errorf("the base game lacks a P1 capital")
	}
	holderIndex, err := demoPlayerNoble(state, "P1", 0)
	if err != nil {
		return err
	}
	chain, err := demoFindChain(state, models.ReachSupport, "winter-grid", "P1 capital then four spare cells", 5, func(chain []models.TerritoryID) bool {
		return len(chain) == 1 && chain[0] == capital || len(chain) > 1 && demoSpare(state, chain[len(chain)-1])
	})
	if err != nil {
		return err
	}
	for _, cell := range chain[1:] {
		demoClearTerritory(state, cell)
		demoClearInfrastructure(state, cell)
	}
	demoBuild(state, "ZY1D", models.InfraTypeSupplyDepot, 1, chain[1])
	demoBuild(state, "ZY1A", models.InfraTypeVillage, 2, chain[2])
	demoBuild(state, "ZY1M", models.InfraTypeMill, 2, chain[3])
	demoBuild(state, "ZY1C", models.InfraTypeCastle, 1, chain[4])
	holder := state.Nobles[holderIndex].ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "ZY1", Title: models.FiefTitleMarquisate, CapitalTerritoryID: capital,
		Territories: chain, OwnerID: "P1", HolderNobleID: &holder,
	})
	demoPlaceArmy(state, "ZYC", "P2", chain[3], 2)

	// An isolated village: the first free village (or bare cell) of the map, in
	// id order, out of the supply range of the chain (four steps or more), held
	// by a P1 army.
	adjacency := demoAdjacency(state, models.ReachSupport)
	depth := map[models.TerritoryID]int{}
	queue := slices.Clone(chain)
	for _, cell := range chain {
		depth[cell] = 0
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		for _, next := range adjacency[current] {
			if _, seen := depth[next]; !seen {
				depth[next] = depth[current] + 1
				queue = append(queue, next)
			}
		}
	}
	isolated := models.TerritoryID("")
	for _, territory := range state.Territories {
		cell := territory.ID
		if depth[cell] >= 4 && demoSpareVillage(state, cell) && demoVacant(state, cell) && (isolated == "" || cell < isolated) {
			isolated = cell
		}
	}
	if isolated == "" {
		return fmt.Errorf("demo winter-grid: no free village four steps or more from the chain")
	}
	demoEnsureVillage(state, "ZY2A", 2, isolated)
	demoPlaceArmy(state, "ZYI", "P1", isolated, 1)
	if err := demoMoveNoble(state, "ZAS", isolated); err != nil {
		return err
	}

	for cell, stock := range map[models.TerritoryID]int{capital: 12, chain[1]: 5, chain[2]: 6, chain[3]: 4, chain[4]: 5, isolated: 16} {
		territoryState := state.TerritoryStates[cell]
		territoryState.Resources = stock
		state.TerritoryStates[cell] = territoryState
	}
	fmt.Printf("demo winter-grid: P1 marquisate %v (capital castle 12 R, depot %s 5 R, village %s 6 R, mill %s 4 R under a P2 army, castle %s 5 R cut off); isolated village %s 16 R with a P1 noble; try `C C %s` (paid by the capital's grid), then `R T %s` and `C C %s` (paid by the stock of %s alone)\n", chain, chain[1], chain[2], chain[3], chain[4], isolated, chain[2], isolated, isolated, isolated)
	return nil
}

// forgeVillages gives the map's villages every level from 0 to 3, in state
// order, to check how levels and ruins are drawn and described.
func forgeVillages(state *models.GameState) error {
	state.Season = models.SeasonSpring
	next := 0
	for index := range state.Infrastructures {
		if state.Infrastructures[index].Type != models.InfraTypeVillage {
			continue
		}
		level := next % 4
		state.Infrastructures[index].Level = level
		fmt.Printf("demo villages: village on %s at level %d\n", state.Infrastructures[index].TerritoryID, level)
		next++
	}
	if next == 0 {
		return fmt.Errorf("the base game has no village")
	}
	return nil
}

// forgePillage turns the annexation scenario into a spring turn where pillage
// can be tried on every kind of infrastructure: P1's fief capital, a mill, a
// village and a fortified village each under a P1 army, plus a ruined castle
// and a level-0 village to check that a ruin cannot be pillaged.
func forgePillage(state *models.GameState) error {
	if err := forgeAnnexation(state); err != nil {
		return err
	}
	state.Season = models.SeasonSpring
	state.Turn = 1
	capitalID := playerCapitalTerritory(state, "P1")
	p1 := ownedNobles(state, "P1")
	if len(p1) < 2 {
		return fmt.Errorf("the base game lacks P1 nobles")
	}
	nobleIDs := []models.NobleID{state.Nobles[p1[1]].ID, "N900"}
	outposts := []models.Infrastructure{
		{ID: "ZPM", Type: models.InfraTypeMill, Level: 2},
		{ID: "ZPV", Type: models.InfraTypeVillage, Level: 1},
		{ID: "ZPF", Type: models.InfraTypeVillage, Level: 1, Fortified: true},
	}
	index := 0
	for _, army := range state.Armies {
		if army.OwnerID != "P1" || index >= len(outposts) || army.TerritoryID == capitalID {
			continue
		}
		if len(army.ID) < 2 || army.ID[:2] != "ZX" {
			continue
		}
		outpost := outposts[index]
		outpost.TerritoryID = army.TerritoryID
		// The scenario replaces whatever the map already put there.
		state.Infrastructures = slices.DeleteFunc(state.Infrastructures, func(existing models.Infrastructure) bool {
			return existing.TerritoryID == army.TerritoryID
		})
		state.Infrastructures = append(state.Infrastructures, outpost)
		territoryState := state.TerritoryStates[army.TerritoryID]
		infrastructureID := outpost.ID
		territoryState.Infrastructures = &infrastructureID
		state.TerritoryStates[army.TerritoryID] = territoryState
		if index < len(nobleIDs) {
			for noble := range state.Nobles {
				if state.Nobles[noble].ID == nobleIDs[index] {
					state.Nobles[noble].LocationID = army.TerritoryID
				}
			}
		}
		fmt.Printf("demo pillage: %s (%s) under army %s on %s\n", outpost.ID, outpost.Type, army.ID, army.TerritoryID)
		index++
	}
	ruins := []models.Infrastructure{
		{ID: "ZPR", Type: models.InfraTypeCastle, Level: 1, Ruined: true},
		{ID: "ZPZ", Type: models.InfraTypeVillage, Level: 0},
	}
	placed := 0
	for _, territory := range state.Territories {
		if placed >= len(ruins) {
			break
		}
		if !isFreeTerritory(state, territory.ID) || state.TerritoryStates[territory.ID].Infrastructures != nil {
			continue
		}
		ruin := ruins[placed]
		ruin.TerritoryID = territory.ID
		state.Infrastructures = append(state.Infrastructures, ruin)
		territoryState := state.TerritoryStates[territory.ID]
		infrastructureID := ruin.ID
		territoryState.Infrastructures = &infrastructureID
		state.TerritoryStates[territory.ID] = territoryState
		fmt.Printf("demo pillage: ruin %s (%s) on %s\n", ruin.ID, ruin.Type, territory.ID)
		placed++
	}
	if index < len(outposts) || placed < len(ruins) {
		return fmt.Errorf("not enough room: %d outposts, %d ruins placed", index, placed)
	}
	return nil
}

// playerCapitalTerritory is the territory of playerID's capital castle, empty
// when the player has none.
func playerCapitalTerritory(state *models.GameState, playerID models.PlayerID) models.TerritoryID {
	for _, player := range state.Players {
		if player.ID != playerID || player.CapitalCastleID == nil {
			continue
		}
		for _, infrastructure := range state.Infrastructures {
			if infrastructure.ID == *player.CapitalCastleID {
				return infrastructure.TerritoryID
			}
		}
	}
	return ""
}

// isNeighbor reports whether otherID is adjacent to territoryID.
func isNeighbor(state *models.GameState, territoryID, otherID models.TerritoryID) bool {
	for _, territory := range state.Territories {
		if territory.ID == territoryID {
			return containsTerritory(territory.Neighbors(models.ReachAttack), otherID)
		}
	}
	return false
}

// isFreeTerritory reports whether territoryID has no controller, no army and
// no infrastructure.
func isFreeTerritory(state *models.GameState, territoryID models.TerritoryID) bool {
	territoryState := state.TerritoryStates[territoryID]
	_, controlled := state.TerritoryController(territoryID)
	return !controlled && territoryState.Army == nil && territoryState.Infrastructures == nil
}

// freeNeighbor is the first territory next to territoryID, other than
// excluded, with no controller, no army and no infrastructure.
func freeNeighbor(state *models.GameState, territoryID models.TerritoryID, excluded ...models.TerritoryID) models.TerritoryID {
	for _, territory := range state.Territories {
		if territory.ID != territoryID {
			continue
		}
		for _, id := range territory.Neighbors(models.ReachAttack) {
			if !containsTerritory(excluded, id) && isFreeTerritory(state, id) {
				return id
			}
		}
	}
	return ""
}

// forgeProduction is the action scenario with mills added where each house
// keeps an army on a bare territory, so the production report lists mill
// harvests for several houses and regions.
func forgeProduction(state *models.GameState) error {
	if err := forgeAction(state); err != nil {
		return err
	}
	perHouse := map[models.PlayerID]int{}
	for _, army := range state.Armies {
		if perHouse[army.OwnerID] >= 2 {
			continue
		}
		territoryState := state.TerritoryStates[army.TerritoryID]
		if territoryState.Infrastructures != nil {
			continue
		}
		perHouse[army.OwnerID]++
		id := models.InfraID(fmt.Sprintf("ZP%s%d", army.OwnerID, perHouse[army.OwnerID]))
		state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: id, Type: models.InfraTypeMill, Level: 3 - perHouse[army.OwnerID], TerritoryID: army.TerritoryID})
		territoryState.Infrastructures = &id
		state.TerritoryStates[army.TerritoryID] = territoryState
		fmt.Printf("demo production: level-%d mill of %s on %s\n", 3-perHouse[army.OwnerID], army.OwnerID, army.TerritoryID)
	}
	return forgeLargeFief(state)
}

// forgeLargeFief gives P1 a six-territory duchy around its capital (grown
// over its own and free territories) and sends two six-troop armies to
// free territories next to it, away from any supply source, so the supply
// report shows rations coming from another territory and armies short of food.
func forgeLargeFief(state *models.GameState) error {
	capitalID := playerCapitalTerritory(state, "P1")
	p1 := ownedNobles(state, "P1")
	if capitalID == "" || len(p1) == 0 {
		return fmt.Errorf("P1 has no capital or noble")
	}
	adjacencies := make(map[models.TerritoryID][]models.TerritoryID, len(state.Territories))
	for _, territory := range state.Territories {
		adjacencies[territory.ID] = territory.Neighbors(models.ReachAttack)
	}
	inFief := make(map[models.TerritoryID]bool)
	for _, fief := range state.Fiefs {
		for _, id := range fief.Territories {
			inFief[id] = true
		}
	}
	usable := func(id models.TerritoryID) bool {
		if inFief[id] {
			return false
		}
		owner, controlled := state.TerritoryController(id)
		return !controlled || owner == "P1"
	}
	members := []models.TerritoryID{capitalID}
	for index := 0; index < len(members) && len(members) < 6; index++ {
		for _, id := range adjacencies[members[index]] {
			if len(members) < 6 && !containsTerritory(members, id) && usable(id) {
				members = append(members, id)
			}
		}
	}
	if len(members) < 6 {
		return fmt.Errorf("no room for a duchy around %s", capitalID)
	}
	holder := state.Nobles[p1[0]].ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "ZD1", Title: models.FiefTitleDuchy, CapitalTerritoryID: capitalID,
		Territories: members, OwnerID: "P1", HolderNobleID: &holder,
	})
	// Villages of several levels: the map's own cycle through 1 to 3, plus new
	// ones on the bare members of the duchy, so income lines show mixed levels.
	next := 0
	for index := range state.Infrastructures {
		if state.Infrastructures[index].Type == models.InfraTypeVillage {
			state.Infrastructures[index].Level = 1 + next%3
			next++
		}
	}
	levels := []int{3, 2, 1, 3}
	added := 0
	for _, member := range members {
		territoryState := state.TerritoryStates[member]
		if added == len(levels) || territoryState.Infrastructures != nil {
			continue
		}
		id := models.InfraID(fmt.Sprintf("ZV%d", added+1))
		state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: id, Type: models.InfraTypeVillage, Level: levels[added], TerritoryID: member})
		territoryState.Infrastructures = &id
		state.TerritoryStates[member] = territoryState
		added++
	}
	placed := 0
	for _, member := range members {
		for _, id := range adjacencies[member] {
			if placed == 2 || containsTerritory(members, id) || !isFreeTerritory(state, id) {
				continue
			}
			armyID := models.ArmyID(fmt.Sprintf("ZH%d", placed+1))
			state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P1", TerritoryID: id, Size: 6})
			territoryState := state.TerritoryStates[id]
			territoryState.Army = &armyID
			state.TerritoryStates[id] = territoryState
			placed++
		}
	}
	state.NextArmyID += placed
	fmt.Printf("demo production: P1 duchy %v, %d hungry armies next to it\n", members, placed)
	return nil
}

func forgeHarvest(state *models.GameState) error {
	capital := playerCapitalTerritory(state, "P1")
	var seed models.TerritoryID
	for _, region := range state.Regions {
		if containsTerritory(region.Territories, capital) {
			seed = region.Seed
		}
	}
	if seed == "" {
		return fmt.Errorf("P1's capital %q is in no region", capital)
	}
	year := state.Year()
	state.Auguries[year] = models.YearAugury{
		Year:       year,
		Capacities: map[models.Season]int{models.SeasonSpring: 1, models.SeasonSummer: 1, models.SeasonAutumn: 1},
		Calamities: []models.Calamity{
			{CardID: "ZF1", Kind: models.CardKindFamine, Year: year, Season: state.Season, RegionSeed: seed},
		},
	}
	if state.SpecialDeck != nil {
		state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, models.SpecialCard{ID: "ZF1", Kind: models.CardKindFamine})
	}
	giveSpecialCards(state, "P1", models.CardKindFairWeather, models.CardKindFairWeather, models.CardKindAbundantHarvest, models.CardKindAbundantHarvest)
	engine.SeedRegionEffects(state)
	fmt.Printf("demo harvest: bad harvest on region %s this season\n", seed)
	return nil
}

func forgeAction(state *models.GameState) error {
	if len(state.Regions) < 3 {
		return fmt.Errorf("the base game lacks regions")
	}
	year := state.Year()
	state.Auguries[year] = models.YearAugury{
		Year:       year,
		Capacities: map[models.Season]int{models.SeasonSpring: 1, models.SeasonSummer: 1, models.SeasonAutumn: 1},
		Calamities: []models.Calamity{
			{CardID: "ZF1", Kind: models.CardKindFamine, Year: year, Season: models.SeasonSpring, RegionSeed: state.Regions[0].Seed},
			{CardID: "ZB1", Kind: models.CardKindBadWeather, Year: year, Season: models.SeasonSummer, RegionSeed: state.Regions[1].Seed, Ritual: true},
			{CardID: "ZB2", Kind: models.CardKindBadWeather, Year: year, Season: models.SeasonAutumn, RegionSeed: state.Regions[2].Seed},
		},
	}
	if state.SpecialDeck != nil {
		for _, card := range []models.SpecialCard{
			{ID: "ZF1", Kind: models.CardKindFamine},
			{ID: "ZB1", Kind: models.CardKindBadWeather},
			{ID: "ZB2", Kind: models.CardKindBadWeather},
		} {
			state.SpecialDeck.Cards = append(state.SpecialDeck.Cards, card)
		}
	}
	giveSpecialCards(state, "P1", models.CardKindFairWeather, models.CardKindAbundantHarvest, models.CardKindRevolt, models.CardKindReinforcement)
	engine.SeedRegionEffects(state)
	return nil
}

// forgeHand is the action scenario with a legal hand for P1: a Fair Weather
// card and a noble card, two of the three places of the hand.
func forgeHand(state *models.GameState) error {
	if err := forgeAction(state); err != nil {
		return err
	}
	if state.SpecialDeck == nil || state.NobleDeck == nil {
		return fmt.Errorf("the base game lacks decks")
	}
	state.SpecialDeck.DrawPile = append(state.SpecialDeck.DrawPile, state.SpecialDeck.Hands["P1"]...)
	state.SpecialDeck.Hands["P1"] = nil
	giveSpecialCards(state, "P1", models.CardKindFairWeather)
	giveNobleCards(state, "P1", models.NobleCard{Kind: models.NobleCardKindNoble, Code: "ZZA", Name: "Alix", Sex: models.SexFemale})
	return nil
}

// forgeAppeasement sets up the revolt appeasement cases (specs/religieux.md):
// P1's first noble is the bishop of the region it stands in, its second noble
// a cardinal (and bishop of another region), and a new abbess stands beside
// the cardinal. Rebel armies wait in four places: 2 troops and 1 troop in the
// bishop's region, 3 troops in the cardinal's, 1 troop in a region where P1 has
// no cleric. The orders to try, with the noble codes printed by the game:
//
//	P AG <bishop> <rebels in his region>      free rite, may kill
//	P AP <bishop> <rebels in his region>      paid, 2^size R
//	P AP <bishop> <rebels elsewhere>          rejected: not his bishopric
//	P AP <cardinal> <rebels anywhere>         paid, anywhere
//	P AG <abbess> <rebels where she stands>   the only way open to her
func forgeAppeasement(state *models.GameState) error {
	p1 := ownedNobles(state, "P1")
	if len(p1) < 2 || len(state.Regions) < 3 {
		return fmt.Errorf("the base game lacks nobles or regions")
	}
	regionOf := func(territoryID models.TerritoryID) int {
		for index, region := range state.Regions {
			for _, id := range region.Territories {
				if id == territoryID {
					return index
				}
			}
		}
		return -1
	}
	bishop, cardinal := state.Nobles[p1[0]], state.Nobles[p1[1]]
	bishopRegion, cardinalRegion := regionOf(bishop.LocationID), regionOf(cardinal.LocationID)
	if bishopRegion < 0 || cardinalRegion < 0 {
		return fmt.Errorf("a noble stands outside every region")
	}
	if cardinalRegion == bishopRegion {
		// Their own bishoprics must differ: the cardinal takes the next region.
		cardinalRegion = (bishopRegion + 1) % len(state.Regions)
	}
	state.Bishops = []models.Bishop{
		{Region: state.Regions[bishopRegion].ID, Noble: bishop.ID},
		{Region: state.Regions[cardinalRegion].ID, Noble: cardinal.ID},
	}
	state.Cardinals = []models.NobleID{cardinal.ID}
	state.Nobles = append(state.Nobles, models.Noble{
		ID: "N901", Code: "ZAB", Name: "Aliénor", Sex: models.SexFemale, OwnerID: "P1",
		LocationID: cardinal.LocationID, Status: models.NobleStatusFree,
		Dignities: []models.Dignity{models.DignityAbbess}, AbbeyRegion: state.Regions[cardinalRegion].Seed,
	})
	occupied := make(map[models.TerritoryID]bool)
	for _, army := range state.Armies {
		occupied[army.TerritoryID] = true
	}
	freeIn := func(region int) (models.TerritoryID, bool) {
		for _, id := range state.Regions[region].Territories {
			if !occupied[id] {
				occupied[id] = true
				return id, true
			}
		}
		return "", false
	}
	other := 0
	for other == bishopRegion || other == cardinalRegion {
		other++
	}
	next := 1
	for _, rebel := range []struct {
		region int
		size   int
	}{{bishopRegion, 2}, {bishopRegion, 1}, {cardinalRegion, 3}, {other, 1}} {
		territoryID, found := freeIn(rebel.region)
		if !found {
			return fmt.Errorf("region %d has no free territory for a rebel army", rebel.region)
		}
		armyID := models.ArmyID(fmt.Sprintf("ZR%d", next))
		next++
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: models.NeutralPlayerID, TerritoryID: territoryID, Size: rebel.size})
		territoryState := state.TerritoryStates[territoryID]
		territoryState.Army = &armyID
		state.TerritoryStates[territoryID] = territoryState
		fmt.Printf("demo appeasement: %d rebel troops at %s (region %s)\n", rebel.size, territoryID, state.Regions[rebel.region].Seed)
	}
	state.NextArmyID += len(state.Armies)
	for territoryID, territoryState := range state.TerritoryStates {
		if owner, controlled := state.TerritoryController(territoryID); controlled && owner == "P1" && territoryState.Infrastructures != nil {
			territoryState.Resources = 40
			state.TerritoryStates[territoryID] = territoryState
		}
	}
	fmt.Printf("demo appeasement: bishop %s (region %s), cardinal %s (bishop of %s), abbess ZAB stands at %s\n",
		bishop.Code, state.Regions[bishopRegion].Seed, cardinal.Code, state.Regions[cardinalRegion].Seed, cardinal.LocationID)
	return nil
}

// forgeTithe reuses the appeasement clerics (a bishop and a cardinal of P1),
// hands P1 two Tax cards and makes the bishop also the baron of a fief whose
// capital is the seed of his own bishopric, so the same territory can be taxed
// as a fief (seigneurial tax) or as a bishopric (tithe). The orders to try:
//
//	P TX <bishop> <seed>     seigneurial tax on his fief
//	P DI <bishop> <seed>     tithe on his bishopric
//	P DI <cardinal> <seed>   tithe on any bishopric
func forgeTithe(state *models.GameState) error {
	if err := forgeAppeasement(state); err != nil {
		return err
	}
	giveSpecialCards(state, "P1", models.CardKindSeigneurialTax, models.CardKindSeigneurialTax)
	p1 := ownedNobles(state, "P1")
	bishop := state.Nobles[p1[0]]
	region, found := state.RegionOfTerritory(bishop.LocationID)
	if !found {
		return fmt.Errorf("the bishop stands outside every region")
	}
	// The fief reaches out of the bishopric first, which leaves its territories
	// to the mills of the other houses; the two free territories of the
	// bishopric that those mills take are never given to the fief.
	var reserved []models.TerritoryID
	for _, id := range region.Territories {
		if id != region.Seed && len(reserved) < 2 && isFreeTerritory(state, id) {
			reserved = append(reserved, id)
		}
	}
	territories := []models.TerritoryID{region.Seed}
	for _, outside := range []bool{true, false} {
		for index := 0; index < len(territories) && len(territories) < models.FiefMinTerritories; index++ {
			for _, territory := range state.Territories {
				if len(territories) < models.FiefMinTerritories && !containsTerritory(territories, territory.ID) &&
					containsTerritory(territory.Neighbors(models.ReachAttack), territories[index]) &&
					containsTerritory(region.Territories, territory.ID) != outside && !containsTerritory(reserved, territory.ID) {
					territories = append(territories, territory.ID)
				}
			}
		}
	}
	if len(territories) < models.FiefMinTerritories {
		return fmt.Errorf("the bishopric seed %s has too few neighbors for a fief", region.Seed)
	}
	title, _ := models.FiefTitleForSize(len(territories))
	holder := bishop.ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "F901", Title: title, CapitalTerritoryID: region.Seed,
		Territories: territories, OwnerID: "P1", HolderNobleID: &holder,
	})
	fmt.Printf("demo tithe: %s is bishop of %s and holds a fief whose capital is %s\n", bishop.Code, region.Seed, region.Seed)
	return forgeTitheMill(state, region)
}

// forgeTitheMill puts a mill of a different level for P2, P3 and P1 in the
// bishopric (the bishopric has little room left, so no other house fits): the
// first two are held by a one-troop army, P1's by its fief, so the tithe
// report shows the tithed houses and the collector.
func forgeTitheMill(state *models.GameState, region models.Region) error {
	next := 0
	for index, owner := range []models.PlayerID{"P2", "P3", "P1"} {
		millID, held := models.TerritoryID(""), false
		for ; next < len(region.Territories) && millID == ""; next++ {
			territoryID := region.Territories[next]
			territoryState := state.TerritoryStates[territoryID]
			_, controlled := state.TerritoryController(territoryID)
			if territoryID == region.Seed || territoryState.Infrastructures != nil || (territoryState.Army != nil && (!controlled || owner != "P1")) || (controlled && owner != "P1") {
				continue
			}
			millID, held = territoryID, controlled
		}
		if millID == "" {
			return fmt.Errorf("the bishopric %s has no free territory for the mill of %s", region.Seed, owner)
		}
		level := index + 1
		infrastructureID := models.InfraID(fmt.Sprintf("ZTM%d", index))
		state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: infrastructureID, Type: models.InfraTypeMill, Level: level, TerritoryID: millID})
		millState := state.TerritoryStates[millID]
		millState.Infrastructures = &infrastructureID
		if !held {
			armyID := models.ArmyID(fmt.Sprintf("ZTA%d", index))
			state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: owner, TerritoryID: millID, Size: 1})
			millState.Army = &armyID
		}
		state.TerritoryStates[millID] = millState
		fmt.Printf("demo tithe: level %d mill on %s held by %s in the bishopric of %s\n", level, millID, owner, region.Seed)
	}
	return nil
}

func containsTerritory(list []models.TerritoryID, target models.TerritoryID) bool {
	for _, id := range list {
		if id == target {
			return true
		}
	}
	return false
}

// forgeRoyalTax puts the throne in P1's hands in spring with a barony per
// player (see forgeKing), a dowager queen of P2, and Tax cards: P1 has three
// (the winter scenario's one plus two more, for royal taxes on other players'
// fiefs), P2 one (a seigneurial tax, which takes priority over a royal tax on
// the same fief).
func forgeRoyalTax(state *models.GameState) error {
	if err := forgeKing(state); err != nil {
		return err
	}
	state.Season = models.SeasonSpring
	state.Turn = 1
	state.CandidacyTurns, state.ElectionCall = 0, nil
	location := state.Nobles[ownedNobles(state, "P1")[0]].LocationID
	state.Nobles = append(state.Nobles,
		models.Noble{ID: "N950", Code: "ZRK", Name: "Robert", Sex: models.SexMale, OwnerID: "P1", LocationID: location, Status: models.NobleStatusFree},
		models.Noble{ID: "N951", Code: "ZQN", Name: "Quitterie", Sex: models.SexFemale, OwnerID: "P2", LocationID: state.Nobles[ownedNobles(state, "P2")[0]].LocationID, Status: models.NobleStatusFree},
	)
	king, queen := models.NobleID("N950"), models.NobleID("N951")
	state.King, state.Queen = &king, &queen
	giveSpecialCards(state, "P1", models.CardKindSeigneurialTax, models.CardKindSeigneurialTax)
	giveSpecialCards(state, "P2", models.CardKindSeigneurialTax)
	return nil
}

// forgeArmies shows the soldier packs and the control shields: it starts from
// the annexation scenario, then adds armies of growing size on free
// territories, one enemy army on a member of the barony, and an army of P1 on
// its own capital.
func forgeArmies(state *models.GameState) error {
	if err := forgeAnnexation(state); err != nil {
		return err
	}
	place := func(id models.TerritoryID, owner models.PlayerID, size int) {
		armyID := models.ArmyID(fmt.Sprintf("ZY%d", state.NextArmyID))
		state.NextArmyID++
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: owner, TerritoryID: id, Size: size})
		territoryState := state.TerritoryStates[id]
		territoryState.Army = &armyID
		state.TerritoryStates[id] = territoryState
	}
	players := []models.PlayerID{"P1", "P2", "P3", "P4"}
	sizes := []int{2, 4, 6, 9, 12, 25}
	next := 0
	for _, territory := range state.Territories {
		if next == len(sizes) {
			break
		}
		if _, controlled := state.TerritoryController(territory.ID); controlled || state.TerritoryStates[territory.ID].Army != nil {
			continue
		}
		place(territory.ID, players[next%len(players)], sizes[next])
		next++
	}
	var member, capitalID models.TerritoryID
	for _, fief := range state.Fiefs {
		if fief.ID == "F1" {
			for _, id := range fief.Territories {
				if id != fief.CapitalTerritoryID {
					member = id
				}
			}
			capitalID = fief.CapitalTerritoryID
		}
	}
	if member != "" {
		// The annexation scenario may already stand a P1 army on the member:
		// hand it to P2 so the member is occupied against its controller.
		if armyID := state.TerritoryStates[member].Army; armyID != nil {
			for index := range state.Armies {
				if state.Armies[index].ID == *armyID {
					state.Armies[index].OwnerID = "P2"
				}
			}
		} else {
			place(member, "P2", 3)
		}
	}
	if p1Capital := playerCapitalTerritory(state, "P1"); p1Capital != "" && state.TerritoryStates[p1Capital].Army == nil {
		place(p1Capital, "P1", 2)
	}
	// Armies on territories where nobles stand, to see pawns and packs together.
	crowded := 0
	for _, noble := range state.Nobles {
		if crowded == 4 || noble.LocationID == "" || state.TerritoryStates[noble.LocationID].Army != nil {
			continue
		}
		place(noble.LocationID, noble.OwnerID, []int{3, 6, 9, 12}[crowded])
		crowded++
	}
	fmt.Printf("demo armies: %d armies placed, member %s occupied by P2, barony capital %s\n", next, member, capitalID)
	return nil
}

// forgeChains lays a line of seven free territories and puts P1 armies on
// it: an own-army attack (P0 on P1) and a maneuver followed by an attack
// from its last destination (P4 splits to P3 and P5, then P5 attacks P6).
func forgeChains(state *models.GameState) error {
	p1 := ownedNobles(state, "P1")
	if len(p1) < 2 {
		return fmt.Errorf("the base game lacks two P1 nobles")
	}
	adjacent := make(map[models.TerritoryID][]models.TerritoryID, len(state.Territories))
	free := func(id models.TerritoryID) bool {
		_, controlled := state.TerritoryController(id)
		return !controlled && state.TerritoryStates[id].Army == nil
	}
	for _, territory := range state.Territories {
		adjacent[territory.ID] = territory.Neighbors(models.ReachAttack)
	}
	var line []models.TerritoryID
	var extend func() bool
	extend = func() bool {
		if len(line) == 7 {
			return true
		}
		for _, id := range adjacent[line[len(line)-1]] {
			if free(id) && !slices.Contains(line, id) {
				line = append(line, id)
				if extend() {
					return true
				}
				line = line[:len(line)-1]
			}
		}
		return false
	}
	for _, territory := range state.Territories {
		if free(territory.ID) {
			line = []models.TerritoryID{territory.ID}
			if extend() {
				break
			}
			line = nil
		}
	}
	if line == nil {
		return fmt.Errorf("no line of seven free territories")
	}
	place := func(index, size int, armyID models.ArmyID, villageID models.InfraID) {
		territoryID := line[index]
		// A neutral building already standing there gives way to the village.
		if previous := state.TerritoryStates[territoryID].Infrastructures; previous != nil {
			state.Infrastructures = slices.DeleteFunc(state.Infrastructures, func(infra models.Infrastructure) bool { return infra.ID == *previous })
		}
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P1", TerritoryID: territoryID, Size: size})
		state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: villageID, Type: models.InfraTypeVillage, Level: 1, TerritoryID: territoryID})
		territoryState := state.TerritoryStates[territoryID]
		territoryState.Army = &armyID
		territoryState.Infrastructures = &villageID
		territoryState.Resources = 40
		state.TerritoryStates[territoryID] = territoryState
		state.NextArmyID++
	}
	place(0, 3, "ZC1", "ZCV1")
	place(1, 2, "ZC2", "ZCV2")
	place(4, 2, "ZC3", "ZCV3")
	state.Nobles[p1[0]].LocationID = line[0]
	state.Nobles[p1[1]].LocationID = line[4]
	for index, territoryID := range line {
		fmt.Printf("demo chains: P%d = %s\n", index, territoryID)
	}
	fmt.Printf("demo chains: noble %s on P0, noble %s on P4\n", state.Nobles[p1[0]].Code, state.Nobles[p1[1]].Code)
	return nil
}

// baronyMembers picks the members of a barony around capitalID, each next to
// a member already picked: territories controlled by P2 first, then free ones.
func baronyMembers(state *models.GameState, capitalID models.TerritoryID) ([]models.TerritoryID, error) {
	neighbors := make(map[models.TerritoryID][]models.TerritoryID, len(state.Territories))
	for _, territory := range state.Territories {
		neighbors[territory.ID] = territory.Neighbors(models.ReachAttack)
	}
	members := []models.TerritoryID{capitalID}
	for _, wantFree := range []bool{false, true} {
		for grown := true; grown && len(members) < models.FiefMinTerritories; {
			grown = false
			for _, member := range slices.Clone(members) {
				for _, id := range neighbors[member] {
					owner, controlled := state.TerritoryController(id)
					if len(members) == models.FiefMinTerritories || containsTerritory(members, id) {
						continue
					}
					if (!wantFree && (!controlled || owner != "P2")) || (wantFree && !isFreeTerritory(state, id)) {
						continue
					}
					members = append(members, id)
					grown = true
				}
			}
		}
	}
	if len(members) < models.FiefMinTerritories {
		return nil, fmt.Errorf("no room for a barony around %s", capitalID)
	}
	return members, nil
}

// forgeClaim makes P2's capital the one of a barony held by P2's first noble,
// married to a P1 noble whose house claims the title (specs/succession.md
// "Prétentions"): P1's first noble is the heir. P1 holds two Assassination
// cards: `P AS <P1 noble> <P2 first noble>` kills the holder, and the claim
// passes the fief to the heir, or to a free noble of an army standing on the
// capital (P2's second noble sits on a neighbouring member: move it, with its
// army, onto the capital to see the garrison case).
func forgeClaim(state *models.GameState) error {
	if err := forgeAmbush(state); err != nil {
		return err
	}
	capitalID := playerCapitalTerritory(state, "P2")
	p1, p2 := ownedNobles(state, "P1"), ownedNobles(state, "P2")
	if capitalID == "" || len(p1) < 2 || len(p2) < 2 {
		return fmt.Errorf("the base game lacks a P2 capital or two nobles for P1 or P2")
	}
	members, err := baronyMembers(state, capitalID)
	if err != nil {
		return err
	}
	holder, heir := state.Nobles[p2[0]], state.Nobles[p1[0]]
	holderID := holder.ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: capitalID,
		Territories: members, OwnerID: "P2", HolderNobleID: &holderID,
	})
	spouseName, spouseSex := "Sébastien", models.SexMale
	if holder.Sex == models.SexMale {
		spouseName, spouseSex = "Sébastienne", models.SexFemale
	}
	state.Nobles = append(state.Nobles, models.Noble{
		ID: "N970", Code: "ZSP", Name: spouseName, Sex: spouseSex,
		OwnerID: "P1", LocationID: heir.LocationID, Status: models.NobleStatusFree,
	})
	state.Marriages = append(state.Marriages, models.Marriage{NobleA: "N970", NobleB: holder.ID, Turn: 1})
	state.Claims = append(state.Claims, models.Claim{Heir: heir.ID, Target: holder.ID, Spouse: "N970", Turn: 1})
	giveSpecialCards(state, "P1", models.CardKindAssassination, models.CardKindAssassination)
	fmt.Printf("demo claim: barony %v of P2 held by %s, married to ZSP (P1); %s (P1) claims it\n", members, holder.Code, heir.Code)
	return nil
}

// forgeUsurpation builds the ambush situation (a P1 army that beats the
// defense of P2's capital, standing next to it) and makes the capital the one
// of a barony of P2 (titres.md "Conquête d'un fief par un noble"): P2's first
// noble holds it as usurper and P1's first noble is the exile. The winning
// attack A <origin> <capital> restores the exile and gives the fief back to P1.
func forgeUsurpation(state *models.GameState) error {
	if err := forgeAmbush(state); err != nil {
		return err
	}
	capitalID := playerCapitalTerritory(state, "P2")
	p1, p2 := ownedNobles(state, "P1"), ownedNobles(state, "P2")
	if capitalID == "" || len(p1) == 0 || len(p2) == 0 {
		return fmt.Errorf("the base game lacks a P2 capital or a noble for P1 or P2")
	}
	members, err := baronyMembers(state, capitalID)
	if err != nil {
		return err
	}
	usurper, exile := state.Nobles[p2[0]].ID, state.Nobles[p1[0]].ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: capitalID,
		Territories: members, OwnerID: "P2", HolderNobleID: &usurper, ExiledNobleID: &exile,
	})
	// A P3 claim on the exile, to try the deaths of the simulator: the exile
	// is married to P3's second noble and P3's first noble claims its titles.
	if len(ownedNobles(state, "P3")) >= 2 {
		spouse, heir := state.Nobles[ownedNobles(state, "P3")[1]], state.Nobles[ownedNobles(state, "P3")[0]]
		if spouse.Sex != state.Nobles[p1[0]].Sex {
			state.Marriages = append(state.Marriages, models.Marriage{NobleA: exile, NobleB: spouse.ID, Turn: 1})
			state.Claims = append(state.Claims, models.Claim{Heir: heir.ID, Target: exile, Spouse: spouse.ID, Turn: 1})
		}
	}
	fmt.Printf("demo usurpation: barony %v of P2, usurper %s, exile %s (P1)\n", members, state.Nobles[p2[0]].Code, state.Nobles[p1[0]].Code)
	return nil
}

// forgeConquest sends a four-troop P1 army with its noble (the second noble of
// P1) to a free cell two steps from a P2 army, reduced to one troop, along a
// free cell (cell, free cell, P2 army), so that its attack wins a contested
// territory. The cells are picked on the map.
func forgeConquest(state *models.GameState) error {
	commander, err := demoPlayerNoble(state, "P1", 1)
	if err != nil {
		return err
	}
	line, err := demoFindChain(state, models.ReachAttack, "conquest", "two free cells then a cell held by a P2 army", 3, func(chain []models.TerritoryID) bool {
		last := chain[len(chain)-1]
		if len(chain) < 3 {
			return isFreeTerritory(state, last)
		}
		army := state.TerritoryStates[last].Army
		return army != nil && slices.ContainsFunc(state.Armies, func(candidate models.Army) bool {
			return candidate.ID == *army && candidate.OwnerID == "P2"
		})
	})
	if err != nil {
		return err
	}
	// The army that stood with the commander is the one that marches.
	demoClearTerritory(state, state.Nobles[commander].LocationID)
	state.Nobles[commander].LocationID = line[0]
	demoPlaceArmy(state, "ZC", "P1", line[0], 4)
	target := *state.TerritoryStates[line[2]].Army
	for index := range state.Armies {
		if state.Armies[index].ID == target {
			state.Armies[index].Size = 1
		}
	}
	fmt.Printf("demo conquest: P1 army of 4 and noble %s on %s, one-troop P2 army on %s (via %s)\n", state.Nobles[commander].Code, line[0], line[2], line[1])
	return nil
}

// forgeSupportColors puts a P1 army on a free territory with at least three
// free neighbours, an army of P2, P3 and P4 on three of them, and gives each a
// chain supporting the P1 army, emitted by a noble the P1 army holds hostage.
func forgeSupportColors(state *models.GameState) error {
	free := func(id models.TerritoryID) bool {
		_, controlled := state.TerritoryController(id)
		return !controlled && state.TerritoryStates[id].Army == nil
	}
	var center models.TerritoryID
	var around []models.TerritoryID
	for _, territory := range state.Territories {
		if !free(territory.ID) {
			continue
		}
		around = around[:0]
		for _, neighbour := range territory.Neighbors(models.ReachAttack) {
			if free(neighbour) {
				around = append(around, neighbour)
			}
		}
		if len(around) >= 3 {
			center = territory.ID
			break
		}
	}
	if center == "" {
		return fmt.Errorf("no free territory with three free neighbours")
	}
	place := func(id models.TerritoryID, owner models.PlayerID, size int) models.ArmyID {
		armyID := models.ArmyID(fmt.Sprintf("ZK%d", state.NextArmyID))
		state.NextArmyID++
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: owner, TerritoryID: id, Size: size})
		territoryState := state.TerritoryStates[id]
		territoryState.Army = &armyID
		state.TerritoryStates[id] = territoryState
		return armyID
	}
	place(center, "P1", 3)
	// The hostages stand with other P1 armies, to keep the supported pack readable.
	var holders []models.TerritoryID
	for _, army := range state.Armies {
		if army.OwnerID == "P1" && army.TerritoryID != center {
			holders = append(holders, army.TerritoryID)
		}
	}
	if len(holders) < 3 {
		return fmt.Errorf("the base game lacks three other P1 armies")
	}
	if state.Privacy == nil {
		state.Privacy = &models.PrivacyMeta{}
	}
	if state.Privacy.ChainKnowledge == nil {
		state.Privacy.ChainKnowledge = map[models.PlayerID]map[models.ChainID]models.ChainSnapshot{}
	}
	if state.Privacy.ChainKnowledge["P1"] == nil {
		state.Privacy.ChainKnowledge["P1"] = map[models.ChainID]models.ChainSnapshot{}
	}
	for index, owner := range []models.PlayerID{"P2", "P3", "P4"} {
		owned := ownedNobles(state, owner)
		if len(owned) == 0 {
			return fmt.Errorf("the base game lacks a noble for %s", owner)
		}
		armyID := place(around[index], owner, 2)
		noble := &state.Nobles[owned[0]]
		noble.Status = models.NobleStatusHostage
		noble.LocationID = holders[index]
		chainID := models.ChainID(fmt.Sprintf("ZKC%d", state.NextChainID))
		state.NextChainID++
		chain := models.Chain{
			ID: chainID, NobleID: noble.ID, ArmyID: armyID, EmittedTurn: state.Turn,
			Orders: []models.Order{{
				ID: "o1", Type: models.OrderTypeSupport, ArmyID: armyID,
				PositionID: around[index], TargetIDs: []models.TerritoryID{center},
				Liaison: models.LiaisonModeSingle,
			}},
		}
		state.Chains = append(state.Chains, chain)
		// P1 holds the hostage, so it knows the chain.
		state.Privacy.ChainKnowledge["P1"][chainID] = models.ChainSnapshot{
			ID: chainID, NobleID: noble.ID, ArmyID: armyID, Orders: chain.Orders, CapturedTurn: state.Turn,
		}
		for armyIndex := range state.Armies {
			if state.Armies[armyIndex].ID == armyID {
				state.Armies[armyIndex].ChainID = &chainID
			}
		}
	}
	fmt.Printf("demo support-colors: P1 army on %s supported from %v by P2, P3 and P4\n", center, around[:3])
	return nil
}

// forgeSupport keeps the P1 army of the capital (with the first noble of P1)
// and another P1 army next to it, and moves a two-troop P1 army, commanded by
// the second noble of P1, to a vacant cell whose two vacant neighbours touch
// each other (a triangle). The other P1 armies are removed so that only the
// three remain.
func forgeSupport(state *models.GameState) error {
	capital := playerCapitalTerritory(state, "P1")
	commander, err := demoPlayerNoble(state, "P1", 1)
	if err != nil {
		return err
	}
	adjacency := demoAdjacency(state, models.ReachAttack)
	armyOwner := map[models.TerritoryID]models.PlayerID{}
	for _, army := range state.Armies {
		armyOwner[army.TerritoryID] = army.OwnerID
	}
	var neighbour models.TerritoryID
	for _, id := range adjacency[capital] {
		if armyOwner[id] == "P1" {
			neighbour = id
			break
		}
	}
	if capital == "" || armyOwner[capital] != "P1" || neighbour == "" {
		return fmt.Errorf("demo support: the base game lacks a P1 army on its capital and another next to it")
	}
	var base models.TerritoryID
	var pair [2]models.TerritoryID
	ids := make([]models.TerritoryID, 0, len(adjacency))
	for id := range adjacency {
		ids = append(ids, id)
	}
	slices.Sort(ids)
search:
	for _, id := range ids {
		if id == capital || id == neighbour || !demoVacant(state, id) {
			continue
		}
		for _, first := range adjacency[id] {
			for _, second := range adjacency[id] {
				if first < second && demoVacant(state, first) && demoVacant(state, second) && slices.Contains(adjacency[first], second) {
					base, pair = id, [2]models.TerritoryID{first, second}
					break search
				}
			}
		}
	}
	if base == "" {
		return fmt.Errorf("demo support: this map has no vacant cell whose two vacant neighbours touch each other")
	}
	for _, army := range slices.Clone(state.Armies) {
		if army.OwnerID == "P1" && army.TerritoryID != capital && army.TerritoryID != neighbour {
			demoClearTerritory(state, army.TerritoryID)
		}
	}
	state.Nobles[commander].LocationID = base
	demoPlaceArmy(state, "ZS", "P1", base, 2)
	fmt.Printf("demo support: P1 armies on %s (capital), %s and %s (%s); %s touches %s and %s\n", capital, neighbour, base, state.Nobles[commander].Code, base, pair[0], pair[1])
	return nil
}

// forgeSplit gives P1 a duchy of 8 territories connected through its own
// territories around the capital castle, held by the first noble of P1, with a
// second castle on a member far from the capital. The order to try: `T F
// <noble> <castle> <territory>…` with a group taken from the duchy.
func forgeSplit(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	capitalID := playerCapitalTerritory(state, "P1")
	if capitalID == "" {
		return fmt.Errorf("P1 has no capital castle")
	}
	adjacencies := make(map[models.TerritoryID][]models.TerritoryID, len(state.Territories))
	for _, territory := range state.Territories {
		adjacencies[territory.ID] = territory.Neighbors(models.ReachAttack)
	}
	members := []models.TerritoryID{capitalID}
	for index := 0; index < len(members) && len(members) < 8; index++ {
		for _, id := range adjacencies[members[index]] {
			owner, controlled := state.TerritoryController(id)
			if len(members) < 8 && ((!controlled && state.TerritoryStates[id].Army == nil) || (controlled && owner == "P1")) && !containsTerritory(members, id) {
				members = append(members, id)
			}
		}
	}
	// A duchy (6+) must keep room to split 3 off and keep 3.
	if len(members) < 2*models.FiefMinTerritories {
		return fmt.Errorf("only %d connected territories around %s", len(members), capitalID)
	}
	holderNoble := state.Nobles[ownedNobles(state, "P1")[0]]
	holder := holderNoble.ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "F1", Title: models.FiefTitleDuchy, CapitalTerritoryID: capitalID,
		Territories: members, OwnerID: "P1", HolderNobleID: &holder,
	})
	// The second castle goes on the member farthest from the capital that
	// carries nothing yet.
	castleID := models.TerritoryID("")
	for _, id := range slices.Backward(members) {
		if id != capitalID && state.TerritoryStates[id].Infrastructures == nil {
			castleID = id
			break
		}
	}
	if castleID == "" {
		return fmt.Errorf("the duchy of %s has no bare territory for its second castle", capitalID)
	}
	state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: "ZSC", Type: models.InfraTypeCastle, Level: 1, TerritoryID: castleID})
	castleInfra := models.InfraID("ZSC")
	castleState := state.TerritoryStates[castleID]
	castleState.Infrastructures = &castleInfra
	state.TerritoryStates[castleID] = castleState
	territoryState := state.TerritoryStates[capitalID]
	territoryState.Resources = 40
	state.TerritoryStates[capitalID] = territoryState
	// A second area to found a fief on: up to 4 connected free territories away
	// from the duchy, each held by a one-troop P1 army, with a castle on the first.
	free := func(id models.TerritoryID) bool {
		_, controlled := state.TerritoryController(id)
		return !controlled && state.TerritoryStates[id].Army == nil && state.TerritoryStates[id].Infrastructures == nil && !containsTerritory(members, id)
	}
	var site []models.TerritoryID
	for _, territory := range state.Territories {
		if !free(territory.ID) {
			continue
		}
		group := []models.TerritoryID{territory.ID}
		for index := 0; index < len(group) && len(group) < 4; index++ {
			for _, id := range adjacencies[group[index]] {
				if len(group) < 4 && free(id) && !containsTerritory(group, id) {
					group = append(group, id)
				}
			}
		}
		if len(group) >= models.FiefMinTerritories {
			site = group
			break
		}
	}
	if len(site) < models.FiefMinTerritories {
		return fmt.Errorf("no free area of 3 territories to found a fief on")
	}
	siteCastle := models.InfraID("ZNC")
	state.Infrastructures = append(state.Infrastructures, models.Infrastructure{ID: siteCastle, Type: models.InfraTypeCastle, Level: 1, TerritoryID: site[0]})
	for index, id := range site {
		armyID := models.ArmyID(fmt.Sprintf("ZX%d", index+1))
		state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P1", TerritoryID: id, Size: 1})
		siteState := state.TerritoryStates[id]
		siteState.Army = &armyID
		if id == site[0] {
			siteState.Infrastructures = &siteCastle
		}
		state.TerritoryStates[id] = siteState
	}
	state.NextArmyID += len(site)
	fmt.Printf("demo split: duchy %v (holder %s), second castle on %s; free area %v with a castle on %s\n", members, holderNoble.Code, castleID, site, site[0])
	return nil
}

// forgeHostage makes P2's first noble the hostage of the first army of P1. Her
// chain still starts from a P2 army, so P1 only learns it as her holder.
func forgeHostage(state *models.GameState) error {
	var holder *models.Army
	for index := range state.Armies {
		if state.Armies[index].OwnerID == "P1" {
			holder = &state.Armies[index]
			break
		}
	}
	owned := ownedNobles(state, "P2")
	if holder == nil || len(owned) == 0 {
		return fmt.Errorf("the base game lacks a P1 army or a P2 noble")
	}
	noble := &state.Nobles[owned[0]]
	noble.Status = models.NobleStatusHostage
	noble.LocationID = holder.TerritoryID
	return nil
}

// forgeSacrifice sets up the sacrifice of an attack (specs/sacrifice.md): a
// P1 army of three troops with its noble, and two P2 armies of four and nine
// troops on two free neighbors of its territory.
func forgeSacrifice(state *models.GameState) error {
	for index, army := range state.Armies {
		if army.OwnerID != "P1" {
			continue
		}
		led := false
		for _, noble := range state.Nobles {
			led = led || (noble.OwnerID == "P1" && noble.LocationID == army.TerritoryID && noble.Status == models.NobleStatusFree)
		}
		if !led {
			continue
		}
		var targets []models.TerritoryID
		for _, territory := range state.Territories {
			if territory.ID != army.TerritoryID {
				continue
			}
			for _, id := range territory.Neighbors(models.ReachAttack) {
				if id != playerCapitalTerritory(state, "P1") {
					targets = append(targets, id)
				}
			}
		}
		if len(targets) < 2 {
			continue
		}
		weak, strong := targets[0], targets[1]
		demoClearTerritory(state, weak)
		demoClearTerritory(state, strong)
		state.Armies[index].Size = 3
		demoPlaceArmy(state, "ZS", "P2", weak, 4)
		demoPlaceArmy(state, "ZS", "P2", strong, 9)
		fmt.Printf("demo sacrifice: P1 army (3 troops, noble) on %s; P2 armies of 4 troops on %s and 9 on %s\n", army.TerritoryID, weak, strong)
		return nil
	}
	return fmt.Errorf("no P1 army with a noble and two attackable neighbors")
}

// forgeRumors starts from the action scenario and fills the hands of every
// house, so that more hand rumors circulate than a house hears.
func forgeRumors(state *models.GameState) error {
	if err := forgeAction(state); err != nil {
		return err
	}
	giveSpecialCards(state, "P2", models.CardKindFairWeather, models.CardKindRevolt, models.CardKindTunnel)
	giveSpecialCards(state, "P3", models.CardKindAbundantHarvest, models.CardKindAmbush, models.CardKindJustice)
	giveSpecialCards(state, "P4", models.CardKindSeigneurialTax, models.CardKindSlaughter, models.CardKindAssassination)
	giveNobleCards(state, "P2",
		models.NobleCard{Kind: models.NobleCardKindNoble, Code: "ZZA", Name: "Alix", Sex: models.SexFemale},
		models.NobleCard{Kind: models.NobleCardKindDignity, Code: models.DignitySpy.Effect().CardCode, Dignity: models.DignitySpy},
		models.NobleCard{Kind: models.NobleCardKindDignity, Code: models.DignityBastardCardCode, Dignity: models.DignityBastard},
		models.NobleCard{Kind: models.NobleCardKindDignity, Code: models.DignityBastardCardCode, Dignity: models.DignityBastard},
	)
	return nil
}

// forgeGift starts from the action scenario and gives P1, P2 and P3 a full
// hand (two bonus cards and a card of the noble deck each), and two embassy
// tokens to every house, to try the gift order `G KIND Pn`.
func forgeGift(state *models.GameState) error {
	if err := forgeAction(state); err != nil {
		return err
	}
	if state.SpecialDeck == nil || state.NobleDeck == nil {
		return fmt.Errorf("the base game lacks decks")
	}
	type hand struct {
		player models.PlayerID
		bonus  []models.CardKind
		codes  []string
		noble  models.NobleCard
	}
	hands := []hand{
		{"P1", []models.CardKind{models.CardKindFairWeather, models.CardKindRevolt}, []string{"BT", "RE"},
			models.NobleCard{Kind: models.NobleCardKindNoble, Code: "ZZA", Name: "Alix", Sex: models.SexFemale}},
		{"P2", []models.CardKind{models.CardKindAbundantHarvest, models.CardKindTunnel}, []string{"RA", "SO"},
			models.NobleCard{Kind: models.NobleCardKindDignity, Code: models.DignitySpy.Effect().CardCode, Dignity: models.DignitySpy}},
		{"P3", []models.CardKind{models.CardKindAmbush, models.CardKindJustice}, []string{"EM", "JU"},
			models.NobleCard{Kind: models.NobleCardKindNoble, Code: "ZZB", Name: "Berthe", Sex: models.SexFemale}},
	}
	for index, entry := range hands {
		state.SpecialDeck.DrawPile = append(state.SpecialDeck.DrawPile, state.SpecialDeck.Hands[entry.player]...)
		state.SpecialDeck.Hands[entry.player] = nil
		state.NobleDeck.DrawPile = append(state.NobleDeck.DrawPile, state.NobleDeck.Hands[entry.player]...)
		state.NobleDeck.Hands[entry.player] = nil
		giveSpecialCards(state, entry.player, entry.bonus...)
		card := entry.noble
		card.ID = models.NobleCardID(fmt.Sprintf("KG%d", index+1))
		state.NobleDeck.Cards = append(state.NobleDeck.Cards, card)
		state.NobleDeck.Hands[entry.player] = append(state.NobleDeck.Hands[entry.player], card.ID)
		fmt.Printf("demo gift: %s holds %s and %s (bonus) and %s (noble deck)\n", entry.player, entry.codes[0], entry.codes[1], card.Code)
	}
	state.EmbassyTokens = make(map[models.PlayerID]int, len(state.Players))
	for _, player := range state.Players {
		state.EmbassyTokens[player.ID] = 2
	}
	fmt.Printf("demo gift: as P1 `G BT P2` or `G ZZA P2`, as P2 `G RA P3` or `G %s P3`, as P3 `G EM P1` or `G ZZB P1` (the circle keeps the hands full); every house holds 2 embassy tokens\n", models.DignitySpy.Effect().CardCode)
	return nil
}

// forgeCombat stages the combat of the player rules on the first bare
// territory F with four bare plain-border neighbors: a P1 army (2 troops +
// noble) attacks a two-troop P2 army on F, supported by a two-troop P1 army
// with a noble on the first neighbor, while a two-troop P3 army with a noble
// on the third neighbor supports F. A noble of P3 is a hostage of the
// attacking army, whose holder reads the chain of the P3 army.
func forgeCombat(state *models.GameState) error { return forgeCombatWith(state, false) }

// forgeCombatWith stages the combat; tie empties F, makes the armies weigh
// the same on it (P2's army on the fourth neighbor attacks it) and keeps every
// noble away from them.
func forgeCombatWith(state *models.GameState, tie bool) error {
	var target models.TerritoryID
	var around []models.TerritoryID
	for _, territory := range state.Territories {
		if !demoVacant(state, territory.ID) || state.TerritoryStates[territory.ID].Infrastructures != nil {
			continue
		}
		var free []models.TerritoryID
		for _, id := range territory.Neighbors(models.ReachAttack) {
			if demoVacant(state, id) {
				free = append(free, id)
			}
		}
		if len(free) >= 4 {
			target, around = territory.ID, free[:4]
			break
		}
	}
	if target == "" {
		return fmt.Errorf("no bare territory with four free plain-border neighbors")
	}
	supporterAt, attackerAt, thirdAt, fourthAt := around[0], around[1], around[2], around[3]
	p1, p2, p3 := ownedNobles(state, "P1"), ownedNobles(state, "P2"), ownedNobles(state, "P3")
	if len(p1) < 2 || len(p2) < 2 || len(p3) < 2 {
		return fmt.Errorf("the base game lacks nobles for the combat")
	}
	attackerSize, supporterSize := 2, 2
	if tie {
		attackerSize, supporterSize = 1, 1
	}
	attackerID := demoPlaceArmy(state, "ZC", "P1", attackerAt, attackerSize)
	supporterID := demoPlaceArmy(state, "ZC", "P1", supporterAt, supporterSize)
	var thirdID models.ArmyID
	var hostage int
	if tie {
		thirdID = demoPlaceArmy(state, "ZC", "P2", fourthAt, 2)
		hostage = p2[1]
		for _, index := range p2 {
			state.Nobles[index].Status = models.NobleStatusHostage
			state.Nobles[index].LocationID = attackerAt
		}
	} else {
		demoPlaceArmy(state, "ZC", "P2", target, 2)
		thirdID = demoPlaceArmy(state, "ZC", "P3", thirdAt, 2)
		// A noble accompanies each army but the one on F.
		state.Nobles[p1[1]].LocationID = attackerAt
		state.Nobles[p1[0]].LocationID = supporterAt
		state.Nobles[p3[0]].LocationID = thirdAt
		hostage = p3[1]
		state.Nobles[hostage].Status = models.NobleStatusHostage
		state.Nobles[hostage].LocationID = attackerAt
	}
	// Chains already received by their armies and read by P1: its own two, and
	// the one of the third army, which P1 reads through the hostage.
	privacy := state.Privacy
	if privacy == nil {
		privacy = &models.PrivacyMeta{}
		state.Privacy = privacy
	}
	if privacy.ChainKnowledge == nil {
		privacy.ChainKnowledge = make(map[models.PlayerID]map[models.ChainID]models.ChainSnapshot)
	}
	addChain := func(noble models.Noble, armyID models.ArmyID, order models.Order) {
		id := models.ChainID(fmt.Sprintf("C%d", state.NextChainID))
		state.NextChainID++
		order.ID, order.ArmyID, order.Liaison = "O1", armyID, models.LiaisonModeSingle
		chain := models.Chain{ID: id, NobleID: noble.ID, ArmyID: armyID, Orders: []models.Order{order}, EmittedTurn: state.Turn}
		state.Chains = append(state.Chains, chain)
		for index := range state.Armies {
			if state.Armies[index].ID == armyID {
				state.Armies[index].ChainID = &id
			}
		}
		snapshot := models.ChainSnapshot{ID: id, NobleID: noble.ID, ArmyID: armyID, Orders: chain.Orders, CapturedTurn: state.Turn}
		for _, viewer := range []models.PlayerID{noble.OwnerID, "P1"} {
			if privacy.ChainKnowledge[viewer] == nil {
				privacy.ChainKnowledge[viewer] = make(map[models.ChainID]models.ChainSnapshot)
			}
			privacy.ChainKnowledge[viewer][id] = snapshot
		}
	}
	addChain(state.Nobles[p1[1]], attackerID, models.Order{Type: models.OrderTypeAttack, PositionID: attackerAt, TargetIDs: []models.TerritoryID{target}})
	addChain(state.Nobles[p1[0]], supporterID, models.Order{Type: models.OrderTypeSupport, PositionID: supporterAt, TargetIDs: []models.TerritoryID{attackerAt, target}})
	third := models.Order{Type: models.OrderTypeSupport, PositionID: thirdAt, TargetIDs: []models.TerritoryID{target}}
	if tie {
		third = models.Order{Type: models.OrderTypeAttack, PositionID: fourthAt, TargetIDs: []models.TerritoryID{target}}
	}
	addChain(state.Nobles[hostage], thirdID, third)
	thirdArmyAt := thirdAt
	if tie {
		thirdArmyAt = fourthAt
	}
	fmt.Printf("demo combat: F=%s; P1 attacks from %s, supported from %s; the third army stands on %s\n", target, attackerAt, supporterAt, thirdArmyAt)
	return nil
}

// forgeSupply stages a supply cut. P1 holds a barony of three territories in a
// row, the capital, a middle territory and a village with a full stock at the
// far end; two armies outside the barony could be fed by the village stock, but
// an enemy army on the middle territory cuts the grid, so the capital stock
// alone feeds the smaller army and falls short of the bigger one.
func forgeSupply(state *models.GameState) error {
	capitalID := playerCapitalTerritory(state, "P1")
	if capitalID == "" {
		return fmt.Errorf("P1 has no capital castle")
	}
	middle, far, found := freeRowFrom(state, capitalID, "")
	if !found {
		return fmt.Errorf("no row of free territories next to %s", capitalID)
	}
	if state.TerritoryStates[far].Infrastructures == nil {
		demoBuild(state, "ZSV", models.InfraTypeVillage, 1, far)
	}
	holder := ownedNobles(state, "P1")
	if len(holder) == 0 {
		return fmt.Errorf("P1 has no noble")
	}
	holderID := state.Nobles[holder[0]].ID
	state.Fiefs = append(state.Fiefs, models.Fief{
		ID: "F1", Title: models.FiefTitleBarony, CapitalTerritoryID: capitalID,
		Territories: []models.TerritoryID{capitalID, middle, far}, OwnerID: "P1", HolderNobleID: &holderID,
	})
	farState := state.TerritoryStates[far]
	farState.Resources = 12
	state.TerritoryStates[far] = farState
	demoPlaceArmy(state, "ZS", "P2", middle, 1)
	grown := 0
	for index := range state.Armies {
		army := &state.Armies[index]
		if army.OwnerID != "P1" || army.TerritoryID == capitalID {
			continue
		}
		army.Size = 3 + 2*grown
		grown++
	}
	if grown < 2 {
		return fmt.Errorf("P1 has fewer than two armies outside its capital")
	}
	fmt.Printf("demo supply: barony %s-%s-%s, enemy army on %s\n", capitalID, middle, far, middle)
	return nil
}

// forgeWorld stages the examples of the world chapter of the player rules:
// the church of the winter scenario back in spring, a barony for P3 and one
// for P4, enemy and neutral occupations, and one infrastructure of every kind
// on free territories.
func forgeWorld(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	state.Season, state.Turn = models.SeasonSpring, 1
	var fiefs int
	for _, player := range []models.PlayerID{"P3", "P4"} {
		capitalID := playerCapitalTerritory(state, player)
		holders := ownedNobles(state, player)
		if capitalID == "" || len(holders) == 0 {
			return fmt.Errorf("%s has no capital or noble", player)
		}
		middle, far, found := freeRowFrom(state, capitalID, player)
		if !found {
			return fmt.Errorf("no row of free territories next to %s", capitalID)
		}
		fiefs++
		holder := state.Nobles[holders[0]].ID
		state.Fiefs = append(state.Fiefs, models.Fief{
			ID: models.FiefID(fmt.Sprintf("F%d", fiefs)), Title: models.FiefTitleBarony, CapitalTerritoryID: capitalID,
			Territories: []models.TerritoryID{capitalID, middle, far}, OwnerID: player, HolderNobleID: &holder,
		})
		if player == "P4" {
			// An enemy army occupies the far territory of the P4 barony.
			demoClearTerritory(state, far)
			demoPlaceArmy(state, "ZW", "P2", far, 2)
		}
	}
	// One infrastructure of every kind on free territories.
	kinds := []models.Infrastructure{
		{Type: models.InfraTypeCastle, Level: 1},
		{Type: models.InfraTypeCastle, Level: 1, Ruined: true},
		{Type: models.InfraTypeVillage, Level: 1},
		{Type: models.InfraTypeVillage, Level: 2},
		{Type: models.InfraTypeVillage, Level: 3},
		{Type: models.InfraTypeVillage, Level: 0},
		{Type: models.InfraTypeVillage, Level: 1, Fortified: true},
		{Type: models.InfraTypeMill, Level: 1},
		{Type: models.InfraTypeMill, Level: 2},
		{Type: models.InfraTypeMill, Level: 3},
		{Type: models.InfraTypeSupplyDepot, Level: 1},
	}
	next := 0
	for _, territory := range state.Territories {
		if next == len(kinds) {
			break
		}
		territoryState := state.TerritoryStates[territory.ID]
		if !demoVacant(state, territory.ID) || territoryState.Infrastructures != nil {
			continue
		}
		kind := kinds[next]
		kind.ID, kind.TerritoryID = models.InfraID(fmt.Sprintf("ZI%d", next+1)), territory.ID
		state.Infrastructures = append(state.Infrastructures, kind)
		infraID := kind.ID
		territoryState.Infrastructures = &infraID
		state.TerritoryStates[territory.ID] = territoryState
		next++
	}
	if next < len(kinds) {
		return fmt.Errorf("only %d free territories for the infrastructures", next)
	}
	return nil
}

// freeRowFrom finds two territories in a row next to capitalID that the owner
// can fold into a fief: a middle one and a far one, the far one with a village
// when possible. A territory qualifies when it is free or held by the owner's own
// outpost, and no foreign army stands on it; with no owner, only free
// territories qualify.
func freeRowFrom(state *models.GameState, capitalID models.TerritoryID, owner models.PlayerID) (middle, far models.TerritoryID, found bool) {
	free := func(id models.TerritoryID) bool {
		controller, controlled := state.TerritoryController(id)
		if controlled && controller != owner {
			return false
		}
		army := state.TerritoryStates[id].Army
		if army == nil {
			return true
		}
		for _, candidate := range state.Armies {
			if candidate.ID == *army {
				return candidate.OwnerID == owner
			}
		}
		return false
	}
	adjacency := demoAdjacency(state, models.ReachSupport)
	for _, candidate := range adjacency[capitalID] {
		if !free(candidate) || state.TerritoryStates[candidate].Infrastructures != nil {
			continue
		}
		for _, next := range adjacency[candidate] {
			if next == capitalID || !free(next) {
				continue
			}
			if far == "" || (state.TerritoryStates[next].Infrastructures != nil && state.TerritoryStates[far].Infrastructures == nil) {
				middle, far = candidate, next
			}
		}
	}
	return middle, far, far != ""
}
