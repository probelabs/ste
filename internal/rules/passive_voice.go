package rules

import (
	"fmt"
	"strings"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-009

// PassiveVoice flags likely passive voice with a heuristic: a form of "be"
// followed by a word that ends in "ed". The heuristic has false positives, so
// findings are warnings. ASD-STE100 requires the active voice.
type PassiveVoice struct{}

var beVerbs = map[string]bool{
	"is": true, "are": true, "was": true, "were": true,
	"be": true, "been": true, "being": true,
}

// ID returns the rule identifier.
func (PassiveVoice) ID() string { return "passive-voice" }

// Section returns the ASD-STE100 section the rule maps to.
func (PassiveVoice) Section() string { return "3" }

// Description states what the rule checks.
func (PassiveVoice) Description() string {
	return "Use the active voice. This heuristic checks for a be-verb with an -ed form."
}

// Check examines every sentence for the be-verb + -ed pattern.
func (r PassiveVoice) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for i, w := range s.Words {
			if !beVerbs[strings.ToLower(w.Text)] || i+1 >= len(s.Words) {
				continue
			}
			next := s.Words[i+1]
			if strings.HasSuffix(strings.ToLower(next.Text), "ed") && len(next.Text) > 3 { // proof:domain-exempt: suffix guard needs a non-empty stem before the ed test; structural, not a spec domain
				diags = append(diags, ste.Diagnostic{
					Rule:       r.ID(),
					Severity:   ste.SeverityWarning,
					Message:    fmt.Sprintf("possible passive voice %q", w.Text+" "+next.Text),
					Suggestion: "rewrite in the active voice: name the actor before the verb",
					Line:       w.Line, Column: w.Column,
					Length: len([]rune(w.Text + " " + next.Text)),
				})
			}
		}
	}
	return diags
}
