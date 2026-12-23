package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
)

func newTestCodexHandler(t *testing.T) http.Handler {
	t.Helper()
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	codex, err := assetgen.LoadCodex("../../assets", balance)
	if err != nil {
		t.Fatalf("LoadCodex = %v", err)
	}
	rules, err := assetgen.LoadRules("../../assets", balance)
	if err != nil {
		t.Fatalf("LoadRules = %v", err)
	}
	return CodexHandler(codex, rules)
}

func getCodex(t *testing.T, handler http.Handler, path string, into any) int {
	t.Helper()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	if recorder.Code == http.StatusOK && into != nil {
		if err := json.Unmarshal(recorder.Body.Bytes(), into); err != nil {
			t.Fatalf("GET %s: invalid JSON: %v", path, err)
		}
	}
	return recorder.Code
}

func TestCodexHandlerServesDecksInTheRequestedLanguage(t *testing.T) {
	handler := newTestCodexHandler(t)

	var french, english assetgen.CodexDeck
	if code := getCodex(t, handler, "/api/codex/decks/combat-support", &french); code != http.StatusOK {
		t.Fatalf("GET deck = %d", code)
	}
	if code := getCodex(t, handler, "/api/codex/decks/combat-support?lang=en", &english); code != http.StatusOK {
		t.Fatalf("GET deck en = %d", code)
	}
	if french.Title != "Combats et soutiens" || english.Title != "Combat and support" {
		t.Errorf("titles = %q, %q", french.Title, english.Title)
	}
	if len(french.Slides) == 0 || len(french.Slides) != len(english.Slides) {
		t.Errorf("slides = %d fr, %d en", len(french.Slides), len(english.Slides))
	}
}

func TestCodexHandlerNotFound(t *testing.T) {
	handler := newTestCodexHandler(t)
	for _, path := range []string{
		"/api/codex/decks/missing",
		"/api/codex/journeys/missing",
		"/api/codex/concepts/missing",
		"/api/codex/decks/combat-support?lang=de",
	} {
		if code := getCodex(t, handler, path, nil); code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
	}
	if code := getCodex(t, handler, "/api/codex/search?q=soutien&limit=0", nil); code != http.StatusBadRequest {
		t.Errorf("limit 0 = %d, want 400", code)
	}
}

func TestCodexHandlerJourneyListsItsDecks(t *testing.T) {
	var journey struct {
		ID       string               `json:"id"`
		DeckList []assetgen.CodexDeck `json:"deck_list"`
	}
	if code := getCodex(t, newTestCodexHandler(t), "/api/codex/journeys/support-and-standoffs", &journey); code != http.StatusOK {
		t.Fatalf("GET journey = %d", code)
	}
	if len(journey.DeckList) != 1 || journey.DeckList[0].ID != "combat-support" {
		t.Errorf("deck list = %+v", journey.DeckList)
	}
}

func TestCodexHandlerConceptByNameOrAlias(t *testing.T) {
	handler := newTestCodexHandler(t)
	for _, path := range []string{
		"/api/codex/concepts/support-cut",
		"/api/codex/concepts/Soutien%20coup%C3%A9",
		"/api/codex/concepts/coupure",
	} {
		var concept assetgen.CodexConcept
		if code := getCodex(t, handler, path, &concept); code != http.StatusOK || concept.ID != "support-cut" {
			t.Errorf("GET %s = %d, concept %q", path, code, concept.ID)
		}
	}
}

func TestCodexHandlerSearchRanksTheConceptFirst(t *testing.T) {
	handler := newTestCodexHandler(t)
	var results []assetgen.CodexResult
	if code := getCodex(t, handler, "/api/codex/search?q=soutien+coup%C3%A9", &results); code != http.StatusOK {
		t.Fatalf("GET search = %d", code)
	}
	if len(results) == 0 || results[0].ID != "support-cut" || results[0].Type != assetgen.CodexResultConcept {
		t.Fatalf("results = %+v, want the support-cut concept first", results)
	}
	for _, result := range results {
		if result.ID == "chain" {
			t.Errorf("the chain concept does not match %q: %+v", "soutien coupé", results)
		}
	}
	var none []assetgen.CodexResult
	if code := getCodex(t, handler, "/api/codex/search?q=xyzzy", &none); code != http.StatusOK || none == nil || len(none) != 0 {
		t.Errorf("empty search = %d, %v, want an empty list", code, none)
	}
}

func TestCodexHandlerServesRulePassages(t *testing.T) {
	handler := newTestCodexHandler(t)
	var passage assetgen.Passage
	if code := getCodex(t, handler, "/api/codex/rules/rules-army-strength", &passage); code != http.StatusOK {
		t.Fatalf("GET rule = %d", code)
	}
	if passage.ID != "rules-army-strength" || passage.Title == "" || passage.Text == "" {
		t.Errorf("passage = %+v", passage)
	}
	var english assetgen.Passage
	getCodex(t, handler, "/api/codex/rules/rules-army-strength?lang=en", &english)
	if english.Title == passage.Title {
		t.Errorf("the English passage has the French title %q", english.Title)
	}
	if code := getCodex(t, handler, "/api/codex/rules/rules-missing", nil); code != http.StatusNotFound {
		t.Errorf("missing rule = %d, want 404", code)
	}
}

func TestCodexHandlerServesTracks(t *testing.T) {
	handler := newTestCodexHandler(t)
	var tracks []assetgen.CodexTrack
	if code := getCodex(t, handler, "/api/codex/tracks", &tracks); code != http.StatusOK || len(tracks) != 4 {
		t.Fatalf("GET tracks = %d, %d tracks, want 4", code, len(tracks))
	}
	var track assetgen.CodexResolvedTrack
	if code := getCodex(t, handler, "/api/codex/tracks/veteran?lang=en", &track); code != http.StatusOK {
		t.Fatalf("GET track = %d", code)
	}
	if track.Title != "Veteran player" || len(track.DeckList) == 0 || track.DeckList[0].Mode != assetgen.CodexModeSkim {
		t.Errorf("track = %+v", track)
	}
	if code := getCodex(t, handler, "/api/codex/tracks/ghost", nil); code != http.StatusNotFound {
		t.Errorf("unknown track = %d, want 404", code)
	}
}
