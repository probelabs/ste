package rules

import (
	"fmt"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-002

// SentenceLength flags sentences that exceed the ASD-STE100 word limits: 20
// words for an instruction, 25 words for a descriptive sentence. A procedure
// step, or a sentence that starts with an approved verb, counts as an
// instruction. The limits come from Env.Opts.
type SentenceLength struct{}

// ID returns the rule identifier.
func (SentenceLength) ID() string { return "sentence-length" }

// Section returns the ASD-STE100 section the rule maps to.
func (SentenceLength) Section() string { return "4" }

// Description states what the rule checks.
func (SentenceLength) Description() string {
	return "Keep sentences short: 20 words for an instruction, 25 for a descriptive sentence."
}

// Check examines every sentence in the document.
func (r SentenceLength) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		limit := env.Opts.DescriptiveWords
		kind := "descriptive"
		if s.Step || (env.Dict != nil && len(s.Words) > 0 && env.Dict.IsVerb(s.Words[0].Text)) {
			limit = env.Opts.InstructionWords
			kind = "instruction"
		}
		if len(s.Words) > limit {
			diags = append(diags, ste.Diagnostic{
				Rule:     r.ID(),
				Severity: ste.SeverityError,
				Message: fmt.Sprintf("%s sentence has %d words; the limit is %d",
					kind, len(s.Words), limit),
				Suggestion: "split the sentence into shorter sentences",
				Line:       s.Line,
				Column:     s.Column,
				Length:     len([]rune(s.Text)),
			})
		}
	}
	return diags
}
