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
				if looksLikeUnit(next) && !unitOK(next) {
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
