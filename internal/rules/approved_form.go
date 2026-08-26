package rules

import (
	"fmt"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-020

// ApprovedForm flags an inflected form that the dictionary entry does not
// list. Dictionary entries declare their approved forms; a form that resolves
// to an approved base but is not listed is a warning.
type ApprovedForm struct{}

// ID returns the rule identifier.
func (ApprovedForm) ID() string { return "approved-form" }

// Section returns the ASD-STE100 section the rule maps to.
func (ApprovedForm) Section() string { return "1" }

// Description states what the rule checks.
func (ApprovedForm) Description() string {
	return "Use only the approved forms of an approved word."
}

// Check examines every word. Without a dictionary the rule reports nothing.
func (r ApprovedForm) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for _, w := range s.Words {
			if skippable(w.Text) {
				continue
			}
			if _, known := env.Dict.Lookup(w.Text); known {
				continue // the base form itself
			}
			base, approved, resolved := env.Dict.FormApproved(w.Text)
			//mcdc:ignore:defensive base.Word != ""=F => F -- FormApproved only reports resolved with a real base entry, so base.Word is never empty here [reviewed: REVIEW-68]
			if resolved && !approved && base.Word != "" {
				diags = append(diags, ste.Diagnostic{
					Rule:     r.ID(),
					Severity: ste.SeverityWarning,
					Message: fmt.Sprintf("%q is an unapproved form of %q",
						w.Text, base.Word),
					Suggestion: fmt.Sprintf("use an approved form of %q: %s",
						base.Word, formsList(append([]string{base.Word}, base.Forms...))),
					Line: w.Line, Column: w.Column, Length: len([]rune(w.Text)),
				})
			}
		}
	}
	return diags
}

func formsList(forms []string) string {
	//mcdc:ignore:defensive len(forms) == 0=T => T -- the only caller prepends the base word, so the slice is never empty [reviewed: REVIEW-68]
	if len(forms) == 0 {
		return "base form only"
	}
	out := "base form"
	for _, f := range forms {
		out += ", " + f
	}
	return out
}
