package engine

import (
	"math/rand/v2"
	"slices"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// ritualOrder is D S NNN CAL, D E NNN CAL or D A NNN CAL (specs/dames.md §
// Rituels et calamités): the Witch, the Enchantress or the Astrologue NNN of
// the player acts on the calamities of the kind CAL. The Astrologue strikes
// the first calamity of that kind of her forecast at once; the Witch and the
// Enchantress are only recorded here: they bend the draw of the calamities,
// which happens at the end of the winter.
type ritualOrder struct{ order models.WinterOrder }

// pendingRitual is a ritual of a Witch or an Enchantress ordered this winter.
type pendingRitual struct {
	playerID models.PlayerID
	order    models.WinterOrder
	noble    models.NobleID
	// region is the seed village of the region the noble stands in when she
	// declares the ritual.
	region models.TerritoryID
	used   bool
}

// ritualNotCarrierReason is the rejection reason of an order whose noble does
// not carry the dignity of the ritual.
var ritualNotCarrierReason = map[models.Dignity]string{
	models.DignityWitch:       "noble_not_witch",
	models.DignityEnchantress: "noble_not_enchantress",
	models.DignityAstrologer:  "noble_not_astrologer",
}

func (order ritualOrder) Apply(ctx *ExecutionContext) {
	resolution := ctx.resolution
	playerID := ctx.playerID
	winterOrder := order.order
	nobleID, exists := resolution.noblesByCode[winterOrder.NobleCode]
	noble := resolution.noblesByID[nobleID]
	if !exists || noble == nil {
		resolution.rejectWinterOrder(playerID, winterOrder, "unknown_noble")
		return
	}
	// Only the owner commands the noble: a captor profits from the forecast
	// but cannot strike calamities. The Witch and the Enchantress act from a
	// dungeon, the Astrologue loses her vision there.
	dignity := winterOrder.Dignity
	if noble.OwnerID != playerID || !noble.Has(dignity) || (dignity == models.DignityAstrologer && !noble.DignityActive()) {
		resolution.rejectWinterOrder(playerID, winterOrder, ritualNotCarrierReason[dignity])
		return
	}
	if !winterOrder.Calamity.IsCalamity() {
		resolution.rejectWinterOrder(playerID, winterOrder, "ritual_invalid_target")
		return
	}
	region := regionForTerritory(resolution, noble.LocationID)
	orderCopy := winterOrder
	ritual := &pendingRitual{playerID: playerID, order: winterOrder, noble: noble.ID, region: region}
	if dignity == models.DignityAstrologer {
		resolution.strikeForecastCalamity(ritual, noble.CalamityForecast())
		return
	}
	if region == "" {
		resolution.rejectWinterOrder(playerID, winterOrder, "ritual_no_region")
		return
	}
	resolution.rituals = append(resolution.rituals, ritual)
	resolution.events = append(resolution.events, Event{
		Type:      EventTypeRitual,
		Phase:     winterPhase,
		OwnerID:   playerID,
		OrderID:   winterOrder.ID,
		NobleID:   noble.ID,
		NobleCode: models.NobleCode(noble.Code),
		NobleName: resolution.state.NobleDisplayName(*noble),
		Reason:    "declared",
		Dignity:   dignity,
		// The report shows the order as the subtitle of the entry.
		WinterOrder: &orderCopy,
	})
}

// strikeForecastCalamity strikes the first calamity of the ritual kind among
// the forecast calamities: the ones set aside first, then those of the draw
// pile. A struck draw-pile card goes to the discard pile; a struck set-aside
// card is replaced by the next calamity of the draw pile (the bonus cards are
// skipped), which is set aside in its turn.
func (ctx *resolutionContext) strikeForecastCalamity(ritual *pendingRitual, forecastSize int) {
	forecast := CalamityForecast(ctx.state, forecastSize)
	index := slices.IndexFunc(forecast, func(calamity ForecastedCalamity) bool { return calamity.Kind == ritual.order.Calamity })
	if index < 0 {
		ctx.rejectWinterOrder(ritual.playerID, ritual.order, "calamity_not_forecast")
		return
	}
	struck := forecast[index]
	deck := ctx.state.SpecialDeck
	if struck.SetAside {
		deck.SetAside = slices.DeleteFunc(deck.SetAside, func(id models.SpecialCardID) bool { return id == struck.CardID })
	} else {
		deck.DrawPile = slices.DeleteFunc(deck.DrawPile, func(id models.SpecialCardID) bool { return id == struck.CardID })
	}
	deck.Discard = append(deck.Discard, struck.CardID)
	if struck.SetAside {
		if next := ctx.takePileCalamity(); next != "" {
			deck.SetAside = append(deck.SetAside, next)
		}
	}
	ritual.used = true
	ctx.emitRitualOutcome(ritual, "succeeded", ritual.order.Calamity, "")
}

// takePileCalamity removes the first calamity card from the draw pile and
// returns it, or "" when the pile holds none.
func (ctx *resolutionContext) takePileCalamity() models.SpecialCardID {
	deck := ctx.state.SpecialDeck
	index := slices.IndexFunc(deck.DrawPile, func(id models.SpecialCardID) bool { return cardKind(deck, id).IsCalamity() })
	if index < 0 {
		return ""
	}
	cardID := deck.DrawPile[index]
	deck.DrawPile = slices.Delete(deck.DrawPile, index, index+1)
	return cardID
}

// ritualOf returns the unused ritual of a dignity that targets the kind. Every
// dignity exists in a single copy, so there is at most one.
func (ctx *resolutionContext) ritualOf(dignity models.Dignity, kind models.CardKind) *pendingRitual {
	for _, ritual := range ctx.rituals {
		if !ritual.used && ritual.order.Dignity == dignity && ritual.order.Calamity == kind {
			return ritual
		}
	}
	return nil
}

// ritualRegion settles the region of the calamity of kind being scheduled in
// season, given the calamities already scheduled for the year and the region
// the random draw gave it. The Witch and the Enchantress only act on the first
// calamity of the kind: the Witch diverts it to her region; the Enchantress
// keeps it out of hers by redrawing among the other regions; the Witch wins
// over an Enchantress standing in the same region. bent is set when the
// Witch's ritual decided the region.
func (ctx *resolutionContext) ritualRegion(kind models.CardKind, season models.Season, scheduled []models.Calamity, seeds []models.TerritoryID, regionRNG *rand.Rand, drawn models.TerritoryID) (region models.TerritoryID, bent bool) {
	if slices.ContainsFunc(scheduled, func(calamity models.Calamity) bool { return calamity.Kind == kind }) {
		return drawn, false
	}
	region = drawn
	witch := ctx.ritualOf(models.DignityWitch, kind)
	if witch != nil {
		bent = true
		region = witch.region
		ctx.completeRitual(witch, kind, season)
	}
	enchantress := ctx.ritualOf(models.DignityEnchantress, kind)
	if enchantress == nil {
		return region, bent
	}
	if witch != nil && witch.region == enchantress.region {
		ctx.failRitual(enchantress)
		ctx.emitRitualOutcome(enchantress, "malevolent_forces", "", "")
		ctx.emitRitualOutcome(witch, "benevolent_forces", "", "")
		return region, bent
	}
	if !bent {
		others := slices.DeleteFunc(slices.Clone(seeds), func(seed models.TerritoryID) bool { return seed == enchantress.region })
		if len(others) == 0 {
			return region, bent
		}
		if !slices.Contains(others, region) {
			region = others[regionRNG.IntN(len(others))]
		}
	}
	ctx.completeRitual(enchantress, kind, season)
	return region, bent
}

func (ctx *resolutionContext) completeRitual(ritual *pendingRitual, kind models.CardKind, season models.Season) {
	ritual.used = true
	ctx.emitRitualOutcome(ritual, "succeeded", kind, season)
}

// failRitual closes a ritual that bent nothing; its outcome is reported by the
// caller.
func (ctx *resolutionContext) failRitual(ritual *pendingRitual) {
	ritual.used = true
	ctx.emitRitualOutcome(ritual, "failed", ritual.order.Calamity, "")
}

// concludeRitual reports every ritual that bent no calamity as failed.
func (ctx *resolutionContext) concludeRitual() {
	for _, ritual := range ctx.rituals {
		if !ritual.used {
			ctx.failRitual(ritual)
		}
	}
}

func (ctx *resolutionContext) emitRitualOutcome(ritual *pendingRitual, reason string, kind models.CardKind, season models.Season) {
	noble := ctx.noblesByID[ritual.noble]
	orderCopy := ritual.order
	event := Event{
		Type:       EventTypeRitual,
		Phase:      winterPhase,
		OwnerID:    ritual.playerID,
		OrderID:    ritual.order.ID,
		NobleID:    ritual.noble,
		Reason:     reason,
		Dignity:    ritual.order.Dignity,
		CardKind:   kind,
		Season:     season,
		RegionSeed: ritual.region,
		// The report words the outcome after the region the lady stands in.
		TerritoryID: ritual.region,
		WinterOrder: &orderCopy,
	}
	if noble != nil {
		event.NobleCode = models.NobleCode(noble.Code)
		event.NobleName = ctx.state.NobleDisplayName(*noble)
	}
	ctx.events = append(ctx.events, event)
}

// ForecastedCalamity is one calamity card an astrologer sees.
type ForecastedCalamity struct {
	CardID models.SpecialCardID
	Kind   models.CardKind
	// SetAside is true for a calamity already set aside for the next year,
	// false for one still in the draw pile.
	SetAside bool
}

// CalamityForecast lists the next count calamities: the cards set aside this
// year first, in the order they were met, then the calamity cards of the draw
// pile, in draw order.
func CalamityForecast(state *models.GameState, count int) []ForecastedCalamity {
	if state.SpecialDeck == nil || count <= 0 {
		return nil
	}
	kinds := make(map[models.SpecialCardID]models.CardKind, len(state.SpecialDeck.Cards))
	for _, card := range state.SpecialDeck.Cards {
		kinds[card.ID] = card.Kind
	}
	var forecast []ForecastedCalamity
	for _, source := range []struct {
		cards    []models.SpecialCardID
		setAside bool
	}{{state.SpecialDeck.SetAside, true}, {state.SpecialDeck.DrawPile, false}} {
		for _, cardID := range source.cards {
			if kind := kinds[cardID]; kind.IsCalamity() {
				forecast = append(forecast, ForecastedCalamity{CardID: cardID, Kind: kind, SetAside: source.setAside})
				if len(forecast) == count {
					return forecast
				}
			}
		}
	}
	return forecast
}
