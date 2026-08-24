package rules

import (
	"fmt"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-002

const (
	// MaxInstructionWords is the ASD-STE100 limit for an instruction sentence.
	MaxInstructionWords = 20
	// MaxDescriptiveWords is the ASD-STE100 limit for a descriptive sentence.
	MaxDescriptiveWords = 25
)

// SentenceLength flags sentences that exceed the ASD-STE100 word limits: 20
// words for an instruction, 25 words for a descriptive sentence. A sentence
// that starts with an approved verb counts as an instruction.
type SentenceLength struct{}

// ID returns the rule identifier.
func (SentenceLength) ID() string { return "sentence-length" }

// Description states what the rule checks.
func (SentenceLength) Description() string {
	return "Keep sentences short: 20 words for an instruction, 25 for a descriptive sentence."
}

// Check examines every sentence in the document.
func (SentenceLength) Check(d *ste.Document, dict *ste.Dictionary) []ste.Diagnostic {
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		limit := MaxDescriptiveWords
		kind := "descriptive"
		if dict != nil && len(s.Words) > 0 && dict.IsVerb(s.Words[0]) {
			limit = MaxInstructionWords
			kind = "instruction"
		}
		if len(s.Words) > limit {
			diags = append(diags, ste.Diagnostic{
				Rule:     SentenceLength{}.ID(),
				Severity: ste.SeverityError,
				Message: fmt.Sprintf("%s sentence has %d words; the limit is %d",
					kind, len(s.Words), limit),
				Line:   s.Line,
				Column: s.Column,
			})
		}
	}
	return diags
}
