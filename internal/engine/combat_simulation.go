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

// HypothesisError reports a hypothesis the simulator cannot apply. Index counts
// from 1, in the order of the request; Cards tells that it is a card
// hypothesis (CardHypothesis) rather than an army one.
type HypothesisError struct {
	Index   int
	Cards   bool
	Message string
}

func (err *HypothesisError) Error() string {
	if err.Cards {
		return fmt.Sprintf("engine: combat simulation: card hypothesis %d: %s", err.Index, err.Message)
	}
	return fmt.Sprintf("engine: combat simulation: hypothesis %d: %s", err.Index, err.Message)
}

// CardHypothesis puts Count cards of Kind into the hand of Player in the
// simulated state, as if the house held them: the simulator never reads the
// hands of the game. Only the cards that weigh on a combat or on its
// surroundings can be assumed (see hypotheticalCardKinds).
type CardHypothesis struct {
	Player models.PlayerID
	Kind   models.CardKind
	Count  int
}

// hypotheticalCardKinds are the special cards a simulation may assume in a
// hand: the played cards that act on armies, nobles and revolts. Justice (it
// needs a hidden past assassination) and the calamities (drawn, never played)
// are refused.
var hypotheticalCardKinds = map[models.CardKind]bool{
	models.CardKindSlaughter:     true,
	models.CardKindAmbush:        true,
	models.CardKindTunnel:        true,
	models.CardKindReinforcement: true,
	models.CardKindAssassination: true,
	models.CardKindRevolt:        true,
}

// maxHypotheticalCards bounds the cards of one hypothesis.
const maxHypotheticalCards = 8

// ArmyHypothesis is one assumption about the army standing on Territory,
// applied to the simulated state only:
//   - AddNobles moves the named nobles onto the territory, RemoveNobles moves
//     the named nobles standing there to a neighbouring territory without army;
//     a noble who moves loses the chain it had in progress;
//   - Troops is added to the army (negative removes; an army left with none is
//     dissolved, and a territory without army gets one of Owner, or of the first
//     noble added when Owner is empty);
//   - Attack and Support are the ArmyModifier of the army.
type ArmyHypothesis struct {
	Territory    models.TerritoryID
	Owner        models.PlayerID
	AddNobles    []models.NobleCode
	RemoveNobles []models.NobleCode
	Troops       int
	Attack       int
	Support      int
}

// CombatSimulationInput is what the simulator runs: the chains and special
// orders of any house (typed by the viewer), the army hypotheses and the card
// hypotheses.
type CombatSimulationInput struct {
	Orders     OrdersInput
	Hypotheses []ArmyHypothesis
	Cards      []CardHypothesis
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
	if err := applyCardHypotheses(working, input.Cards); err != nil {
		return simulation, err
	}
	if err := working.Validate(); err != nil {
		return simulation, &HypothesisError{Message: err.Error()}
	}
	simulation.Before = working

	current := cloneOrdersInput(input.Orders)
	current.Winter = nil
	attributeChains(working, &current)
	for pass := 0; pass < maxSimulationPasses; pass++ {
		report, err := resolveTurn(working, balance, current, modifiers, true)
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
		chain, _ := orders.ParseChain(submission.Text, working)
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

// attributeChains gives every chain that parses the noble named by its header
// and the house of that noble, so that the chains of any house can be typed
// without ownership errors, and the errors of a chain name it.
func attributeChains(state *models.GameState, input *OrdersInput) {
	for index, submission := range input.Chains {
		chain, parseErrors := orders.ParseChain(submission.Text, state)
		if len(parseErrors) != 0 {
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
		addIndexes := make([]int, 0, len(hypothesis.AddNobles))
		for _, code := range hypothesis.AddNobles {
			index := nobleIndexByCode(state, code)
			if index < 0 {
				return nil, fail("unknown noble %q", code)
			}
			addIndexes = append(addIndexes, index)
		}
		army := armyOn(state, hypothesis.Territory)
		if hypothesis.Troops != 0 {
			switch {
			case army == nil:
				if hypothesis.Troops < 0 {
					return nil, fail("no army on %q to remove troops from", hypothesis.Territory)
				}
				owner := hypothesis.Owner
				if owner == "" && len(addIndexes) != 0 {
					owner = state.Nobles[addIndexes[0]].OwnerID
				}
				if !players[owner] {
					return nil, fail("the owner of the new army on %q is unknown", hypothesis.Territory)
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
		for _, code := range hypothesis.RemoveNobles {
			index := nobleIndexByCode(state, code)
			if index < 0 || state.Nobles[index].LocationID != hypothesis.Territory {
				return nil, fail("noble %q does not stand on %q", code, hypothesis.Territory)
			}
			destination, found := freeNeighbour(state, territory)
			if !found {
				return nil, fail("no neighbouring territory without army to move noble %q to", code)
			}
			state.Nobles[index].LocationID = destination
			dropChainOf(state, state.Nobles[index].ID)
		}
		for _, index := range addIndexes {
			if state.Nobles[index].LocationID != hypothesis.Territory {
				dropChainOf(state, state.Nobles[index].ID)
			}
			state.Nobles[index].LocationID = hypothesis.Territory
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

// applyCardHypotheses adds the hypothetical cards to the hands of state, with
// identifiers no real card can bear. The cards sit in the deck of the working
// copy only: they come from the request, never from a hidden hand or pile. The
// hand limit is not checked: it caps the draws and the winter, not what a
// simulation assumes.
func applyCardHypotheses(state *models.GameState, hypotheses []CardHypothesis) error {
	if len(hypotheses) == 0 {
		return nil
	}
	players := playerSet(state)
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
	next := 1
	for position, hypothesis := range hypotheses {
		fail := func(format string, args ...any) error {
			return &HypothesisError{Index: position + 1, Cards: true, Message: fmt.Sprintf(format, args...)}
		}
		if !players[hypothesis.Player] {
			return fail("unknown house %q", hypothesis.Player)
		}
		if !hypotheticalCardKinds[hypothesis.Kind] {
			return fail("the card %q cannot be assumed", hypothesis.Kind)
		}
		if hypothesis.Count < 1 || hypothesis.Count > maxHypotheticalCards {
			return fail("a house holds 1 to %d cards of a kind", maxHypotheticalCards)
		}
		for count := 0; count < hypothesis.Count; count++ {
			id := models.SpecialCardID(fmt.Sprintf("SIM%d", next))
			next++
			deck.Cards = append(deck.Cards, models.SpecialCard{ID: id, Kind: hypothesis.Kind})
			deck.Hands[hypothesis.Player] = append(deck.Hands[hypothesis.Player], id)
		}
	}
	return nil
}

func nobleIndexByCode(state *models.GameState, code models.NobleCode) int {
	for index, noble := range state.Nobles {
		if models.NobleCode(noble.Code) == code {
			return index
		}
	}
	return -1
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
