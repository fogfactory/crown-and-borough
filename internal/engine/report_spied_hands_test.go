package engine

import (
	"slices"
	"testing"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

func TestBuildTurnReportCarriesTheHandsOfTheSpiesCaptors(t *testing.T) {
	state := models.NewGameState()
	state.Players = []models.Player{{ID: "P1", Name: "One"}, {ID: "P2", Name: "Two"}}
	state.Armies = []models.Army{{ID: "A2", OwnerID: "P2", TerritoryID: "AAA", Size: 1}}
	army := models.ArmyID("A2")
	state.TerritoryStates = map[models.TerritoryID]models.TerritoryState{"AAA": {Army: &army}}
	state.Nobles = []models.Noble{
		{ID: "N1", Code: "ESP", OwnerID: "P1", LocationID: "AAA", Status: models.NobleStatusHostage, Dignities: []models.Dignity{models.DignitySpy}},
		{ID: "N2", Code: "OTH", OwnerID: "P1", LocationID: "AAA", Status: models.NobleStatusHostage},
	}
	state.SpecialDeck = &models.SpecialDeck{
		Cards: []models.SpecialCard{{ID: "C1", Kind: models.CardKindFairWeather}},
		Hands: map[models.PlayerID][]models.SpecialCardID{"P1": {}, "P2": {"C1"}},
	}

	hands := BuildTurnReport(state, state, nil, nil).SpiedHands
	if len(hands) != 1 || hands[0].Viewer != "P1" || hands[0].Player != "P2" ||
		!slices.Equal(hands[0].SpecialHand, []models.CardKind{models.CardKindFairWeather}) {
		t.Errorf("spied hands = %+v, want the hand of P2 for P1", hands)
	}

	state.Nobles[0].Status = models.NobleStatusFree
	if hands := BuildTurnReport(state, state, nil, nil).SpiedHands; len(hands) != 0 {
		t.Errorf("free spy hands = %+v, want none", hands)
	}
}
