package assetgen

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// codexMaxSlideWords keeps a slide readable on a phone screen.
const codexMaxSlideWords = 80

const codexTestAssets = "../../../assets"

func loadShippedCodex(t *testing.T) (Codex, Balance) {
	t.Helper()
	balance, err := LoadBalance(codexTestAssets)
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	codex, err := LoadCodex(codexTestAssets, balance)
	if err != nil {
		t.Fatalf("LoadCodex = %v", err)
	}
	return codex, balance
}

// anchorsOf lists the `<a id="…">` anchors of a document.
func anchorsOf(t *testing.T, path string) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	anchors := map[string]bool{}
	for _, match := range regexp.MustCompile(`<a id="([^"]+)"></a>`).FindAllStringSubmatch(string(raw), -1) {
		anchors[match[1]] = true
	}
	return anchors
}

func TestShippedCodexCitesExistingAnchors(t *testing.T) {
	codex, _ := loadShippedCodex(t)
	rules := map[string]map[string]bool{
		"fr": anchorsOf(t, filepath.Join(codexTestAssets, playerRulesAsset)),
		"en": anchorsOf(t, filepath.Join(codexTestAssets, englishRulesAsset)),
	}
	gdd := anchorsOf(t, filepath.Join("..", "..", "..", "specs", "gdd.md"))
	for _, language := range codex.Languages() {
		corpus, _ := codex.Language(language)
		anchors, ok := rules[language]
		if !ok {
			t.Fatalf("no player rules document for codex language %q", language)
		}
		for _, deck := range corpus.Decks {
			for _, slide := range deck.Slides {
				for _, id := range slide.Cites {
					if !anchors[id] {
						t.Errorf("%s: slide %s/%s cites %q, missing from the player rules", language, deck.ID, slide.ID, id)
					}
				}
				for _, id := range slide.GDD {
					if !gdd[id] {
						t.Errorf("%s: slide %s/%s cites %q, missing from gdd.md", language, deck.ID, slide.ID, id)
					}
				}
			}
		}
		for _, concept := range corpus.Concepts {
			for _, id := range concept.Cites {
				if !anchors[id] {
					t.Errorf("%s: concept %s cites %q, missing from the player rules", language, concept.ID, id)
				}
			}
		}
	}
}

// Every language tells the same story: same ids, same order, same citations.
func TestShippedCodexLanguagesAreAligned(t *testing.T) {
	codex, _ := loadShippedCodex(t)
	french, _ := codex.Language(DefaultRulesLanguage)
	for _, language := range codex.Languages() {
		if language == DefaultRulesLanguage {
			continue
		}
		other, _ := codex.Language(language)
		if got, want := len(other.Decks), len(french.Decks); got != want {
			t.Errorf("%s has %d decks, fr has %d", language, got, want)
			continue
		}
		for index, deck := range french.Decks {
			translated := other.Decks[index]
			if translated.ID != deck.ID || translated.Position != deck.Position ||
				!reflect.DeepEqual(translated.Prerequisites, deck.Prerequisites) ||
				!reflect.DeepEqual(translated.Concepts, deck.Concepts) {
				t.Errorf("%s: deck %q differs from fr in its metadata", language, deck.ID)
			}
			if len(translated.Slides) != len(deck.Slides) {
				t.Errorf("%s: deck %q has %d slides, fr has %d", language, deck.ID, len(translated.Slides), len(deck.Slides))
				continue
			}
			for slideIndex, slide := range deck.Slides {
				other := translated.Slides[slideIndex]
				if other.ID != slide.ID || !reflect.DeepEqual(other.Cites, slide.Cites) ||
					!reflect.DeepEqual(other.GDD, slide.GDD) || !reflect.DeepEqual(other.Concepts, slide.Concepts) ||
					(other.Check == nil) != (slide.Check == nil) {
					t.Errorf("%s: slide %s/%s differs from fr", language, deck.ID, slide.ID)
				}
				if !reflect.DeepEqual(other.Tracks, slide.Tracks) {
					t.Errorf("%s: slide %s/%s is tagged for other tracks than fr", language, deck.ID, slide.ID)
				}
				if slide.Check != nil && other.Check != nil && other.Check.Answer != slide.Check.Answer {
					t.Errorf("%s: slide %s/%s has another right answer than fr", language, deck.ID, slide.ID)
				}
			}
		}
		if !reflect.DeepEqual(other.Tracks, french.Tracks) {
			// Titles differ by language; the steps and the ids do not.
			if len(other.Tracks) != len(french.Tracks) {
				t.Errorf("%s has %d tracks, fr has %d", language, len(other.Tracks), len(french.Tracks))
			} else {
				for index, track := range french.Tracks {
					if other.Tracks[index].ID != track.ID || !reflect.DeepEqual(other.Tracks[index].Steps, track.Steps) {
						t.Errorf("%s: track %q differs from fr in its steps", language, track.ID)
					}
				}
			}
		}
		conceptIDs := func(c CodexLanguage) []string {
			ids := []string{}
			for _, concept := range c.Concepts {
				ids = append(ids, concept.ID)
			}
			return ids
		}
		if !reflect.DeepEqual(conceptIDs(other), conceptIDs(french)) {
			t.Errorf("%s concepts differ from fr", language)
		}
	}
}

var (
	codexForbiddenWording = regexp.MustCompile(`(?i)désormais|ne fait plus|ne font plus|no longer|any more|now instead|used to|ne bloque plus|plus rien`)
	codexFence            = regexp.MustCompile("(?s)```text\n(.*?)```")
	// The syntax of the army orders, as the player rules give it.
	codexOrderLine = regexp.MustCompile(`^[A-Z]{3} (A [A-Z]{3}( \d+)?|S [A-Z]{3}( - [A-Z]{3})?|M [A-Z]{3}(/\d+|\+)?(\*([A-Z]{3})?)?( [A-Z]{3}(/\d+|\+)?(\*([A-Z]{3})?)?)*|T [A-Z]{3} \d+)$|^P [A-Z]{3}$|^(R|D) T [A-Z]{3}$|^C [MCD] [A-Z]{3}$|^T F [A-Z]{3}( [A-Z]{3}){3,}$|^T X [A-Z]{3} [A-Z]{3} [A-Z]{3}$|^T R [A-Z]{3} [A-Z]{3}$|^G [A-Z]{3} [A-Z]{3} \d+$|^T N$|^(R|C|D|M) N [A-Z]{3} [A-Z]{3}$|^(O|P) N [A-Z]{3}$|^T C [A-Z]{3}$|^(K|V) (R|P) [A-Z]{3}$|^(K|V) E [A-Z]{3} [A-Z]{3}$|^X [ELD] [A-Z]{3}$|^N C [A-Z]{3}( \d+)?$|^[QJ] [A-Z]{3} [A-Z]{3}$|^W [XRFG] [A-Z]{3} [A-Z]{3}( [A-Z]{3})?$|^P (BT|RA|RE|FW|AH|RV|TX|DI|SO|EM|BO|RF|AS|JU|AG|AP) [A-Z]{3}( [A-Z]{3})?$`)
	codexBodyImage = regexp.MustCompile(`!\\[[^\\]]*\\]\\(([^)]+)\\)`)
	codexNobleCode = regexp.MustCompile(`^[A-Z]{3}$`)
	codexLoopLine  = regexp.MustCompile(`^\((.*)\)$`)
)

func TestShippedCodexContentRules(t *testing.T) {
	codex, _ := loadShippedCodex(t)
	for _, language := range codex.Languages() {
		corpus, _ := codex.Language(language)
		for _, deck := range corpus.Decks {
			for _, slide := range deck.Slides {
				where := fmt.Sprintf("%s: slide %s/%s", language, deck.ID, slide.ID)
				// A slide fits on a phone screen, next to its illustration.
				if words := len(strings.Fields(slide.Body)); words > codexMaxSlideWords {
					t.Errorf("%s has %d words, want %d at most", where, words, codexMaxSlideWords)
				}
				if slide.Image != "" {
					path := filepath.Join("..", "..", "..", "web", "public", filepath.FromSlash(strings.ReplaceAll(slide.Image, "{lang}", language)))
					if _, err := os.Stat(path); err != nil {
						t.Errorf("%s: image %s: %v", where, slide.Image, err)
					}
				}
				for _, match := range codexBodyImage.FindAllStringSubmatch(slide.Body, -1) {
					path := filepath.Join("..", "..", "..", "web", "public", filepath.FromSlash(strings.ReplaceAll(match[1], "{lang}", language)))
					if _, err := os.Stat(path); err != nil {
						t.Errorf("%s: image %s: %v", where, match[1], err)
					}
				}
				text := slide.Title + "\n" + slide.Body
				if slide.Check != nil {
					text += "\n" + slide.Check.Question + "\n" + slide.Check.Explain
				}
				if match := codexForbiddenWording.FindString(text); match != "" {
					t.Errorf("%s compares with a previous state (%q)", where, match)
				}
				for _, fence := range codexFence.FindAllStringSubmatch(slide.Body, -1) {
					lines := strings.Split(strings.TrimSpace(fence[1]), "\n")
					// The interface adds the noble's code on its own: an order
					// sheet shown to a human holds the order lines only.
					if codexNobleCode.MatchString(lines[0]) {
						t.Errorf("%s: an order example must not show the noble code %q", where, lines[0])
						continue
					}
					for _, line := range lines {
						order := strings.TrimSpace(strings.SplitN(line, "#", 2)[0])
						if loop := codexLoopLine.FindStringSubmatch(order); loop != nil {
							order = loop[1]
						}
						if !codexOrderLine.MatchString(order) {
							t.Errorf("%s: %q is not a valid army order", where, order)
						}
					}
				}
			}
		}
	}
}

func TestCodexRejectsBadContent(t *testing.T) {
	balance, err := LoadBalance(codexTestAssets)
	if err != nil {
		t.Fatalf("LoadBalance = %v", err)
	}
	deck := func(extraDeck, slide string) string {
		return "---\nkind: deck\nid: demo\ntitle: Demo\n" + extraDeck + "---\nkind: slide\nid: first\ntitle: First\ncites: [rules-chain]\n" + slide + "---\n\nBody\n"
	}
	journeys := "---\nkind: journey\nid: path\ntitle: Path\ngoal: g\naudience: both\ndecks: [demo]\ndone_when: d\n"
	trackBlock := func(step string) string {
		return "---\nkind: track\nid: path\ntitle: Path\nassumes: a\nsteps:\n  - { " + step + " }\ndone_when: d\n"
	}
	tests := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{name: "valid", files: map[string]string{"decks/demo.md": deck("", "")}},
		{name: "unknown field", files: map[string]string{"decks/demo.md": deck("", "tytle: oops\n")}, want: "tytle"},
		{name: "id differs from file", files: map[string]string{"decks/other.md": deck("", "")}, want: "must match the file name"},
		{name: "unknown placeholder", files: map[string]string{"decks/demo.md": strings.Replace(deck("", ""), "Body", "{{nope}}", 1)}, want: "unknown placeholder"},
		{name: "unknown prerequisite", files: map[string]string{"decks/demo.md": deck("prerequisites: [ghost]\n", "")}, want: "unknown prerequisite"},
		{name: "unknown concept", files: map[string]string{"decks/demo.md": deck("concepts: [ghost]\n", "")}, want: "unknown concept"},
		{name: "missing citation", files: map[string]string{"decks/demo.md": strings.Replace(deck("", ""), "cites: [rules-chain]\n", "", 1)}, want: "cites no rule"},
		{name: "journey with unknown deck", files: map[string]string{"decks/demo.md": deck("", ""), "journeys.md": strings.Replace(journeys, "[demo]", "[ghost]", 1)}, want: "unknown deck"},
		{name: "stale balance assumption", files: map[string]string{"decks/demo.md": deck("balance_assumptions:\n  noble_command_bonus: 99\n", "")}, want: "balance assumption"},
		{name: "too many slides", files: map[string]string{"decks/demo.md": deck("", "") + strings.Repeat("---\nkind: slide\nid: s\ntitle: S\ncites: [x]\n---\nB\n", 8)}, want: "slides"},
		{name: "track with an unknown deck", files: map[string]string{"decks/demo.md": deck("", ""), "tracks.md": trackBlock("deck: ghost, mode: full")}, want: "unknown deck"},
		{name: "track with a bad mode", files: map[string]string{"decks/demo.md": deck("", ""), "tracks.md": trackBlock("deck: demo, mode: quick")}, want: "want full, skim or skip"},
		{name: "skim without tagged slide", files: map[string]string{"decks/demo.md": deck("", ""), "tracks.md": trackBlock("deck: demo, mode: skim")}, want: "no slide tagged"},
		{name: "skim with a tagged slide", files: map[string]string{"decks/demo.md": deck("", "tracks: [path]\n"), "tracks.md": trackBlock("deck: demo, mode: skim")}},
		{name: "slide tagged for an unknown track", files: map[string]string{"decks/demo.md": deck("", "tracks: [ghost]\n"), "tracks.md": trackBlock("deck: demo, mode: full")}, want: "unknown track"},
		{name: "prerequisite cycle", files: map[string]string{
			"decks/demo.md":  deck("prerequisites: [other]\n", ""),
			"decks/other.md": strings.Replace(deck("prerequisites: [demo]\n", ""), "id: demo", "id: other", 1),
		}, want: "cycle"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range test.files {
				path := filepath.Join(root, "codex", "fr", filepath.FromSlash(name))
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			codex, err := LoadCodex(root, balance)
			if test.want == "" {
				if err != nil {
					t.Fatalf("LoadCodex = %v", err)
				}
				corpus, _ := codex.Language("fr")
				deck, ok := corpus.Deck("demo")
				if !ok || len(deck.Slides) != 1 || deck.Slides[0].Body != "Body" {
					t.Fatalf("deck = %+v, %t", deck, ok)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("LoadCodex = %v, want an error containing %q", err, test.want)
			}
		})
	}
}

func TestCodexRendersBalancePlaceholders(t *testing.T) {
	codex, balance := loadShippedCodex(t)
	french, _ := codex.Language(DefaultRulesLanguage)
	deck, ok := french.Deck("combat-support")
	if !ok {
		t.Fatal("deck combat-support missing")
	}
	strength := deck.Slides[1]
	want := fmt.Sprintf("**+%d**", balance.NobleCommandBonus)
	if !strings.Contains(strength.Body, want) {
		t.Errorf("army-strength slide does not render the noble bonus %s:\n%s", want, strength.Body)
	}
}

// The right answer of a quiz must not always sit at the same place.
func TestShippedCodexQuizAnswersAreSpreadOut(t *testing.T) {
	codex, _ := loadShippedCodex(t)
	for _, language := range codex.Languages() {
		corpus, _ := codex.Language(language)
		positions := map[int]int{}
		total := 0
		for _, deck := range corpus.Decks {
			for _, slide := range deck.Slides {
				if slide.Check != nil {
					positions[slide.Check.Answer]++
					total++
				}
			}
		}
		if total < 3 {
			continue
		}
		for position, count := range positions {
			if count*2 > total {
				t.Errorf("%s: %d of %d quizzes have their answer at position %d", language, count, total, position)
			}
		}
		if len(positions) < 3 {
			t.Errorf("%s: answers use only %d positions, want 3", language, len(positions))
		}
	}
}

func TestResolveTrackSkimKeepsTheTaggedSlides(t *testing.T) {
	codex, _ := loadShippedCodex(t)
	corpus, _ := codex.Language(DefaultRulesLanguage)
	resolved, ok := corpus.ResolveTrack("diplomacy")
	if !ok || len(resolved.DeckList) == 0 {
		t.Fatalf("diplomacy track = %+v, %t", resolved, ok)
	}
	for index, step := range resolved.Steps {
		deck := resolved.DeckList[index]
		full, _ := corpus.Deck(step.Deck)
		if step.Mode == CodexModeSkim && (len(deck.Slides) == 0 || len(deck.Slides) >= len(full.Slides)) {
			t.Errorf("deck %s skimmed to %d of %d slides", step.Deck, len(deck.Slides), len(full.Slides))
		}
		if step.Mode == CodexModeFull && len(deck.Slides) != len(full.Slides) {
			t.Errorf("deck %s read in full has %d of %d slides", step.Deck, len(deck.Slides), len(full.Slides))
		}
	}
	if _, ok := corpus.ResolveTrack("ghost"); ok {
		t.Error("an unknown track was resolved")
	}
}

// A "why" is rendered like a body and exists in every language or in none.
func TestShippedCodexWhyIsRenderedAndAligned(t *testing.T) {
	codex, _ := loadShippedCodex(t)
	french, _ := codex.Language(DefaultRulesLanguage)
	for _, language := range codex.Languages() {
		corpus, _ := codex.Language(language)
		for index, deck := range corpus.Decks {
			for position, slide := range deck.Slides {
				where := fmt.Sprintf("%s: slide %s/%s", language, deck.ID, slide.ID)
				if strings.Contains(slide.Why, "{{") {
					t.Errorf("%s: why has an unrendered placeholder: %s", where, slide.Why)
				}
				if got, want := slide.Why != "", french.Decks[index].Slides[position].Why != ""; got != want {
					t.Errorf("%s: why is present in one language only", where)
				}
			}
		}
	}
}
