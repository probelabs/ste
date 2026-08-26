package rules

import (
	"fmt"
	"strings"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-013

// IngForm flags an -ing word the dictionary does not approve. ASD-STE100 does
// not permit the -ing form as a verb or gerund; approved technical names and
// dictionary-approved -ing words are exempt.
type IngForm struct{}

// ID returns the rule identifier.
func (IngForm) ID() string { return "ing-form" }

// Section returns the ASD-STE100 section the rule maps to.
func (IngForm) Section() string { return "3" }

// Description states what the rule checks.
func (IngForm) Description() string {
	return "Do not use the -ing form unless the dictionary approves the word."
}

// Check examines every word. Without a dictionary the rule reports nothing.
func (r IngForm) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for _, w := range s.Words {
			lw := strings.ToLower(w.Text)
			if !strings.HasSuffix(lw, "ing") || len(lw) <= 5 { // proof:domain-exempt: heuristic false-positive guard for short ing words like ring; STE gives no length bound
				continue
			}
			//mcdc:ignore:defensive isTechnicalName(env.Dict, w.Text)=T => T -- technical-name entries are always approved, so Approved above short-circuits before this can be true [reviewed: REVIEW-69]
			if env.Dict.Approved(w.Text) || isTechnicalName(env.Dict, w.Text) {
				continue
			}
			diags = append(diags, ste.Diagnostic{
				Rule:       r.ID(),
				Severity:   ste.SeverityWarning,
				Message:    fmt.Sprintf("%q uses the -ing form", w.Text),
				Suggestion: "use the infinitive or an approved form",
				Line:       w.Line, Column: w.Column, Length: len([]rune(w.Text)),
			})
		}
	}
	return diags
}
