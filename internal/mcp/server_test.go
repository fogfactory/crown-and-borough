package mcp

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
)

const testAssets = "../../assets"

func loadAssets(t *testing.T) (assetgen.Codex, assetgen.Rules) {
	t.Helper()
	balance, err := assetgen.LoadBalance(testAssets)
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	codex, err := assetgen.LoadCodex(testAssets, balance)
	if err != nil {
		t.Fatalf("LoadCodex = %v", err)
	}
	rules, err := assetgen.LoadRules(testAssets, balance)
	if err != nil {
		t.Fatalf("LoadRules = %v", err)
	}
	return codex, rules
}

// connect starts an in-memory client session on the server.
func connect(t *testing.T) *sdk.ClientSession {
	t.Helper()
	codex, rules := loadAssets(t)
	server := NewServer(codex, rules)
	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	ctx := context.Background()
	if _, err := server.Connect(ctx, serverTransport, nil); err != nil {
		t.Fatalf("server connect: %v", err)
	}
	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *sdk.ClientSession, name string, args map[string]any) *sdk.CallToolResult {
	t.Helper()
	result, err := session.CallTool(context.Background(), &sdk.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool %s: %v", name, err)
	}
	return result
}

func textOf(t *testing.T, result *sdk.CallToolResult) string {
	t.Helper()
	var out strings.Builder
	for _, content := range result.Content {
		if text, ok := content.(*sdk.TextContent); ok {
			out.WriteString(text.Text)
		}
	}
	return out.String()
}

func TestToolsAreReadOnly(t *testing.T) {
	session := connect(t)
	list, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"search": false, "get_journey": false, "get_deck": false, "get_concept": false, "get_rule": false}
	for _, tool := range list.Tools {
		if _, known := want[tool.Name]; !known {
			t.Errorf("unexpected tool %q", tool.Name)
			continue
		}
		want[tool.Name] = true
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("tool %q is not marked read-only", tool.Name)
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("tool %q is missing", name)
		}
	}
}

func TestSearchFindsTheSupportCut(t *testing.T) {
	session := connect(t)
	result := call(t, session, "search", map[string]any{"query": "soutien coupé", "limit": 3})
	if result.IsError {
		t.Fatalf("search failed: %s", textOf(t, result))
	}
	text := textOf(t, result)
	if !strings.Contains(text, "support-cut") || !strings.Contains(text, "rules-support-cut") {
		t.Errorf("search result lacks the concept and its rule id:\n%s", text)
	}
}

func TestGetRuleReturnsTheCanonicalPassage(t *testing.T) {
	session := connect(t)
	result := call(t, session, "get_rule", map[string]any{"rule_id": "rules-support-cut", "lang": "en"})
	if result.IsError {
		t.Fatalf("get_rule failed: %s", textOf(t, result))
	}
	if text := textOf(t, result); !strings.Contains(text, "Cancelled if `XXX` is attacked by another player") {
		t.Errorf("rule text = %q", text)
	}
	missing := call(t, session, "get_rule", map[string]any{"rule_id": "rules-nope"})
	if !missing.IsError {
		t.Error("an unknown rule did not report an error")
	}
}

func TestGetConceptByAlias(t *testing.T) {
	session := connect(t)
	result := call(t, session, "get_concept", map[string]any{"name": "coupure"})
	if result.IsError || !strings.Contains(textOf(t, result), "Soutien coupé") {
		t.Errorf("get_concept = %v, %q", result.IsError, textOf(t, result))
	}
}

func TestGetDeckRendersSlidesAndQuiz(t *testing.T) {
	session := connect(t)
	result := call(t, session, "get_deck", map[string]any{"id": "combat-support", "lang": "en"})
	text := textOf(t, result)
	for _, want := range []string{"Combat and support", "Cutting a support", "Quiz:", "Cites: rules-support-cut"} {
		if !strings.Contains(text, want) {
			t.Errorf("deck text lacks %q", want)
		}
	}
	if !call(t, session, "get_deck", map[string]any{"id": "ghost"}).IsError {
		t.Error("an unknown deck did not report an error")
	}
}

func TestGetJourneyListsJourneysProfilesAndSkimmedDecks(t *testing.T) {
	session := connect(t)
	catalog := textOf(t, call(t, session, "get_journey", map[string]any{}))
	for _, want := range []string{"diplomacy", "beginner-next", "first-turn", "crown-church-chance"} {
		if !strings.Contains(catalog, want) {
			t.Errorf("catalog lacks %q:\n%s", want, catalog)
		}
	}
	journey := textOf(t, call(t, session, "get_journey", map[string]any{"id": "feeding-armies"}))
	if !strings.Contains(journey, "army-cost") || !strings.Contains(journey, "Journey feeding-armies") && !strings.Contains(journey, "feeding-armies") {
		t.Errorf("journey text = %q", journey)
	}
	profile := call(t, session, "get_journey", map[string]any{"id": "veteran", "lang": "en"})
	if profile.IsError || !strings.Contains(textOf(t, profile), "Profile veteran") {
		t.Fatalf("profile = %v, %q", profile.IsError, textOf(t, profile))
	}
	if !call(t, session, "get_journey", map[string]any{"id": "ghost"}).IsError {
		t.Error("an unknown journey did not report an error")
	}
}

func TestUnknownLanguageIsRefused(t *testing.T) {
	session := connect(t)
	if !call(t, session, "get_deck", map[string]any{"id": "combat-support", "lang": "de"}).IsError {
		t.Error("an unknown language did not report an error")
	}
}

// The handler answers over HTTP, with no session and no authentication.
func TestHandlerServesTheStreamableHTTPTransport(t *testing.T) {
	codex, rules := loadAssets(t)
	server := httptest.NewServer(NewHandler(codex, rules))
	defer server.Close()

	client := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, nil)
	session, err := client.Connect(context.Background(), &sdk.StreamableClientTransport{Endpoint: server.URL}, nil)
	if err != nil {
		t.Fatalf("connect over HTTP: %v", err)
	}
	defer session.Close()
	result := call(t, session, "get_rule", map[string]any{"rule_id": "rules-army-strength"})
	if result.IsError || strings.TrimSpace(textOf(t, result)) == "" {
		t.Errorf("get_rule over HTTP = %v, %q", result.IsError, textOf(t, result))
	}
}
