package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
)

const (
	codexDefaultSearchLimit = 10
	codexMaxSearchLimit     = 50
)

// CodexHandler serves the learning codex (journeys, decks, concepts, a lexical
// search and the canonical passages of the player rules) read-only. Like the player rules it needs no authentication
// and defaults to French when the caller gives no ?lang.
func CodexHandler(codex assetgen.Codex, rules assetgen.Rules) http.Handler {
	mux := http.NewServeMux()

	// lookup resolves the language of the request or answers 404.
	lookup := func(w http.ResponseWriter, r *http.Request) (assetgen.CodexLanguage, bool) {
		language := r.URL.Query().Get("lang")
		if language == "" {
			language = assetgen.DefaultRulesLanguage
		}
		corpus, ok := codex.Language(language)
		if !ok {
			http.Error(w, "codex translation not found", http.StatusNotFound)
		}
		return corpus, ok
	}

	mux.HandleFunc("GET /api/codex/journeys", func(w http.ResponseWriter, r *http.Request) {
		if corpus, ok := lookup(w, r); ok {
			writeCodexJSON(w, corpus.Journeys)
		}
	})
	mux.HandleFunc("GET /api/codex/journeys/{id}", func(w http.ResponseWriter, r *http.Request) {
		corpus, ok := lookup(w, r)
		if !ok {
			return
		}
		journey, found := corpus.Journey(r.PathValue("id"))
		if !found {
			http.Error(w, "journey not found", http.StatusNotFound)
			return
		}
		decks := make([]assetgen.CodexDeck, 0, len(journey.Decks))
		for _, id := range journey.Decks {
			if deck, found := corpus.Deck(id); found {
				decks = append(decks, deck)
			}
		}
		writeCodexJSON(w, struct {
			assetgen.CodexJourney
			DeckList []assetgen.CodexDeck `json:"deck_list"`
		}{journey, decks})
	})
	mux.HandleFunc("GET /api/codex/tracks", func(w http.ResponseWriter, r *http.Request) {
		corpus, ok := lookup(w, r)
		if !ok {
			return
		}
		tracks := corpus.Tracks
		if tracks == nil {
			tracks = []assetgen.CodexTrack{}
		}
		writeCodexJSON(w, tracks)
	})
	mux.HandleFunc("GET /api/codex/tracks/{id}", func(w http.ResponseWriter, r *http.Request) {
		corpus, ok := lookup(w, r)
		if !ok {
			return
		}
		track, found := corpus.ResolveTrack(r.PathValue("id"))
		if !found {
			http.Error(w, "track not found", http.StatusNotFound)
			return
		}
		writeCodexJSON(w, track)
	})
	mux.HandleFunc("GET /api/codex/decks/{id}", func(w http.ResponseWriter, r *http.Request) {
		corpus, ok := lookup(w, r)
		if !ok {
			return
		}
		deck, found := corpus.Deck(r.PathValue("id"))
		if !found {
			http.Error(w, "deck not found", http.StatusNotFound)
			return
		}
		writeCodexJSON(w, deck)
	})
	mux.HandleFunc("GET /api/codex/concepts/{name}", func(w http.ResponseWriter, r *http.Request) {
		corpus, ok := lookup(w, r)
		if !ok {
			return
		}
		concept, found := corpus.Concept(r.PathValue("name"))
		if !found {
			http.Error(w, "concept not found", http.StatusNotFound)
			return
		}
		writeCodexJSON(w, concept)
	})
	mux.HandleFunc("GET /api/codex/rules/{id}", func(w http.ResponseWriter, r *http.Request) {
		language := r.URL.Query().Get("lang")
		passage, found := rules.Passage(language, r.PathValue("id"))
		if !found {
			http.Error(w, "rule not found", http.StatusNotFound)
			return
		}
		writeCodexJSON(w, passage)
	})
	mux.HandleFunc("GET /api/codex/search", func(w http.ResponseWriter, r *http.Request) {
		corpus, ok := lookup(w, r)
		if !ok {
			return
		}
		limit := codexDefaultSearchLimit
		if raw := r.URL.Query().Get("limit"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil || parsed < 1 || parsed > codexMaxSearchLimit {
				http.Error(w, "limit must be between 1 and 50", http.StatusBadRequest)
				return
			}
			limit = parsed
		}
		results := corpus.Search(r.URL.Query().Get("q"), limit)
		if results == nil {
			results = []assetgen.CodexResult{}
		}
		writeCodexJSON(w, results)
	})
	return mux
}

func writeCodexJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(value)
}
