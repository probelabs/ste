package rules

import (
	"fmt"
	"unicode"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-017

// OneInstruction flags a procedure step that holds more than one imperative
// verb. ASD-STE100 permits one instruction per sentence. The imperative check
// is dictionary-based, so findings are warnings.
type OneInstruction struct{}

// ID returns the rule identifier.
func (OneInstruction) ID() string { return "one-instruction" }

// Section returns the ASD-STE100 section the rule maps to.
func (OneInstruction) Section() string { return "4" }

// Description states what the rule checks.
func (OneInstruction) Description() string {
	return "Write only one instruction in a procedure step."
}

// Check examines every step sentence.
func (r OneInstruction) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		if !s.Step {
			continue
		}
		imperatives := 0
		expectVerb := true // a step must start with a verb; "and" restarts
		var first ste.Word
		for _, w := range s.Words {
			if expectVerb && isVerb(env.Dict, w.Text) {
				imperatives++
				if first.Text == "" {
					first = w
				}
			}
			lw := w.Text
			expectVerb = lw == "and" || lw == "then" ||
				(len(lw) > 0 && unicode.IsPunct(rune(lw[0])))
			_ = lw
		}
		if imperatives > 1 {
			diags = append(diags, ste.Diagnostic{
				Rule:     r.ID(),
				Severity: ste.SeverityWarning,
				Message: fmt.Sprintf("step holds %d instructions; write one instruction "+
					"per sentence", imperatives),
				Line: first.Line, Column: first.Column,
			})
		}
	}
	return diags
}
