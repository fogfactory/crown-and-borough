package engine

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// ErrSimulationPhase is returned when the combat simulator is asked about a
// turn that is not a regular season turn: it does not cover winter nor the
// candidacy turn.
var ErrSimulationPhase = errors.New("engine: combat simulation: only regular seasons can be simulated")

// maxSimulationPasses bounds the passes that drop the failing orders and
// resolve the rest again.
const maxSimulationPasses = 4

// SimulationApproximateCode is the code of the warning every simulation
// carries: it runs on the viewer's own view of the game, so what the viewer
// cannot see is missing. It is unconditional on purpose: its presence must not
// tell whether something hidden mattered.
const SimulationApproximateCode = "simulation_approximate"

// ArmyModifier is a flat force bonus (or malus, when negative) the combat
// simulator adds to an army: Attack to its own force when it attacks, Support
// to the force it lends when it supports another army, offensively or
// defensively. It stands for a hidden bonus without naming it.
type ArmyModifier struct {
	Attack  int
	Support int
}

// attackModifier is the flat bonus the simulator gives army when it attacks:
// zero outside a simulation.
func (ctx *resolutionContext) attackModifier(army models.ArmyID) int {
	return ctx.modifiers[army].Attack
}

// supportModifier is the flat bonus the simulator gives army to the force it
// lends when it supports: zero outside a simulation.
func (ctx *resolutionContext) supportModifier(army models.ArmyID) int {
	return ctx.modifiers[army].Support
}

// HypothesisError reports a hypothesis the simulator cannot apply. Index counts
// from 1, in the order of the request.
type HypothesisError struct {
	Index   int
	Message string
}

func (err *HypothesisError) Error() string {
	return fmt.Sprintf("engine: combat simulation: hypothesis %d: %s", err.Index, err.Message)
}

// suppliedCardKinds are the special cards the simulator puts in a hand by
// itself when a line plays one: the played cards that act on armies, nobles and
// revolts. The simulator never reads the hands of the game, so it assumes the
// house holds them. Justice (it needs a hidden past assassination) and the
// calamities (drawn, never played) are not supplied, nor are the economy cards,
// which keep failing when the house holds none.
var suppliedCardKinds = map[models.CardKind]bool{
	models.CardKindSlaughter:     true,
	models.CardKindAmbush:        true,
	models.CardKindTunnel:        true,
	models.CardKindReinforcement: true,
	models.CardKindAssassination: true,
	models.CardKindRevolt:        true,
}

// SuppliedCardKind reports whether the simulator puts a card of kind in a hand
// by itself when a line plays one.
func SuppliedCardKind(kind models.CardKind) bool { return suppliedCardKinds[kind] }

// ArmyHypothesis is one assumption about the army standing on Territory,
// applied to the simulated state only:
//   - Nobles is a count: n > 0 brings n more nobles of the army's owner onto the
//     territory (the first free ones by code, not in dungeon, not already
//     there), n < 0 moves -n nobles standing there to a neighbouring territory
//     without army; a noble who moves loses the chain it had in progress;
//   - Troops is added to the army (negative removes; an army left with none is
//     dissolved, and a territory without army gets one of Owner);
//   - Attack and Support are the ArmyModifier of the army.
//
// The owner of the nobles brought is the one of the army on the territory, else
// Owner.
type ArmyHypothesis struct {
	Territory models.TerritoryID
	Owner     models.PlayerID
	Nobles    int
	Troops    int
	Attack    int
	Support   int
}

// CombatSimulationInput is what the simulator runs: the chains of any house
// (typed by the viewer), the special orders as one text, and the army
// hypotheses. Orders.Special is ignored: the simulator derives it from Special.
type CombatSimulationInput struct {
	// Preview stops after the orders were parsed and validated: the answer
	// holds the errors, warnings and chains, and no report.
	Preview bool
	Orders  OrdersInput
	// Special holds the special orders lines of any house, without naming it:
	// each line belongs to the house its armies or nobles designate (see
	// deriveSpecial). The errors name the line of this text.
	Special    string
	Hypotheses []ArmyHypothesis
}

// CombatSimulation is the outcome of a simulation. Errors lists the lines the
// resolution refused, which did not run; Resolved is false when nothing could
// be resolved (Report is then empty). Before is the state the orders ran on,
// hypotheses included, and Applied the orders that ran.
type CombatSimulation struct {
	Errors   []InputError
	Warnings []PreviewWarning
	Resolved bool
	Report   TurnReport
	Before   *models.GameState
	Applied  OrdersInput
	// Chains holds the order lines of every chain that ran, of any house, as
	// the orders preview lists them (legs and transfer routes read on Before).
	Chains []SimulatedChain
}

// SimulatedChain is one typed chain that ran, with the house of its noble.
type SimulatedChain struct {
	Player models.PlayerID
	ChainPreview
}

// SimulateCombat resolves a season on a copy of game, with the hypotheses
// applied, and keeps the orders that parse and validate when others fail. game
// must already be what the viewer may know: the simulator reads it whole.
// Nothing of game is modified.
func SimulateCombat(game *models.GameState, balance assetgen.Balance, viewer models.PlayerID, input CombatSimulationInput) (CombatSimulation, error) {
	simulation := CombatSimulation{Errors: []InputError{}, Warnings: []PreviewWarning{}}
	if game == nil {
		return simulation, fmt.Errorf("engine: combat simulation: nil game state")
	}
	if GameFinished(game, balance) {
		return simulation, ErrGameFinished
	}
	if game.Phase() != models.TurnPhaseRegular {
		return simulation, ErrSimulationPhase
	}
	working := cloneGameState(game)
	modifiers, err := applyHypotheses(working, input.Hypotheses)
	if err != nil {
		return simulation, err
	}
	current := cloneOrdersInput(input.Orders)
	current.Special = deriveSpecial(working, viewer, input.Special)
	if err := working.Validate(); err != nil {
		return simulation, &HypothesisError{Message: err.Error()}
	}
	simulation.Before = working

	current.Winter = nil
	attributeChains(working, &current)
	for pass := 0; pass < maxSimulationPasses; pass++ {
		report, err := resolveTurn(working, balance, current, modifiers, true, input.Preview)
		var inputErrors *InputErrors
		if errors.As(err, &inputErrors) {
			simulation.Errors = append(simulation.Errors, inputErrors.Errors...)
			var dropped bool
			current, dropped = dropFailingOrders(current, inputErrors.Errors)
			if !dropped {
				return simulation, nil
			}
			continue
		}
		if err != nil {
			return simulation, err
		}
		simulation.Resolved = true
		simulation.Report = report
		simulation.Applied = current
		break
	}
	if !simulation.Resolved {
		return simulation, nil
	}
	router := NewTransferRouter(working, balance)
	for _, submission := range simulation.Applied.Chains {
		chain, _ := parseSubmission(submission, working)
		simulation.Chains = append(simulation.Chains, SimulatedChain{
			Player: submission.Player,
			ChainPreview: ChainPreview{
				Noble:  submission.Noble,
				Orders: chain.Orders,
				Legs:   previewManeuverLegs(working, submission.Player, chain),
				Paths:  router.Paths(submission.Player, chain.Orders),
			},
		})
	}
	for _, reception := range simulation.Report.Receptions {
		if reception.Received {
			continue
		}
		simulation.Errors = append(simulation.Errors, InputError{
			Player:      reception.Player,
			Noble:       reception.Noble,
			Source:      InputSourceChain,
			Code:        "not_received",
			Message:     reception.Reason,
			MessageKey:  reception.ReasonKey,
			MessageArgs: reception.ReasonArgs,
		})
	}
	appeasementErrors := ValidateAppeasements(working, balance, simulation.Applied)
	markSource(appeasementErrors, 0, InputSourceSpecial)
	simulation.Errors = append(simulation.Errors, appeasementErrors...)

	simulation.Warnings = append(simulation.Warnings, previewChainWarnings(working, balance, viewer, simulation.Applied)...)
	approximate := newInputError(viewer, "", 0, SimulationApproximateCode, i18n.WarningSimulationApprox)
	simulation.Warnings = append(simulation.Warnings, PreviewWarning{InputError: approximate, Level: WarningLevelNote})
	return simulation, nil
}

func cloneOrdersInput(input OrdersInput) OrdersInput {
	return OrdersInput{
		Chains:  append([]ChainSubmission(nil), input.Chains...),
		Winter:  append([]WinterSubmission(nil), input.Winter...),
		Special: append([]DeckSubmission(nil), input.Special...),
	}
}

// parseSubmission parses the text of a typed chain, with or without noble
// header according to the submission.
func parseSubmission(submission ChainSubmission, state *models.GameState) (models.Chain, []orders.ParseError) {
	if submission.ByArmy {
		return orders.ParseOrders(submission.Text, state)
	}
	return orders.ParseChain(submission.Text, state)
}

// attributeChains gives every chain that parses the house that owns it, so that
// the chains of any house can be typed without ownership errors, and the errors
// of a chain name it. A chain given by army belongs to the house of the army on
// its first order's position and, without a key, is keyed by that position;
// any other belongs to the house of the noble its header names.
func attributeChains(state *models.GameState, input *OrdersInput) {
	for index, submission := range input.Chains {
		chain, parseErrors := parseSubmission(submission, state)
		if len(parseErrors) != 0 {
			continue
		}
		if submission.ByArmy {
			if len(chain.Orders) == 0 {
				continue
			}
			position := chain.Orders[0].PositionID
			if input.Chains[index].Noble == "" {
				input.Chains[index].Noble = models.NobleCode(position)
			}
			if army := armyOn(state, position); army != nil {
				input.Chains[index].Player = army.OwnerID
			}
			continue
		}
		noble, found := findNoble(state.Nobles, chain.NobleID)
		if !found {
			continue
		}
		input.Chains[index].Player = noble.OwnerID
		if submission.Noble == "" {
			input.Chains[index].Noble = models.NobleCode(noble.Code)
		}
	}
}

// dropFailingOrders removes the chains the errors name, and blanks the failing
// lines of the special orders (the other lines keep their numbers). It reports
// whether anything was dropped.
func dropFailingOrders(input OrdersInput, failures []InputError) (OrdersInput, bool) {
	dropped := false
	failingChains := make(map[[2]string]bool)
	failingSpecial := make(map[models.PlayerID]map[int]bool)
	for _, failure := range failures {
		switch failure.Source {
		case InputSourceSpecial:
			if failingSpecial[failure.Player] == nil {
				failingSpecial[failure.Player] = make(map[int]bool)
			}
			failingSpecial[failure.Player][failure.Line] = true
		default:
			failingChains[[2]string{string(failure.Player), string(failure.Noble)}] = true
		}
	}
	chains := make([]ChainSubmission, 0, len(input.Chains))
	for _, chain := range input.Chains {
		if failingChains[[2]string{string(chain.Player), string(chain.Noble)}] {
			dropped = true
			continue
		}
		chains = append(chains, chain)
	}
	input.Chains = chains
	special := make([]DeckSubmission, 0, len(input.Special))
	for _, submission := range input.Special {
		lines, failing := failingSpecial[submission.Player]
		if !failing {
			special = append(special, submission)
			continue
		}
		dropped = true
		if lines[0] {
			continue
		}
		texts := strings.Split(submission.Text, "\n")
		for index := range texts {
			if lines[index+1] {
				texts[index] = ""
			}
		}
		submission.Text = strings.Join(texts, "\n")
		special = append(special, submission)
	}
	input.Special = special
	return input, dropped
}

// applyHypotheses changes state according to the hypotheses and returns the
// modifiers they set, by army.
func applyHypotheses(state *models.GameState, hypotheses []ArmyHypothesis) (map[models.ArmyID]ArmyModifier, error) {
	modifiers := make(map[models.ArmyID]ArmyModifier)
	territories := make(map[models.TerritoryID]models.Territory, len(state.Territories))
	for _, territory := range state.Territories {
		territories[territory.ID] = territory
	}
	players := playerSet(state)
	for position, hypothesis := range hypotheses {
		fail := func(format string, args ...any) error {
			return &HypothesisError{Index: position + 1, Message: fmt.Sprintf(format, args...)}
		}
		territory, exists := territories[hypothesis.Territory]
		if !exists {
			return nil, fail("unknown territory %q", hypothesis.Territory)
		}
		army := armyOn(state, hypothesis.Territory)
		owner := hypothesis.Owner
		if army != nil {
			owner = army.OwnerID
		}
		if (hypothesis.Troops > 0 && army == nil || hypothesis.Nobles > 0) && !players[owner] {
			return nil, fail("the owner of the army or nobles on %q is unknown", hypothesis.Territory)
		}
		if hypothesis.Troops != 0 {
			switch {
			case army == nil:
				if hypothesis.Troops < 0 {
					return nil, fail("no army on %q to remove troops from", hypothesis.Territory)
				}
				armyID := models.ArmyID(fmt.Sprintf("A%d", state.NextArmyID))
				state.NextArmyID++
				state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: owner, TerritoryID: hypothesis.Territory, Size: hypothesis.Troops})
				territoryState := state.TerritoryStates[hypothesis.Territory]
				territoryState.Army = &armyID
				state.TerritoryStates[hypothesis.Territory] = territoryState
			case army.Size+hypothesis.Troops < 0:
				return nil, fail("the army on %q holds %d troops, cannot remove %d", hypothesis.Territory, army.Size, -hypothesis.Troops)
			case army.Size+hypothesis.Troops == 0:
				dissolveArmy(state, army.ID, hypothesis.Territory)
			default:
				army.Size += hypothesis.Troops
			}
			army = armyOn(state, hypothesis.Territory)
		}
		switch {
		case hypothesis.Nobles < 0:
			standing := noblesByCode(state, func(noble models.Noble) bool {
				return noble.LocationID == hypothesis.Territory && noble.Status != models.NobleStatusDungeon
			})
			if len(standing) < -hypothesis.Nobles {
				return nil, fail("%d nobles stand on %q, cannot remove %d", len(standing), hypothesis.Territory, -hypothesis.Nobles)
			}
			for _, index := range standing[:-hypothesis.Nobles] {
				destination, found := freeNeighbour(state, territory)
				if !found {
					return nil, fail("no neighbouring territory without army to move noble %q to", state.Nobles[index].Code)
				}
				state.Nobles[index].LocationID = destination
				dropChainOf(state, state.Nobles[index].ID)
			}
		case hypothesis.Nobles > 0:
			free := noblesByCode(state, func(noble models.Noble) bool {
				return noble.OwnerID == owner && noble.LocationID != hypothesis.Territory && noble.Status != models.NobleStatusDungeon
			})
			// Nobles who command no army come first: bringing one in must not
			// strip another army of its commander when another noble is free.
			sort.SliceStable(free, func(i, j int) bool {
				idle := func(index int) bool { return armyOn(state, state.Nobles[index].LocationID) == nil }
				return idle(free[i]) && !idle(free[j])
			})
			if len(free) < hypothesis.Nobles {
				return nil, fail("house %q has %d free nobles to bring to %q, cannot add %d", owner, len(free), hypothesis.Territory, hypothesis.Nobles)
			}
			for _, index := range free[:hypothesis.Nobles] {
				dropChainOf(state, state.Nobles[index].ID)
				state.Nobles[index].LocationID = hypothesis.Territory
			}
		}
		if hypothesis.Attack != 0 || hypothesis.Support != 0 {
			if army == nil {
				return nil, fail("no army on %q to modify", hypothesis.Territory)
			}
			modifier := modifiers[army.ID]
			modifier.Attack += hypothesis.Attack
			modifier.Support += hypothesis.Support
			modifiers[army.ID] = modifier
		}
	}
	return modifiers, nil
}

// noblesByCode returns the indexes of the nobles of state that match, ordered
// by code.
func noblesByCode(state *models.GameState, match func(models.Noble) bool) []int {
	var indexes []int
	for index, noble := range state.Nobles {
		if match(noble) {
			indexes = append(indexes, index)
		}
	}
	sort.Slice(indexes, func(i, j int) bool { return state.Nobles[indexes[i]].Code < state.Nobles[indexes[j]].Code })
	return indexes
}

// deriveSpecial splits the typed special orders between the houses and returns
// one submission per house, each keeping the line numbers of the typed text
// (the lines of the others are blanked) so that errors match what was typed.
// The house of a play line is the one of the army standing on its source
// territory (an attack card), else on its target territory, else of the
// commissioner noble (an assassination), else the viewer's; every other line
// is the viewer's. A play of a suppliedCardKinds card adds one card of that
// kind to the hand of its house in state, which is the simulated copy: the
// order can be played, with no hand of the game read. The hand limit is not
// checked: it caps the draws and the winter, not what a simulation assumes.
func deriveSpecial(state *models.GameState, viewer models.PlayerID, text string) []DeckSubmission {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	texts := strings.Split(text, "\n")
	owners := make([]models.PlayerID, len(texts))
	var houses []models.PlayerID
	for _, line := range orders.ParseSpecialLines(text, state) {
		owner := viewer
		if line.Deck != nil && line.Deck.Type == models.DeckOrderTypePlay {
			owner = deckOrderHouse(state, *line.Deck, viewer)
			if suppliedCardKinds[line.Deck.Kind] {
				supplyCard(state, owner, line.Deck.Kind)
			}
		}
		owners[line.Line-1] = owner
		if !slices.Contains(houses, owner) {
			houses = append(houses, owner)
		}
	}
	submissions := make([]DeckSubmission, 0, len(houses))
	for _, house := range houses {
		lines := make([]string, len(texts))
		for index, line := range texts {
			if owners[index] == house {
				lines[index] = line
			}
		}
		submissions = append(submissions, DeckSubmission{Player: house, Text: strings.Join(lines, "\n")})
	}
	return submissions
}

// deckOrderHouse is the house a played card belongs to, from what the order
// designates on state; fallback when nothing does.
func deckOrderHouse(state *models.GameState, order models.DeckOrder, fallback models.PlayerID) models.PlayerID {
	for _, territoryID := range []models.TerritoryID{order.SourceTerritoryID, order.TargetTerritoryID} {
		if territoryID == "" {
			continue
		}
		if army := armyOn(state, territoryID); army != nil {
			return army.OwnerID
		}
	}
	if order.CommissionerNobleID != "" {
		if noble, found := findNoble(state.Nobles, order.CommissionerNobleID); found {
			return noble.OwnerID
		}
	}
	return fallback
}

// supplyCard adds a card of kind to the hand of player in state, with an
// identifier no real card can bear.
func supplyCard(state *models.GameState, player models.PlayerID, kind models.CardKind) {
	if state.SpecialDeck == nil {
		state.SpecialDeck = &models.SpecialDeck{
			DrawPile: []models.SpecialCardID{}, Discard: []models.SpecialCardID{},
			Hands: map[models.PlayerID][]models.SpecialCardID{},
		}
	}
	deck := state.SpecialDeck
	if deck.Hands == nil {
		deck.Hands = map[models.PlayerID][]models.SpecialCardID{}
	}
	id := models.SpecialCardID(fmt.Sprintf("SIM%d", len(deck.Cards)+1))
	deck.Cards = append(deck.Cards, models.SpecialCard{ID: id, Kind: kind})
	deck.Hands[player] = append(deck.Hands[player], id)
}

func armyOn(state *models.GameState, territoryID models.TerritoryID) *models.Army {
	for index := range state.Armies {
		if state.Armies[index].TerritoryID == territoryID {
			return &state.Armies[index]
		}
	}
	return nil
}

// dropChainOf removes the chain a noble emitted that is still in progress: a
// noble who changes place no longer commands the army the chain was given to.
func dropChainOf(state *models.GameState, nobleID models.NobleID) {
	chains := state.Chains[:0:0]
	for _, chain := range state.Chains {
		if chain.NobleID != nobleID {
			chains = append(chains, chain)
			continue
		}
		for index := range state.Armies {
			if state.Armies[index].ChainID != nil && *state.Armies[index].ChainID == chain.ID {
				state.Armies[index].ChainID = nil
			}
		}
	}
	state.Chains = chains
}

// dissolveArmy removes an army and the chain it carried.
func dissolveArmy(state *models.GameState, armyID models.ArmyID, territoryID models.TerritoryID) {
	armies := state.Armies[:0:0]
	for _, army := range state.Armies {
		if army.ID != armyID {
			armies = append(armies, army)
		}
	}
	state.Armies = armies
	chains := state.Chains[:0:0]
	for _, chain := range state.Chains {
		if chain.ArmyID != armyID {
			chains = append(chains, chain)
		}
	}
	state.Chains = chains
	territoryState := state.TerritoryStates[territoryID]
	territoryState.Army = nil
	state.TerritoryStates[territoryID] = territoryState
}

// freeNeighbour returns the first neighbour of territory, by identifier, that
// holds no army.
func freeNeighbour(state *models.GameState, territory models.Territory) (models.TerritoryID, bool) {
	neighbours := make([]models.TerritoryID, 0, len(territory.Borders))
	for _, border := range territory.Borders {
		neighbours = append(neighbours, border.ID)
	}
	sort.Slice(neighbours, func(i, j int) bool { return neighbours[i] < neighbours[j] })
	for _, id := range neighbours {
		if armyOn(state, id) == nil {
			return id, true
		}
	}
	return "", false
}

// validateCardLines finds the card plays of the special orders that the
// resolution would refuse: the order cannot be played (the same CanPlay checks
// as validateActionDeckOrders, on game with the chains assigned) or the house
// holds no card of the kind (the discards of the texts come first, then the
// plays, each taking a card from the hand). The errors name the house and the
// line of its text; submissions of one house share its hand.
func validateCardLines(game *models.GameState, balance assetgen.Balance, special []DeckSubmission, deckOrders map[models.PlayerID][]models.DeckOrder) []InputError {
	type play struct {
		player models.PlayerID
		line   int
		order  models.DeckOrder
	}
	var discards, plays []play
	for _, submission := range special {
		for _, line := range orders.ParseSpecialLines(submission.Text, game) {
			if line.Deck == nil || line.Deck.Type.IsAppeasement() {
				continue
			}
			switch line.Deck.Type {
			case models.DeckOrderTypeDiscard:
				discards = append(discards, play{submission.Player, line.Line, *line.Deck})
			case models.DeckOrderTypePlay:
				plays = append(plays, play{submission.Player, line.Line, *line.Deck})
			}
		}
	}
	hands := make(map[models.PlayerID][]models.SpecialCardID)
	if game.SpecialDeck != nil {
		for playerID, hand := range game.SpecialDeck.Hands {
			hands[playerID] = append([]models.SpecialCardID(nil), hand...)
		}
	}
	take := func(entry play) bool {
		hand := hands[entry.player]
		index := slices.IndexFunc(hand, func(cardID models.SpecialCardID) bool { return cardKind(game.SpecialDeck, cardID) == entry.order.Kind })
		if index < 0 {
			return false
		}
		hands[entry.player] = slices.Delete(hand, index, index+1)
		return true
	}
	var found []InputError
	missing := func(entry play) {
		found = append(found, newInputError(entry.player, "", entry.line, "card_missing", i18n.DeckOrderCardMissing, string(entry.order.Kind)))
	}
	for _, entry := range discards {
		if !entry.order.Kind.IsBonus() || !take(entry) {
			missing(entry)
		}
	}
	context := newResolutionContext(game, balance)
	markPendingTaxWindowFiefs(context, deckOrders)
	for _, entry := range plays {
		definition := cardDefinitions[entry.order.Kind]
		if definition == nil {
			found = append(found, newInputError(entry.player, "", entry.line, "card_rejected", i18n.DeckOrderCardRejected, string(entry.order.Kind), "unknown card"))
			continue
		}
		if playable, reason := definition.CanPlay(&ExecutionContext{resolution: context, playerID: entry.player, season: game.Season}, entry.order); !playable {
			found = append(found, newInputError(entry.player, "", entry.line, "card_rejected", i18n.DeckOrderCardRejected, string(entry.order.Kind), reason))
			continue
		}
		if !take(entry) {
			missing(entry)
		}
	}
	markSource(found, 0, InputSourceSpecial)
	return found
}
