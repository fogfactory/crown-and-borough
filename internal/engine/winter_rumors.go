package engine

import (
	"fmt"
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/db/assetgen"
	"github.com/fogfactory/crown-and-borough/internal/models"
)

func currentHandRumorEvents(state *models.GameState, handLimit int) []Event {
	if state == nil || state.SpecialDeck == nil {
		return nil
	}
	playersWithCards := 0
	rumorCounts := make(map[models.CardKind]int)
	for _, player := range state.Players {
		hand := state.SpecialDeck.Hands[player.ID]
		if len(hand) > 0 {
			playersWithCards++
		}
		for _, cardID := range hand {
			kind := cardKind(state.SpecialDeck, cardID)
			if kind.IsBonus() {
				rumorCounts[kind]++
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
	return RumorReport{Key: fmt.Sprintf("rumor.calamity.level%d", level), Level: level}, true
}

func rumorKey(kind models.CardKind, level int) string {
	return fmt.Sprintf("rumor.%s.level%d", kind, level)
}
