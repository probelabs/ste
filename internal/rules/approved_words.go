package rules

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-003

// ApprovedWords flags words that the dictionary does not approve. A word that
// is in the dictionary as unapproved is an error; the diagnostic names the
// approved alternatives. A word that is absent from the dictionary is a
// warning: it can be a permitted technical name. Numbers and tokens with
// digits are skipped.
type ApprovedWords struct{}

// ID returns the rule identifier.
func (ApprovedWords) ID() string { return "approved-words" }

// Description states what the rule checks.
func (ApprovedWords) Description() string {
	return "Use only dictionary-approved words with their approved meaning."
}

// Check examines every word in the document. Without a dictionary the rule
// reports nothing.
func (ApprovedWords) Check(d *ste.Document, dict *ste.Dictionary) []ste.Diagnostic {
	if dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for _, w := range s.Words {
			if skippable(w) {
				continue
			}
			entry, known := dict.Lookup(w)
			switch {
			case known && !entry.Approved:
				msg := fmt.Sprintf("%q is not an approved word", w)
				if len(entry.Alternatives) > 0 {
					msg += fmt.Sprintf("; use %s", strings.Join(entry.Alternatives, " or "))
				}
				diags = append(diags, ste.Diagnostic{
					Rule:     ApprovedWords{}.ID(),
					Severity: ste.SeverityError,
					Message:  msg,
					Line:     s.Line,
					Column:   s.Column,
				})
			case !known:
				diags = append(diags, ste.Diagnostic{
					Rule:     ApprovedWords{}.ID(),
					Severity: ste.SeverityWarning,
					Message: fmt.Sprintf("%q is not in the dictionary; approved words and "+
						"technical names only", w),
					Line:   s.Line,
					Column: s.Column,
				})
			}
		}
	}
	return diags
}

// skippable reports whether a token is outside word checking: numbers, part
// numbers, and single letters.
func skippable(w string) bool {
	if len(w) == 1 {
		return true
	}
	for _, r := range w {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}
