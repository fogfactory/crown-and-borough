package engine

import (
	"sort"

	"github.com/fogfactory/crown-and-borough/internal/models"
)

// AnnouncementReport describes a calamity that strikes the current season and
// that the players can still counter. Announcements are surfaced as a warning
// in the special-cards panel from the start of the turn until the calamity
// applies or is countered.
type AnnouncementReport struct {
	Kind   models.CardKind    `json:"kind"`
	Season models.Season      `json:"season"`
	Region models.TerritoryID `json:"region"`
	Year   int                `json:"year"`
	// Ritual is set on a calamity bent by a ritual; the interface words its
	// announcement a little differently, without saying why.
	Ritual bool `json:"ritual,omitempty"`
}

// SeedRegionEffects replaces the state's regional effects with the calamities
// scheduled for the current season. Called after the calendar advances, it
// makes the map overlay and the command post surface a calamity on the turn it
// applies, while players can still counter it with a bonus card.
func SeedRegionEffects(state *models.GameState) {
	if state == nil {
		return
	}
	effects := []models.ActiveRegionEffect{}
	seen := make(map[models.TerritoryID]map[models.CardKind]bool)
	if augury, exists := state.Auguries[state.Year()]; exists {
		for _, calamity := range augury.Calamities {
			if calamity.Season != state.Season {
				continue
			}
			if seen[calamity.RegionSeed] == nil {
				seen[calamity.RegionSeed] = make(map[models.CardKind]bool)
			}
			if seen[calamity.RegionSeed][calamity.Kind] {
				continue
			}
			seen[calamity.RegionSeed][calamity.Kind] = true
			effects = append(effects, models.ActiveRegionEffect{
				Kind: calamity.Kind, RegionSeed: calamity.RegionSeed,
				Season: state.Season, Year: state.Year(),
			})
		}
	}
	sort.Slice(effects, func(i, j int) bool {
		if effects[i].RegionSeed != effects[j].RegionSeed {
			return effects[i].RegionSeed < effects[j].RegionSeed
		}
		return effects[i].Kind < effects[j].Kind
	})
	state.ActiveRegionEffects = effects
}

// CurrentAnnouncements lists the calamities that strike the current season of
// the state, in the order the reports show them. They are public from the start
// of the turn, so that the players can cancel them with their cards; the
// calamities of the later seasons stay unknown.
func CurrentAnnouncements(state *models.GameState) []AnnouncementReport {
	announcements := []AnnouncementReport{}
	if state == nil {
		return announcements
	}
	for _, calamity := range state.Auguries[state.Year()].Calamities {
		if calamity.Season == state.Season {
			announcements = append(announcements, AnnouncementReport{
				Kind: calamity.Kind, Season: calamity.Season,
				Region: calamity.RegionSeed, Year: calamity.Year, Ritual: calamity.Ritual,
			})
		}
	}
	sort.SliceStable(announcements, func(i, j int) bool {
		if announcements[i].Region != announcements[j].Region {
			return announcements[i].Region < announcements[j].Region
		}
		return announcements[i].Kind < announcements[j].Kind
	})
	return announcements
}
