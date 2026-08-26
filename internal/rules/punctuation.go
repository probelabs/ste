package rules

import (
	"fmt"
	"unicode"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-015

// Punctuation flags punctuation marks outside the approved set in
// Env.Opts.AllowedPunctuation. Semicolons are always errors; other
// unapproved marks are warnings.
type Punctuation struct{}

// ID returns the rule identifier.
func (Punctuation) ID() string { return "punctuation" }

// Section returns the ASD-STE100 section the rule maps to.
func (Punctuation) Section() string { return "8" }

// Description states what the rule checks.
func (Punctuation) Description() string {
	return "Use only approved punctuation marks."
}

// Check scans the raw sentence text for unapproved marks.
func (r Punctuation) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	allowed := map[rune]bool{}
	for _, c := range env.Opts.AllowedPunctuation {
		allowed[c] = true
	}
	var diags []ste.Diagnostic
	seen := map[string]bool{}
	for _, s := range d.Sentences {
		for _, c := range s.Text {
			if unicode.IsLetter(c) || unicode.IsDigit(c) || unicode.IsSpace(c) || allowed[c] {
				continue
			}
			// Report each unapproved mark once per sentence.
			key := fmt.Sprintf("%d:%c", s.Line, c)
			if seen[key] {
				continue
			}
			seen[key] = true
			sev := ste.SeverityWarning
			if c == ';' {
				sev = ste.SeverityError
			}
			diags = append(diags, ste.Diagnostic{
				Rule:       r.ID(),
				Severity:   sev,
				Message:    fmt.Sprintf("punctuation mark %q is not approved", string(c)),
				Suggestion: "remove the mark or rewrite the sentence with approved punctuation",
				Line:       s.Line,
				Column:     s.Column,
			})
		}
	}
	return diags
}
