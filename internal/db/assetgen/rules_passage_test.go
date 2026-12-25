package assetgen

import (
	"strings"
	"testing"
)

const passageDocument = `# Rules

<a id="rules-one"></a>

## 1. One

Intro text.

### Sub

Sub text.

<a id="rules-two"></a>

## 2. Two

- <a id="rules-item"></a>An item that
  continues here.
- Another item.

Plain paragraph with <a id="rules-para"></a>an inline anchor
on two lines.

| A | B |
|---|---|
| x | <a id="rules-row"></a>y |
| z | w |

` + "```" + `orders
# not a heading
` + "```" + `
`

func TestFindPassage(t *testing.T) {
	tests := []struct {
		id        string
		wantTitle string
		contains  []string
		excludes  []string
	}{
		{id: "rules-one", wantTitle: "1. One", contains: []string{"Intro text.", "### Sub", "Sub text."}, excludes: []string{"## 1. One", "## 2. Two", "<a id"}},
		{id: "rules-two", wantTitle: "2. Two", contains: []string{"An item that", "Plain paragraph", "# not a heading"}, excludes: []string{"Intro text."}},
		{id: "rules-item", wantTitle: "2. Two", contains: []string{"An item that\n  continues here."}, excludes: []string{"Another item."}},
		{id: "rules-para", wantTitle: "2. Two", contains: []string{"Plain paragraph with an inline anchor\non two lines."}, excludes: []string{"Another item."}},
		{id: "rules-row", wantTitle: "2. Two", contains: []string{"| A | B |", "| x | y |"}, excludes: []string{"| z | w |"}},
	}
	for _, test := range tests {
		t.Run(test.id, func(t *testing.T) {
			passage, ok := findPassage(passageDocument, test.id)
			if !ok {
				t.Fatal("passage not found")
			}
			if passage.Title != test.wantTitle {
				t.Errorf("title = %q, want %q", passage.Title, test.wantTitle)
			}
			for _, want := range test.contains {
				if !strings.Contains(passage.Text, want) {
					t.Errorf("text lacks %q:\n%s", want, passage.Text)
				}
			}
			for _, unwanted := range test.excludes {
				if strings.Contains(passage.Text, unwanted) {
					t.Errorf("text holds %q:\n%s", unwanted, passage.Text)
				}
			}
		})
	}
	if _, ok := findPassage(passageDocument, "rules-missing"); ok {
		t.Error("a missing anchor was found")
	}
}

// Every anchor cited by the shipped codex gives a passage.
func TestShippedRulesPassagesOfTheCodex(t *testing.T) {
	balance, err := LoadBalance(codexTestAssets)
	if err != nil {
		t.Fatal(err)
	}
	rules, err := LoadRules(codexTestAssets, balance)
	if err != nil {
		t.Fatal(err)
	}
	codex, _ := loadShippedCodex(t)
	for _, language := range codex.Languages() {
		corpus, _ := codex.Language(language)
		for _, deck := range corpus.Decks {
			for _, slide := range deck.Slides {
				for _, id := range slide.Cites {
					passage, ok := rules.Passage(language, id)
					if !ok || strings.TrimSpace(passage.Text) == "" || passage.Title == "" {
						t.Errorf("%s: slide %s/%s: no passage for %s (%+v)", language, deck.ID, slide.ID, id, passage)
					}
				}
			}
		}
	}
	houses, _ := rules.Passage("fr", "rules-houses")
	if !strings.Contains(houses.Text, "![](/rules/icons/shield.webp)") || strings.Contains(houses.Text, "<img") {
		t.Errorf("the icons of the houses passage are not Markdown images:\n%s", houses.Text)
	}
	support, _ := rules.Passage("fr", "rules-support-cut")
	if !strings.Contains(support.Text, "XXX S YYY") {
		t.Errorf("support-cut passage = %q, want the support rows", support.Text)
	}
}
