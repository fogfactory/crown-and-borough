//go:build demo

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"
	"testing"
)

// chronicleOf reads the chronicle of the only game of the server through the
// API, as scripts/endgame-demo.sh does.
func chronicleOf(t *testing.T, server http.Handler) (kinds map[string]int, awards []string, turns int, finished bool) {
	t.Helper()
	listing := serve(t, server, "GET", "/api/games?player=P1", "")
	var games []struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}
	if err := json.Unmarshal(listing.Body.Bytes(), &games); err != nil || len(games) != 1 {
		t.Fatalf("games: %v %s", err, listing.Body.String())
	}
	var detail struct {
		Winner string `json:"winner"`
		Scores map[string]struct {
			Total int `json:"total"`
		} `json:"scores"`
	}
	if err := json.Unmarshal(serve(t, server, "GET", "/api/games/"+games[0].ID+"?player=P1", "").Body.Bytes(), &detail); err != nil {
		t.Fatalf("game: %v", err)
	}
	t.Logf("winner %q scores %+v", detail.Winner, detail.Scores)
	if detail.Winner == "" {
		t.Errorf("the game has no winner")
	}
	recorder := serve(t, server, "GET", "/api/games/"+games[0].ID+"/chronicle?player=P1", "")
	var view struct {
		Turns      []json.RawMessage `json:"turns"`
		Highlights []struct {
			Kind   string         `json:"kind"`
			Turn   int            `json:"turn"`
			Nobles []string       `json:"nobles"`
			Data   map[string]any `json:"data"`
		} `json:"highlights"`
		Awards []struct {
			Kind string `json:"kind"`
		} `json:"awards"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &view); err != nil {
		t.Fatalf("chronicle: %v %s", err, recorder.Body.String())
	}
	kinds = map[string]int{}
	for _, highlight := range view.Highlights {
		kinds[highlight.Kind]++
		if highlight.Kind == "calamity" {
			kinds[fmt.Sprint("calamity:", highlight.Data["cardKind"])]++
		}
		if os.Getenv("ENDGAME_VERBOSE") != "" && highlight.Kind != "battle" && highlight.Kind != "calamity" {
			t.Logf("report %d %s %v %v", highlight.Turn, highlight.Kind, highlight.Nobles, highlight.Data)
		}
	}
	for _, award := range view.Awards {
		awards = append(awards, award.Kind)
	}
	return kinds, awards, len(view.Turns), games[0].Status == "finished"
}

// The endgame scenario plays a whole game; its chronicle holds the events the
// demo promises (every kind of highlight but the elimination, every award).
func TestEndgameScenarioPlaysAWholeGame(t *testing.T) {
	server, memory := newTestServerWithStore(t, true)
	t.Setenv("SEED", "endgame-demo")
	if err := createHotseatGame(context.Background(), memory); err != nil {
		t.Fatalf("createHotseatGame: %v", err)
	}
	if err := demoRegistered("endgame", memory); err != nil {
		t.Fatalf("endgame: %v", err)
	}
	kinds, awards, turns, finished := chronicleOf(t, server)
	if !finished || turns < endgameYears*4 {
		t.Errorf("finished = %v after %d reports, want a finished game of %d years", finished, turns, endgameYears)
	}
	for _, kind := range []string{
		"marriage", "marriage_dissolved", "election", "fief_conquered", "calamity", "execution", "battle", "death",
		"fief_founded", "hostage_captured", "annexation", "claim", "bastard", "dignity", "troop_loss",
	} {
		if kinds[kind] == 0 {
			t.Errorf("no %s highlight in %v", kind, kinds)
		}
	}
	for _, kind := range []string{
		"sword_of_honor", "rising_star", "last_breath", "gallant", "masked_lady", "field_of_mars", "wandering_banner",
		"unbreached_rampart", "land_of_plenty", "cursed_fief", "phoenix", "wheel_of_fortune", "kingmaker",
	} {
		if !slices.Contains(awards, kind) {
			t.Errorf("no %s award in %v", kind, awards)
		}
	}
}
