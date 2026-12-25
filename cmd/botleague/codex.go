package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// The codex is the learning corpus of the player rules (specs/narrated-map.md),
// served read-only by the game server under /api/codex. A league can give it
// to its bots in two ways: the "codex" rules mode injects the first-turn
// profile in the system prompt, and codex_tools lets a model look rules up on
// demand through function calling (the same five tools as the MCP endpoint).

// codexLanguage is the language the codex is read in: the table speaks French
// by default, like the rules.
const codexLanguage = "fr"

// maxToolResult bounds what one function call hands back to the model.
const maxToolResult = 7000

// codexToolsNote is appended to the rules when codex_tools is on.
const codexToolsNote = `## Rules lookup tools
You can call functions to read the player rules while you decide, instead of guessing. Use them whenever you are unsure of an order's syntax, of how a combat, a support, a retreat or a supply resolves, or of what a winter order costs:
- search(query): finds concepts and slides, each with the rule ids it cites;
- get_rule(rule_id): the exact text of a rule, from a cited id such as rules-support-cut;
- get_deck(id), get_concept(name), get_journey(id): decks, definitions and learning paths.
The first page you were given only covers a first turn: before your first winter, read the decks build, found-fief and winter-sheet (castles, fiefs, mills, troops), and before playing or discarding a card read the deck cards. A rejected order line cancels your whole turn: check the syntax with get_rule before you send an unusual order. Calls are cheap but your answer is still one JSON decision.`

// codexRunner executes the codex functions against the game server.
type codexRunner struct {
	base string
	lang string
	http *http.Client
}

func newCodexRunner(base string) *codexRunner {
	return &codexRunner{base: strings.TrimRight(base, "/"), lang: codexLanguage, http: &http.Client{Timeout: 30 * time.Second}}
}

// specs describes the functions in the chat-completions "tools" format.
func (r *codexRunner) specs() []map[string]any {
	function := func(name, description string, properties map[string]any, required ...string) map[string]any {
		// "required" is always a list: some providers reject null.
		if required == nil {
			required = []string{}
		}
		return map[string]any{"type": "function", "function": map[string]any{
			"name": name, "description": description,
			"parameters": map[string]any{"type": "object", "properties": properties, "required": required},
		}}
	}
	text := func(description string) map[string]any {
		return map[string]any{"type": "string", "description": description}
	}
	return []map[string]any{
		function("search", "Search the rules, mechanics, order examples and edge cases. Returns concepts and slides with the rule ids they cite.",
			map[string]any{"query": text("words to look for"), "limit": map[string]any{"type": "integer", "description": "at most this many results (default 8)"}}, "query"),
		function("get_rule", "Get the exact text of a passage of the player rules from a rule id cited by a slide or a concept, for example rules-support-cut.",
			map[string]any{"rule_id": text("a rule id")}, "rule_id"),
		function("get_deck", "Get a deck: a short series of slides on one topic, with the rule ids they cite.",
			map[string]any{"id": text("a deck id, for example combat-support")}, "id"),
		function("get_concept", "Look up the definition of a game term by id, name or alias.",
			map[string]any{"name": text("a concept id, name or alias")}, "name"),
		function("get_journey", "List the learning journeys and profiles (empty id), or the decks of one journey or profile.",
			map[string]any{"id": text("a journey id or a profile id; empty lists them all")}),
	}
}

// Run executes one function call and returns its result as text. A failure is
// returned as text too, so that the model can recover.
func (r *codexRunner) Run(ctx context.Context, name, arguments string) string {
	var args map[string]any
	if strings.TrimSpace(arguments) != "" {
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return "error: the arguments are not valid JSON"
		}
	}
	str := func(key string) string {
		value, _ := args[key].(string)
		return strings.TrimSpace(value)
	}
	var out string
	var err error
	switch name {
	case "search":
		limit := 8
		if value, ok := args["limit"].(float64); ok && value >= 1 && value <= 20 {
			limit = int(value)
		}
		out, err = r.search(ctx, str("query"), limit)
	case "get_rule":
		out, err = r.rule(ctx, str("rule_id"))
	case "get_deck":
		out, err = r.deck(ctx, str("id"))
	case "get_concept":
		out, err = r.concept(ctx, str("name"))
	case "get_journey":
		out, err = r.journey(ctx, str("id"))
	default:
		return "error: unknown function " + name
	}
	if err != nil {
		return "error: " + err.Error()
	}
	if len(out) > maxToolResult {
		out = out[:maxToolResult] + "\n[truncated]"
	}
	return out
}

func (r *codexRunner) get(ctx context.Context, path string, query url.Values, into any) error {
	if query == nil {
		query = url.Values{}
	}
	query.Set("lang", r.lang)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, r.base+"/api/codex/"+path+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	response, err := r.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if response.StatusCode == http.StatusNotFound {
		return fmt.Errorf("not found")
	}
	if response.StatusCode >= 300 {
		return fmt.Errorf("the codex answered %s", response.Status)
	}
	return json.Unmarshal(raw, into)
}

// The parts of the codex JSON the bots read.
type codexSlide struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Why   string   `json:"why"`
	Cites []string `json:"cites"`
}

type codexDeck struct {
	ID      string       `json:"id"`
	Title   string       `json:"title"`
	Summary string       `json:"summary"`
	Slides  []codexSlide `json:"slides"`
	Mode    string       `json:"mode"`
}

func writeCodexDeck(out *strings.Builder, deck codexDeck, level int, withBodies bool) {
	heading := strings.Repeat("#", level)
	fmt.Fprintf(out, "%s %s (%s)\n%s\n", heading, deck.Title, deck.ID, deck.Summary)
	if !withBodies {
		return
	}
	for _, slide := range deck.Slides {
		fmt.Fprintf(out, "\n%s# %s\n\n%s\n", heading, slide.Title, strings.TrimSpace(slide.Body))
		if slide.Why != "" {
			fmt.Fprintf(out, "At stake: %s\n", slide.Why)
		}
		if len(slide.Cites) > 0 {
			fmt.Fprintf(out, "Rules: %s\n", strings.Join(slide.Cites, ", "))
		}
	}
}

func (r *codexRunner) search(ctx context.Context, query string, limit int) (string, error) {
	if query == "" {
		return "", fmt.Errorf("query is required")
	}
	var results []struct {
		Type, ID, Deck, Title, Excerpt string
		Cites                          []string
	}
	if err := r.get(ctx, "search", url.Values{"q": {query}, "limit": {fmt.Sprint(limit)}}, &results); err != nil {
		return "", err
	}
	if len(results) == 0 {
		return "no result", nil
	}
	var out strings.Builder
	for index, result := range results {
		where := result.ID
		if result.Deck != "" {
			where = result.Deck + "/" + result.ID
		}
		fmt.Fprintf(&out, "%d. [%s] %s (%s): %s\n   rules: %s\n", index+1, strings.ToLower(result.Type), result.Title, where,
			strings.ReplaceAll(result.Excerpt, "\n", " "), strings.Join(result.Cites, ", "))
	}
	return out.String(), nil
}

func (r *codexRunner) rule(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("rule_id is required")
	}
	var passage struct{ ID, Title, Text string }
	if err := r.get(ctx, "rules/"+url.PathEscape(id), nil, &passage); err != nil {
		return "", fmt.Errorf("no rule %q (rule ids are cited by search results)", id)
	}
	return fmt.Sprintf("# %s (%s)\n\n%s", passage.Title, passage.ID, passage.Text), nil
}

func (r *codexRunner) deck(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("id is required")
	}
	var deck codexDeck
	if err := r.get(ctx, "decks/"+url.PathEscape(id), nil, &deck); err != nil {
		return "", fmt.Errorf("no deck %q (list them with get_journey)", id)
	}
	var out strings.Builder
	writeCodexDeck(&out, deck, 1, true)
	return out.String(), nil
}

func (r *codexRunner) concept(ctx context.Context, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("name is required")
	}
	var concept struct {
		ID, Name, Definition string
		Cites                []string
	}
	if err := r.get(ctx, "concepts/"+url.PathEscape(name), nil, &concept); err != nil {
		return "", fmt.Errorf("no concept %q (try search)", name)
	}
	return fmt.Sprintf("# %s (%s)\n%s\nRules: %s", concept.Name, concept.ID, concept.Definition, strings.Join(concept.Cites, ", ")), nil
}

func (r *codexRunner) journey(ctx context.Context, id string) (string, error) {
	var out strings.Builder
	if id == "" {
		var profiles []struct{ ID, Title, Assumes string }
		var journeys []struct{ ID, Title, Goal string }
		if err := r.get(ctx, "tracks", nil, &profiles); err != nil {
			return "", err
		}
		if err := r.get(ctx, "journeys", nil, &journeys); err != nil {
			return "", err
		}
		out.WriteString("Profiles:\n")
		for _, profile := range profiles {
			fmt.Fprintf(&out, "- %s: %s. %s\n", profile.ID, profile.Title, profile.Assumes)
		}
		out.WriteString("Journeys:\n")
		for _, journey := range journeys {
			fmt.Fprintf(&out, "- %s: %s. %s\n", journey.ID, journey.Title, journey.Goal)
		}
		return out.String(), nil
	}
	var resolved struct {
		Title    string      `json:"title"`
		DeckList []codexDeck `json:"deck_list"`
	}
	if err := r.get(ctx, "tracks/"+url.PathEscape(id), nil, &resolved); err != nil {
		if err := r.get(ctx, "journeys/"+url.PathEscape(id), nil, &resolved); err != nil {
			return "", fmt.Errorf("no journey or profile %q (call get_journey with an empty id)", id)
		}
	}
	fmt.Fprintf(&out, "# %s\nDecks, in reading order (read one with get_deck):\n", resolved.Title)
	for _, deck := range resolved.DeckList {
		fmt.Fprintf(&out, "- %s: %s. %s\n", deck.ID, deck.Title, deck.Summary)
	}
	return out.String(), nil
}

// codexRules renders the first-turn profile of the codex as Markdown, the
// replacement of the player rules in the system prompt for rules: codex.
func codexRules(ctx context.Context, base string) (string, error) {
	runner := newCodexRunner(base)
	var profile struct {
		Title    string      `json:"title"`
		DeckList []codexDeck `json:"deck_list"`
	}
	if err := runner.get(ctx, "tracks/beginner", nil, &profile); err != nil {
		return "", fmt.Errorf("fetch the codex: %w", err)
	}
	var out strings.Builder
	out.WriteString("# Règles du jeu (codex : premier tour)\n\nCes pages résument les règles utiles pour jouer une saison. Les identifiants de règle cités permettent de relire le texte exact.\n")
	for _, deck := range profile.DeckList {
		out.WriteString("\n")
		writeCodexDeck(&out, deck, 2, true)
	}
	return out.String(), nil
}
