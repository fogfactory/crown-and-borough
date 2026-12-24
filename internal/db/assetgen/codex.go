package assetgen

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// The codex is the player learning corpus: short decks of slides grouped in
// journeys, written in one directory per language (specs/narrated-map.md).
//
//	codex/<lang>/journeys.md
//	codex/<lang>/concepts.md
//	codex/<lang>/decks/<deck-id>.md
const (
	codexDirectory     = "codex"
	codexJourneysFile  = "journeys.md"
	codexConceptsFile  = "concepts.md"
	codexDecksDir      = "decks"
	codexMaxDeckSlides = 8
)

var (
	codexIDPattern          = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	codexPlaceholderPattern = regexp.MustCompile(`\{\{[^}]*\}\}`)
)

// Kinds of deck and slide.
const (
	CodexKindDeck   = "deck"
	CodexKindBridge = "bridge"
	CodexKindTip    = "tip"
	CodexKindSlide  = "slide"
	CodexKindRule   = "rule"
)

// CodexCheck is the optional multiple choice question closing a slide.
type CodexCheck struct {
	Question string   `yaml:"question" json:"question"`
	Options  []string `yaml:"options" json:"options"`
	Answer   int      `yaml:"answer" json:"answer"`
	Explain  string   `yaml:"explain" json:"explain"`
}

// maxCodexWhyWords keeps a "why" to a glance.
const maxCodexWhyWords = 35

// CodexSlide is one short, focused explanation. Cites are anchors of the
// player rules; GDD are anchors of the game design document.
type CodexSlide struct {
	ID       string   `yaml:"id" json:"id"`
	Title    string   `yaml:"title" json:"title"`
	Kind     string   `yaml:"kind" json:"kind"`
	Cites    []string `yaml:"cites" json:"cites"`
	GDD      []string `yaml:"gdd" json:"gdd"`
	Concepts []string `yaml:"concepts" json:"concepts"`
	Tracks   []string `yaml:"tracks" json:"tracks"`
	// Image is a path under web/public; "{lang}" stands for the language.
	Image    string      `yaml:"image" json:"image,omitempty"`
	ImageAlt string      `yaml:"image_alt" json:"image_alt,omitempty"`
	Check    *CodexCheck `yaml:"check" json:"check"`
	// Why is what the player stands to gain or risk, in one short sentence,
	// placeholders rendered. It never justifies a design choice.
	Why string `yaml:"why" json:"why,omitempty"`
	// Body is the Markdown of the slide, placeholders rendered.
	Body string `yaml:"-" json:"body"`
}

// CodexDeck is an ordered list of slides on one topic.
type CodexDeck struct {
	ID            string   `yaml:"id" json:"id"`
	Title         string   `yaml:"title" json:"title"`
	Kind          string   `yaml:"kind" json:"kind"`
	Summary       string   `yaml:"summary" json:"summary"`
	Journey       string   `yaml:"journey" json:"journey"`
	Position      int      `yaml:"position" json:"position"`
	Minutes       int      `yaml:"minutes" json:"minutes"`
	Prerequisites []string `yaml:"prerequisites" json:"prerequisites"`
	Concepts      []string `yaml:"concepts" json:"concepts"`
	// BalanceAssumptions are the balance values the worked examples of the
	// deck were computed with. They must equal the current balance.
	BalanceAssumptions map[string]string `yaml:"balance_assumptions" json:"balance_assumptions"`
	Slides             []CodexSlide      `yaml:"-" json:"slides"`
}

// CodexConcept is a glossary entry.
type CodexConcept struct {
	Kind       string   `yaml:"kind" json:"kind"`
	ID         string   `yaml:"id" json:"id"`
	Name       string   `yaml:"name" json:"name"`
	Aliases    []string `yaml:"aliases" json:"aliases"`
	Definition string   `yaml:"definition" json:"definition"`
	Cites      []string `yaml:"cites" json:"cites"`
	See        []string `yaml:"see" json:"see"`
}

// CodexJourney is an ordered learning path through decks.
type CodexJourney struct {
	Kind     string   `yaml:"kind" json:"kind"`
	ID       string   `yaml:"id" json:"id"`
	Title    string   `yaml:"title" json:"title"`
	Goal     string   `yaml:"goal" json:"goal"`
	Audience string   `yaml:"audience" json:"audience"`
	Decks    []string `yaml:"decks" json:"decks"`
	DoneWhen string   `yaml:"done_when" json:"done_when"`
}

// CodexLanguage is the corpus of one language.
type CodexLanguage struct {
	Journeys []CodexJourney `json:"journeys"`
	Tracks   []CodexTrack   `json:"tracks"`
	Concepts []CodexConcept `json:"concepts"`
	Decks    []CodexDeck    `json:"decks"`
}

// Codex holds the learning corpus of every available language.
type Codex struct {
	languages map[string]CodexLanguage
}

// Language returns the corpus of a language.
func (c Codex) Language(language string) (CodexLanguage, bool) {
	corpus, ok := c.languages[strings.ToLower(strings.TrimSpace(language))]
	return corpus, ok
}

// Languages lists the available languages, sorted.
func (c Codex) Languages() []string {
	languages := make([]string, 0, len(c.languages))
	for language := range c.languages {
		languages = append(languages, language)
	}
	sort.Strings(languages)
	return languages
}

// Deck returns a deck by id.
func (l CodexLanguage) Deck(id string) (CodexDeck, bool) {
	for _, deck := range l.Decks {
		if deck.ID == id {
			return deck, true
		}
	}
	return CodexDeck{}, false
}

// LoadCodex reads the codex found in assetsDir/codex, French being required.
// Placeholders of the slide bodies are rendered from the balance, and the
// structure of each language is validated: unique valid ids, known references
// between decks, concepts and journeys, an acyclic prerequisite graph.
func LoadCodex(assetsDir string, balance Balance) (Codex, error) {
	root := filepath.Join(assetsDir, codexDirectory)
	entries, err := os.ReadDir(root)
	if err != nil {
		return Codex{}, fmt.Errorf("assetgen: codex: %w", err)
	}
	codex := Codex{languages: map[string]CodexLanguage{}}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		corpus, err := loadCodexLanguage(filepath.Join(root, entry.Name()), balance)
		if err != nil {
			return Codex{}, fmt.Errorf("assetgen: codex %s: %w", entry.Name(), err)
		}
		codex.languages[entry.Name()] = corpus
	}
	if _, ok := codex.languages[DefaultRulesLanguage]; !ok {
		return Codex{}, fmt.Errorf("assetgen: codex: missing %s language", DefaultRulesLanguage)
	}
	return codex, nil
}

func loadCodexLanguage(dir string, balance Balance) (CodexLanguage, error) {
	var corpus CodexLanguage

	blocks, err := readCodexBlocks(filepath.Join(dir, codexJourneysFile))
	if err != nil {
		return corpus, err
	}
	for _, block := range blocks {
		var journey CodexJourney
		if err := block.decode(CodexKindJourney, &journey); err != nil {
			return corpus, err
		}
		corpus.Journeys = append(corpus.Journeys, journey)
	}

	blocks, err = readCodexBlocks(filepath.Join(dir, codexTracksFile))
	if err != nil {
		return corpus, err
	}
	for _, block := range blocks {
		var track CodexTrack
		if err := block.decode(CodexKindTrack, &track); err != nil {
			return corpus, err
		}
		corpus.Tracks = append(corpus.Tracks, track)
	}

	blocks, err = readCodexBlocks(filepath.Join(dir, codexConceptsFile))
	if err != nil {
		return corpus, err
	}
	for _, block := range blocks {
		var concept CodexConcept
		if err := block.decode(CodexKindConcept, &concept); err != nil {
			return corpus, err
		}
		corpus.Concepts = append(corpus.Concepts, concept)
	}

	files, err := filepath.Glob(filepath.Join(dir, codexDecksDir, "*.md"))
	if err != nil {
		return corpus, err
	}
	sort.Strings(files)
	for _, file := range files {
		deck, err := loadCodexDeck(file, balance)
		if err != nil {
			return corpus, err
		}
		corpus.Decks = append(corpus.Decks, deck)
	}
	if err := corpus.validate(); err != nil {
		return corpus, err
	}
	corpus.fillEmpty()
	return corpus, nil
}

// fillEmpty replaces the nil lists and maps by empty ones, so that a corpus
// always serializes as JSON arrays and objects, never null.
func (l *CodexLanguage) fillEmpty() {
	list := func(values *[]string) {
		if *values == nil {
			*values = []string{}
		}
	}
	for index := range l.Journeys {
		list(&l.Journeys[index].Decks)
	}
	for index := range l.Concepts {
		list(&l.Concepts[index].Aliases)
		list(&l.Concepts[index].Cites)
		list(&l.Concepts[index].See)
	}
	for index := range l.Tracks {
		if l.Tracks[index].Steps == nil {
			l.Tracks[index].Steps = []CodexStep{}
		}
	}
	for index := range l.Decks {
		deck := &l.Decks[index]
		list(&deck.Prerequisites)
		list(&deck.Concepts)
		if deck.BalanceAssumptions == nil {
			deck.BalanceAssumptions = map[string]string{}
		}
		for slideIndex := range deck.Slides {
			slide := &deck.Slides[slideIndex]
			list(&slide.Cites)
			list(&slide.GDD)
			list(&slide.Concepts)
			list(&slide.Tracks)
		}
	}
}

// Kinds of the journey and concept blocks.
const (
	CodexKindJourney = "journey"
	CodexKindConcept = "concept"
)

func loadCodexDeck(path string, balance Balance) (CodexDeck, error) {
	var deck CodexDeck
	blocks, err := readCodexBlocks(path)
	if err != nil {
		return deck, err
	}
	if len(blocks) == 0 {
		return deck, fmt.Errorf("%s: empty deck", path)
	}
	if err := blocks[0].decode("", &deck); err != nil {
		return deck, err
	}
	if deck.Kind == "" {
		deck.Kind = CodexKindDeck
	}
	if want := strings.TrimSuffix(filepath.Base(path), ".md"); deck.ID != want {
		return deck, fmt.Errorf("%s: deck id %q must match the file name", path, deck.ID)
	}
	for _, block := range blocks[1:] {
		var slide CodexSlide
		if err := block.decode(CodexKindSlide, &slide); err != nil {
			return deck, err
		}
		if slide.Kind == "" || slide.Kind == CodexKindSlide {
			slide.Kind = CodexKindRule
		}
		body, err := renderCodexText(block.body, balance)
		if err != nil {
			return deck, fmt.Errorf("%s: slide %q: %w", path, slide.ID, err)
		}
		slide.Body = strings.TrimSpace(body)
		why, err := renderCodexText(slide.Why, balance)
		if err != nil {
			return deck, fmt.Errorf("%s: slide %q: why: %w", path, slide.ID, err)
		}
		slide.Why = strings.TrimSpace(why)
		deck.Slides = append(deck.Slides, slide)
	}
	if err := checkAssumptions(deck, balance); err != nil {
		return deck, fmt.Errorf("%s: %w", path, err)
	}
	return deck, nil
}

// renderCodexText renders the balance placeholders and rejects the unknown
// ones, which the rules renderer leaves untouched.
func renderCodexText(text string, balance Balance) (string, error) {
	rendered, err := renderRules([]byte(text), balance)
	if err != nil {
		return "", err
	}
	if left := codexPlaceholderPattern.Find(rendered); left != nil {
		return "", fmt.Errorf("unknown placeholder %s", left)
	}
	return string(rendered), nil
}

func checkAssumptions(deck CodexDeck, balance Balance) error {
	keys := make([]string, 0, len(deck.BalanceAssumptions))
	for key := range deck.BalanceAssumptions {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		got, err := renderCodexText("{{"+key+"}}", balance)
		if err != nil {
			return fmt.Errorf("balance assumption %q: %w", key, err)
		}
		if got != deck.BalanceAssumptions[key] {
			return fmt.Errorf("balance assumption %s = %s, but the balance is %s: review the worked examples of deck %q",
				key, deck.BalanceAssumptions[key], got, deck.ID)
		}
	}
	return nil
}

func (l CodexLanguage) validate() error {
	decks := map[string]bool{}
	for _, deck := range l.Decks {
		if err := checkCodexID("deck", deck.ID, decks); err != nil {
			return err
		}
	}
	concepts := map[string]bool{}
	for _, concept := range l.Concepts {
		if err := checkCodexID("concept", concept.ID, concepts); err != nil {
			return err
		}
		if strings.TrimSpace(concept.Name) == "" || strings.TrimSpace(concept.Definition) == "" {
			return fmt.Errorf("concept %q needs a name and a definition", concept.ID)
		}
		for _, see := range concept.See {
			if !decks[see] {
				return fmt.Errorf("concept %q: unknown deck %q", concept.ID, see)
			}
		}
	}
	journeys := map[string]bool{}
	for _, journey := range l.Journeys {
		if err := checkCodexID("journey", journey.ID, journeys); err != nil {
			return err
		}
		for _, id := range journey.Decks {
			if !decks[id] {
				return fmt.Errorf("journey %q: unknown deck %q", journey.ID, id)
			}
		}
	}
	for _, deck := range l.Decks {
		if err := l.validateDeck(deck, decks, concepts, journeys); err != nil {
			return err
		}
	}
	if err := l.validateTracks(decks); err != nil {
		return err
	}
	return l.checkPrerequisiteCycles()
}

func (l CodexLanguage) validateDeck(deck CodexDeck, decks, concepts, journeys map[string]bool) error {
	if strings.TrimSpace(deck.Title) == "" {
		return fmt.Errorf("deck %q needs a title", deck.ID)
	}
	if len(deck.Slides) == 0 || len(deck.Slides) > codexMaxDeckSlides {
		return fmt.Errorf("deck %q has %d slides, want 1 to %d", deck.ID, len(deck.Slides), codexMaxDeckSlides)
	}
	if deck.Journey != "" && !journeys[deck.Journey] {
		return fmt.Errorf("deck %q: unknown journey %q", deck.ID, deck.Journey)
	}
	for _, id := range deck.Prerequisites {
		if !decks[id] || id == deck.ID {
			return fmt.Errorf("deck %q: unknown prerequisite %q", deck.ID, id)
		}
	}
	for _, id := range deck.Concepts {
		if !concepts[id] {
			return fmt.Errorf("deck %q: unknown concept %q", deck.ID, id)
		}
	}
	slides := map[string]bool{}
	for _, slide := range deck.Slides {
		if err := checkCodexID("slide of deck "+deck.ID, slide.ID, slides); err != nil {
			return err
		}
		if strings.TrimSpace(slide.Title) == "" || strings.TrimSpace(slide.Body) == "" {
			return fmt.Errorf("slide %s/%s needs a title and a body", deck.ID, slide.ID)
		}
		if words := len(strings.Fields(slide.Why)); words > maxCodexWhyWords {
			return fmt.Errorf("slide %s/%s: why has %d words, at most %d", deck.ID, slide.ID, words, maxCodexWhyWords)
		}
		if (slide.Image == "") != (slide.ImageAlt == "") {
			return fmt.Errorf("slide %s/%s: image and image_alt go together", deck.ID, slide.ID)
		}
		if len(slide.Cites) == 0 {
			return fmt.Errorf("slide %s/%s cites no rule", deck.ID, slide.ID)
		}
		for _, id := range slide.Concepts {
			if !concepts[id] {
				return fmt.Errorf("slide %s/%s: unknown concept %q", deck.ID, slide.ID, id)
			}
		}
		if check := slide.Check; check != nil {
			if len(check.Options) < 2 || check.Answer < 0 || check.Answer >= len(check.Options) {
				return fmt.Errorf("slide %s/%s: the check needs 2 options or more and a valid answer", deck.ID, slide.ID)
			}
		}
	}
	return nil
}

func checkCodexID(what, id string, seen map[string]bool) error {
	if !codexIDPattern.MatchString(id) {
		return fmt.Errorf("%s: invalid id %q, want kebab-case", what, id)
	}
	if seen[id] {
		return fmt.Errorf("%s: duplicate id %q", what, id)
	}
	seen[id] = true
	return nil
}

func (l CodexLanguage) checkPrerequisiteCycles() error {
	prerequisites := map[string][]string{}
	for _, deck := range l.Decks {
		prerequisites[deck.ID] = deck.Prerequisites
	}
	const (
		visiting = 1
		done     = 2
	)
	state := map[string]int{}
	var visit func(id string) error
	visit = func(id string) error {
		switch state[id] {
		case visiting:
			return fmt.Errorf("prerequisite cycle through deck %q", id)
		case done:
			return nil
		}
		state[id] = visiting
		for _, next := range prerequisites[id] {
			if err := visit(next); err != nil {
				return err
			}
		}
		state[id] = done
		return nil
	}
	for _, deck := range l.Decks {
		if err := visit(deck.ID); err != nil {
			return err
		}
	}
	return nil
}

// codexBlock is one YAML header, starting with its "kind:" line, and the
// Markdown body that follows it (empty for decks, concepts and journeys).
type codexBlock struct {
	path string
	meta []byte
	body string
}

func (b codexBlock) decode(kind string, into any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(b.meta))
	decoder.KnownFields(true)
	if err := decoder.Decode(into); err != nil {
		return fmt.Errorf("%s: %w", b.path, err)
	}
	if kind == "" {
		return nil
	}
	var header struct {
		Kind string `yaml:"kind"`
	}
	if err := yaml.Unmarshal(b.meta, &header); err != nil {
		return fmt.Errorf("%s: %w", b.path, err)
	}
	if header.Kind != "" && header.Kind != kind && !(kind == CodexKindSlide && header.Kind == CodexKindTip) {
		return fmt.Errorf("%s: expected a %s block, found kind %q", b.path, kind, header.Kind)
	}
	return nil
}

// readCodexBlocks splits a file on its "---" lines. A segment whose first line
// is "kind:" is the YAML header of a new block; any other segment is the
// Markdown body of the previous block. Bodies therefore never contain a "---"
// line, and never start with "kind:".
func readCodexBlocks(path string) ([]codexBlock, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && (filepath.Base(path) == codexJourneysFile || filepath.Base(path) == codexConceptsFile || filepath.Base(path) == codexTracksFile) {
			return nil, nil
		}
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var blocks []codexBlock
	var segment []string
	flush := func() error {
		text := strings.Join(segment, "\n")
		segment = segment[:0]
		trimmed := strings.TrimSpace(text)
		switch {
		case trimmed == "":
			return nil
		case strings.HasPrefix(trimmed, "kind:"):
			blocks = append(blocks, codexBlock{path: path, meta: []byte(trimmed)})
		case len(blocks) == 0:
			return fmt.Errorf("%s: text before the first kind: header", path)
		case blocks[len(blocks)-1].body != "":
			return fmt.Errorf("%s: two bodies after block %d", path, len(blocks))
		default:
			blocks[len(blocks)-1].body = text
		}
		return nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if line == "---" {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		segment = append(segment, line)
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return blocks, nil
}
