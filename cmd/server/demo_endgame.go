//go:build demo

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
	"github.com/fogfactory/crown-and-borough/internal/store"
)

// The "endgame" demo plays a whole game of eight years on the hotseat server
// before it starts listening: the houses really submit their orders turn after
// turn and the engine resolves them, so the reports the chronicle reads are the
// engine's own. Between two turns the director may forge a situation that
// would take many turns to reach (a church, extra nobles, cards, stocks, the
// calamities of the year, armies in position): it never writes an outcome.
// scripts/endgame-demo.sh runs it; the stages live in demo_endgame_script.go.

const endgameYears = 8

// sheet is the orders of one house for one turn.
type sheet struct {
	chains  []engine.ChainSubmission
	winter  []string
	special []string
}

// director drives the hotseat game of a store.
type director struct {
	memory *store.MemoryStore
	id     store.GameID
}

func (d *director) say(format string, args ...any) {
	fmt.Printf("endgame: "+format+"\n", args...)
}

// peek is a private copy of the live state of the game.
func (d *director) peek() *models.GameState {
	var copyOf *models.GameState
	if err := d.memory.Forge(func(state *models.GameState) {
		raw, _ := json.Marshal(state)
		copyOf = new(models.GameState)
		_ = json.Unmarshal(raw, copyOf)
	}); err != nil {
		panic(err)
	}
	return copyOf
}

// stage forges the live state of the game; the store validates the result.
func (d *director) stage(fn func(*models.GameState) error) error {
	var failure error
	if err := d.memory.Forge(func(state *models.GameState) { failure = fn(state) }); err != nil {
		return err
	}
	return failure
}

func playerActor(player models.PlayerID) store.Actor {
	return store.Actor{ID: string(player), Development: true}
}

// play submits the sheets of every house still awaited and lets the last one
// resolve the turn. A sheet the server refuses is replaced by an empty one.
func (d *director) play(state *models.GameState, sheets map[models.PlayerID]sheet) {
	required := engine.RequiredPlayers(state)
	players := make([]models.PlayerID, 0, len(state.Players))
	for _, player := range state.Players {
		if required[player.ID] {
			players = append(players, player.ID)
		}
	}
	for _, player := range players {
		orders := sheets[player]
		request := store.SubmitRequest{Chains: orders.chains, Winter: []engine.WinterSubmission{}, Special: []engine.DeckSubmission{}}
		if len(orders.winter) != 0 {
			request.Winter = append(request.Winter, engine.WinterSubmission{Player: player, Lines: strings.Join(orders.winter, "\n")})
		}
		for _, text := range orders.special {
			request.Special = append(request.Special, engine.DeckSubmission{Player: player, Text: text})
		}
		if request.Chains == nil {
			request.Chains = []engine.ChainSubmission{}
		}
		if _, err := d.memory.Submit(context.Background(), playerActor(player), d.id, request); err != nil {
			d.say("turn %d: %s refused (%v); sealing nothing; chains %+v winter %v special %v", state.Turn, player, err, orders.chains, orders.winter, orders.special)
			request = store.SubmitRequest{Chains: []engine.ChainSubmission{}, Winter: []engine.WinterSubmission{}, Special: []engine.DeckSubmission{}}
			if _, err := d.memory.Submit(context.Background(), playerActor(player), d.id, request); err != nil {
				panic(fmt.Sprintf("turn %d: %s: %v", state.Turn, player, err))
			}
		}
	}
}

// debrief prints, when ENDGAME_VERBOSE is set, what the engine refused in the
// report of the turn just resolved: the way to tune the script.
func (d *director) debrief() {
	if os.Getenv("ENDGAME_VERBOSE") == "" {
		return
	}
	headers, err := d.memory.ReportHeaders(context.Background(), playerActor("P1"), d.id)
	if err != nil {
		panic(err)
	}
	record, _, err := d.memory.Report(context.Background(), playerActor("P1"), d.id, len(headers)-1)
	if err != nil {
		panic(err)
	}
	report := record.Report
	tally := map[string]int{}
	if report.Winter != nil {
		for _, investment := range report.Winter.Investments {
			if investment.Outcome != engine.OutcomeSuccess {
				tally[fmt.Sprintf("%s %s %s %s", investment.Player, investment.Kind, investment.NobleCode, investment.Reason)]++
			}
		}
	}
	for _, order := range report.Orders {
		if order.Outcome != engine.OutcomeSuccess && order.Reason != "" {
			tally[fmt.Sprintf("%s %s %s %s", order.Owner, order.Type, order.Source, order.Reason)]++
		}
	}
	for _, line := range report.Consumption {
		if line.Famine {
			tally[fmt.Sprintf("famine %s %s at %s size %d missing %d destroyed %v", line.Owner, line.Army, line.Territory, line.Size, line.Missing, line.Destroyed)]++
		}
	}
	for _, marriage := range report.Marriages {
		if marriage.Outcome != engine.OutcomeSuccess {
			tally[fmt.Sprintf("marriage %s", marriage.Outcome)]++
		}
	}
	keys := make([]string, 0, len(tally))
	for key := range tally {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		d.say("  turn %d refused: %s", report.Header.Turn, key)
	}
}

// playEndgame runs the whole scripted game on the hotseat game of memory.
func playEndgame(memory *store.MemoryStore) error {
	snapshots, err := memory.List(context.Background(), playerActor("P1"))
	if err != nil || len(snapshots) == 0 {
		return fmt.Errorf("no hotseat game: %v", err)
	}
	d := &director{memory: memory, id: snapshots[0].ID}
	if err := d.stage(func(state *models.GameState) error {
		state.YearCount = endgameYears
		return stageSetup(state)
	}); err != nil {
		return err
	}
	for guard := 0; guard < endgameYears*6; guard++ {
		state := d.peek()
		snapshot, err := memory.State(context.Background(), playerActor("P1"), d.id)
		if err != nil {
			return err
		}
		if snapshot.Status == store.StatusFinished {
			break
		}
		if err := d.stage(func(live *models.GameState) error { return stageTurn(live) }); err != nil {
			return fmt.Errorf("turn %d: %w", state.Turn, err)
		}
		state = d.peek()
		d.play(state, planTurn(state))
		d.debrief()
	}
	return nil
}
