// Package mcp serves the learning codex to AI agents and to players'
// assistants through the Model Context Protocol, read-only: it holds no game
// state and sends no order. It is a second adapter over the same loader as the
// REST API and the web client (assetgen.LoadCodex), and the only package of the
// server that depends on the MCP SDK.
package mcp

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
)

const (
	serverName         = "crown-and-borough-codex"
	serverVersion      = "1.0.0"
	defaultLimit       = 10
	maxLimit           = 50
	serverInstructions = `Crown & Borough is a medieval strategy game played by writing secret orders that are resolved at the same time. ` +
		`These tools give read-only access to the player rules, organised as short decks, learning journeys and profiles. ` +
		`Start with get_journey with an empty id to list the journeys and the profiles (diplomacy, fief, beginner, beginner-next, veteran). ` +
		`Use search to find a rule, a term or an order example, get_rule for the canonical text of a rule by its id, and get_concept for a definition. ` +
		`Every slide and concept lists the rule ids it cites. Nothing here gives access to a game in progress.`
)

// NewHandler serves the codex over the Streamable HTTP transport, without
// sessions: every request is independent, as the tools hold no state.
func NewHandler(codex assetgen.Codex, rules assetgen.Rules) http.Handler {
	server := NewServer(codex, rules)
	return sdk.NewStreamableHTTPHandler(func(*http.Request) *sdk.Server { return server }, &sdk.StreamableHTTPOptions{
		Stateless:    true,
		JSONResponse: true,
	})
}

// NewServer builds the MCP server with its five read-only tools.
func NewServer(codex assetgen.Codex, rules assetgen.Rules) *sdk.Server {
	server := sdk.NewServer(&sdk.Implementation{Name: serverName, Version: serverVersion}, &sdk.ServerOptions{
		Instructions: serverInstructions,
	})
	tools := &tools{codex: codex, rules: rules}
	readOnly := &sdk.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true}
	closedWorld := false
	readOnly.OpenWorldHint = &closedWorld

	sdk.AddTool(server, &sdk.Tool{
		Name:        "search",
		Description: "Search the rules, mechanics, order examples and edge cases. Returns ranked concepts and slides, each with the ids of the rules it cites.",
		Annotations: readOnly,
	}, tools.search)
	sdk.AddTool(server, &sdk.Tool{
		Name:        "get_journey",
		Description: "Follow a structured learning path. With an empty id, lists the journeys and the profiles. With a journey id, returns its decks in order. With a profile id (diplomacy, fief, beginner, beginner-next, veteran), returns the decks that profile reads, already reduced to the essential slides.",
		Annotations: readOnly,
	}, tools.getJourney)
	sdk.AddTool(server, &sdk.Tool{
		Name:        "get_deck",
		Description: "Get a deck: a short series of slides on one topic, with their cited rule ids and optional quiz.",
		Annotations: readOnly,
	}, tools.getDeck)
	sdk.AddTool(server, &sdk.Tool{
		Name:        "get_concept",
		Description: "Look up the definition of a game term by id, name or alias (for example support-cut, \"soutien coupé\" or \"famine\").",
		Annotations: readOnly,
	}, tools.getConcept)
	sdk.AddTool(server, &sdk.Tool{
		Name:        "get_rule",
		Description: "Get the exact text of a passage of the player rules, from the rule id that slides and concepts cite (for example rules-support-cut).",
		Annotations: readOnly,
	}, tools.getRule)
	return server
}

type tools struct {
	codex assetgen.Codex
	rules assetgen.Rules
}

// language resolves the language of a call, French by default.
func (t *tools) language(lang string) (string, assetgen.CodexLanguage, error) {
	if strings.TrimSpace(lang) == "" {
		lang = assetgen.DefaultRulesLanguage
	}
	lang = strings.ToLower(strings.TrimSpace(lang))
	corpus, ok := t.codex.Language(lang)
	if !ok {
		return "", assetgen.CodexLanguage{}, fmt.Errorf("language %q is not available, use one of: %s", lang, strings.Join(t.codex.Languages(), ", "))
	}
	return lang, corpus, nil
}

func text(markdown string) *sdk.CallToolResult {
	return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: markdown}}}
}

// --- search -----------------------------------------------------------------

// SearchInput is the input of the search tool.
type SearchInput struct {
	Query string `json:"query" jsonschema:"words to look for, in the language of the codex"`
	Lang  string `json:"lang,omitempty" jsonschema:"fr (default) or en"`
	Limit int    `json:"limit,omitempty" jsonschema:"maximum number of results, 10 by default, 50 at most"`
}

// SearchOutput is the output of the search tool.
type SearchOutput struct {
	Results []assetgen.CodexResult `json:"results"`
}

func (t *tools) search(_ context.Context, _ *sdk.CallToolRequest, in SearchInput) (*sdk.CallToolResult, SearchOutput, error) {
	_, corpus, err := t.language(in.Lang)
	if err != nil {
		return nil, SearchOutput{}, err
	}
	if strings.TrimSpace(in.Query) == "" {
		return nil, SearchOutput{}, fmt.Errorf("query is required")
	}
	limit := in.Limit
	if limit <= 0 {
		limit = defaultLimit
	}
	if limit > maxLimit {
		limit = maxLimit
	}
	results := corpus.Search(in.Query, limit)
	if results == nil {
		results = []assetgen.CodexResult{}
	}
	var out strings.Builder
	if len(results) == 0 {
		fmt.Fprintf(&out, "No result for %q.\n", in.Query)
	}
	for index, result := range results {
		where := result.ID
		if result.Deck != "" {
			where = result.Deck + "/" + result.ID
		}
		fmt.Fprintf(&out, "%d. [%s] %s (%s)\n   %s\n   cites: %s\n", index+1, result.Type, result.Title, where,
			strings.ReplaceAll(result.Excerpt, "\n", " "), strings.Join(result.Cites, ", "))
	}
	return text(out.String()), SearchOutput{Results: results}, nil
}

// --- get_journey ------------------------------------------------------------

// GetJourneyInput is the input of the get_journey tool.
type GetJourneyInput struct {
	ID   string `json:"id,omitempty" jsonschema:"a journey id or a profile id; empty lists them all"`
	Lang string `json:"lang,omitempty" jsonschema:"fr (default) or en"`
}

// JourneyOutput is the output of get_journey. Kind says which of the other
// fields is set: "catalog", "journey" or "profile".
type JourneyOutput struct {
	Kind     string                       `json:"kind"`
	Journeys []assetgen.CodexJourney      `json:"journeys,omitempty"`
	Profiles []assetgen.CodexTrack        `json:"profiles,omitempty"`
	Journey  *JourneyWithDecks            `json:"journey,omitempty"`
	Profile  *assetgen.CodexResolvedTrack `json:"profile,omitempty"`
}

// JourneyWithDecks is a journey with the decks it lists, in order.
type JourneyWithDecks struct {
	assetgen.CodexJourney
	DeckList []assetgen.CodexDeck `json:"deck_list"`
}

func (t *tools) getJourney(_ context.Context, _ *sdk.CallToolRequest, in GetJourneyInput) (*sdk.CallToolResult, JourneyOutput, error) {
	_, corpus, err := t.language(in.Lang)
	if err != nil {
		return nil, JourneyOutput{}, err
	}
	id := strings.TrimSpace(in.ID)
	var out strings.Builder

	if id == "" {
		fmt.Fprintln(&out, "# Profiles (get_journey with the profile id)")
		for _, track := range corpus.Tracks {
			fmt.Fprintf(&out, "- %s: %s. %s\n", track.ID, track.Title, track.Assumes)
		}
		fmt.Fprintln(&out, "\n# Journeys (get_journey with the journey id)")
		for _, journey := range corpus.Journeys {
			fmt.Fprintf(&out, "- %s: %s, decks %s\n", journey.ID, journey.Title, strings.Join(journey.Decks, ", "))
		}
		return text(out.String()), JourneyOutput{Kind: "catalog", Journeys: corpus.Journeys, Profiles: corpus.Tracks}, nil
	}

	if resolved, ok := corpus.ResolveTrack(id); ok {
		fmt.Fprintf(&out, "# Profile %s: %s\n%s\nDone when: %s\n", resolved.ID, resolved.Title, resolved.Assumes, resolved.DoneWhen)
		for index, deck := range resolved.DeckList {
			fmt.Fprintf(&out, "\n## Step %d (%s)\n", index+1, deck.Mode)
			writeDeck(&out, deck.CodexDeck, 3)
		}
		return text(out.String()), JourneyOutput{Kind: "profile", Profile: &resolved}, nil
	}
	if journey, ok := corpus.Journey(id); ok {
		view := JourneyWithDecks{CodexJourney: journey, DeckList: []assetgen.CodexDeck{}}
		fmt.Fprintf(&out, "# Journey %s: %s\nGoal: %s\nDone when: %s\n", journey.ID, journey.Title, journey.Goal, journey.DoneWhen)
		for index, deckID := range journey.Decks {
			if deck, found := corpus.Deck(deckID); found {
				view.DeckList = append(view.DeckList, deck)
				fmt.Fprintf(&out, "\n## Step %d\n", index+1)
				writeDeck(&out, deck, 3)
			}
		}
		return text(out.String()), JourneyOutput{Kind: "journey", Journey: &view}, nil
	}
	return nil, JourneyOutput{}, fmt.Errorf("no journey or profile %q: call get_journey with an empty id to list them", id)
}

// --- get_deck ---------------------------------------------------------------

// GetDeckInput is the input of the get_deck tool.
type GetDeckInput struct {
	ID   string `json:"id" jsonschema:"a deck id, for example combat-support"`
	Lang string `json:"lang,omitempty" jsonschema:"fr (default) or en"`
}

func (t *tools) getDeck(_ context.Context, _ *sdk.CallToolRequest, in GetDeckInput) (*sdk.CallToolResult, assetgen.CodexDeck, error) {
	_, corpus, err := t.language(in.Lang)
	if err != nil {
		return nil, assetgen.CodexDeck{}, err
	}
	deck, ok := corpus.Deck(strings.TrimSpace(in.ID))
	if !ok {
		return nil, assetgen.CodexDeck{}, fmt.Errorf("no deck %q: find deck ids with get_journey", in.ID)
	}
	var out strings.Builder
	writeDeck(&out, deck, 1)
	return text(out.String()), deck, nil
}

// --- get_concept ------------------------------------------------------------

// GetConceptInput is the input of the get_concept tool.
type GetConceptInput struct {
	Name string `json:"name" jsonschema:"a concept id, name or alias"`
	Lang string `json:"lang,omitempty" jsonschema:"fr (default) or en"`
}

func (t *tools) getConcept(_ context.Context, _ *sdk.CallToolRequest, in GetConceptInput) (*sdk.CallToolResult, assetgen.CodexConcept, error) {
	_, corpus, err := t.language(in.Lang)
	if err != nil {
		return nil, assetgen.CodexConcept{}, err
	}
	concept, ok := corpus.Concept(strings.TrimSpace(in.Name))
	if !ok {
		return nil, assetgen.CodexConcept{}, fmt.Errorf("no concept %q: try search", in.Name)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "# %s (%s)\n%s\n", concept.Name, concept.ID, concept.Definition)
	if len(concept.Aliases) > 0 {
		fmt.Fprintf(&out, "Aliases: %s\n", strings.Join(concept.Aliases, ", "))
	}
	fmt.Fprintf(&out, "Cites: %s\nSee decks: %s\n", strings.Join(concept.Cites, ", "), strings.Join(concept.See, ", "))
	return text(out.String()), concept, nil
}

// --- get_rule ---------------------------------------------------------------

// GetRuleInput is the input of the get_rule tool.
type GetRuleInput struct {
	RuleID string `json:"rule_id" jsonschema:"a rule id as cited by slides and concepts, for example rules-support-cut"`
	Lang   string `json:"lang,omitempty" jsonschema:"fr (default) or en"`
}

func (t *tools) getRule(_ context.Context, _ *sdk.CallToolRequest, in GetRuleInput) (*sdk.CallToolResult, assetgen.Passage, error) {
	lang, _, err := t.language(in.Lang)
	if err != nil {
		return nil, assetgen.Passage{}, err
	}
	passage, ok := t.rules.Passage(lang, strings.TrimSpace(in.RuleID))
	if !ok {
		return nil, assetgen.Passage{}, fmt.Errorf("no rule %q: rule ids are cited by slides and concepts", in.RuleID)
	}
	return text(fmt.Sprintf("# %s (%s)\n\n%s\n", passage.Title, passage.ID, passage.Text)), passage, nil
}

// --- rendering --------------------------------------------------------------

// writeDeck renders a deck as Markdown, its title at the given heading level.
func writeDeck(out *strings.Builder, deck assetgen.CodexDeck, level int) {
	heading := strings.Repeat("#", level)
	fmt.Fprintf(out, "%s %s (%s)\n%s\n", heading, deck.Title, deck.ID, deck.Summary)
	for _, slide := range deck.Slides {
		fmt.Fprintf(out, "\n%s# %s [%s]\n\n%s\n", heading, slide.Title, slide.ID, slide.Body)
		if slide.Why != "" {
			fmt.Fprintf(out, "\nAt stake: %s\n", slide.Why)
		}
		if slide.Check != nil {
			fmt.Fprintf(out, "\nQuiz: %s\n", slide.Check.Question)
			for index, option := range slide.Check.Options {
				fmt.Fprintf(out, "  %d. %s\n", index+1, option)
			}
			fmt.Fprintf(out, "Answer: %d. %s\n", slide.Check.Answer+1, slide.Check.Explain)
		}
		if len(slide.Cites) > 0 {
			fmt.Fprintf(out, "\nCites: %s\n", strings.Join(slide.Cites, ", "))
		}
	}
}
