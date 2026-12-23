package assetgen

import (
	"regexp"
	"strings"
)

// Passage is one citable passage of the player rules, found by the id of its
// `<a id="…"></a>` anchor.
type Passage struct {
	ID string `json:"id"`
	// Title is the heading of the passage, or the nearest heading above it.
	Title string `json:"title"`
	// Text is the Markdown of the passage, anchors removed.
	Text string `json:"text"`
}

var (
	passageAnchorTag = regexp.MustCompile(`<a id="[^"]*"></a>`)
	passageHTMLTag   = regexp.MustCompile(`</?(img|span|br|div)[^>]*>`)
	passageHeading   = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	passageImgTag    = regexp.MustCompile(`<img\s[^>]*?src="([^"]*)"[^>]*?>`)
	passageImgAlt    = regexp.MustCompile(`alt="([^"]*)"`)
)

// Passage returns the passage of a language that carries an anchor. An anchor
// placed on its own line before a heading gives the section below that heading,
// down to the next heading of the same or a higher level; an anchor inside a paragraph, a
// list item or a table row gives that block.
func (r Rules) Passage(language, id string) (Passage, bool) {
	document, ok := r.Document(language)
	if !ok {
		return Passage{}, false
	}
	return findPassage(string(document), id)
}

func findPassage(document, id string) (Passage, bool) {
	tag := `<a id="` + id + `"></a>`
	lines := strings.Split(document, "\n")
	levels := headingLevels(lines)

	at := -1
	for index, line := range lines {
		if strings.Contains(line, tag) {
			at = index
			break
		}
	}
	if at < 0 {
		return Passage{}, false
	}

	title := ""
	for index := at; index >= 0; index-- {
		if levels[index] > 0 {
			title = headingText(lines[index])
			break
		}
	}

	start, end := at, at+1
	if strings.TrimSpace(lines[at]) == tag {
		next := at + 1
		for next < len(lines) && strings.TrimSpace(lines[next]) == "" {
			next++
		}
		if next >= len(lines) {
			return Passage{}, false
		}
		start = next
		if level := levels[next]; level > 0 {
			// The title is given apart: the text starts below the heading.
			title = headingText(lines[next])
			start = next + 1
			end = next + 1
			for end < len(lines) && (levels[end] == 0 || levels[end] > level) {
				end++
			}
		} else {
			end = blockEnd(lines, next)
		}
	} else if strings.HasPrefix(strings.TrimSpace(lines[at]), "|") {
		// A table row: the header and the separator, then the row.
		header := at
		for header > 0 && strings.HasPrefix(strings.TrimSpace(lines[header-1]), "|") {
			header--
		}
		text := strings.Join(append(append([]string{}, lines[header:header+2]...), lines[at]), "\n")
		return Passage{ID: id, Title: title, Text: cleanPassage(text)}, true
	} else {
		for start > 0 && strings.TrimSpace(lines[start-1]) != "" && levels[start-1] == 0 && !isListItem(lines[start]) {
			start--
		}
		end = blockEnd(lines, at)
	}
	return Passage{ID: id, Title: title, Text: cleanPassage(strings.Join(lines[start:end], "\n"))}, true
}

// headingLevels gives the heading level of each line, 0 for other lines and
// for what looks like a heading inside a code fence.
func headingLevels(lines []string) []int {
	levels := make([]int, len(lines))
	fenced := false
	for index, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if match := passageHeading.FindStringSubmatch(line); match != nil {
			levels[index] = len(match[1])
		}
	}
	return levels
}

func headingText(line string) string {
	match := passageHeading.FindStringSubmatch(line)
	if match == nil {
		return ""
	}
	return strings.TrimSpace(passageHTMLTag.ReplaceAllString(passageAnchorTag.ReplaceAllString(match[2], ""), ""))
}

func isListItem(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ")
}

// blockEnd returns the line after the paragraph or list item starting at
// start: a list item continues over its indented lines.
func blockEnd(lines []string, start int) int {
	end := start + 1
	item := isListItem(lines[start])
	for end < len(lines) && strings.TrimSpace(lines[end]) != "" {
		if item && !strings.HasPrefix(lines[end], " ") {
			break
		}
		if !item && isListItem(lines[end]) {
			break
		}
		end++
	}
	return end
}

func cleanPassage(text string) string {
	// An HTML icon becomes a Markdown image, which the clients render.
	text = passageImgTag.ReplaceAllStringFunc(text, func(tag string) string {
		src := passageImgTag.FindStringSubmatch(tag)[1]
		alt := ""
		if match := passageImgAlt.FindStringSubmatch(tag); match != nil {
			alt = match[1]
		}
		return "![" + alt + "](" + src + ")"
	})
	text = passageAnchorTag.ReplaceAllString(text, "")
	text = passageHTMLTag.ReplaceAllString(text, "")
	return strings.TrimSpace(text)
}
