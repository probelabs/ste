package rules

import (
	"fmt"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-003, SW-REQ-025

// ApprovedWords flags words that the dictionary does not approve. A word that
// is in the dictionary as unapproved is an error; the diagnostic names the
// approved alternatives. A word that is absent from the dictionary is a
// warning: it can be a permitted technical name. Numbers, tokens with digits,
// and single letters are skipped.
type ApprovedWords struct{}

// ID returns the rule identifier.
func (ApprovedWords) ID() string { return "approved-words" }

// Section returns the ASD-STE100 section the rule maps to.
func (ApprovedWords) Section() string { return "1" }

// Description states what the rule checks.
func (ApprovedWords) Description() string {
	return "Use only dictionary-approved words with their approved meaning."
}

// Check examines every word in the document. Without a dictionary the rule
// reports nothing.
func (r ApprovedWords) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for _, w := range s.Words {
			if skippable(w.Text) {
				continue
			}
			entry, known := env.Dict.Lookup(w.Text)
			span := len([]rune(w.Text))
			switch {
			case known && !entry.Approved:
				d := ste.Diagnostic{
					Rule: r.ID(), Severity: ste.SeverityError,
					Message: fmt.Sprintf("%q is not an approved word", w.Text),
					Line:    w.Line, Column: w.Column, Length: span,
				}
				if len(entry.Alternatives) > 0 {
					d.Suggestion = fmt.Sprintf("use %s", quotedOr(entry.Alternatives))
				}
				diags = append(diags, d)
			case !known:
				if _, approved, resolved := env.Dict.FormApproved(w.Text); resolved && approved {
					continue // an approved inflected form of a known word
				}
				diags = append(diags, ste.Diagnostic{
					Rule:     r.ID(),
					Severity: ste.SeverityWarning,
					Message: fmt.Sprintf("%q is not in the dictionary; approved words and "+
						"technical names only", w.Text),
					Suggestion: fmt.Sprintf("add %q to the project technical names or replace it", w.Text),
					Line:       w.Line, Column: w.Column, Length: span,
				})
			}
		}
	}
	return diags
}

// quotedOr joins alternatives as "a" or "b".
func quotedOr(alts []string) string {
	out := ""
	for i, a := range alts {
		if i > 0 {
			out += " or "
		}
		out += fmt.Sprintf("%q", a)
	}
	return out
}

// skippable reports whether a token is outside word checking: numbers, part
// numbers, and single letters.
func skippable(w string) bool {
	if len(w) == 1 {
		return true
	}
	return hasDigit(w)
}
