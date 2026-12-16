package engine

import (
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// The candidacy turn (the call to candidacies) is inserted before a winter in
// which an election is open. It is a real turn, so deadlines and the rhythm
// work unchanged, but the calendar does not count it (models.CalendarTurn) and
// nothing happens in it except the candidacies: no deck draw, supply, income or
// region effect. Its sheet accepts K E, K P and K R lines only. The candidacies
// are public and binding; the winter checks them again against the world it
// opens with (see resolveWinterElections).

// CandidacyTurnOnly is the code of the input error given to every order, other
// than a candidacy, sent during the candidacy turn.
const CandidacyTurnOnly = "candidacy_turn_only"

// CandidacyReport is one candidacy declared during the candidacy turn, public.
type CandidacyReport struct {
	Kind      models.ElectionKind `json:"kind"`
	Region    models.RegionID     `json:"region,omitempty"`
	Seat      models.TerritoryID  `json:"seat,omitempty"`
	Noble     models.NobleID      `json:"noble"`
	NobleCode models.NobleCode    `json:"nobleCode"`
	NobleName string              `json:"nobleName"`
	Owner     models.PlayerID     `json:"owner"`
}

// declaredCandidacy is a candidacy line of a sheet: who files it, the order and
// the line of the sheet it comes from.
type declaredCandidacy struct {
	electionOrder
	line int
}

// candidacyContext is the registry of the called elections read on the state of
// the candidacy turn. The context only reads the state (the registry and the
// filed candidacies live on the context), so the state is not cloned.
func candidacyContext(game *models.GameState, balance assetgen.Balance) *resolutionContext {
	ctx := newResolutionContext(game, balance)
	ctx.openElections()
	return ctx
}

// eligibleHouses lists the houses that own at least one noble who may stand in
// one of the elections of the registry.
func (ctx *resolutionContext) eligibleHouses() map[models.PlayerID]bool {
	houses := map[models.PlayerID]bool{}
	for _, open := range ctx.elections {
		for i := range ctx.state.Nobles {
			noble := &ctx.state.Nobles[i]
			if !houses[noble.OwnerID] && open.eligible(noble) == "" {
				houses[noble.OwnerID] = true
			}
		}
	}
	return houses
}

// candidacyCall reads the registry of the winter that state opens once: the
// elections open, in the order of the winter, and whether a candidacy turn is
// needed (an election is open and at least one noble may stand in it).
func candidacyCall(state *models.GameState) (keys []models.CalledElection, needed bool) {
	ctx := candidacyContext(state, assetgen.Balance{})
	return ctx.calledElectionKeys(), len(ctx.eligibleHouses()) != 0
}

// OpenElectionKeys lists the elections that would be open if the winter began
// on state, in the order of the winter (bishoprics by region, the conclave, then
// the throne): what the candidacy turn freezes as its call. Tests and demo
// scenarios forge a candidacy turn with it.
func OpenElectionKeys(state *models.GameState) []models.CalledElection {
	keys, _ := candidacyCall(state)
	return keys
}

// unknownPlayerError is the input error of a submission sent by a player who is
// not in the game.
func unknownPlayerError(player models.PlayerID, noble models.NobleCode) InputError {
	return newInputError(player, noble, 0, "unknown_player", i18n.ErrorUnknownPlayer, player)
}

// hasSheetContent reports whether a text holds a line besides blanks and comments.
func hasSheetContent(text string) bool {
	for _, line := range strings.Split(text, "\n") {
		if orders.FirstField(line) != "" {
			return true
		}
	}
	return false
}

// isCandidacyParseError reports whether a sheet line that failed to parse is a
// candidacy (K) line, whose parse error the candidacy turn reports as such.
func isCandidacyParseError(line orders.WinterSheetLine) bool {
	return line.Error != nil && line.Keyword == "K"
}

// classifyCandidacy checks a candidacy against the registry of the call: the
// election is called, the noble is the player's and may stand, and the player
// files one candidacy per election. A valid candidacy is filed on the context
// and comes back with its election and noble; a refused one comes back with its
// rejection reason (and the noble, when it exists but is not the player's).
// Resolving the candidacy turn and previewing a sheet share it.
func (ctx *resolutionContext) classifyCandidacy(playerID models.PlayerID, order models.WinterOrder) (open *election, noble *models.Noble, reason string) {
	open = ctx.matchElection(order)
	if open == nil {
		return nil, nil, "election_not_open"
	}
	noble = ctx.noblesByID[ctx.noblesByCode[order.NobleCode]]
	if reason = open.fileCandidate(playerID, noble); reason != "" {
		return nil, noble, reason
	}
	return open, noble, ""
}

// candidacyRejectionError turns the reason a candidacy is refused with into the
// input error of the sheet line.
func candidacyRejectionError(player models.PlayerID, order models.WinterOrder, line int, reason string, owner models.PlayerID) InputError {
	code := order.NobleCode
	switch reason {
	case "unknown_noble":
		return newInputError(player, code, line, reason, i18n.ErrorCandidacyUnknownNoble, code)
	case "noble_not_owned":
		return newInputError(player, code, line, reason, i18n.ErrorNobleNotOwned, code, owner)
	case "election_not_open":
		return newInputError(player, code, line, reason, i18n.ErrorCandidacyElectionClosed)
	case "candidacy_already_filed":
		return newInputError(player, code, line, reason, i18n.ErrorCandidacyAlreadyFiled)
	}
	return newInputError(player, code, line, reason, i18n.ErrorCandidacyNotEligible, code)
}

// resolveCandidacyTurn resolves the candidacy turn: it validates every sheet,
// records the candidacies and moves on to the winter. The state changes only
// by Candidacies and by the calendar.
func resolveCandidacyTurn(game *models.GameState, balance assetgen.Balance, input OrdersInput) (TurnReport, error) {
	players := playerSet(game)
	ctx := candidacyContext(game, balance)
	inputErrors := &InputErrors{Errors: []InputError{}}

	for _, submission := range input.Chains {
		if !players[submission.Player] {
			inputErrors.Errors = append(inputErrors.Errors, unknownPlayerError(submission.Player, submission.Noble))
			continue
		}
		inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, submission.Noble, 0, CandidacyTurnOnly, i18n.ErrorCandidacyTurnOnly))
	}
	markSource(inputErrors.Errors, 0, InputSourceChain)

	winterErrorsStart := len(inputErrors.Errors)
	var declared []declaredCandidacy
	for _, submission := range input.Winter {
		if !players[submission.Player] {
			inputErrors.Errors = append(inputErrors.Errors, unknownPlayerError(submission.Player, ""))
			continue
		}
		for _, line := range orders.ParseWinterSheetLines(submission.Lines, game) {
			switch {
			case line.Winter != nil && line.Winter.Type == models.WinterOrderTypeCandidacy:
				declared = append(declared, declaredCandidacy{
					electionOrder: electionOrder{playerID: submission.Player, order: *line.Winter},
					line:          line.Line,
				})
			case isCandidacyParseError(line):
				inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, "", line.Line, "parse_"+line.Error.Code, line.Error.MessageKey, line.Error.MessageArgs...))
			default:
				inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, "", line.Line, CandidacyTurnOnly, i18n.ErrorCandidacyTurnOnly))
			}
		}
	}
	// Each candidacy is checked on the state of the call, like the winter will
	// check it again: the noble is the player's and may stand, the election is
	// called, and the player files one candidacy per election.
	var candidacies []models.Candidacy
	var events []Event
	for _, recorded := range declared {
		open, noble, reason := ctx.classifyCandidacy(recorded.playerID, recorded.order)
		if reason != "" {
			var owner models.PlayerID
			if noble != nil {
				owner = noble.OwnerID
			}
			inputErrors.Errors = append(inputErrors.Errors, candidacyRejectionError(recorded.playerID, recorded.order, recorded.line, reason, owner))
			continue
		}
		candidacies = append(candidacies, models.Candidacy{
			Kind: open.key.kind, Region: open.key.region, NobleID: noble.ID, PlayerID: recorded.playerID,
		})
		events = append(events, Event{
			Type:      EventTypeCandidacyDeclared,
			Phase:     winterPhase,
			OwnerID:   recorded.playerID,
			NobleID:   noble.ID,
			NobleCode: models.NobleCode(noble.Code),
			NobleName: ctx.state.NobleDisplayName(*noble),
			Election:  &ElectionResult{Kind: open.key.kind, Region: open.key.region, Seat: open.seat, Candidates: []ElectionCandidate{}},
		})
	}
	markSource(inputErrors.Errors, winterErrorsStart, InputSourceWinter)

	specialErrorsStart := len(inputErrors.Errors)
	for _, submission := range input.Special {
		if !players[submission.Player] {
			inputErrors.Errors = append(inputErrors.Errors, unknownPlayerError(submission.Player, ""))
			continue
		}
		if hasSheetContent(submission.Text) {
			inputErrors.Errors = append(inputErrors.Errors, newInputError(submission.Player, "", 0, CandidacyTurnOnly, i18n.ErrorCandidacyTurnOnly))
		}
	}
	markSource(inputErrors.Errors, specialErrorsStart, InputSourceSpecial)
	if len(inputErrors.Errors) != 0 {
		return TurnReport{}, inputErrors
	}

	result := cloneGameState(game)
	result.Candidacies = candidacies
	advanceCalendar(result)
	SeedRegionEffects(result)
	if err := result.Validate(); err != nil {
		return TurnReport{}, err
	}
	report := BuildTurnReportWithBalance(game, result, events, nil, balance.SpecialOrders.HandLimit, balance)
	report.State = result
	return report, nil
}
