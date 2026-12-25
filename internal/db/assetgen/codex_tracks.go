package assetgen

import "fmt"

const (
	codexTracksFile = "tracks.md"
	// CodexKindTrack is the kind of a persona track block.
	CodexKindTrack = "track"
)

// Modes of a deck in a track.
const (
	CodexModeFull = "full"
	CodexModeSkim = "skim"
	CodexModeSkip = "skip"
)

// CodexStep is a deck in a track. In "skim" mode only the slides tagged with
// the track id are read; "skip" leaves the deck out of the track.
type CodexStep struct {
	Deck string `yaml:"deck" json:"deck"`
	Mode string `yaml:"mode" json:"mode"`
}

// CodexTrack is the learning path of one kind of player: a persona.
type CodexTrack struct {
	Kind     string      `yaml:"kind" json:"kind"`
	ID       string      `yaml:"id" json:"id"`
	Title    string      `yaml:"title" json:"title"`
	Assumes  string      `yaml:"assumes" json:"assumes"`
	Steps    []CodexStep `yaml:"steps" json:"steps"`
	DoneWhen string      `yaml:"done_when" json:"done_when"`
}

// CodexTrackDeck is a deck as a track reads it: with the slides of its mode.
type CodexTrackDeck struct {
	Mode string `json:"mode"`
	CodexDeck
}

// CodexResolvedTrack is a track with the decks it reads, in order.
type CodexResolvedTrack struct {
	CodexTrack
	DeckList []CodexTrackDeck `json:"deck_list"`
}

// Track returns a track by id.
func (l CodexLanguage) Track(id string) (CodexTrack, bool) {
	for _, track := range l.Tracks {
		if track.ID == id {
			return track, true
		}
	}
	return CodexTrack{}, false
}

// ResolveTrack lists the decks of a track in order, a skimmed deck keeping
// only the slides tagged for the track and a skipped deck being left out.
func (l CodexLanguage) ResolveTrack(id string) (CodexResolvedTrack, bool) {
	track, ok := l.Track(id)
	if !ok {
		return CodexResolvedTrack{}, false
	}
	resolved := CodexResolvedTrack{CodexTrack: track, DeckList: []CodexTrackDeck{}}
	for _, step := range track.Steps {
		if step.Mode == CodexModeSkip {
			continue
		}
		deck, found := l.Deck(step.Deck)
		if !found {
			continue
		}
		if step.Mode == CodexModeSkim {
			var kept []CodexSlide
			for _, slide := range deck.Slides {
				if containsString(slide.Tracks, id) {
					kept = append(kept, slide)
				}
			}
			deck.Slides = kept
		}
		resolved.DeckList = append(resolved.DeckList, CodexTrackDeck{Mode: step.Mode, CodexDeck: deck})
	}
	return resolved, true
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}

func (l CodexLanguage) validateTracks(decks map[string]bool) error {
	tracks := map[string]bool{}
	for _, track := range l.Tracks {
		if err := checkCodexID("track", track.ID, tracks); err != nil {
			return err
		}
		if track.Title == "" || len(track.Steps) == 0 {
			return fmt.Errorf("track %q needs a title and steps", track.ID)
		}
		for _, step := range track.Steps {
			if !decks[step.Deck] {
				return fmt.Errorf("track %q: unknown deck %q", track.ID, step.Deck)
			}
			switch step.Mode {
			case CodexModeFull, CodexModeSkip:
			case CodexModeSkim:
				deck, _ := l.Deck(step.Deck)
				tagged := false
				for _, slide := range deck.Slides {
					tagged = tagged || containsString(slide.Tracks, track.ID)
				}
				if !tagged {
					return fmt.Errorf("track %q skims deck %q, which has no slide tagged for it", track.ID, step.Deck)
				}
			default:
				return fmt.Errorf("track %q: deck %q has mode %q, want full, skim or skip", track.ID, step.Deck, step.Mode)
			}
		}
	}
	// A slide may only be tagged for an existing track.
	for _, deck := range l.Decks {
		for _, slide := range deck.Slides {
			for _, id := range slide.Tracks {
				if !tracks[id] {
					return fmt.Errorf("slide %s/%s: unknown track %q", deck.ID, slide.ID, id)
				}
			}
		}
	}
	return nil
}
