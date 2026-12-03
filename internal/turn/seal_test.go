package turn

import (
	"reflect"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// sealDrafts is SealDraftsReport without the discards.
func sealDrafts(state *models.GameState, balance assetgen.Balance, submissions, drafts map[models.PlayerID]engine.OrdersInput) map[models.PlayerID]engine.OrdersInput {
	sealed, _ := SealDraftsReport(state, balance, submissions, drafts)
	return sealed
}

func sealTestGame(t *testing.T) (*models.GameState, assetgen.Balance) {
	t.Helper()
	assets, err := assetgen.Load("../../assets")
	if err != nil {
		t.Fatalf("load assets: %v", err)
	}
	balance, err := assetgen.LoadBalance("../../assets")
	if err != nil {
		t.Fatalf("load balance: %v", err)
	}
	players := []engine.PlayerInit{{Name: "One"}, {Name: "Two"}}
	mapData, err := engine.GenerateMap("seal-drafts", len(players), assets)
	if err != nil {
		t.Fatalf("map: %v", err)
	}
	state, err := engine.CreateGameFromMap("seal-drafts", mapData, players, 0, balance, assets)
	if err != nil {
		t.Fatalf("game: %v", err)
	}
	return state, balance
}

// ownNobles are the nobles of P1, with a valid hold order each.
func ownChains(state *models.GameState) []engine.ChainSubmission {
	var chains []engine.ChainSubmission
	for _, noble := range state.Nobles {
		if noble.OwnerID == "P1" {
			chains = append(chains, engine.ChainSubmission{
				Player: "P1",
				Noble:  models.NobleCode(noble.Code),
				Text:   noble.Code + "\nH " + string(noble.LocationID),
			})
		}
	}
	return chains
}

func TestSealDraftsKeepsOnlyTheValidChains(t *testing.T) {
	state, balance := sealTestGame(t)
	chains := ownChains(state)
	if len(chains) < 2 {
		t.Fatalf("P1 has %d chains, the test needs two", len(chains))
	}
	garbage := engine.ChainSubmission{Player: "P1", Noble: chains[1].Noble, Text: string(chains[1].Noble) + "\nnot an order"}
	draft := engine.OrdersInput{Chains: []engine.ChainSubmission{chains[0], garbage}}

	sealed := sealDrafts(state, balance, map[models.PlayerID]engine.OrdersInput{}, map[models.PlayerID]engine.OrdersInput{"P1": draft})
	got, ok := sealed["P1"]
	if !ok || len(got.Chains) != 1 || got.Chains[0] != chains[0] {
		t.Fatalf("sealed = %#v, want the valid chain only", sealed)
	}
	if len(draft.Chains) != 2 {
		t.Fatal("SealDrafts mutated the draft")
	}
}

func TestSealDraftsKeepsAValidDraftAsItIs(t *testing.T) {
	state, balance := sealTestGame(t)
	draft := engine.OrdersInput{Chains: ownChains(state)}
	sealed := sealDrafts(state, balance, nil, map[models.PlayerID]engine.OrdersInput{"P1": draft})
	if !reflect.DeepEqual(sealed["P1"], draft) {
		t.Fatalf("sealed = %#v, want %#v", sealed["P1"], draft)
	}
}

func TestSealDraftsLeavesAHouseWithoutValidLinesOut(t *testing.T) {
	state, balance := sealTestGame(t)
	draft := engine.OrdersInput{
		Chains:  []engine.ChainSubmission{{Player: "P1", Noble: "ZZZ", Text: "nonsense"}},
		Winter:  []engine.WinterSubmission{{Player: "P1", Lines: "not an order"}},
		Special: []engine.DeckSubmission{{Player: "P1", Text: "not an order either"}},
	}
	sealed := sealDrafts(state, balance, nil, map[models.PlayerID]engine.OrdersInput{"P1": draft})
	if _, ok := sealed["P1"]; ok {
		t.Fatalf("sealed = %#v, want no orders for P1", sealed)
	}
}

func TestSealDraftsDropsInvalidSpecialAndWinterEntriesButKeepsChains(t *testing.T) {
	state, balance := sealTestGame(t)
	chains := ownChains(state)
	draft := engine.OrdersInput{
		Chains:  chains[:1],
		Winter:  []engine.WinterSubmission{{Player: "P1", Lines: "not an order"}},
		Special: []engine.DeckSubmission{{Player: "P1", Text: "not an order either"}},
	}
	sealed := sealDrafts(state, balance, nil, map[models.PlayerID]engine.OrdersInput{"P1": draft})
	got, ok := sealed["P1"]
	if !ok || len(got.Chains) != 1 || len(got.Winter) != 0 || len(got.Special) != 0 {
		t.Fatalf("sealed = %#v, want the chain alone", sealed)
	}
}

func TestSealDraftsKeepsSealedOrdersOverDrafts(t *testing.T) {
	state, balance := sealTestGame(t)
	chains := ownChains(state)
	submitted := engine.OrdersInput{Chains: chains[:1]}
	drafts := map[models.PlayerID]engine.OrdersInput{"P1": {Chains: chains}}
	sealed := sealDrafts(state, balance, map[models.PlayerID]engine.OrdersInput{"P1": submitted}, drafts)
	if !reflect.DeepEqual(sealed["P1"], submitted) {
		t.Fatalf("sealed = %#v, want the sealed orders", sealed["P1"])
	}
}

func TestSealDraftsReportListsWhatItSetAside(t *testing.T) {
	state, balance := sealTestGame(t)
	chains := ownChains(state)
	garbage := engine.ChainSubmission{Player: "P1", Noble: chains[1].Noble, Text: string(chains[1].Noble) + "\nnot an order"}
	drafts := map[models.PlayerID]engine.OrdersInput{
		"P2": {Chains: []engine.ChainSubmission{{Player: "P2", Noble: "ZZZ", Text: "nonsense"}}},
		"P1": {Chains: []engine.ChainSubmission{chains[0], garbage}},
	}
	sealed, discards := SealDraftsReport(state, balance, nil, drafts)
	if len(sealed["P1"].Chains) != 1 {
		t.Fatalf("sealed = %#v, want the valid chain of P1", sealed)
	}
	if _, ok := sealed["P2"]; ok {
		t.Fatalf("sealed = %#v, want nothing for P2", sealed)
	}
	if len(discards) != 3 {
		t.Fatalf("discards = %#v, want one line of P1 and two entries of P2", discards)
	}
	first := discards[0]
	if first.Player != "P1" || first.Scope != engine.DiscardScopeLine || first.Source != engine.InputSourceChain || first.Noble != garbage.Noble || first.Code == "" || first.Message == "" || first.MessageKey == "" {
		t.Fatalf("P1 discard = %#v", first)
	}
	last := discards[2]
	if last.Player != "P2" || last.Scope != engine.DiscardScopeDraft || last.Code != discardNoValidLine {
		t.Fatalf("P2 draft discard = %#v", last)
	}
	if discards[1].Player != "P2" || discards[1].Scope != engine.DiscardScopeLine {
		t.Fatalf("P2 line discard = %#v", discards[1])
	}
}

func TestSealDraftsReportHasNoDiscardForAValidDraft(t *testing.T) {
	state, balance := sealTestGame(t)
	draft := engine.OrdersInput{Chains: ownChains(state)}
	if _, discards := SealDraftsReport(state, balance, nil, map[models.PlayerID]engine.OrdersInput{"P1": draft, "P2": {}}); len(discards) != 0 {
		t.Fatalf("discards = %#v, want none", discards)
	}
}

func TestValidLinesBlanksOnlyTheBadLinesOfATextSheet(t *testing.T) {
	text := blankLine("A\nB\nC", 2)
	if text != "A\n\nC" {
		t.Fatalf("blankLine = %q", text)
	}
}

func TestRemoveInvalid(t *testing.T) {
	chain := func(noble, text string) engine.ChainSubmission {
		return engine.ChainSubmission{Player: "P1", Noble: models.NobleCode(noble), Text: text}
	}
	tests := []struct {
		name   string
		input  engine.OrdersInput
		errs   []engine.InputError
		want   engine.OrdersInput
		wantOK bool
	}{
		{
			name:   "winter line",
			input:  engine.OrdersInput{Winter: []engine.WinterSubmission{{Player: "P1", Lines: "a\nb\nc"}}},
			errs:   []engine.InputError{{Player: "P1", Source: engine.InputSourceWinter, Line: 2}},
			want:   engine.OrdersInput{Winter: []engine.WinterSubmission{{Player: "P1", Lines: "a\n\nc"}}},
			wantOK: true,
		},
		{
			name:   "special line",
			input:  engine.OrdersInput{Special: []engine.DeckSubmission{{Player: "P1", Text: "a\nb\nc"}}},
			errs:   []engine.InputError{{Player: "P1", Source: engine.InputSourceSpecial, Line: 3}, {Player: "P1", Source: engine.InputSourceSpecial, Line: 1}},
			want:   engine.OrdersInput{Special: []engine.DeckSubmission{{Player: "P1", Text: "\nb\n"}}},
			wantOK: true,
		},
		{
			name:   "a text left blank is dropped",
			input:  engine.OrdersInput{Winter: []engine.WinterSubmission{{Player: "P1", Lines: "a"}}},
			errs:   []engine.InputError{{Player: "P1", Source: engine.InputSourceWinter, Line: 1}},
			want:   engine.OrdersInput{Winter: []engine.WinterSubmission{}},
			wantOK: true,
		},
		{
			name: "winter and special errors without a line drop the entry",
			input: engine.OrdersInput{
				Winter:  []engine.WinterSubmission{{Player: "P1", Lines: "a\nb"}},
				Special: []engine.DeckSubmission{{Player: "P1", Text: "a\nb"}},
			},
			errs: []engine.InputError{
				{Player: "P1", Source: engine.InputSourceWinter, Code: "winter_out_of_season"},
				{Player: "P1", Source: engine.InputSourceSpecial, Code: "unknown_player"},
			},
			want:   engine.OrdersInput{Winter: []engine.WinterSubmission{}, Special: []engine.DeckSubmission{}},
			wantOK: true,
		},
		{
			name:   "an appeasement error with no matching line drops the special entries",
			input:  engine.OrdersInput{Special: []engine.DeckSubmission{{Player: "P1", Text: "a\nb"}}, Chains: []engine.ChainSubmission{chain("HUG", "HUG\nH X")}},
			errs:   []engine.InputError{{Player: "P1", Noble: "BER", Code: "appeasement_out_of_season"}},
			want:   engine.OrdersInput{Special: []engine.DeckSubmission{}, Chains: []engine.ChainSubmission{chain("HUG", "HUG\nH X")}},
			wantOK: true,
		},
		{
			name:   "a duplicate emission drops the later chain",
			input:  engine.OrdersInput{Chains: []engine.ChainSubmission{chain("HUG", "HUG\nH A"), chain("HUG", "HUG\nH B")}},
			errs:   []engine.InputError{{Player: "P1", Noble: "HUG", Source: engine.InputSourceChain, Code: "duplicate_emission"}},
			want:   engine.OrdersInput{Chains: []engine.ChainSubmission{chain("HUG", "HUG\nH A")}},
			wantOK: true,
		},
		{
			name:   "a chain error only drops that chain",
			input:  engine.OrdersInput{Chains: []engine.ChainSubmission{chain("HUG", "HUG\nH A"), chain("ROS", "ROS\nbad")}},
			errs:   []engine.InputError{{Player: "P1", Noble: "ROS", Source: engine.InputSourceChain, Line: 2}},
			want:   engine.OrdersInput{Chains: []engine.ChainSubmission{chain("HUG", "HUG\nH A")}},
			wantOK: true,
		},
		{
			name:   "a chain submitted without its noble is found by its header",
			input:  engine.OrdersInput{Chains: []engine.ChainSubmission{chain("", "# my chain\nhug\nH A"), chain("", "ROS\nH B")}},
			errs:   []engine.InputError{{Player: "P1", Noble: "HUG", Source: engine.InputSourceChain, Line: 2}},
			want:   engine.OrdersInput{Chains: []engine.ChainSubmission{chain("", "ROS\nH B")}},
			wantOK: true,
		},
		{
			name:   "an unattributable chain error gives up",
			input:  engine.OrdersInput{Chains: []engine.ChainSubmission{chain("HUG", "HUG\nH A")}},
			errs:   []engine.InputError{{Player: "P1", Noble: "ZZZ", Source: engine.InputSourceChain}},
			wantOK: false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := CloneOrders(test.input)
			ok := removeInvalid(&models.GameState{}, &input, test.errs)
			if ok != test.wantOK {
				t.Fatalf("removeInvalid = %v, want %v", ok, test.wantOK)
			}
			if !ok {
				return
			}
			normalize := func(o engine.OrdersInput) engine.OrdersInput {
				return engine.OrdersInput{Chains: append([]engine.ChainSubmission{}, o.Chains...), Winter: append([]engine.WinterSubmission{}, o.Winter...), Special: append([]engine.DeckSubmission{}, o.Special...)}
			}
			if !reflect.DeepEqual(normalize(input), normalize(test.want)) {
				t.Fatalf("input = %#v, want %#v", input, test.want)
			}
		})
	}
}

// An engine error that names no house, line or noble cannot be attributed to
// an entry of the draft: the whole draft is set aside, with that error.
func TestValidLinesSetsTheWholeDraftAsideForAnUnattributableError(t *testing.T) {
	state, balance := sealTestGame(t)
	winter := *state
	winter.Turn, winter.Season = 4, models.SeasonWinter
	draft := engine.OrdersInput{Chains: ownChains(&winter)}

	valid, dropped, ok := ValidLines(&winter, balance, draft)
	if ok || hasOrders(valid) {
		t.Fatalf("ValidLines = %#v, ok=%v, want nothing read", valid, ok)
	}
	if len(dropped) != 1 {
		t.Fatalf("dropped = %#v, want one whole-draft entry", dropped)
	}
	got := dropped[0]
	if got.Scope != engine.DiscardScopeDraft || got.Code != "chains_in_winter" || got.Message == "" {
		t.Fatalf("discard = %#v, want the draft set aside with the engine error", got)
	}

	sealed, discards := SealDraftsReport(&winter, balance, nil, map[models.PlayerID]engine.OrdersInput{"P1": draft})
	if _, read := sealed["P1"]; read {
		t.Fatalf("sealed = %#v, want the draft of P1 unread", sealed)
	}
	if len(discards) != 1 || discards[0].Player != "P1" || discards[0].Code != "chains_in_winter" {
		t.Fatalf("discards = %#v, want the error attached to P1", discards)
	}
}

// An error that is not an input error (here a finished game) leaves nothing to
// reduce: the draft is set aside as invalid.
func TestValidLinesSetsTheDraftAsideWhenTheErrorIsNotAnInputError(t *testing.T) {
	state, balance := sealTestGame(t)
	finished := *state
	finished.YearCount = 1
	finished.Turn = 5
	if !engine.GameFinished(&finished, balance) {
		t.Fatal("the game should be over after its last year")
	}
	_, dropped, ok := ValidLines(&finished, balance, engine.OrdersInput{Chains: ownChains(&finished)})
	if ok || len(dropped) != 1 || dropped[0].Scope != engine.DiscardScopeDraft || dropped[0].Code != discardInvalidDraft {
		t.Fatalf("ValidLines ok=%v dropped=%#v, want one invalid_draft entry", ok, dropped)
	}
}
