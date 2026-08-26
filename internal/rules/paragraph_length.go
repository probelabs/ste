package rules

import (
	"fmt"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-021

// ParagraphLength flags a descriptive paragraph with more sentences than
// Env.Opts.ParagraphSentences (ASD-STE100: 10). Procedure steps are exempt.
type ParagraphLength struct{}

// ID returns the rule identifier.
func (ParagraphLength) ID() string { return "paragraph-length" }

// Section returns the ASD-STE100 section the rule maps to.
func (ParagraphLength) Section() string { return "6" }

// Description states what the rule checks.
func (ParagraphLength) Description() string {
	return "Keep a descriptive paragraph to 10 sentences or fewer."
}

// Check counts the sentences of each paragraph.
func (r ParagraphLength) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	counts := map[int]int{}
	first := map[int]ste.Sentence{}
	for _, s := range d.Sentences {
		if s.Step {
			continue
		}
		counts[s.Paragraph]++
		if _, ok := first[s.Paragraph]; !ok {
			first[s.Paragraph] = s
		}
	}
	var diags []ste.Diagnostic
	for p, n := range counts {
		if n > env.Opts.ParagraphSentences {
			s := first[p]
			diags = append(diags, ste.Diagnostic{
				Rule:     r.ID(),
				Severity: ste.SeverityWarning,
				Message: fmt.Sprintf("paragraph %d has %d sentences; the limit is %d",
					p, n, env.Opts.ParagraphSentences),
				Suggestion: "split the paragraph",
				Line:       s.Line, Column: s.Column,
			})
		}
	}
	return diags
}
