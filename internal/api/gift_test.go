package api

import (
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/engine"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestProjectStateExposesEmbassyTokensOfEveryHouse(t *testing.T) {
	state := models.NewGameState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}, {ID: "P3", Name: "Three"}}
	state.EmbassyTokens = map[models.PlayerID]int{"P1": 0, "P2": 2}
	balance := assetgen.Balance{SpecialOrders: assetgen.SpecialOrdersBalance{HandLimit: 3, EmbassyTokensPerYear: 1, EmbassyTokenCap: 2}}
	for _, viewer := range []models.PlayerID{"P1", "P3"} {
		view := ProjectStateForPlayer(state, viewer, balance)
		got := map[models.PlayerID]int{}
		for _, player := range view.Players {
			got[player.ID] = player.EmbassyTokens
		}
		// P3 has no stored count: a state saved before the field existed.
		if got["P1"] != 0 || got["P2"] != 2 || got["P3"] != 1 {
			t.Fatalf("viewer %s reads tokens %v, want P1=0 P2=2 P3=1", viewer, got)
		}
	}
}

func TestProjectReportKeepsGiftsToTheHousesTold(t *testing.T) {
	report := engine.TurnReport{Gifts: []engine.GiftReport{
		{EventType: engine.EventTypeCardGiven, Player: "P1", Other: "P2", Kind: models.CardKindFairWeather},
		{EventType: engine.EventTypeCardReceived, Player: "P2", Other: "P1", Kind: models.CardKindFairWeather},
		{EventType: engine.EventTypeCardGiftRejected, Player: "P3", Other: "P1", Reason: engine.GiftNoEmbassyToken},
		{EventType: engine.EventTypeHandOverflowDiscard, Player: "P2", CardCode: "ABC", CardName: "Ada"},
	}}
	for viewer, want := range map[models.PlayerID]int{"P1": 1, "P2": 2, "P3": 1, "P4": 0, models.SpectatorViewer: 4} {
		view := ProjectReport(report, viewer, nil)
		if len(view.Gifts) != want {
			t.Errorf("viewer %q reads %d gift entries, want %d", viewer, len(view.Gifts), want)
		}
		for _, gift := range view.Gifts {
			if viewer != models.SpectatorViewer && gift.Player != viewer {
				t.Errorf("viewer %q reads the entry of %s: %#v", viewer, gift.Player, gift)
			}
		}
	}
	if view := ProjectReport(engine.TurnReport{}, "P1", nil); view.Gifts == nil {
		t.Fatal("a report without gifts must project an empty array")
	}
}
