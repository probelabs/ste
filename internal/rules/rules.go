// Package rules holds the catalog of ASD-STE100 checkers. Each rule examines
// a Document and emits Diagnostics. Rules that use a heuristic (part-of-speech
// guessing, passive voice) emit warnings; rules that decide from the
// dictionary alone emit errors.
package rules

import (
	"strings"
	"unicode"

	"github.com/probelabs/ste"
)

// Implements: SYS-REQ-005, SW-REQ-008, SYS-REQ-007, SW-REQ-025

// Catalog returns every rule of the default catalog in stable order. A new
// rule is added here and in its own file; the engine needs no change.
func Catalog() []ste.Rule {
	return []ste.Rule{
		ApprovedWords{},
		ApprovedForm{},
		Abbreviation{},
		Numbers{},
		NounCluster{},
		PassiveVoice{},
		IngForm{},
		ModalVerb{},
		SentenceLength{},
		OneInstruction{},
		ProcedureStep{},
		ParagraphLength{},
		Punctuation{},
	}
}

// wordTexts flattens a sentence's words to strings.
func wordTexts(s ste.Sentence) []string {
	out := make([]string, len(s.Words))
	for i, w := range s.Words {
		out[i] = w.Text
	}
	return out
}

// nounSuffixes mark a likely noun when the dictionary does not know the word.
var nounSuffixes = []string{"tion", "sion", "ness", "ment", "ity", "ance", "ence", "er", "or", "ist", "ism", "age", "ure"}

// isNoun reports whether a word is a noun: dictionary noun, technical name,
// or a suffix heuristic match.
func isNoun(dict *ste.Dictionary, w string) bool {
	if dict != nil {
		if e, ok := dict.Lookup(w); ok {
			return e.PartOfSpeech == "noun"
		}
	}
	lw := strings.ToLower(w)
	for _, s := range nounSuffixes {
		if strings.HasSuffix(lw, s) && len(lw) > len(s)+2 {
			return true
		}
	}
	return false
}

// isVerb reports whether a word is a verb: dictionary verb, or a stemmed
// form of a dictionary verb.
func isVerb(dict *ste.Dictionary, w string) bool {
	if dict == nil {
		return false
	}
	if dict.IsVerb(w) {
		return true
	}
	if e, approved, resolved := dict.FormApproved(w); resolved && approved {
		return e.PartOfSpeech == "verb"
	}
	return false
}

// isTechnicalName reports whether the dictionary marks the word as a project
// technical name.
func isTechnicalName(dict *ste.Dictionary, w string) bool {
	if dict == nil {
		return false
	}
	e, ok := dict.Lookup(w)
	return ok && e.TechnicalName
}

// hasDigit reports whether a word contains a digit.
func hasDigit(w string) bool {
	for _, r := range w {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
