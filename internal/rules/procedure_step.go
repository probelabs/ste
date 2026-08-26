package rules

import (
	"fmt"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-018

// ProcedureStep flags a step sentence that does not start with an approved
// imperative verb. ASD-STE100 requires the imperative form in procedures. The
// dictionary can be incomplete, so findings are warnings.
type ProcedureStep struct{}

// ID returns the rule identifier.
func (ProcedureStep) ID() string { return "procedure-step" }

// Section returns the ASD-STE100 section the rule maps to.
func (ProcedureStep) Section() string { return "5" }

// Description states what the rule checks.
func (ProcedureStep) Description() string {
	return "Start each procedure step with an approved verb in the imperative form."
}

// Check examines every step sentence. Without a dictionary the rule reports
// nothing.
func (r ProcedureStep) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		if !s.Step || len(s.Words) == 0 {
			continue
		}
		first := s.Words[0]
		if !env.Dict.IsVerb(first.Text) {
			diags = append(diags, ste.Diagnostic{
				Rule:       r.ID(),
				Severity:   ste.SeverityWarning,
				Message:    fmt.Sprintf("step starts with %q", first.Text),
				Suggestion: "start the step with an approved verb in the imperative form",
				Line:       first.Line, Column: first.Column, Length: len([]rune(first.Text)),
			})
		}
	}
	return diags
}
