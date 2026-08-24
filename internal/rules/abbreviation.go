package rules

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-019

// Abbreviation flags an abbreviation the dictionary does not approve. A token
// counts as an abbreviation when it is two or more capital letters or holds an
// internal period ("e.g."). Approved abbreviations are dictionary entries with
// the abbreviation flag.
type Abbreviation struct{}

var (
	allCapsRe  = regexp.MustCompile(`^[A-Z]{2,}s?$`)
	innerDotRe = regexp.MustCompile(`^[A-Za-z](\.[A-Za-z])+\.?$`)
)

// ID returns the rule identifier.
func (Abbreviation) ID() string { return "abbreviation" }

// Section returns the ASD-STE100 section the rule maps to.
func (Abbreviation) Section() string { return "1" }

// Description states what the rule checks.
func (Abbreviation) Description() string {
	return "Use only approved abbreviations."
}

// Check examines every word. Without a dictionary the rule reports nothing.
func (r Abbreviation) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for _, w := range s.Words {
			if !allCapsRe.MatchString(w.Text) && !innerDotRe.MatchString(w.Text) {
				continue
			}
			if env.Dict.IsApprovedAbbreviation(w.Text) {
				continue
			}
			entry, known := env.Dict.LookupAbbreviation(w.Text)
			switch {
			case known && !entry.Approved:
				msg := fmt.Sprintf("abbreviation %q is not approved", w.Text)
				if len(entry.Alternatives) > 0 {
					msg += fmt.Sprintf("; use %s", strings.Join(entry.Alternatives, " or "))
				}
				diags = append(diags, ste.Diagnostic{
					Rule: r.ID(), Severity: ste.SeverityError,
					Message: msg, Line: w.Line, Column: w.Column,
				})
			case known && entry.Approved && !entry.Abbreviation:
				// A real word in all caps is not an abbreviation.
			default:
				diags = append(diags, ste.Diagnostic{
					Rule:     r.ID(),
					Severity: ste.SeverityWarning,
					Message: fmt.Sprintf("abbreviation %q is not in the dictionary; "+
						"approved abbreviations only", w.Text),
					Line: w.Line, Column: w.Column,
				})
			}
		}
	}
	return diags
}
