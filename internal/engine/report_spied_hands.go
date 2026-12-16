package engine

import "github.com/fogfactory/crown-and-borough/internal/models"

// SpiedHandReport is the hand of the player holding a Spy hostage, as it stands
// at the end of the turn. It is private to Viewer, the owner of the Spy.
type SpiedHandReport struct {
	Viewer      models.PlayerID    `json:"viewer"`
	Player      models.PlayerID    `json:"player"`
	SpecialHand []models.CardKind  `json:"specialHand"`
	NobleHand   []models.NobleCard `json:"nobleHand"`
}

// buildSpiedHands lists, for the owner of every active Spy held hostage by
// another player's army, the whole hand of that captor in the final state.
func buildSpiedHands(state *models.GameState) []SpiedHandReport {
	hands := []SpiedHandReport{}
	if state == nil {
		return hands
	}
	armyAt := func(territoryID models.TerritoryID) *models.Army {
		armyID := state.TerritoryStates[territoryID].Army
		if armyID == nil {
			return nil
		}
		for i := range state.Armies {
			if state.Armies[i].ID == *armyID && state.Armies[i].TerritoryID == territoryID {
				return &state.Armies[i]
			}
		}
		return nil
	}
	seen := map[[2]models.PlayerID]bool{}
	for _, noble := range state.Nobles {
		host := dignityHolder(armyAt, noble)
		key := [2]models.PlayerID{noble.OwnerID, host}
		if host == "" || seen[key] || !noble.SeesHostHand() {
			continue
		}
		seen[key] = true
		hand := SpiedHandReport{Viewer: noble.OwnerID, Player: host, SpecialHand: []models.CardKind{}, NobleHand: []models.NobleCard{}}
		if state.SpecialDeck != nil {
			kinds := make(map[models.SpecialCardID]models.CardKind, len(state.SpecialDeck.Cards))
			for _, card := range state.SpecialDeck.Cards {
				kinds[card.ID] = card.Kind
			}
			for _, cardID := range state.SpecialDeck.Hands[host] {
				hand.SpecialHand = append(hand.SpecialHand, kinds[cardID])
			}
		}
		if state.NobleDeck != nil {
			for _, cardID := range state.NobleDeck.Hands[host] {
				if card, exists := state.NobleDeck.Card(cardID); exists {
					hand.NobleHand = append(hand.NobleHand, card)
				}
			}
		}
		hands = append(hands, hand)
	}
	return hands
}
