package rules

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-016

// Numbers checks numerals and units: a sentence must not start with a
// numeral, a numeral and its unit need a space, and units must come from the
// approved list in Env.Opts.
type Numbers struct{}

var digitUnitRe = regexp.MustCompile(`^(\d+(?:\.\d+)?)([A-Za-z°]+)$`)

// ID returns the rule identifier.
func (Numbers) ID() string { return "numbers" }

// Section returns the ASD-STE100 section the rule maps to.
func (Numbers) Section() string { return "1" }

// Description states what the rule checks.
func (Numbers) Description() string {
	return "Do not start a sentence with a numeral. Put a space before a unit. Use approved units."
}

// Check examines every sentence.
func (r Numbers) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	var diags []ste.Diagnostic
	unitOK := func(u string) bool {
		for _, approved := range env.Opts.Units {
			if u == approved {
				return true
			}
		}
		return false
	}
	lines := strings.Split(d.Source, "\n") // source layout for context lookups
	for _, s := range d.Sentences {
		if len(s.Words) == 0 {
			continue
		}
		if first := s.Words[0].Text; unicode.IsDigit(rune(first[0])) {
			diags = append(diags, ste.Diagnostic{
				Rule:       r.ID(),
				Severity:   ste.SeverityError,
				Message:    fmt.Sprintf("sentence starts with the numeral %q", first),
				Suggestion: "write the number in full or rewrite the sentence",
				Line:       s.Words[0].Line, Column: s.Words[0].Column,
				Length: len([]rune(first)),
			})
		}
		for i, w := range s.Words {
			if m := digitUnitRe.FindStringSubmatch(w.Text); m != nil {
				d := ste.Diagnostic{
					Rule: r.ID(), Severity: ste.SeverityWarning,
					Message:    fmt.Sprintf("put a space between the numeral and the unit in %q", w.Text),
					Suggestion: fmt.Sprintf("write %q as %q", w.Text, m[1]+" "+m[2]),
					Line:       w.Line, Column: w.Column, Length: len([]rune(w.Text)),
				}
				if !unitOK(m[2]) {
					d.Message = fmt.Sprintf("%q holds the unapproved unit %q", w.Text, m[2])
					d.Suggestion = "use an approved unit: " + strings.Join(env.Opts.Units, ", ")
				}
				diags = append(diags, d)
				continue
			}
			// "<numeral> <unit>": flag an unapproved unit candidate.
			if isNumeric(w.Text) && i+1 < len(s.Words) {
				next := s.Words[i+1].Text
				if looksLikeUnit(next) && !unitOK(next) && unitCandidate(env, lines, s, i) {
					diags = append(diags, ste.Diagnostic{
						Rule:       r.ID(),
						Severity:   ste.SeverityWarning,
						Message:    fmt.Sprintf("unit %q is not in the approved list", next),
						Suggestion: "use an approved unit: " + strings.Join(env.Opts.Units, ", "),
						Line:       s.Words[i+1].Line, Column: s.Words[i+1].Column,
						Length: len([]rune(next)),
					})
				}
			}
		}
	}
	return diags
}

// unitCandidate reports whether the word after a numeral is a plausible unit
// symbol rather than an ordinary word. Two guards keep plain words out of the
// unapproved-unit report:
//
//   - Dictionary evidence: a word the dictionary knows — as an entry, as a
//     declared form ("has" for "have"), or through a strippable stem ("keys"
//     for "key") — is an English word, not a unit symbol. Approved units are
//     symbols handled by Env.Opts.Units, never dictionary entries.
//   - Enumeration context: a numeral whose source text runs directly into ","
//     or ")" is a list item or a parenthetical reference ("0, 1, or 17",
//     "section 3.3.2)"), not a quantity, so the next word is not its unit.
//
// proof:domain-exempt: unit heuristics are the library's guess at ASD-STE100
// approved units; the standard names no word-class test.
func unitCandidate(env *ste.Env, lines []string, s ste.Sentence, i int) bool {
	if isPlainWord(env.Dict, s.Words[i+1].Text) {
		return false
	}
	return !numeralEndsListPunct(lines, s.Words[i])
}

// isPlainWord reports whether the dictionary knows the word as an English
// word: an entry, a declared form of one, or an inflection of one. Without a
// dictionary nothing is provable and the guard stays open.
func isPlainWord(dict *ste.Dictionary, w string) bool {
	if dict == nil {
		return false
	}
	if _, ok := dict.Lookup(w); ok {
		return true
	}
	if _, _, resolved := dict.FormApproved(w); resolved {
		return true
	}
	return dict.KnowsForm(w)
}

// numeralEndsListPunct reports whether the source character right after the
// numeral token is "," or ")". Positions are 1-based; the token text is
// trimmed of punctuation, so the checked offset is the trimmed length.
func numeralEndsListPunct(lines []string, w ste.Word) bool {
	if w.Line < 1 || w.Line > len(lines) {
		return false
	}
	runes := []rune(lines[w.Line-1])
	pos := w.Column - 1 + len([]rune(w.Text))
	return pos >= 0 && pos < len(runes) && (runes[pos] == ',' || runes[pos] == ')') //mcdc:ignore:defensive pos >= 0=F => F -- pos = Column-1+len(Text) with 1-based columns and non-empty token text, so pos is never negative [reviewed: REVIEW-111]
}

func isNumeric(w string) bool {
	for _, r := range w {
		if !unicode.IsDigit(r) && r != '.' {
			return false
		}
	}
	return hasDigit(w)
}

// looksLikeUnit reports whether a word is a plausible unit: short, letters
// and degree signs only.
func looksLikeUnit(w string) bool {
	if len(w) == 0 || len(w) > 4 { // proof:domain-exempt: unit heuristic caps units at four letters like mm or kg; STE gives no length bound
		return false
	}
	for _, r := range w {
		if !unicode.IsLetter(r) && r != '°' {
			return false
		}
	}
	return true
}
