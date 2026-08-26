// Package text splits source text into sentences and words. The splitter is
// STE-aware: it knows common abbreviations and does not split on a period that
// follows them. Every word carries its 1-based line and column.
package text

import (
	"strings"
	"unicode"
)

// abbreviations that end with a period but do not end a sentence.
var abbreviations = map[string]bool{
	"e.g": true, "i.e": true, "etc": true, "fig": true,
	"no": true, "ca": true, "approx": true,
}

// Word is one token with its 1-based source position.
type Word struct {
	Text   string
	Line   int
	Column int
}

// Sentence is one sentence of source text with its 1-based position.
type Sentence struct {
	Text      string
	Line      int
	Column    int
	Words     []Word
	Step      bool // the sentence is a procedure step (list item)
	Paragraph int  // 1-based paragraph index
}

// pos is the 1-based source position of one rune.
type pos struct{ line, col int }

// Split breaks content into sentences. A sentence ends at ., !, or ? followed
// by whitespace, or at a blank line. A period that closes a known abbreviation
// does not end a sentence. stepLines marks lines that start a procedure step;
// a sentence that starts on such a line is a step. stepLines may be nil.
//
// Implements: SW-REQ-001, SW-REQ-010
func Split(content string, stepLines map[int]bool) []Sentence {
	var sentences []Sentence
	line, col := 1, 1
	startLine, startCol := 1, 1
	paragraph := 1
	sentenceParagraph := 1
	var cur []rune
	var curPos []pos
	started := false

	flush := func() {
		if len(cur) > 0 {
			if s := buildSentence(cur, curPos, startLine, startCol, sentenceParagraph, stepLines); s != nil {
				sentences = append(sentences, *s)
			}
		}
		cur, curPos = nil, nil
		started = false
	}

	runes := []rune(content)
	blankPending := false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if !started && !unicode.IsSpace(r) {
			startLine, startCol = line, col
			sentenceParagraph = paragraph
			started = true
		}
		if r == '\n' {
			if blankPending {
				flush()
				paragraph++
			} else {
				cur = append(cur, r)
				curPos = append(curPos, pos{line, col})
			}
			blankPending = true
			line++
			col = 1
			continue
		}
		if !unicode.IsSpace(r) {
			blankPending = false
		}
		cur = append(cur, r)
		curPos = append(curPos, pos{line, col})
		col++
		if r != '.' && r != '!' && r != '?' {
			continue
		}
		// A terminator ends the sentence only if whitespace or EOF follows
		// and the period does not close a known abbreviation.
		if i+1 < len(runes) && !unicode.IsSpace(runes[i+1]) {
			continue
		}
		if r == '.' && endsWithAbbreviation(string(cur)) {
			continue
		}
		flush()
	}
	flush()
	return sentences
}

// buildSentence assembles a Sentence from raw runes and their positions. It
// returns nil for whitespace-only buffers.
//
// Implements: SW-REQ-010
func buildSentence(cur []rune, curPos []pos, startLine, startCol, paragraph int, stepLines map[int]bool) *Sentence {
	// Trim leading and trailing whitespace, keeping positions in sync.
	lo, hi := 0, len(cur)
	for lo < hi && unicode.IsSpace(cur[lo]) {
		lo++
	}
	for hi > lo && unicode.IsSpace(cur[hi-1]) {
		hi--
	}
	if lo == hi {
		return nil
	}
	cur, curPos = cur[lo:hi], curPos[lo:hi]
	text := string(cur)

	var words []Word
	i := 0
	for i < len(cur) {
		//mcdc:ignore:defensive i < len(cur)=F => F -- the outer word loop only enters with i < len(cur); trailing whitespace was trimmed above [reviewed: REVIEW-65]
		for i < len(cur) && unicode.IsSpace(cur[i]) {
			i++
		}
		//mcdc:ignore:defensive i >= len(cur)=T => T -- the space-skip loop cannot exhaust cur: trailing whitespace is trimmed before word scanning [reviewed: REVIEW-65]
		if i >= len(cur) {
			break
		}
		start := i
		for i < len(cur) && !unicode.IsSpace(cur[i]) {
			i++
		}
		w := strings.Trim(string(cur[start:i]), ".,;:!?()[]{}\"“”")
		if w != "" {
			words = append(words, Word{Text: w, Line: curPos[start].line, Column: curPos[start].col})
		}
	}
	return &Sentence{
		Text:      text,
		Line:      startLine,
		Column:    startCol,
		Words:     words,
		Step:      stepLines[startLine],
		Paragraph: paragraph,
	}
}

// endsWithAbbreviation reports whether the buffer text ends with a known
// abbreviation such as "e.g.".
//
// Implements: SW-REQ-001
func endsWithAbbreviation(s string) bool {
	s = strings.TrimRight(s, ".")
	end := len(s)
	start := end
	for start > 0 && (unicode.IsLetter(rune(s[start-1])) || s[start-1] == '.') {
		start--
	}
	return abbreviations[strings.ToLower(s[start:end])]
}
