// Package turn owns the turn lifecycle shared by every game backend: the
// hotseat session, the memory store and the Firestore store.
//
// It decides how a player's submission is normalized and validated, which
// players the turn still waits for, how submissions are combined and resolved,
// and when a game is over. It performs no I/O and knows nothing about
// persistence, locking or HTTP; backends keep those concerns and call these
// functions so the rules cannot drift between them.
package turn

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/engine/orders"
	"github.com/fogfactory/crown-and-borough/internal/i18n"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// PrivacyTracker is called immediately after the engine has produced the next
// state and report, while the game is exclusively held by the caller. It is an
// injection point for server-side privacy metadata; the engine itself never
// needs to know about viewers.
type PrivacyTracker func(before, after *models.GameState, input engine.OrdersInput, report engine.TurnReport)

// NormalizeSubmission assigns every order of input to playerID. An order that
// already names another player is rejected, so a client can never submit on
// someone else's behalf. The returned error is an *engine.InputErrors.
func NormalizeSubmission(playerID models.PlayerID, input engine.OrdersInput) (engine.OrdersInput, error) {
	normalized := CloneOrders(input)
	inputErrors := &engine.InputErrors{Errors: []engine.InputError{}}
	foreign := func(noble models.NobleCode, key string, index int, owner models.PlayerID) {
		args := []any{index + 1, owner}
		inputErrors.Errors = append(inputErrors.Errors, engine.InputError{
			Player:      playerID,
			Noble:       noble,
			Code:        "foreign_player_order",
			Message:     i18n.EnglishText(i18n.Message{Key: key, Args: args}),
			MessageKey:  key,
			MessageArgs: args,
		})
	}
	for index := range normalized.Chains {
		chain := &normalized.Chains[index]
		if chain.Player != "" && chain.Player != playerID {
			foreign(chain.Noble, i18n.ErrorForeignChain, index, chain.Player)
			continue
		}
		chain.Player = playerID
	}
	for index := range normalized.Winter {
		winter := &normalized.Winter[index]
		if winter.Player != "" && winter.Player != playerID {
			foreign("", i18n.ErrorForeignWinter, index, winter.Player)
			continue
		}
		winter.Player = playerID
	}
	for index := range normalized.Special {
		special := &normalized.Special[index]
		if special.Player != "" && special.Player != playerID {
			foreign("", i18n.ErrorForeignWinter, index, special.Player)
			continue
		}
		special.Player = playerID
	}
	if len(inputErrors.Errors) != 0 {
		return engine.OrdersInput{}, inputErrors
	}
	return normalized, nil
}

// ValidateSubmission checks one player's normalized submission against the
// current state without keeping any result, so an invalid submission is
// rejected before it is stored.
func ValidateSubmission(state *models.GameState, balance assetgen.Balance, input engine.OrdersInput) error {
	_, err := engine.ResolveTurn(state, balance, input)
	extra := engine.ValidateAppeasements(state, balance, input)
	if len(extra) == 0 {
		return err
	}
	var inputErrors *engine.InputErrors
	switch {
	case errors.As(err, &inputErrors):
		inputErrors.Errors = append(inputErrors.Errors, extra...)
		return inputErrors
	case err != nil:
		return err
	}
	return &engine.InputErrors{Errors: extra}
}

// Progress splits the players of state into those who submitted and those the
// turn still waits for. Players who neither submitted nor must submit (see
// engine.PlayerMustSubmit) appear in neither list.
func Progress(state *models.GameState, hasSubmitted func(models.PlayerID) bool) (submitted, remaining []models.PlayerID) {
	submitted = []models.PlayerID{}
	remaining = []models.PlayerID{}
	if state == nil {
		return submitted, remaining
	}
	for _, player := range state.Players {
		switch {
		case hasSubmitted(player.ID):
			submitted = append(submitted, player.ID)
		case engine.PlayerMustSubmit(state, player.ID):
			remaining = append(remaining, player.ID)
		}
	}
	return submitted, remaining
}

// CombineSubmissions merges every stored submission, in player order, into the
// single input resolved by the engine. Players without a submission simply
// contribute no orders.
func CombineSubmissions(state *models.GameState, submissions map[models.PlayerID]engine.OrdersInput) engine.OrdersInput {
	combined := engine.OrdersInput{
		Chains:  []engine.ChainSubmission{},
		Winter:  []engine.WinterSubmission{},
		Special: []engine.DeckSubmission{},
	}
	if state == nil {
		return combined
	}
	for _, player := range state.Players {
		input, ok := submissions[player.ID]
		if !ok {
			continue
		}
		combined.Chains = append(combined.Chains, input.Chains...)
		combined.Winter = append(combined.Winter, input.Winter...)
		combined.Special = append(combined.Special, input.Special...)
	}
	return combined
}

// Resolution is the outcome of resolving one turn from stored submissions.
type Resolution struct {
	Input  engine.OrdersInput
	Report engine.TurnReport
}

// Resolve resolves the current turn from every stored submission. The
// privacy tracker, when set, annotates the next state before it is validated.
// The input state is never mutated.
func Resolve(state *models.GameState, balance assetgen.Balance, submissions map[models.PlayerID]engine.OrdersInput, tracker PrivacyTracker) (Resolution, error) {
	combined := CombineSubmissions(state, submissions)
	report, err := engine.ResolveTurn(state, balance, combined)
	if err != nil {
		return Resolution{}, err
	}
	if tracker != nil {
		tracker(state, report.State, combined, report)
	}
	if err := report.State.Validate(); err != nil {
		return Resolution{}, fmt.Errorf("turn: resolved state is invalid: %w", err)
	}
	return Resolution{Input: combined, Report: report}, nil
}

// Outcome reports whether the game is over and, if so, its winner. A finished
// game without a winner is an exact score tie.
func Outcome(state *models.GameState, balance assetgen.Balance) (finished bool, winner *models.PlayerID) {
	if !engine.GameFinished(state, balance) {
		return false, nil
	}
	return true, engine.WinnerForFinishedGame(state, balance)
}

// CloneOrders copies every order list of input, including special orders.
func CloneOrders(input engine.OrdersInput) engine.OrdersInput {
	return engine.OrdersInput{
		Chains:  append([]engine.ChainSubmission(nil), input.Chains...),
		Winter:  append([]engine.WinterSubmission(nil), input.Winter...),
		Special: append([]engine.DeckSubmission(nil), input.Special...),
	}
}

// SealDraftsReport returns the submissions the resolution reads once the
// drafts are sealed: the sealed orders plus, for every house that has not
// sealed, the lines of its draft that are valid (see ValidLines). A house whose
// draft has no valid line left plays with no orders; a house that already
// sealed orders keeps them. Neither input map is modified; without drafts,
// submissions itself is returned and must be treated as read-only.
//
// It also returns what it set aside, to put in the turn report: one discard
// per removed line or chain, and one for a draft read no further. The discards
// follow the player order of the state, then the source and line of each
// entry; a draft that validates fully yields none.
func SealDraftsReport(state *models.GameState, balance assetgen.Balance, submissions, drafts map[models.PlayerID]engine.OrdersInput) (sealed map[models.PlayerID]engine.OrdersInput, discards []engine.OrderDiscard) {
	if len(drafts) == 0 {
		return submissions, nil
	}
	// The state's player order first, then any other owner by identifier.
	players := make([]models.PlayerID, 0, len(drafts))
	if state != nil {
		for _, player := range state.Players {
			if _, ok := drafts[player.ID]; ok {
				players = append(players, player.ID)
			}
		}
	}
	others := slices.DeleteFunc(slices.Sorted(maps.Keys(drafts)), func(id models.PlayerID) bool {
		return slices.Contains(players, id)
	})
	players = append(players, others...)
	sealed = make(map[models.PlayerID]engine.OrdersInput, len(submissions)+len(drafts))
	maps.Copy(sealed, submissions)
	for _, playerID := range players {
		if _, ok := sealed[playerID]; ok {
			continue
		}
		valid, dropped, ok := ValidLines(state, balance, drafts[playerID])
		for _, discard := range dropped {
			discard.Player = playerID
			discards = append(discards, discard)
		}
		if !ok {
			continue
		}
		sealed[playerID] = valid
	}
	return sealed, discards
}

// Codes of the discards that no engine error gives.
const (
	discardNoValidLine  = "no_valid_line"
	discardInvalidDraft = "invalid_draft"
)

// ValidLines keeps of a draft what validates on its own: the chains, the
// winter lines and the special order lines that the engine accepts. A draft
// that validates as it is comes back unchanged (even empty). Otherwise the
// entries the engine rejects are removed, pass after pass (a later check, such
// as the support of a chain, only shows once the earlier ones are clean), and
// ok is false when nothing valid remains or an error cannot be attributed to
// an entry. The input is never modified.
//
// dropped says what was set aside, without the player: a "line" discard per
// removed entry carrying the engine error, then, when ok is false, a single
// "draft" discard saying why the whole draft is not read (an unattributable
// error then replaces the line discards, since nothing is read).
func ValidLines(state *models.GameState, balance assetgen.Balance, input engine.OrdersInput) (valid engine.OrdersInput, dropped []engine.OrderDiscard, ok bool) {
	// The common case, a draft that validates as it is, copies nothing.
	firstErr := ValidateSubmission(state, balance, input)
	if firstErr == nil {
		return input, nil, true
	}
	current := CloneOrders(input)
	bound := len(current.Chains) + len(current.Winter) + len(current.Special) + 2
	for _, entry := range current.Winter {
		bound += strings.Count(entry.Lines, "\n") + 1
	}
	for _, entry := range current.Special {
		bound += strings.Count(entry.Text, "\n") + 1
	}
	whole := func(discard engine.OrderDiscard) (engine.OrdersInput, []engine.OrderDiscard, bool) {
		discard.Scope = engine.DiscardScopeDraft
		return engine.OrdersInput{}, []engine.OrderDiscard{discard}, false
	}
	for pass := 0; pass < bound; pass++ {
		err := firstErr
		if pass > 0 {
			err = ValidateSubmission(state, balance, current)
		}
		if err == nil {
			if pass > 0 && !hasOrders(current) {
				dropped = sortDiscards(dropped)
				return engine.OrdersInput{}, append(dropped, engine.OrderDiscard{
					Scope: engine.DiscardScopeDraft, Code: discardNoValidLine, Message: "no valid line remains in the sketch",
				}), false
			}
			return current, sortDiscards(dropped), true
		}
		var inputErrors *engine.InputErrors
		if !errors.As(err, &inputErrors) || len(inputErrors.Errors) == 0 {
			return whole(engine.OrderDiscard{Code: discardInvalidDraft, Message: err.Error()})
		}
		if !removeInvalid(state, &current, inputErrors.Errors) {
			return whole(discardOf(inputErrors.Errors[0]))
		}
		for _, found := range inputErrors.Errors {
			line := discardOf(found)
			line.Scope = engine.DiscardScopeLine
			dropped = append(dropped, line)
		}
	}
	return whole(engine.OrderDiscard{Code: discardInvalidDraft, Message: "the sketch could not be reduced to valid lines"})
}

// discardOf is the discard an engine error stands for, without its scope.
func discardOf(found engine.InputError) engine.OrderDiscard {
	return engine.OrderDiscard{
		Source: found.Source, Noble: found.Noble, Line: found.Line, Code: found.Code,
		Message: found.Message, MessageKey: found.MessageKey, MessageArgs: found.MessageArgs,
	}
}

// sortDiscards orders discards by source (chains, winter, special, then the
// errors without source) and, outside the chains, by line; the removal order
// is kept otherwise.
func sortDiscards(discards []engine.OrderDiscard) []engine.OrderDiscard {
	rank := func(source string) int {
		switch source {
		case engine.InputSourceChain:
			return 0
		case engine.InputSourceWinter:
			return 1
		case engine.InputSourceSpecial:
			return 2
		}
		return 3
	}
	slices.SortStableFunc(discards, func(a, b engine.OrderDiscard) int {
		if d := rank(a.Source) - rank(b.Source); d != 0 {
			return d
		}
		if a.Source == engine.InputSourceChain {
			return 0
		}
		return a.Line - b.Line
	})
	return discards
}

func hasOrders(input engine.OrdersInput) bool {
	return len(input.Chains) != 0 || len(input.Winter) != 0 || len(input.Special) != 0
}

// removeInvalid drops from input the entries the errors point at and reports
// whether it removed anything. Chains are dropped whole (their lines depend on
// each other), winter and special texts line by line. Lines are blanked, not
// deleted, so the line numbers of the other errors stay valid.
func removeInvalid(state *models.GameState, input *engine.OrdersInput, errs []engine.InputError) bool {
	changed := false
	droppedChains := make(map[int]bool)
	droppedWinter := make(map[int]bool)
	droppedSpecial := make(map[int]bool)
	for _, found := range errs {
		switch found.Source {
		case engine.InputSourceChain:
			index := chainIndex(input.Chains, droppedChains, found)
			if index < 0 {
				return false
			}
			droppedChains[index] = true
			changed = true
		case engine.InputSourceWinter:
			if found.Line > 0 {
				for index := range input.Winter {
					if input.Winter[index].Player == found.Player {
						input.Winter[index].Lines = blankLine(input.Winter[index].Lines, found.Line)
						changed = true
					}
				}
				continue
			}
			for index := range input.Winter {
				if input.Winter[index].Player == found.Player {
					droppedWinter[index] = true
					changed = true
				}
			}
		case engine.InputSourceSpecial:
			if found.Line > 0 {
				for index := range input.Special {
					if input.Special[index].Player == found.Player {
						input.Special[index].Text = blankLine(input.Special[index].Text, found.Line)
						changed = true
					}
				}
				continue
			}
			for index := range input.Special {
				if input.Special[index].Player == found.Player {
					droppedSpecial[index] = true
					changed = true
				}
			}
		default:
			// Appeasement errors carry no source: they name the cleric the
			// special order targets.
			if removeAppeasement(state, input, found) {
				changed = true
				continue
			}
			for index := range input.Special {
				if input.Special[index].Player == found.Player {
					droppedSpecial[index] = true
					changed = true
				}
			}
		}
	}
	if !changed {
		return false
	}
	input.Chains = dropIndexes(input.Chains, droppedChains)
	input.Winter = dropIndexes(input.Winter, droppedWinter)
	input.Special = dropIndexes(input.Special, droppedSpecial)
	input.Winter = slices.DeleteFunc(input.Winter, func(entry engine.WinterSubmission) bool { return strings.TrimSpace(entry.Lines) == "" })
	input.Special = slices.DeleteFunc(input.Special, func(entry engine.DeckSubmission) bool { return strings.TrimSpace(entry.Text) == "" })
	return true
}

// NameUnlockedOnSealBreak reports whether breaking a seal in turnNumber gives
// the house name back: the first sealing locks it, and only the first turn
// has resolved nothing with that name yet.
func NameUnlockedOnSealBreak(turnNumber int) bool {
	return turnNumber <= 1
}

// chainIndex finds the chain an error is about: the one for its noble, the
// last of them for a duplicate emission (the first one is the legitimate
// emission). Chains already dropped in this pass are skipped; -1 means the
// error cannot be attributed.
func chainIndex(chains []engine.ChainSubmission, dropped map[int]bool, found engine.InputError) int {
	match := -1
	for index, chain := range chains {
		if chain.Noble != found.Noble || chain.Player != found.Player || dropped[index] {
			continue
		}
		if found.Code != "duplicate_emission" {
			return index
		}
		match = index
	}
	if match >= 0 || found.Noble == "" {
		return match
	}
	// The noble of a submission is optional: the engine then reads it from the
	// header of the text, and reports its errors under that code.
	for index, chain := range chains {
		if chain.Noble == "" && chain.Player == found.Player && !dropped[index] && headerCode(chain.Text) == strings.ToUpper(string(found.Noble)) {
			return index
		}
	}
	return -1
}

// headerCode is the first word of the first non-empty line of a chain text,
// read the way the order parser reads it: comments cut, upper case.
func headerCode(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if comment := strings.IndexByte(line, '#'); comment >= 0 {
			line = line[:comment]
		}
		if fields := strings.Fields(strings.ToUpper(line)); len(fields) > 0 {
			return fields[0]
		}
	}
	return ""
}

// blankLine empties the 1-based line of text, keeping the others where they are.
func blankLine(text string, line int) string {
	lines := strings.Split(text, "\n")
	if line >= 1 && line <= len(lines) {
		lines[line-1] = ""
	}
	return strings.Join(lines, "\n")
}

// removeAppeasement blanks the special order lines an appeasement error is
// about: the appeasements of the cleric it names (all of them, or all but the
// first for a cleric played twice).
func removeAppeasement(state *models.GameState, input *engine.OrdersInput, found engine.InputError) bool {
	if state == nil || found.Noble == "" {
		return false
	}
	changed := false
	seen := false
	for index := range input.Special {
		entry := &input.Special[index]
		if entry.Player != found.Player {
			continue
		}
		for _, line := range orders.ParseSpecialLines(entry.Text, state) {
			if line.Deck == nil || !line.Deck.Type.IsAppeasement() {
				continue
			}
			code := ""
			for _, noble := range state.Nobles {
				if noble.ID == line.Deck.TargetNobleID {
					code = noble.Code
				}
			}
			if models.NobleCode(code) != found.Noble {
				continue
			}
			if found.Code == "appeasement_already_played" && !seen {
				seen = true
				continue
			}
			entry.Text = blankLine(entry.Text, line.Line)
			changed = true
		}
	}
	return changed
}

// dropIndexes returns entries without the ones at the dropped indexes.
func dropIndexes[T any](entries []T, dropped map[int]bool) []T {
	if len(dropped) == 0 {
		return entries
	}
	kept := make([]T, 0, len(entries))
	for index, entry := range entries {
		if !dropped[index] {
			kept = append(kept, entry)
		}
	}
	return kept
}
