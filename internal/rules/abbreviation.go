package rules

import (
	"fmt"
	"regexp"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-019

// Abbreviation flags an abbreviation the dictionary does not approve. A token
// counts as an abbreviation when it is two or more capital letters or holds an
// internal period ("e.g."). Approved abbreviations are dictionary entries with
// the abbreviation flag.
//
// An ALL-CAPS token that is NOT sentence-initial is exempt: mid-sentence caps
// are technical names or caps emphasis ("EOF", "JSON", "WPT"), which
// ASD-STE100 accepts without expansion, not abbreviations. Sentence-initial
// caps keep their finding: there caps can be an emphasized sentence word.
// Abbreviations the dictionary explicitly declares unapproved still report at
// any position and capitalization.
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
		for si, w := range s.Words {
			if !allCapsRe.MatchString(w.Text) && !innerDotRe.MatchString(w.Text) {
				continue
			}
			if env.Dict.IsApprovedAbbreviation(w.Text) {
				continue
			}
			entry, known := env.Dict.LookupAbbreviation(w.Text)
			switch {
			case known && !entry.Approved:
				d := ste.Diagnostic{
					Rule: r.ID(), Severity: ste.SeverityError,
					Message: fmt.Sprintf("abbreviation %q is not approved", w.Text),
					Line:    w.Line, Column: w.Column, Length: len([]rune(w.Text)),
				}
				if len(entry.Alternatives) > 0 {
					d.Suggestion = fmt.Sprintf("use %s", quotedOr(entry.Alternatives))
				}
				diags = append(diags, d)
			//mcdc:ignore:defensive entry.Approved=F => F -- the case above (known && !entry.Approved) catches every known unapproved entry first, so this row never evaluates here [reviewed: REVIEW-67]
			//mcdc:ignore:defensive !entry.Abbreviation=F => F -- an approved abbreviation never reaches this case: IsApprovedAbbreviation above already continued [reviewed: REVIEW-67]
			case known && entry.Approved && !entry.Abbreviation:
				// A real word in all caps is not an abbreviation.
			default:
				// Mid-sentence ALL-CAPS is a technical name or caps
				// emphasis, not an abbreviation needing expansion.
				if allCapsRe.MatchString(w.Text) && si > 0 { // proof:domain-exempt: caps-position heuristic; ASD-STE100 names no sentence-position bound
					continue
				}
				diags = append(diags, ste.Diagnostic{
					Rule:     r.ID(),
					Severity: ste.SeverityWarning,
					Message: fmt.Sprintf("abbreviation %q is not in the dictionary; "+
						"approved abbreviations only", w.Text),
					Suggestion: "write the words in full or add the abbreviation to the dictionary",
					Line:       w.Line, Column: w.Column, Length: len([]rune(w.Text)),
				})
			}
		}
	}
	return diags
}
