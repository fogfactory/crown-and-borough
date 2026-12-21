package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// Limits of one combat simulation: each call resolves a whole season.
const (
	maxSimulationBody    = 1 << 17
	maxSimulationChains  = 32
	maxSimulationSpecial = 8
	// maxSimulationCards bounds the hypothetical cards, all houses together;
	// maxSimulationSpecialLines the lines of all the special texts together.
	maxSimulationCards        = 16
	maxSimulationSpecialLines = 32
	maxSimulationHypotheses   = 32
	maxSimulationNobles       = 8
	maxSimulationText         = 4096
	// maxSimulationDelta bounds the troops and the modifiers of a hypothesis.
	maxSimulationDelta = 99
)

// combatChainRequest is one typed chain. Player is informative: the chain runs
// for the house of the noble its header names.
type combatChainRequest struct {
	Player models.PlayerID  `json:"player,omitempty"`
	Noble  models.NobleCode `json:"noble"`
	Text   string           `json:"text"`
}

// hypothesisNoblesRequest lists the nobles a hypothesis brings to and takes
// from an army.
type hypothesisNoblesRequest struct {
	Add    []models.NobleCode `json:"add,omitempty"`
	Remove []models.NobleCode `json:"remove,omitempty"`
}

// armyHypothesisRequest is one assumption about the army (or the empty cell)
// at Territory; Owner is needed only to create an army on an empty cell
// without adding a noble.
type armyHypothesisRequest struct {
	Territory       models.TerritoryID      `json:"territory"`
	Owner           models.PlayerID         `json:"owner,omitempty"`
	Nobles          hypothesisNoblesRequest `json:"nobles"`
	Troops          int                     `json:"troops,omitempty"`
	AttackModifier  int                     `json:"attackModifier,omitempty"`
	SupportModifier int                     `json:"supportModifier,omitempty"`
}

// combatSpecialRequest is one typed special orders text. Player is the house
// the lines are typed for; it defaults to the viewer.
type combatSpecialRequest struct {
	Player models.PlayerID `json:"player,omitempty"`
	Text   string          `json:"text"`
}

// cardHypothesisRequest assumes Count cards of Kind (slaughter, ambush, tunnel,
// reinforcement, assassination or revolt) in the hand of Player, which
// defaults to the viewer.
type cardHypothesisRequest struct {
	Player models.PlayerID `json:"player,omitempty"`
	Kind   models.CardKind `json:"kind"`
	Count  int             `json:"count"`
}

type combatSimulationRequest struct {
	Chains     []combatChainRequest    `json:"chains"`
	Special    []combatSpecialRequest  `json:"special"`
	Hypotheses []armyHypothesisRequest `json:"hypotheses"`
	Cards      []cardHypothesisRequest `json:"cards"`
}

// CombatSimulationView is the answer of a combat simulation. Report and State
// are projected for the viewer; they are null (with Error and Message set, and
// the 422 status) when nothing could be resolved.
type CombatSimulationView struct {
	Error    string                  `json:"error,omitempty"`
	Message  string                  `json:"message,omitempty"`
	Errors   []engine.InputError     `json:"errors"`
	Warnings []engine.PreviewWarning `json:"warnings"`
	// Chains lists the order lines of every typed chain that ran, of every
	// house, to draw their intents; it is read from the typed text only.
	Chains []SimulatedChainView `json:"chains"`
	Report *TurnReportView      `json:"report"`
	State  *StateView           `json:"state"`
}

// SimulatedChainView is a ChainPreviewView with the house of its noble.
type SimulatedChainView struct {
	Player models.PlayerID `json:"player"`
	ChainPreviewView
}

func (h *GamesHandler) simulateCombat(w http.ResponseWriter, r *http.Request, actor store.Actor, id store.GameID) {
	var request combatSimulationRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxSimulationBody)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_simulation_request", err.Error())
		return
	}
	if err := request.validate(); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_simulation_request", err.Error())
		return
	}
	snapshot, err := h.store.State(r.Context(), actor, id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	viewerID, ok := snapshot.PlayerFor(actor)
	if !ok {
		writeAPIError(w, http.StatusForbidden, "not_member", "only a player of this game can simulate combats")
		return
	}
	status, view, err := simulateCombatView(snapshot.State, h.balance, viewerID, request, i18n.FromRequest(r))
	switch {
	case errors.Is(err, engine.ErrGameFinished):
		writeAPIError(w, http.StatusConflict, "game_not_playable", err.Error())
	case errors.Is(err, engine.ErrSimulationPhase):
		writeAPIError(w, http.StatusUnprocessableEntity, "simulation_unavailable", "combats can only be simulated in a regular season")
	case err != nil:
		var hypothesisError *engine.HypothesisError
		if errors.As(err, &hypothesisError) {
			writeAPIError(w, http.StatusUnprocessableEntity, "invalid_hypothesis", hypothesisError.Error())
			return
		}
		writeAPIError(w, http.StatusInternalServerError, "simulation_failed", err.Error())
	default:
		writeJSON(w, status, view)
	}
}

// validate caps the size of a request.
func (request combatSimulationRequest) validate() error {
	if len(request.Chains) > maxSimulationChains {
		return fmt.Errorf("at most %d chains per simulation", maxSimulationChains)
	}
	if len(request.Special) > maxSimulationSpecial {
		return fmt.Errorf("at most %d special order texts per simulation", maxSimulationSpecial)
	}
	if len(request.Cards) > maxSimulationCards {
		return fmt.Errorf("at most %d card hypotheses per simulation", maxSimulationCards)
	}
	if len(request.Hypotheses) > maxSimulationHypotheses {
		return fmt.Errorf("at most %d hypotheses per simulation", maxSimulationHypotheses)
	}
	for _, chain := range request.Chains {
		if len(chain.Text) > maxSimulationText {
			return fmt.Errorf("a chain holds at most %d characters", maxSimulationText)
		}
	}
	lines := 0
	for _, special := range request.Special {
		if len(special.Text) > maxSimulationText {
			return fmt.Errorf("special orders hold at most %d characters", maxSimulationText)
		}
		lines += strings.Count(special.Text, "\n") + 1
	}
	if lines > maxSimulationSpecialLines {
		return fmt.Errorf("at most %d special order lines per simulation", maxSimulationSpecialLines)
	}
	cards := 0
	for _, card := range request.Cards {
		cards += max(card.Count, 0)
	}
	if cards > maxSimulationCards {
		return fmt.Errorf("at most %d hypothetical cards per simulation", maxSimulationCards)
	}
	for _, hypothesis := range request.Hypotheses {
		if len(hypothesis.Nobles.Add) > maxSimulationNobles || len(hypothesis.Nobles.Remove) > maxSimulationNobles {
			return fmt.Errorf("at most %d nobles added and %d removed per hypothesis", maxSimulationNobles, maxSimulationNobles)
		}
		for _, value := range []int{hypothesis.Troops, hypothesis.AttackModifier, hypothesis.SupportModifier} {
			if value < -maxSimulationDelta || value > maxSimulationDelta {
				return fmt.Errorf("troops and modifiers range from -%d to %d", maxSimulationDelta, maxSimulationDelta)
			}
		}
	}
	return nil
}

// simulateCombatView runs the simulation on the view of viewerID: nothing of
// the canonical state that the viewer cannot see takes part in it. It returns
// the HTTP status of a resolved or unresolvable simulation with its view; an
// error is a refusal (finished game, phase, hypothesis) or a failure.
func simulateCombatView(canonical *models.GameState, balance assetgen.Balance, viewerID models.PlayerID, request combatSimulationRequest, language i18n.Language) (int, CombatSimulationView, error) {
	if engine.GameFinished(canonical, balance) {
		return 0, CombatSimulationView{}, engine.ErrGameFinished
	}
	redacted, err := redactStateForViewer(canonical, viewerID)
	if err != nil {
		return 0, CombatSimulationView{}, err
	}
	// The special orders and the assumed cards belong to the house they name,
	// the viewer's by default; the chains follow the house of their noble.
	input := engine.CombatSimulationInput{}
	for _, special := range request.Special {
		player := special.Player
		if player == "" {
			player = viewerID
		}
		input.Orders.Special = append(input.Orders.Special, engine.DeckSubmission{Player: player, Text: special.Text})
	}
	for _, card := range request.Cards {
		player := card.Player
		if player == "" {
			player = viewerID
		}
		input.Cards = append(input.Cards, engine.CardHypothesis{Player: player, Kind: card.Kind, Count: card.Count})
	}
	for _, chain := range request.Chains {
		input.Orders.Chains = append(input.Orders.Chains, engine.ChainSubmission{Player: chain.Player, Noble: chain.Noble, Text: chain.Text})
	}
	for _, hypothesis := range request.Hypotheses {
		input.Hypotheses = append(input.Hypotheses, engine.ArmyHypothesis{
			Territory: hypothesis.Territory, Owner: hypothesis.Owner,
			AddNobles: hypothesis.Nobles.Add, RemoveNobles: hypothesis.Nobles.Remove,
			Troops: hypothesis.Troops, Attack: hypothesis.AttackModifier, Support: hypothesis.SupportModifier,
		})
	}
	simulation, err := engine.SimulateCombat(redacted, balance, viewerID, input)
	if err != nil {
		return 0, CombatSimulationView{}, err
	}
	view := CombatSimulationView{Errors: simulation.Errors, Warnings: simulation.Warnings, Chains: []SimulatedChainView{}}
	if !simulation.Resolved {
		view.Error, view.Message = "nothing_to_resolve", "the orders are too invalid to resolve anything"
		return http.StatusUnprocessableEntity, localizedSimulationView(view, language), nil
	}
	result := simulation.Report.State
	trackTurnPrivacy(simulation.Before, result, simulation.Applied, simulation.Report)
	report := combatOnlyReport(ProjectReport(simulation.Report, viewerID, result.Privacy))
	state := projectStateForPlayer(result, viewerID, balance)
	view.Report, view.State = &report, &state
	for _, chain := range simulation.Chains {
		view.Chains = append(view.Chains, SimulatedChainView{Player: chain.Player, ChainPreviewView: chainPreviewView(chain.ChainPreview)})
	}
	return http.StatusOK, localizedSimulationView(view, language), nil
}

// combatEventKinds are the season effects of a simulated report that belong to
// a combat: the sacrifice of an attack, the combat cards and the revolts.
var combatEventKinds = map[engine.EventType]bool{
	engine.EventTypeSacrifice:             true,
	engine.EventTypeTunnel:                true,
	engine.EventTypeAmbush:                true,
	engine.EventTypeSlaughter:             true,
	engine.EventTypeReinforcement:         true,
	engine.EventTypeAssassination:         true,
	engine.EventTypeAssassinationRevealed: true,
	engine.EventTypeArmyRevolt:            true,
	engine.EventTypeRevoltAppeased:        true,
}

// combatCardKinds are the cards a simulation can assume: the ones that act on
// armies, nobles and revolts.
var combatCardKinds = map[models.CardKind]bool{
	models.CardKindSlaughter:     true,
	models.CardKindAmbush:        true,
	models.CardKindTunnel:        true,
	models.CardKindReinforcement: true,
	models.CardKindAssassination: true,
	models.CardKindRevolt:        true,
}

// combatOnlyReport keeps from the report of a simulation what relates to
// combat: the battles, the orders of the armies, their movements, retreats and
// destructions, the nobles captured or moved with them, the sacrifices and the
// combat cards. Economy, rumours, calamities, titles, elections and the rest of
// the season are emptied: the simulation is no forecast of them.
func combatOnlyReport(full TurnReportView) TurnReportView {
	report := TurnReportView{
		Header:        full.Header,
		Players:       []engine.PlayerReport{},
		Receptions:    []engine.ReceptionReport{},
		Production:    []engine.ProductionReport{},
		Income:        []engine.IncomeReport{},
		Mills:         []engine.MillReport{},
		Tithes:        []engine.TitheIncomeReport{},
		Consumption:   []engine.ConsumptionReport{},
		Combats:       full.Combats,
		Orders:        []OrderReportView{},
		Transfers:     []engine.TransferReport{},
		Movements:     full.Movements,
		Moves:         []engine.MoveReport{},
		Nobles:        []engine.NobleReport{},
		SeasonEffects: []engine.SeasonEffectReport{},
		Rumors:        []engine.RumorReport{},
		Cards:         []engine.CardReport{},
		Announcements: []engine.AnnouncementReport{},
		Fiefs:         []engine.FiefReport{},
		Marriages:     []engine.MarriageReport{},
		Elections:     []engine.ElectionResult{},
		Candidacies:   []engine.CandidacyReport{},
		Discards:      []engine.OrderDiscard{},
		NoOrders:      []models.PlayerID{},
		SpiedHands:    []SpiedHandView{},
		HeadAlliances: []engine.HeadAlliance{},
	}
	for _, order := range full.Orders {
		// A transfer is an economy order; a hidden one says nothing of combat.
		if order.Type != models.OrderTypeTransfer {
			report.Orders = append(report.Orders, order)
		}
	}
	report.Moves = append(report.Moves, full.Moves...)
	for _, noble := range full.Nobles {
		if noble.Kind == engine.EventTypeNobleMovement || noble.Kind == engine.EventTypeCapture {
			report.Nobles = append(report.Nobles, noble)
		}
	}
	for _, effect := range full.SeasonEffects {
		if combatEventKinds[effect.Kind] {
			report.SeasonEffects = append(report.SeasonEffects, effect)
		}
	}
	for _, card := range full.Cards {
		if card.EventType == engine.EventTypeDeckOrderPlayed && combatCardKinds[card.Kind] {
			report.Cards = append(report.Cards, card)
		}
	}
	return report
}

// localizedSimulationView renders the errors and warnings in language and
// makes sure they are lists, never null.
func localizedSimulationView(view CombatSimulationView, language i18n.Language) CombatSimulationView {
	errorsList := make([]engine.InputError, len(view.Errors))
	for index, inputError := range view.Errors {
		errorsList[index] = localizedInputError(inputError, language)
	}
	warnings := make([]engine.PreviewWarning, len(view.Warnings))
	for index, warning := range view.Warnings {
		warning.InputError = localizedInputError(warning.InputError, language)
		warnings[index] = warning
	}
	view.Errors, view.Warnings = errorsList, warnings
	return view
}

// redactStateForViewer returns a copy of state reduced to what viewer may know,
// the starting point of a combat simulation (specs/simulateur.md, option A):
//   - the other houses' hands are empty and the draw and discard piles are
//     empty too, so that no draw can tell what the piles hold;
//   - the dignities hidden to the viewer are neutralised;
//   - the chains in progress of the other houses are removed, their armies
//     stand still unless the viewer types orders for them;
//   - the privacy metadata keeps the viewer's own combat participation only.
func redactStateForViewer(state *models.GameState, viewer models.PlayerID) (*models.GameState, error) {
	encoded, err := json.Marshal(state)
	if err != nil {
		return nil, fmt.Errorf("api: redact state: %w", err)
	}
	redacted := &models.GameState{}
	if err := json.Unmarshal(encoded, redacted); err != nil {
		return nil, fmt.Errorf("api: redact state: %w", err)
	}

	for index := range redacted.Nobles {
		noble := &redacted.Nobles[index]
		if noble.OwnerID == viewer {
			continue
		}
		kept := noble.Dignities[:0:0]
		for _, dignity := range noble.Dignities {
			hidden := dignity.Effect().Hidden && !noble.DignityRevealed && !(dignity == models.DignityDEon && noble.EonUnmasked)
			if !hidden {
				kept = append(kept, dignity)
			}
		}
		noble.Dignities = kept
	}

	chains := redacted.Chains[:0:0]
	owners := make(map[models.NobleID]models.PlayerID, len(redacted.Nobles))
	for _, noble := range redacted.Nobles {
		owners[noble.ID] = noble.OwnerID
	}
	removed := make(map[models.ChainID]bool)
	for _, chain := range redacted.Chains {
		if owners[chain.NobleID] == viewer {
			chains = append(chains, chain)
			continue
		}
		removed[chain.ID] = true
	}
	redacted.Chains = chains
	for index := range redacted.Armies {
		if army := &redacted.Armies[index]; army.ChainID != nil && removed[*army.ChainID] {
			army.ChainID = nil
		}
	}

	if deck := redacted.SpecialDeck; deck != nil {
		// Only the viewer's hand and the cards the year's augury holds stay in
		// the deck: every other card is dropped, so that the piles are empty.
		keep := make(map[models.SpecialCardID]bool)
		for _, id := range deck.Hands[viewer] {
			keep[id] = true
		}
		for _, augury := range redacted.Auguries {
			for _, calamity := range augury.Calamities {
				keep[calamity.CardID] = true
			}
		}
		cards := deck.Cards[:0:0]
		for _, card := range deck.Cards {
			if keep[card.ID] {
				cards = append(cards, card)
			}
		}
		deck.Cards = cards
		deck.DrawPile, deck.Discard, deck.SetAside = []models.SpecialCardID{}, []models.SpecialCardID{}, nil
		for player := range deck.Hands {
			if player != viewer {
				deck.Hands[player] = []models.SpecialCardID{}
			}
		}
	}
	if deck := redacted.NobleDeck; deck != nil {
		nobles := make(map[models.NobleID]models.Noble, len(redacted.Nobles))
		for _, noble := range redacted.Nobles {
			nobles[noble.ID] = noble
		}
		keep := make(map[models.NobleCardID]bool)
		for _, id := range deck.Hands[viewer] {
			keep[id] = true
		}
		played := deck.Played[:0:0]
		for _, play := range deck.Played {
			// A dignity card played on a noble whose dignity is hidden to the
			// viewer goes with the dignity.
			if card, exists := deck.Card(play.Card); exists && card.Kind == models.NobleCardKindDignity && !nobles[play.Noble].Has(card.Dignity) {
				continue
			}
			played = append(played, play)
			keep[play.Card] = true
		}
		deck.Played = played
		cards := deck.Cards[:0:0]
		for _, card := range deck.Cards {
			if keep[card.ID] {
				cards = append(cards, card)
			}
		}
		deck.Cards = cards
		deck.DrawPile, deck.Discard, deck.Reserve = []models.NobleCardID{}, []models.NobleCardID{}, nil
		for player := range deck.Hands {
			if player != viewer {
				deck.Hands[player] = []models.NobleCardID{}
			}
		}
	}

	privacy := &models.PrivacyMeta{
		ChainKnowledge:      map[models.PlayerID]map[models.ChainID]models.ChainSnapshot{},
		CombatParticipation: map[models.PlayerID]map[string]bool{},
	}
	if redacted.Privacy != nil && redacted.Privacy.CombatParticipation[viewer] != nil {
		privacy.CombatParticipation[viewer] = redacted.Privacy.CombatParticipation[viewer]
	}
	redacted.Privacy = privacy
	if err := redacted.Validate(); err != nil {
		return nil, fmt.Errorf("api: redact state: %w", err)
	}
	return redacted, nil
}
