package assetgen

import (
	"sort"
	"strings"
	"unicode"
)

// Kinds of search result.
const (
	CodexResultConcept = "concept"
	CodexResultSlide   = "slide"
)

// CodexResult is one hit of a codex search.
type CodexResult struct {
	Type    string   `json:"type"`
	ID      string   `json:"id"`
	Deck    string   `json:"deck,omitempty"`
	Title   string   `json:"title"`
	Excerpt string   `json:"excerpt"`
	Cites   []string `json:"cites"`
	Score   int      `json:"score"`
}

var codexAccents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "é", "e", "è", "e", "ê", "e", "ë", "e",
	"î", "i", "ï", "i", "ô", "o", "ö", "o", "œ", "oe", "ù", "u", "û", "u",
	"ü", "u", "ç", "c", "’", "'",
)

func codexTokens(text string) []string {
	text = codexAccents.Replace(strings.ToLower(text))
	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// Search ranks the concepts and the slides of a language against a query: a
// lexical match on titles, concept names and aliases weighs more than a match
// in a body. Words of fewer than three letters are ignored.
func (l CodexLanguage) Search(query string, limit int) []CodexResult {
	var words []string
	for _, word := range codexTokens(query) {
		if len([]rune(word)) >= 3 {
			words = append(words, word)
		}
	}
	if len(words) == 0 {
		return nil
	}
	// score sums the weighted occurrences of each query word in the parts of
	// a result; the sum is multiplied by the number of distinct query words
	// found, so that a hit on the whole query beats several hits on one word.
	type part struct {
		text   string
		weight int
	}
	score := func(parts ...part) int {
		total, matched := 0, 0
		for _, word := range words {
			found := false
			for _, p := range parts {
				for _, token := range codexTokens(p.text) {
					if token == word {
						total += p.weight
						found = true
					}
				}
			}
			if found {
				matched++
			}
		}
		return total * matched
	}

	var results []CodexResult
	for _, concept := range l.Concepts {
		total := score(
			part{concept.Name + " " + strings.Join(concept.Aliases, " "), 6},
			part{concept.Definition, 2},
		)
		if named, found := l.Concept(query); found && named.ID == concept.ID {
			// A query that names a concept comes back with that concept first.
			total += 1000
		}
		if total > 0 {
			results = append(results, CodexResult{
				Type: CodexResultConcept, ID: concept.ID, Title: concept.Name,
				Excerpt: concept.Definition, Cites: concept.Cites, Score: total,
			})
		}
	}
	for _, deck := range l.Decks {
		for _, slide := range deck.Slides {
			parts := []part{{slide.Title, 4}, {slide.Body, 1}}
			if slide.Check != nil {
				parts = append(parts, part{slide.Check.Question + " " + slide.Check.Explain, 1})
			}
			if total := score(parts...); total > 0 {
				results = append(results, CodexResult{
					Type: CodexResultSlide, ID: slide.ID, Deck: deck.ID, Title: slide.Title,
					Excerpt: codexExcerpt(slide.Body), Cites: slide.Cites, Score: total,
				})
			}
		}
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results
}

// codexExcerpt keeps the first paragraph of a slide body.
func codexExcerpt(body string) string {
	paragraph, _, _ := strings.Cut(body, "\n\n")
	return strings.TrimSpace(paragraph)
}

// Concept returns a concept by id, or by name or alias, ignoring case and
// accents.
func (l CodexLanguage) Concept(name string) (CodexConcept, bool) {
	wanted := strings.Join(codexTokens(name), " ")
	for _, concept := range l.Concepts {
		if concept.ID == name {
			return concept, true
		}
		for _, label := range append([]string{concept.Name}, concept.Aliases...) {
			if strings.Join(codexTokens(label), " ") == wanted {
				return concept, true
			}
		}
	}
	return CodexConcept{}, false
}

// Journey returns a journey by id.
func (l CodexLanguage) Journey(id string) (CodexJourney, bool) {
	for _, journey := range l.Journeys {
		if journey.ID == id {
			return journey, true
		}
	}
	return CodexJourney{}, false
}
