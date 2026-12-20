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
		Winners []string `json:"winners"`
		Scores  map[string]struct {
			Titles   int `json:"titles"`
			Alliance int `json:"alliance"`
			Hostages int `json:"hostages"`
			Ally     int `json:"ally"`
			Total    int `json:"total"`
		} `json:"scores"`
		Victory struct {
			Players map[string]struct {
				Partner string `json:"partner"`
			} `json:"players"`
		} `json:"victory"`
	}
	if err := json.Unmarshal(serve(t, server, "GET", "/api/games/"+games[0].ID+"/state?player=P1", "").Body.Bytes(), &detail); err != nil {
		t.Fatalf("state: %v", err)
	}
	t.Logf("winners %v scores %+v", detail.Winners, detail.Scores)
	// The head alliance of two houses wins together, and the score holds the other sources of points.
	if len(detail.Winners) != 2 || detail.Victory.Players[detail.Winners[0]].Partner != detail.Winners[1] {
		t.Errorf("winners = %v, want two allied houses (partners %+v)", detail.Winners, detail.Victory.Players)
	}
	influenced, holding := 0, 0
	for _, score := range detail.Scores {
		if score.Alliance > 0 {
			influenced++
		}
		if score.Hostages > 0 {
			holding++
		}
	}
	if influenced < 2 || holding < 2 {
		t.Errorf("%d houses with an alliance bonus and %d with hostages, want at least two of each: %+v", influenced, holding, detail.Scores)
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
		if highlight.Kind == "prosperity" {
			kinds[fmt.Sprint("prosperity:", highlight.Data["reason"])]++
		}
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
// demo promises (every kind of highlight but the elimination, every award), and
// it ends with two allied houses winning together, a few villages founded by
// prosperity and no village raised a level.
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
	if founded := kinds["prosperity"]; founded < 1 || founded > 4 || kinds["prosperity:prosperity_leveled_up"] != 0 {
		t.Errorf("prosperity highlights = %d, %d of them level-ups, want one to four villages and no level-up", founded, kinds["prosperity:prosperity_leveled_up"])
	}
	for _, kind := range []string{
		"marriage", "marriage_dissolved", "election", "fief_conquered", "calamity", "execution", "battle", "death",
		"fief_founded", "hostage_captured", "annexation", "claim", "bastard", "dignity", "troop_loss", "tax",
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
