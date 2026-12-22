package engine

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/mapgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

const (
	mapReferencePlayers = 4
)

// PlayerInit describes one player at game creation. IDs are optional; when an
// ID is omitted, CreateGame allocates P1, P2, and so on in input order.
type PlayerInit struct {
	ID   models.PlayerID `json:"id,omitempty"`
	Name string          `json:"name,omitempty"`
	// Arms are the arms the house bears instead of its seat's (the online
	// lobby resolves them, see store.ResolveArms). Never read from JSON: a
	// client cannot choose arms.
	Arms *models.Arms `json:"-"`
}

// ChainSubmission is one complete chain submitted by a player. Text contains
// the noble header followed by the order lines, exactly as described in the
// text command format.
type ChainSubmission struct {
	Player models.PlayerID  `json:"player"`
	Noble  models.NobleCode `json:"noble"`
	Text   string           `json:"text"`
	// ByArmy is set by the combat simulator only (it never comes from a
	// request): Text holds order lines without header, given to the army
	// standing on the first order's position whatever noble stands there, and
	// Noble is only the key the errors of the chain carry.
	ByArmy bool `json:"-"`
}

// parsedSubmission is a chain that parsed and validated, with the noble that
// emits it.
type parsedSubmission struct {
	input          ChainSubmission
	chain          models.Chain
	noble          models.Noble
	receptionError error
	byArmy         bool
}

// parseArmyChain reads the chain of a ByArmy submission. The emitting noble the
// state needs is a stand-in: a free noble of the house standing on the army,
// else any noble of the house. It lends nothing to the army (the command bonus
// and the sacrifice read the nobles standing with it) and its emission capacity
// is not used; the errors carry the key of the submission instead of its code.
func parseArmyChain(game *models.GameState, submission ChainSubmission) (*parsedSubmission, []InputError) {
	chain, parseErrors := orders.ParseOrders(submission.Text, game)
	var found []InputError
	for _, parseError := range parseErrors {
		found = append(found, newInputError(submission.Player, submission.Noble, parseError.Line, "parse_"+parseError.Code, parseError.MessageKey, parseError.MessageArgs...))
	}
	if len(parseErrors) != 0 {
		return nil, found
	}
	var position models.TerritoryID
	if len(chain.Orders) != 0 {
		position = chain.Orders[0].PositionID
	}
	standIn, exists := standInNoble(game, submission.Player, position)
	if !exists {
		return nil, []InputError{newInputError(submission.Player, submission.Noble, 1, "unknown_noble", i18n.ErrorNobleUnknown)}
	}
	chain.NobleID = standIn.ID
	for _, validationError := range orders.ValidateChain(game, chain) {
		found = append(found, newInputError(submission.Player, submission.Noble, validationError.Line, validationError.Code, validationError.MessageKey, validationError.MessageArgs...))
	}
	if len(found) != 0 {
		return nil, found
	}
	keyed := standIn
	keyed.Code = string(submission.Noble)
	return &parsedSubmission{
		input:          submission,
		chain:          chain,
		noble:          keyed,
		receptionError: orders.ValidateReceivingArmyOwnership(game, chain, submission.Player),
		byArmy:         true,
	}, nil
}

// standInNoble picks the noble that carries the chain of an army of player on
// territoryID in the state: one standing there, else the first of the house
// that can still exist as a chain's emitter. Which one is no matter: whatever
// kills or captures it during the season (assassination, slaughter, plague),
// the chain stays, for the resolution only drops the chain of a dead emitter
// that emitted this turn (LastEmissionTurn), and AssignChainToArmy leaves it
// untouched.
func standInNoble(game *models.GameState, player models.PlayerID, territoryID models.TerritoryID) (models.Noble, bool) {
	var fallback *models.Noble
	for index := range game.Nobles {
		noble := &game.Nobles[index]
		if noble.OwnerID != player || noble.Status == models.NobleStatusDungeon {
			continue
		}
		if noble.LocationID == territoryID {
			return *noble, true
		}
		if fallback == nil {
			fallback = noble
		}
	}
	if fallback == nil {
		return models.Noble{}, false
	}
	return *fallback, true
}

// WinterSubmission contains the direct winter orders for one player. Lines is
// a newline-separated text block without a noble header.
type WinterSubmission struct {
	Player models.PlayerID `json:"player"`
	Lines  string          `json:"lines"`
}

type DeckSubmission struct {
	Player models.PlayerID `json:"player"`
	Text   string          `json:"text"`
}

// OrdersInput is one complete hotseat turn. All players submit at once.
type OrdersInput struct {
	Chains  []ChainSubmission  `json:"chains"`
	Winter  []WinterSubmission `json:"winter"`
	Special []DeckSubmission   `json:"special"`
}

// Draft of the submission an InputError comes from.
const (
	InputSourceChain   = "chain"
	InputSourceWinter  = "winter"
	InputSourceSpecial = "special"
)

// InputError identifies a client-side submission error. Line is the source
// line in the submitted chain or winter text, and is zero for batch errors.
// Source names the draft that holds the error (InputSource*).
type InputError struct {
	Player      models.PlayerID  `json:"player,omitempty"`
	Noble       models.NobleCode `json:"noble,omitempty"`
	Line        int              `json:"line,omitempty"`
	Source      string           `json:"source,omitempty"`
	Code        string           `json:"code"`
	Message     string           `json:"message"`
	MessageKey  string           `json:"-"`
	MessageArgs []any            `json:"-"`
}

// InputErrors groups all errors found before a turn can be resolved. Parsing
// is deliberately atomic: callers receive every source error and the input
// game remains untouched.
type InputErrors struct {
	Errors []InputError `json:"errors"`
}

// playerSet is the set of the players of the game.
func playerSet(game *models.GameState) map[models.PlayerID]bool {
	players := make(map[models.PlayerID]bool, len(game.Players))
	for _, player := range game.Players {
		players[player.ID] = true
	}
	return players
}

func newInputError(player models.PlayerID, noble models.NobleCode, line int, code, key string, args ...any) InputError {
	message := i18n.Message{Key: key, Args: args}
	return InputError{
		Player:      player,
		Noble:       noble,
		Line:        line,
		Code:        code,
		Message:     i18n.EnglishText(message),
		MessageKey:  key,
		MessageArgs: append([]any(nil), args...),
	}
}

// markSource sets the source of the errors found since index start.
func markSource(errs []InputError, start int, source string) {
	for index := start; index < len(errs); index++ {
		errs[index].Source = source
	}
}

func (e *InputErrors) Error() string {
	if e == nil || len(e.Errors) == 0 {
		return "invalid order submission"
	}
	return e.Errors[0].Message
}

// GameMapConfig returns the deterministic map-generation settings used by a
// game with playerCount players. Keeping this in the engine prevents the API
// from having a second, subtly different map configuration. The viewport is
// a square, 837x837 at four players, and scales linearly with the player
// count. A square leaves no dominant axis, hence more contact between houses
// than a landscape format.
func GameMapConfig(playerCount int) mapgen.Config {
	baseTerritories := mapgen.TerritoriesPerPlayer * playerCount
	return mapgen.Config{
		Width:      mapgen.ReferenceMapSide * playerCount / mapReferencePlayers,
		Height:     mapgen.ReferenceMapSide * playerCount / mapReferencePlayers,
		SiteCount:  baseTerritories + mapgen.TerritoriesPerSeat*(playerCount+1),
		StartCount: playerCount,
		SeatCount:  playerCount + 1,
	}
}

// GenerateMap generates the static map used by CreateGame and the hotseat API.
func GenerateMap(seed string, playerCount int, assets assetgen.Assets) (mapgen.MapData, error) {
	if playerCount < models.MinimumGamePlayers || playerCount > models.MaximumGamePlayers {
		return mapgen.MapData{}, fmt.Errorf("engine: player count must be between %d and %d, got %d", models.MinimumGamePlayers, models.MaximumGamePlayers, playerCount)
	}
	return mapgen.Generate(seed, assets, GameMapConfig(playerCount))
}

// CreateGame creates the deterministic initial state for one game using the
// default duration.
func CreateGame(seed string, players []PlayerInit, balance assetgen.Balance, assets assetgen.Assets) (*models.GameState, error) {
	return CreateGameWithYears(seed, players, models.DefaultGameYears, balance, assets)
}

// CreateGameWithYears creates the deterministic initial state for one game.
// Each player receives a distinct starting territory generated by mapgen,
// ordered by territory ID, with its own dedicated home village at graph
// distance two.
func CreateGameWithYears(seed string, players []PlayerInit, yearCount int, balance assetgen.Balance, assets assetgen.Assets) (*models.GameState, error) {
	if len(players) < models.MinimumGamePlayers || len(players) > models.MaximumGamePlayers {
		return nil, fmt.Errorf("engine: player count must be between %d and %d, got %d", models.MinimumGamePlayers, models.MaximumGamePlayers, len(players))
	}
	mapData, err := GenerateMap(seed, len(players), assets)
	if err != nil {
		return nil, err
	}
	return CreateGameFromMap(seed, mapData, players, yearCount, balance, assets)
}

// SeatPlayer is the house the engine seats at index for init: the ID defaults
// to P<n>, the name to the ID and the arms to the seat's unless init carries its
// own; the color is always that of the arms' tincture.
func SeatPlayer(index int, init PlayerInit) models.Player {
	id := init.ID
	if id == "" {
		id = models.PlayerID(fmt.Sprintf("P%d", index+1))
	}
	name := init.Name
	if name == "" {
		name = string(id)
	}
	arms := SeatArms(index)
	if init.Arms != nil {
		arms = *init.Arms
	}
	return models.Player{ID: id, Name: name, Color: TinctureColor(arms.Field), Arms: &arms}
}

// CreateGameFromMap is CreateGameWithYears on a map the caller already
// generated with GenerateMap(seed, len(players), assets).
func CreateGameFromMap(seed string, mapData mapgen.MapData, players []PlayerInit, yearCount int, balance assetgen.Balance, assets assetgen.Assets) (*models.GameState, error) {
	if len(players) < models.MinimumGamePlayers || len(players) > models.MaximumGamePlayers {
		return nil, fmt.Errorf("engine: player count must be between %d and %d, got %d", models.MinimumGamePlayers, models.MaximumGamePlayers, len(players))
	}
	var err error
	yearCount, err = models.NormalizeGameYears(yearCount)
	if err != nil {
		return nil, fmt.Errorf("engine: %w", err)
	}
	if balance.StartingNobles < 0 || balance.StartingTroops < 0 || balance.StartingOutposts < 0 || balance.StartingResources < 0 {
		return nil, fmt.Errorf("engine: starting balance values must be non-negative")
	}

	state := models.NewGameState()
	state.ID = "game"
	state.Seed = seed
	state.YearCount = yearCount
	state.Territories = make([]models.Territory, 0, len(mapData.Territories))
	state.TerritoryStates = make(map[models.TerritoryID]models.TerritoryState, len(mapData.Territories))
	state.Regions = append([]models.Region(nil), mapData.Regions...)

	villageIDs := make([]models.TerritoryID, 0)
	for _, generated := range mapData.Territories {
		territoryID := models.TerritoryID(generated.ID)
		state.Territories = append(state.Territories, models.Territory{
			ID:      territoryID,
			Name:    generated.Name,
			Terrain: generated.Terrain,
			Borders: slices.Clone(generated.Borders),
		})
		state.TerritoryStates[territoryID] = models.TerritoryState{}
		if generated.Village {
			villageIDs = append(villageIDs, territoryID)
		}
	}
	if len(villageIDs) != 2*len(players)+1 {
		return nil, fmt.Errorf("engine: map generated %d villages for %d players, want %d", len(villageIDs), len(players), 2*len(players)+1)
	}
	if len(mapData.Starts) != len(players) {
		return nil, fmt.Errorf("engine: map generated %d starting territories for %d players", len(mapData.Starts), len(players))
	}

	state.Players = make([]models.Player, 0, len(players))
	for index, init := range players {
		player := SeatPlayer(index, init)
		for _, existing := range state.Players {
			if existing.ID == player.ID {
				return nil, fmt.Errorf("engine: duplicate player id %q", player.ID)
			}
		}
		state.Players = append(state.Players, player)
	}

	specialDeck, err := buildSpecialDeck(seed, len(state.Players), balance)
	if err != nil {
		return nil, fmt.Errorf("engine: build special deck: %w", err)
	}
	if specialDeck != nil {
		for _, player := range state.Players {
			specialDeck.Hands[player.ID] = []models.SpecialCardID{}
		}
		state.SpecialDeck = specialDeck
	}

	state.EmbassyTokens = make(map[models.PlayerID]int, len(state.Players))
	for _, player := range state.Players {
		state.EmbassyTokens[player.ID] = balance.SpecialOrders.EmbassyTokensPerYear
	}

	starts := make([]models.TerritoryID, len(mapData.Starts))
	for index, startID := range mapData.Starts {
		starts[index] = models.TerritoryID(startID)
	}

	nextInfrastructureID := 1
	for index, startID := range starts {
		player := &state.Players[index]
		territoryState := state.TerritoryStates[startID]
		territoryState.Resources = balance.StartingResources
		state.TerritoryStates[startID] = territoryState

		infrastructure := models.Infrastructure{
			ID:          models.InfraID(fmt.Sprintf("I%d", nextInfrastructureID)),
			Type:        models.InfraTypeCastle,
			Level:       1,
			TerritoryID: startID,
		}
		nextInfrastructureID++
		state.Infrastructures = append(state.Infrastructures, infrastructure)
		territoryState = state.TerritoryStates[startID]
		capitalInfraID := infrastructure.ID
		territoryState.Infrastructures = &capitalInfraID
		state.TerritoryStates[startID] = territoryState
		capitalID := infrastructure.ID
		player.CapitalCastleID = &capitalID

		if balance.StartingTroops > 0 {
			armyID := models.ArmyID(fmt.Sprintf("A%d", state.NextArmyID))
			state.NextArmyID++
			state.Armies = append(state.Armies, models.Army{
				ID:          armyID,
				OwnerID:     player.ID,
				TerritoryID: startID,
				Size:        balance.StartingTroops,
			})
			territoryState = state.TerritoryStates[startID]
			territoryState.Army = &armyID
			state.TerritoryStates[startID] = territoryState
		}
	}

	for _, generated := range mapData.Territories {
		territoryID := models.TerritoryID(generated.ID)
		if !generated.Village {
			continue
		}
		infrastructure := models.Infrastructure{
			ID:          models.InfraID(fmt.Sprintf("I%d", nextInfrastructureID)),
			Type:        models.InfraTypeVillage,
			Level:       models.InfraTypeVillage.StartingLevel(),
			TerritoryID: territoryID,
		}
		nextInfrastructureID++
		state.Infrastructures = append(state.Infrastructures, infrastructure)
		territoryState := state.TerritoryStates[territoryID]
		villageInfraID := infrastructure.ID
		territoryState.Infrastructures = &villageInfraID
		state.TerritoryStates[territoryID] = territoryState
	}

	// Place outposts before nobles, so we know which territories have starting
	// armies when distributing nobles across them round-robin.
	outpostsByPlayer := make(map[models.PlayerID][]models.TerritoryID)
	if balance.StartingOutposts > 0 {
		for index, startID := range starts {
			player := &state.Players[index]
			outpostTerritories, err := startingOutpostTerritories(state, startID, balance, balance.StartingOutposts)
			if err != nil {
				return nil, fmt.Errorf("engine: create game: %w", err)
			}
			outpostsByPlayer[player.ID] = outpostTerritories
			for _, territoryID := range outpostTerritories {
				armyID := models.ArmyID(fmt.Sprintf("A%d", state.NextArmyID))
				state.NextArmyID++
				state.Armies = append(state.Armies, models.Army{
					ID:          armyID,
					OwnerID:     player.ID,
					TerritoryID: territoryID,
					Size:        1,
				})
				territoryState := state.TerritoryStates[territoryID]
				territoryState.Army = &armyID
				state.TerritoryStates[territoryID] = territoryState
			}
		}
	}

	if balance.StartingNobles > 0 {
		firstNames := append([]assetgen.Asset(nil), assets.Prenoms...)
		shuffleSetupNames(newSetupRNG(seed), firstNames)
		usedCodes := make(map[string]bool)
		nameIndex := 0
		for playerIndex, startID := range starts {
			player := &state.Players[playerIndex]

			// Build the list of territories with starting armies for this player,
			// in order: capital first (if StartingTroops > 0), then outposts.
			armyTerritories := make([]models.TerritoryID, 0, 1+balance.StartingOutposts)
			if balance.StartingTroops > 0 {
				armyTerritories = append(armyTerritories, startID)
			}
			armyTerritories = append(armyTerritories, outpostsByPlayer[player.ID]...)

			// Distribute nobles round-robin across starting armies.
			// If a player has no starting armies (edge case), fall back to capital.
			for nobleIndex := 0; nobleIndex < balance.StartingNobles; nobleIndex++ {
				for nameIndex < len(firstNames) && usedCodes[firstNames[nameIndex].Code] {
					nameIndex++
				}
				if nameIndex == len(firstNames) {
					return nil, fmt.Errorf("engine: need %d unique first names, got %d", len(players)*balance.StartingNobles, len(assets.Prenoms))
				}
				firstName := firstNames[nameIndex]
				nameIndex++
				usedCodes[firstName.Code] = true

				// Select the noble's location round-robin across starting armies.
				nobleLocationID := startID
				if len(armyTerritories) > 0 {
					nobleLocationID = armyTerritories[nobleIndex%len(armyTerritories)]
				}

				territory := territoryByID(state.Territories, nobleLocationID)
				state.Nobles = append(state.Nobles, models.Noble{
					ID:               models.NobleID(fmt.Sprintf("N%d", len(state.Nobles)+1)),
					Code:             firstName.Code,
					Name:             fmt.Sprintf("%s de %s", firstName.Name, territory.Name),
					Sex:              models.Sex(firstName.Sex),
					OwnerID:          player.ID,
					LocationID:       nobleLocationID,
					Status:           models.NobleStatusFree,
					LastEmissionTurn: 0,
				})
			}
		}
	}

	// The noble deck takes the names the starting nobles left free.
	startingCodes := make(map[string]bool, len(state.Nobles))
	for _, noble := range state.Nobles {
		startingCodes[noble.Code] = true
	}
	state.NobleDeck = buildNobleDeck(seed, state.Players, balance.NobleLimitMax, assets.Prenoms, startingCodes, CardinalCardCount(len(state.Players), balance.Religion))

	if err := state.Validate(); err != nil {
		return nil, fmt.Errorf("engine: create game: invalid generated state: %w", err)
	}
	return state, nil
}

// ResolveTurn parses and resolves one complete season without mutating game.
// Calendar advancement is deliberately kept here because Resolve and
// ResolveWinter are reusable season resolvers that do not own the calendar.
func ResolveTurn(game *models.GameState, balance assetgen.Balance, input OrdersInput) (TurnReport, error) {
	return ResolveTurnWith(game, balance, input, nil)
}

// ResolveTurnWith is ResolveTurn with flat force modifiers on some armies, for
// the combat simulator (see ArmyModifier); nil modifiers change nothing.
func ResolveTurnWith(game *models.GameState, balance assetgen.Balance, input OrdersInput, modifiers map[models.ArmyID]ArmyModifier) (TurnReport, error) {
	return resolveTurn(game, balance, input, modifiers, false, false)
}

// resolveTurn is ResolveTurnWith; checkCards reports the card plays the
// resolution would refuse (a card not in hand, an order that cannot be played)
// as input errors on their line of the special orders, instead of failing the
// whole turn, which the combat simulator needs to keep the other orders;
// preview stops once everything is validated and the chains received, and
// returns the receptions alone.
func resolveTurn(game *models.GameState, balance assetgen.Balance, input OrdersInput, modifiers map[models.ArmyID]ArmyModifier, checkCards, preview bool) (TurnReport, error) {
	if game == nil {
		return TurnReport{}, fmt.Errorf("engine: resolve turn: nil game state")
	}
	if err := game.Validate(); err != nil {
		return TurnReport{}, fmt.Errorf("engine: resolve turn: invalid game state: %w", err)
	}
	if GameFinished(game, balance) {
		return TurnReport{}, ErrGameFinished
	}
	if game.Phase() == models.TurnPhaseCandidacy {
		return resolveCandidacyTurn(game, balance, input)
	}

	inWinter := game.Phase() == models.TurnPhaseWinter
	inputErrors := &InputErrors{Errors: []InputError{}}
	if inWinter && len(input.Chains) != 0 {
		inputErrors.Errors = append(inputErrors.Errors, newInputError("", "", 0, "chains_in_winter", i18n.ErrorChainsInWinter))
	}

	players := playerSet(game)

	parsedChains := make([]parsedSubmission, 0, len(input.Chains))
	seenNobles := make(map[models.NobleID]bool)
	for _, submission := range input.Chains {
		if !players[submission.Player] {
			inputErrors.Errors = append(inputErrors.Errors, unknownPlayerError(submission.Player, submission.Noble))
			continue
		}
		if submission.ByArmy {
			parsed, errs := parseArmyChain(game, submission)
			inputErrors.Errors = append(inputErrors.Errors, errs...)
			if parsed != nil {
				parsedChains = append(parsedChains, *parsed)
			}
			continue
		}
		chain, parseErrors := orders.ParseChain(submission.Text, game)
		for _, parseError := range parseErrors {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, submission.Noble, parseError.Line, "parse_"+parseError.Code, parseError.MessageKey, parseError.MessageArgs...))
		}
		if len(parseErrors) != 0 {
			continue
		}

		noble, exists := findNoble(game.Nobles, chain.NobleID)
		if !exists {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, submission.Noble, 1, "unknown_noble", i18n.ErrorNobleUnknown))
			continue
		}
		if submission.Noble != "" && submission.Noble != models.NobleCode(noble.Code) {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, submission.Noble, 1, "noble_mismatch", i18n.ErrorNobleMismatch, submission.Noble, noble.Code))
			continue
		}
		if noble.OwnerID != submission.Player {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, models.NobleCode(noble.Code), 1, "noble_not_owned", i18n.ErrorNobleNotOwned, noble.Code, noble.OwnerID))
			continue
		}
		validationErrors := orders.ValidateChain(game, chain)
		for _, validationError := range validationErrors {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(
				submission.Player,
				models.NobleCode(noble.Code),
				validationError.Line,
				validationError.Code,
				validationError.MessageKey,
				validationError.MessageArgs...,
			))
		}
		if len(validationErrors) != 0 {
			continue
		}
		if seenNobles[noble.ID] {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, models.NobleCode(noble.Code), 1, "duplicate_emission", i18n.ErrorDuplicateEmission, noble.Code))
			continue
		}
		seenNobles[noble.ID] = true
		receptionError := orders.ValidateReceivingArmyOwnership(game, chain, noble.OwnerID)
		parsedChains = append(parsedChains, parsedSubmission{
			input:          submission,
			chain:          chain,
			noble:          noble,
			receptionError: receptionError,
		})
	}

	markSource(inputErrors.Errors, 0, InputSourceChain)

	winterErrorsStart := len(inputErrors.Errors)
	winterOrders := make(map[models.PlayerID][]models.WinterOrder)
	deckOrders := make(map[models.PlayerID][]models.DeckOrder)
	for _, submission := range input.Winter {
		if !players[submission.Player] {
			inputErrors.Errors = append(inputErrors.Errors, unknownPlayerError(submission.Player, ""))
			continue
		}
		sheet := orders.ParseWinterSheet(submission.Lines, game)
		parsed, parsedDeck, parseErrors := sheet.Orders, sheet.Deck, sheet.Errors
		if inWinter {
			// Candidacies are declared during the candidacy turn, never on the
			// winter sheet. A malformed K line only gets its parse error below.
			for index, order := range parsed {
				if order.Type == models.WinterOrderTypeCandidacy {
					inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, "", sheet.Lines[index], CandidacyOutOfTurn, i18n.ErrorCandidacyOutOfTurn))
				}
			}
		}
		for _, parseError := range parseErrors {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, "", parseError.Line, "parse_"+parseError.Code, parseError.MessageKey, parseError.MessageArgs...))
		}
		if len(parseErrors) == 0 && !inWinter && (len(parsed) != 0 || len(parsedDeck) != 0) {
			// The winter sheet exists in winter only: outside it, the card
			// orders of the noble deck travel with the special orders.
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, "", 0, "winter_out_of_season", i18n.ErrorWinterOutOfSeason))
			continue
		}
		if len(parseErrors) == 0 {
			winterOrders[submission.Player] = append(winterOrders[submission.Player], parsed...)
			deckOrders[submission.Player] = append(deckOrders[submission.Player], parsedDeck...)
		}
	}
	markSource(inputErrors.Errors, winterErrorsStart, InputSourceWinter)
	specialErrorsStart := len(inputErrors.Errors)
	for _, submission := range input.Special {
		if !players[submission.Player] {
			inputErrors.Errors = append(inputErrors.Errors, unknownPlayerError(submission.Player, ""))
			continue
		}
		parsed, parsedCards, parseErrors := orders.ParseSpecialOrders(submission.Text, game)
		for _, parseError := range parseErrors {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, "", parseError.Line, "parse_"+parseError.Code, parseError.MessageKey, parseError.MessageArgs...))
		}
		if len(parseErrors) == 0 {
			deckOrders[submission.Player] = append(deckOrders[submission.Player], parsed...)
			// Card orders keep the timing of the noble deck: they resolve
			// first, whatever the season (see ResolveWithOrders).
			winterOrders[submission.Player] = append(winterOrders[submission.Player], parsedCards...)
		}
	}

	inputErrors.Errors = append(inputErrors.Errors, giftInputErrors(game, balance, players, input.Special)...)
	markSource(inputErrors.Errors, specialErrorsStart, InputSourceSpecial)

	if len(inputErrors.Errors) != 0 {
		return TurnReport{}, inputErrors
	}

	working := cloneGameState(game)
	receptions := make([]ReceptionReport, 0, len(parsedChains))
	received := make([]receivedChain, 0, len(parsedChains))
	// Find target collisions before AssignChain can replace a previous chain or
	// consume an emitter's capacity.
	receivingArmies := make([]*models.Army, len(parsedChains))
	receptionCounts := make(map[models.ArmyID]int, len(parsedChains))
	for index, submission := range parsedChains {
		if submission.receptionError != nil {
			continue
		}
		army := orders.ReceivingArmy(working, submission.chain)
		receivingArmies[index] = army
		if army != nil {
			receptionCounts[army.ID]++
		}
	}
	for index, submission := range parsedChains {
		if submission.receptionError != nil {
			reception := ReceptionReport{
				Player:    submission.input.Player,
				Noble:     models.NobleCode(submission.noble.Code),
				NobleName: game.NobleDisplayName(submission.noble),
				Received:  false,
				Reason:    submission.receptionError.Error(),
			}
			if message, ok := orders.CatalogMessage(submission.receptionError); ok {
				reception.ReasonKey = message.Key
				reception.ReasonArgs = message.Args
			}
			receptions = append(receptions, reception)
			continue
		}
		if army := receivingArmies[index]; army != nil && receptionCounts[army.ID] > 1 {
			position := territoryByID(working.Territories, army.TerritoryID)
			positionReference := string(position.ID)
			receptions = append(receptions, ReceptionReport{
				Player:    submission.input.Player,
				Noble:     models.NobleCode(submission.noble.Code),
				NobleName: game.NobleDisplayName(submission.noble),
				Received:  false,
				Reason: fmt.Sprintf(
					"concurrent_reception: army at %q was targeted by %d chains in turn %d",
					positionReference,
					receptionCounts[army.ID],
					working.Turn,
				),
				ReasonKey:  i18n.ReceptionConcurrent,
				ReasonArgs: []any{positionReference, receptionCounts[army.ID], working.Turn},
			})
			continue
		}
		assign := orders.AssignChain
		if submission.byArmy {
			assign = func(game *models.GameState, chain models.Chain) error {
				return orders.AssignChainToArmy(game, chain, submission.input.Player)
			}
		}
		if err := assign(working, submission.chain); err != nil {
			reception := ReceptionReport{
				Player:    submission.input.Player,
				Noble:     models.NobleCode(submission.noble.Code),
				NobleName: game.NobleDisplayName(submission.noble),
				Received:  false,
				Reason:    err.Error(),
			}
			if message, ok := orders.CatalogMessage(err); ok {
				reception.ReasonKey = message.Key
				reception.ReasonArgs = message.Args
			}
			receptions = append(receptions, reception)
			continue
		}
		received = append(received, receivedChain{player: submission.input.Player, noble: models.NobleCode(submission.noble.Code), chain: submission.chain})
		receptions = append(receptions, ReceptionReport{
			Player:    submission.input.Player,
			Noble:     models.NobleCode(submission.noble.Code),
			NobleName: game.NobleDisplayName(submission.noble),
			Received:  true,
		})
	}

	if supportErrors := unplannedSupports(working, balance, received); len(supportErrors) != 0 {
		markSource(supportErrors, 0, InputSourceChain)
		return TurnReport{}, &InputErrors{Errors: supportErrors}
	}

	if checkCards && !inWinter {
		if cardErrors := validateCardLines(working, balance, input.Special, deckOrders); len(cardErrors) != 0 {
			return TurnReport{}, &InputErrors{Errors: cardErrors}
		}
	}

	if preview {
		return TurnReport{Receptions: receptions}, nil
	}

	var resolution Resolution
	var err error
	if inWinter {
		resolution, err = ResolveWinterWithDeckOrders(working, balance, winterOrders, deckOrders)
	} else {
		resolution, err = resolveFromControl(working, balance, deckOrders, winterOrders, nil, modifiers)
	}
	if err != nil {
		return TurnReport{}, err
	}

	result := resolution.State
	advanceCalendar(result)
	SeedRegionEffects(result)
	if err := result.Validate(); err != nil {
		return TurnReport{}, fmt.Errorf("engine: resolve turn: invalid advanced result: %w", err)
	}

	report := BuildTurnReportWithBalance(working, result, resolution.Events, receptions, balance.SpecialOrders.HandLimit, balance)
	report.State = result
	return report, nil
}

// advanceCalendar moves the state on to the next turn. When the turn that
// follows is the first of a winter in which an election is open and someone may
// stand, the candidacy turn is inserted before it: the calendar does not count
// it, so the season stays winter, read on the calendar turn the candidacy turn
// borrows.
func advanceCalendar(state *models.GameState) {
	toWinter := state.FollowedByWinter()
	state.Turn++
	state.Season = models.SeasonForTurn(state.CalendarTurn())
	if !toWinter {
		return
	}
	if keys, needed := candidacyCall(state); needed {
		state.CandidacyTurns++
		state.ElectionCall = &models.ElectionCall{Turn: state.Turn, Elections: keys}
	}
}

func territoryByID(territories []models.Territory, territoryID models.TerritoryID) models.Territory {
	for _, territory := range territories {
		if territory.ID == territoryID {
			return territory
		}
	}
	return models.Territory{ID: territoryID}
}

func findNoble(nobles []models.Noble, nobleID models.NobleID) (models.Noble, bool) {
	for _, noble := range nobles {
		if noble.ID == nobleID {
			return noble, true
		}
	}
	return models.Noble{}, false
}

func newSetupRNG(seed string) *rand.Rand {
	digest := sha256.Sum256([]byte(seed + "|setup-nobles"))
	return rand.New(rand.NewPCG(binary.BigEndian.Uint64(digest[:8]), binary.BigEndian.Uint64(digest[8:16])))
}

func shuffleSetupNames[T any](rng *rand.Rand, values []T) {
	for index := len(values) - 1; index > 0; index-- {
		swap := rng.IntN(index + 1)
		values[index], values[swap] = values[swap], values[index]
	}
}
