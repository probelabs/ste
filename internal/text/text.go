// Package text splits source text into sentences and words. The splitter is
// STE-aware: it knows common abbreviations and does not split on a period that
// follows them.
package text

import (
	"strings"
	"unicode"
)

// Implements: SW-REQ-001

// abbreviations that end with a period but do not end a sentence.
var abbreviations = map[string]bool{
	"e.g": true, "i.e": true, "etc": true, "fig": true,
	"no": true, "ca": true, "approx": true,
}

// Sentence is one sentence of source text with its 1-based position.
type Sentence struct {
	Text   string
	Line   int
	Column int
	Words  []string
}

// Split breaks content into sentences. A sentence ends at ., !, or ?
// followed by whitespace, or at a blank line. A period that closes a known
// abbreviation does not end a sentence.
func Split(content string) []Sentence {
	var sentences []Sentence
	line, col := 1, 1
	startLine, startCol := 1, 1
	var cur strings.Builder

	flush := func() {
		text := strings.TrimSpace(cur.String())
		cur.Reset()
		if text == "" {
			return
		}
		sentences = append(sentences, Sentence{
			Text:   text,
			Line:   startLine,
			Column: startCol,
			Words:  Words(text),
		})
	}

	runes := []rune(content)
	blankPending := false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if cur.Len() == 0 && !unicode.IsSpace(r) {
			startLine, startCol = line, col
		}
		if r == '\n' {
			line++
			col = 1
			if blankPending {
				flush()
				blankPending = true
				continue
			}
			blankPending = true
			cur.WriteRune(r)
			continue
		}
		if !unicode.IsSpace(r) {
			blankPending = false
		}
		cur.WriteRune(r)
		col++
		if r != '.' && r != '!' && r != '?' {
			continue
		}
		// A terminator ends the sentence only if whitespace or EOF follows
		// and the period does not close a known abbreviation.
		if i+1 < len(runes) && !unicode.IsSpace(runes[i+1]) {
			continue
		}
		if r == '.' && endsWithAbbreviation(cur.String()) {
			continue
		}
		flush()
	}
	flush()
	return sentences
}

// endsWithAbbreviation reports whether the buffer text ends with a known
// abbreviation such as "e.g.".
func endsWithAbbreviation(s string) bool {
	s = strings.TrimRight(s, ".")
	// Take the trailing abbreviation candidate: letters and inner periods.
	end := len(s)
	start := end
	for start > 0 && (unicode.IsLetter(rune(s[start-1])) || s[start-1] == '.') {
		start--
	}
	return abbreviations[strings.ToLower(s[start:end])]
}

// Words tokenizes a sentence into words. Punctuation at word boundaries is
// removed; inner hyphens and apostrophes are kept.
func Words(s string) []string {
	fields := strings.Fields(s)
	words := make([]string, 0, len(fields))
	for _, f := range fields {
		w := strings.Trim(f, ".,;:!?()[]{}\"“”")
		if w != "" {
			words = append(words, w)
		}
	}
	return words
}
