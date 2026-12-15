package engine

import (
	"fmt"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

// Rumor kinds of the noble deck: the cards of nobles and of dignities in the
// hands circulate as rumors like the bonus cards do.
const rumorKindNobleCard models.CardKind = "noble_card"

// dignityRumorKind is the rumor kind of a dignity card: each dignity has its
// own phrases ("rumor.dignity_spy.level2").
func dignityRumorKind(dignity models.Dignity) models.CardKind {
	return models.CardKind("dignity_" + string(dignity))
}

func nobleHand(state *models.GameState, player models.PlayerID) []models.NobleCardID {
	if state.NobleDeck == nil {
		return nil
	}
	return state.NobleDeck.Hands[player]
}

func currentHandRumorEvents(state *models.GameState, handLimit int) []Event {
	if state == nil || state.SpecialDeck == nil {
		return nil
	}
	playersWithCards := 0
	rumorCounts := make(map[models.CardKind]int)
	for _, player := range state.Players {
		hand := state.SpecialDeck.Hands[player.ID]
		if len(hand) > 0 || len(nobleHand(state, player.ID)) > 0 {
			playersWithCards++
		}
		for _, cardID := range hand {
			kind := cardKind(state.SpecialDeck, cardID)
			if kind.IsBonus() {
				rumorCounts[kind]++
			}
		}
		for _, cardID := range nobleHand(state, player.ID) {
			card, _ := state.NobleDeck.Card(cardID)
			switch card.Kind {
			case models.NobleCardKindNoble:
				rumorCounts[rumorKindNobleCard]++
			case models.NobleCardKindDignity:
				rumorCounts[dignityRumorKind(card.Dignity)]++
			}
		}
	}
	if playersWithCards < 2 {
		return nil
	}
	return rumorEvents(rumorCounts, len(state.Players), handLimit)
}

func rumorEvents(counts map[models.CardKind]int, playerCount, handLimit int) []Event {
	kinds := make([]models.CardKind, 0, len(counts))
	for kind, count := range counts {
		if count > 0 {
			kinds = append(kinds, kind)
		}
	}
	sort.Slice(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })

	events := make([]Event, 0, len(kinds))
	for _, kind := range kinds {
		if isUniqueDignityRumor(kind) {
			// A single card exists: the rumor has one phrase and no level.
			events = append(events, Event{Type: EventTypeRumor, Phase: winterPhase, CardKind: kind, RumorKey: "rumor." + string(kind)})
			continue
		}
		level := rumorLevel(counts[kind], playerCount, handLimit)
		events = append(events, Event{
			Type:       EventTypeRumor,
			Phase:      winterPhase,
			CardKind:   kind,
			RumorKey:   rumorKey(kind, level),
			RumorLevel: level,
		})
	}
	return events
}

// isUniqueDignityRumor tells the dignity rumors of the lady dignities, which
// have one card each; the bastard and cardinal cards are many, so their
// rumors have levels.
func isUniqueDignityRumor(kind models.CardKind) bool {
	for _, dignity := range models.LadyDignities {
		if kind == dignityRumorKind(dignity) {
			return true
		}
	}
	return false
}

func rumorLevel(count, playerCount, handLimit int) int {
	if count <= 0 {
		return 0
	}
	capacity := playerCount * handLimit
	if capacity < 1 {
		return 1
	}
	level := (count*3 + capacity - 1) / capacity
	if level > 3 {
		return 3
	}
	return level
}

// calamityRumorLevel tells how full the places of the next year are, in six
// tiers (specs/ordres-speciaux.md § Connaissance et rumeurs): 0 calm, then
// up to a quarter, a half and three quarters, almost full, and full.
func calamityRumorLevel(setAside, capacity int) int {
	switch {
	case capacity <= 0 || setAside <= 0:
		return 0
	case setAside >= capacity:
		return 5
	case setAside*4 <= capacity:
		return 1
	case setAside*2 <= capacity:
		return 2
	case setAside*4 <= capacity*3:
		return 3
	}
	return 4
}

// calamityRumor is the public sentence the report of an action turn gives on
// the calamities set aside for the next year: it tells how many, never which.
// A game without calamity places has nothing to tell.
func calamityRumor(state *models.GameState, balance assetgen.Balance) (RumorReport, bool) {
	capacity := balance.SpecialOrders.CalamityCapacityFor(len(state.Players))
	if capacity <= 0 {
		return RumorReport{}, false
	}
	level := calamityRumorLevel(len(state.SpecialDeck.SetAside), capacity)
	return RumorReport{Key: fmt.Sprintf("rumor.always.calamity.level%d", level), Level: level}, true
}

func rumorKey(kind models.CardKind, level int) string {
	return fmt.Sprintf("rumor.%s.level%d", kind, level)
}
