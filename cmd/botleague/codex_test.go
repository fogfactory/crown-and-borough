package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// fakeCodex serves the few routes of /api/codex that the bots read.
func fakeCodex(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/codex/rules/rules-support-cut", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"id":"rules-support-cut","title":"Les ordres","text":"Annulé si XXX subit une attaque d'un autre joueur"}`)
	})
	mux.HandleFunc("/api/codex/search", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") == "rien" {
			_, _ = io.WriteString(w, `[]`)
			return
		}
		_, _ = io.WriteString(w, `[{"type":"concept","id":"support-cut","title":"Soutien coupé","excerpt":"Soutien annulé.","cites":["rules-support-cut"]},{"type":"slide","id":"cutting-support","deck":"combat-support","title":"Couper un soutien","excerpt":"Un soutien est coupé.","cites":["rules-support-cut"]}]`)
	})
	mux.HandleFunc("/api/codex/decks/combat-support", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"id":"combat-support","title":"Combats et soutiens","summary":"Les forces.","slides":[{"id":"a","title":"La force","body":"Taille + noble.","cites":["rules-army-strength"]}]}`)
	})
	mux.HandleFunc("/api/codex/tracks/beginner", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"title":"Débutant","deck_list":[{"id":"orders-chain","title":"Chaînes","summary":"Les ordres.","slides":[{"id":"x","title":"Une ligne par saison","body":"ROS A BOI","cites":["rules-chain"]}]}]}`)
	})
	mux.HandleFunc("/api/codex/tracks", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `[{"id":"veteran","title":"Joueur confirmé","assumes":"Tu lis vite."}]`)
	})
	mux.HandleFunc("/api/codex/journeys", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `[{"id":"first-turn","title":"Ton premier tour","goal":"Jouer."}]`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func TestCodexRunnerAnswersEachFunction(t *testing.T) {
	runner := newCodexRunner(fakeCodex(t).URL)
	ctx := context.Background()
	tests := []struct {
		name, args string
		want       []string
	}{
		{"get_rule", `{"rule_id":"rules-support-cut"}`, []string{"Les ordres (rules-support-cut)", "autre joueur"}},
		{"search", `{"query":"soutien"}`, []string{"[concept] Soutien coupé (support-cut)", "combat-support/cutting-support", "rules: rules-support-cut"}},
		{"search", `{"query":"rien"}`, []string{"no result"}},
		{"get_deck", `{"id":"combat-support"}`, []string{"# Combats et soutiens", "La force", "Rules: rules-army-strength"}},
		{"get_journey", `{}`, []string{"veteran: Joueur confirmé", "first-turn: Ton premier tour"}},
		{"get_rule", `{"rule_id":"rules-ghost"}`, []string{"error: no rule"}},
		{"get_deck", `{"id":"ghost"}`, []string{"error: no deck"}},
		{"nope", `{}`, []string{"error: unknown function"}},
		{"get_rule", `not json`, []string{"error: the arguments are not valid JSON"}},
	}
	for _, test := range tests {
		got := runner.Run(ctx, test.name, test.args)
		for _, want := range test.want {
			if !strings.Contains(got, want) {
				t.Errorf("%s(%s) = %q, want it to contain %q", test.name, test.args, got, want)
			}
		}
	}
}

func TestCodexRunnerTruncatesLongResults(t *testing.T) {
	long := strings.Repeat("x", maxToolResult*2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"id": "r", "title": "T", "text": long})
	}))
	defer server.Close()
	got := newCodexRunner(server.URL).Run(context.Background(), "get_rule", `{"rule_id":"r"}`)
	if len(got) > maxToolResult+20 || !strings.HasSuffix(got, "[truncated]") {
		t.Errorf("result of %d bytes is not truncated", len(got))
	}
}

func TestCodexRulesRendersTheFirstTurnProfile(t *testing.T) {
	rules, err := codexRules(context.Background(), fakeCodex(t).URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# Règles du jeu (codex", "## Chaînes (orders-chain)", "Une ligne par saison", "ROS A BOI", "Rules: rules-chain"} {
		if !strings.Contains(rules, want) {
			t.Errorf("codex rules lack %q:\n%s", want, rules)
		}
	}
}

// A model that calls a function gets its result, then answers.
func TestOpenAIClientLetsTheModelLookRulesUp(t *testing.T) {
	codex := fakeCodex(t)
	var requests []map[string]any
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		requests = append(requests, body)
		if len(requests) == 1 {
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"call_1","type":"function","function":{"name":"get_rule","arguments":"{\"rule_id\":\"rules-support-cut\"}"}}]}}],"usage":{"prompt_tokens":10,"completion_tokens":2}}`)
			return
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"{\"messages\":[]}"}}],"usage":{"prompt_tokens":30,"completion_tokens":5}}`)
	}))
	defer model.Close()

	client := &openAIClient{base: model.URL, model: "m", http: model.Client(), limiter: make(chan struct{}, 1), tools: newCodexRunner(codex.URL)}
	answer, usage, err := client.Complete(context.Background(), []Message{{Role: "system", Content: "s"}, {Role: "user", Content: "u"}})
	if err != nil {
		t.Fatal(err)
	}
	if answer != `{"messages":[]}` {
		t.Errorf("answer = %q", answer)
	}
	if usage.Calls != 2 || usage.PromptToks != 40 || usage.OutputToks != 7 {
		t.Errorf("usage = %+v, want 2 calls, 40 prompt and 7 output tokens", usage)
	}
	if len(requests) != 2 {
		t.Fatalf("%d model requests, want 2", len(requests))
	}
	if _, ok := requests[0]["tools"]; !ok {
		t.Error("the first request declares no tools")
	}
	messages, _ := requests[1]["messages"].([]any)
	last, _ := messages[len(messages)-1].(map[string]any)
	if last["role"] != "tool" || last["tool_call_id"] != "call_1" || !strings.Contains(last["content"].(string), "autre joueur") {
		t.Errorf("the rule text did not come back to the model: %+v", last)
	}
}

// A model that never stops calling functions is made to answer.
func TestOpenAIClientBoundsTheFunctionRounds(t *testing.T) {
	codex := fakeCodex(t)
	calls := 0
	model := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls++
		if _, hasTools := body["tools"]; !hasTools {
			_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"done"}}]}`)
			return
		}
		_, _ = io.WriteString(w, `{"choices":[{"message":{"content":null,"tool_calls":[{"id":"c","type":"function","function":{"name":"search","arguments":"{\"query\":\"soutien\"}"}}]}}]}`)
	}))
	defer model.Close()
	client := &openAIClient{base: model.URL, model: "m", http: model.Client(), limiter: make(chan struct{}, 1), tools: newCodexRunner(codex.URL)}
	answer, _, err := client.Complete(context.Background(), []Message{{Role: "user", Content: "u"}})
	if err != nil || answer != "done" {
		t.Fatalf("answer = %q, err = %v", answer, err)
	}
	if calls != maxToolRounds+1 {
		t.Errorf("%d model calls, want %d", calls, maxToolRounds+1)
	}
}

func TestConfigAcceptsTheCodexRulesMode(t *testing.T) {
	for rules, valid := range map[string]bool{"full": true, "compact": true, "codex": true, "everything": false} {
		cfg := Config{Rules: rules}
		err := cfg.checkRules()
		if (err == nil) != valid {
			t.Errorf("rules %q: err = %v, valid = %t", rules, err, valid)
		}
	}
}

// Providers validate the function schemas: "required" must be a list, even
// for a function without mandatory parameter, and never null.
func TestCodexToolSpecsAreValidSchemas(t *testing.T) {
	raw, err := json.Marshal(newCodexRunner("http://x").specs())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"required":null`) {
		t.Errorf("a tool declares a null required list: %s", raw)
	}
	var specs []struct {
		Function struct {
			Name       string `json:"name"`
			Parameters struct {
				Type       string         `json:"type"`
				Properties map[string]any `json:"properties"`
				Required   []string       `json:"required"`
			} `json:"parameters"`
		} `json:"function"`
	}
	if err := json.Unmarshal(raw, &specs); err != nil {
		t.Fatal(err)
	}
	if len(specs) != 5 {
		t.Fatalf("%d tools, want 5", len(specs))
	}
	for _, spec := range specs {
		if spec.Function.Parameters.Type != "object" || spec.Function.Parameters.Required == nil {
			t.Errorf("tool %s: parameters = %+v", spec.Function.Name, spec.Function.Parameters)
		}
	}
}

func TestReasoningControlInRequestBody(t *testing.T) {
	for reasoning, want := range map[string]any{
		"":    nil,
		"off": map[string]any{"enabled": false},
		"low": map[string]any{"effort": "low"},
	} {
		body := (&openAIClient{model: "m", reasoning: reasoning}).body(nil)
		if !reflect.DeepEqual(body["reasoning"], want) {
			t.Errorf("reasoning %q: body has %v, want %v", reasoning, body["reasoning"], want)
		}
	}
}

func TestHandReminderWarnsOnAFullHand(t *testing.T) {
	state := StateView{Raw: map[string]any{
		"handLimit":   float64(3),
		"specialHand": []any{"revolt", "abundant_harvest"},
		"nobleHand":   []any{map[string]any{"code": "BAS"}},
	}}
	text := handReminder(state)
	if !strings.Contains(text, "3/3") || !strings.Contains(text, "FULL") || !strings.Contains(text, "BAS") {
		t.Errorf("full hand reminder = %q", text)
	}
	state.Raw["nobleHand"] = []any{}
	if text := handReminder(state); strings.Contains(text, "FULL") || !strings.Contains(text, "2/3") {
		t.Errorf("room left reminder = %q", text)
	}
	if text := handReminder(StateView{Raw: map[string]any{"handLimit": float64(3)}}); text != "" {
		t.Errorf("empty hand reminder = %q", text)
	}
}

func TestPreviewIssuesNameTheFlaggedLines(t *testing.T) {
	var preview OrdersPreview
	raw := `{"errors":[],"warnings":[{"noble":"MAI","line":1,"code":"no_target","message":"nothing there","level":"warning"}],
	"special":[{"line":1,"status":"applied"},{"line":2,"status":"rejected","reason":"hand_full"}],
	"winter":[{"line":2,"status":"invalid","message":"no castle"}]}`
	if err := json.Unmarshal([]byte(raw), &preview); err != nil {
		t.Fatal(err)
	}
	orders := Orders{
		Special: []DeckOrder{{Text: "P BT FAL"}, {Text: "T N"}},
		Winter:  []WinterOrder{{Lines: "C M GLE\nT F MAI TBL MCP VGV"}},
	}
	issues := preview.Issues(orders)
	joined := strings.Join(issues, "\n")
	for _, want := range []string{"noble MAI line 1", `card line 2 "T N" is rejected: hand_full`, `winter line 2 "T F MAI TBL MCP VGV" is invalid: no castle`} {
		if !strings.Contains(joined, want) {
			t.Errorf("issues lack %q:\n%s", want, joined)
		}
	}
	if len(issues) != 3 {
		t.Errorf("got %d issues, want 3 (the applied line is not one):\n%s", len(issues), joined)
	}
}
