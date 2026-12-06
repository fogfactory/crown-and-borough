//go:build demo

package main

import (
	"fmt"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

type demoScenario = struct {
	description string
	apply       func(*models.GameState) error
}

func init() {
	demoScenarios["dignities-winter"] = demoScenario{
		description: "winter (see the winter scenario): P1 has a Witch (ZOE) and an Astrologue (ZAS), P3 an Enchanteresse (ZEN) standing in the Witch's region (a conflict), three calamities are set aside and the draw pile starts with calamities; P2 holds a lady card (ZEL) and the Éon card: `R N ZEL <village> EON` recruits her under a male identity",
		apply:       forgeDignitiesWinter,
	}
	demoScenarios["dignities-action"] = demoScenario{
		description: "spring, P1 has a barony with a Castellan (ZCT) in its capital castle and an Éon (ZEX, hiding ZEF) in a village of the region, P2 armies stand in the barony, a Correspondante of P2 (ZCO) is held hostage by a P1 army and a Spy of P3 (ZES) by a P2 army whose owner holds cards",
		apply:       forgeDignitiesAction,
	}
}

// stackCalamities sets aside the first aside calamity cards of the special draw
// pile for the next year, as the draws of the year would have, and moves the
// next ahead ones to the top of the pile, so that the Astrologue sees both.
func stackCalamities(state *models.GameState, aside, ahead int) {
	deck := state.SpecialDeck
	if deck == nil {
		return
	}
	var front []models.SpecialCardID
	for _, card := range deck.Cards {
		if !card.Kind.IsCalamity() || len(deck.SetAside)+len(front) == aside+ahead {
			continue
		}
		position := slices.Index(deck.DrawPile, card.ID)
		if position < 0 {
			continue
		}
		deck.DrawPile = slices.Delete(deck.DrawPile, position, position+1)
		if len(deck.SetAside) < aside {
			deck.SetAside = append(deck.SetAside, card.ID)
		} else {
			front = append(front, card.ID)
		}
	}
	deck.DrawPile = append(front, deck.DrawPile...)
}

// handNobleCards puts noble-deck cards with the given IDs in a player's hand.
func handNobleCards(state *models.GameState, player models.PlayerID, cards ...models.NobleCard) {
	if state.NobleDeck == nil {
		return
	}
	for _, card := range cards {
		state.NobleDeck.Cards = append(state.NobleDeck.Cards, card)
		state.NobleDeck.Hands[player] = append(state.NobleDeck.Hands[player], card.ID)
	}
}

func nobleLocation(state *models.GameState, code string) models.TerritoryID {
	for _, noble := range state.Nobles {
		if noble.Code == code {
			return noble.LocationID
		}
	}
	return ""
}

func forgeDignitiesWinter(state *models.GameState) error {
	if err := forgeWinter(state); err != nil {
		return err
	}
	witchRegion := nobleLocation(state, "ZOE")
	if witchRegion == "" {
		return fmt.Errorf("the winter scenario lacks its Witch")
	}
	state.Nobles = append(state.Nobles, models.Noble{
		ID: "N902", Code: "ZEN", Name: "Edith", Sex: models.SexFemale, OwnerID: "P3",
		LocationID: witchRegion, Status: models.NobleStatusFree,
		Dignities: []models.Dignity{models.DignityEnchantress},
	})
	stackCalamities(state, 3, 3)
	handNobleCards(state, "P2",
		models.NobleCard{ID: "KQ1", Kind: models.NobleCardKindNoble, Code: "ZEL", Name: "Éléonore", Sex: models.SexFemale},
		models.NobleCard{ID: "KQ2", Kind: models.NobleCardKindDignity, Code: models.DignityEonCardCode, Dignity: models.DignityChevalierDEon},
	)
	return nil
}

func forgeDignitiesAction(state *models.GameState) error {
	if err := forgeAnnexation(state); err != nil {
		return err
	}
	state.Season = models.SeasonSpring
	state.Turn = 1
	if len(state.Fiefs) == 0 {
		return fmt.Errorf("no barony forged")
	}
	capital := state.Fiefs[0].CapitalTerritoryID
	var p1Army, p2Army *models.Army
	for index := range state.Armies {
		army := &state.Armies[index]
		if army.OwnerID == "P1" && p1Army == nil {
			p1Army = army
		}
		if army.OwnerID == "P2" && p2Army == nil {
			p2Army = army
		}
	}
	if p1Army == nil || p2Army == nil {
		return fmt.Errorf("the base game lacks a P1 or a P2 army")
	}
	// A Castellan in the capital castle of P1's barony, and an Éon hiding in a
	// village of the same region.
	state.Nobles = append(state.Nobles,
		models.Noble{
			ID: "N910", Code: "ZCT", Name: "Constance", Sex: models.SexFemale, OwnerID: "P1",
			LocationID: capital, Status: models.NobleStatusFree,
			Dignities: []models.Dignity{models.DignityCastellan},
		},
		models.Noble{
			ID: "N911", Code: "ZEX", Name: "Raoul", Sex: models.SexMale, OwnerID: "P1",
			LocationID: capital, Status: models.NobleStatusFree,
			SecretCode: "ZEF", SecretName: "Éléonore", SecretSex: models.SexFemale,
			Dignities: []models.Dignity{models.DignityChevalierDEon},
		},
		// A Correspondante of P2 held hostage by P1's army: P2 reads P1's chains.
		models.Noble{
			ID: "N912", Code: "ZCO", Name: "Corinne", Sex: models.SexFemale, OwnerID: "P2",
			LocationID: p1Army.TerritoryID, Status: models.NobleStatusHostage,
			Dignities: []models.Dignity{models.DignityCorrespondent},
		},
		// A Spy of P3 held hostage by P2's army: P3 reads P2's hand.
		models.Noble{
			ID: "N913", Code: "ZES", Name: "Esther", Sex: models.SexFemale, OwnerID: "P3",
			LocationID: p2Army.TerritoryID, Status: models.NobleStatusHostage,
			Dignities: []models.Dignity{models.DignitySpy},
		},
	)
	giveSpecialCards(state, "P2", models.CardKindFairWeather, models.CardKindRevolt, models.CardKindAmbush)
	handNobleCards(state, "P2",
		models.NobleCard{ID: "KR1", Kind: models.NobleCardKindNoble, Code: "ZGU", Name: "Gui", Sex: models.SexMale},
		models.NobleCard{ID: "KR2", Kind: models.NobleCardKindDignity, Code: models.DignityBastardCardCode, Dignity: models.DignityBastard},
		models.NobleCard{ID: "KR3", Kind: models.NobleCardKindClaim, Code: models.ClaimCardCode},
	)
	// A P2 army, commanded by a P2 noble, stands in the barony of P1 on a
	// member that is not its capital: the Castellan and the Éon see its chain.
	members := state.Fiefs[0].Territories
	for _, id := range members {
		if id == capital {
			continue
		}
		taken := false
		for index := range state.Armies {
			if state.Armies[index].TerritoryID == id {
				state.Armies[index].OwnerID = "P2"
				state.Armies[index].Size = 3
				taken = true
			}
		}
		if !taken {
			armyID := models.ArmyID("ZQ1")
			state.Armies = append(state.Armies, models.Army{ID: armyID, OwnerID: "P2", TerritoryID: id, Size: 3})
			territoryState := state.TerritoryStates[id]
			territoryState.Army = &armyID
			state.TerritoryStates[id] = territoryState
			state.NextArmyID++
		}
		for index := range state.Nobles {
			if state.Nobles[index].OwnerID == "P2" && state.Nobles[index].Status == models.NobleStatusFree {
				state.Nobles[index].LocationID = id
				break
			}
		}
		fmt.Printf("demo dignities: a P2 army stands on %s in the barony of P1 (capital %s)\n", id, capital)
		break
	}
	return nil
}
