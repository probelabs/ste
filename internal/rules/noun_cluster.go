package rules

import (
	"fmt"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-012

// NounCluster flags a cluster of more consecutive nouns than
// Env.Opts.NounClusterWords (ASD-STE100: 3). The rule uses dictionary parts
// of speech and suffix heuristics, so findings are warnings.
type NounCluster struct{}

// ID returns the rule identifier.
func (NounCluster) ID() string { return "noun-cluster" }

// Section returns the ASD-STE100 section the rule maps to.
func (NounCluster) Section() string { return "2" }

// Description states what the rule checks.
func (NounCluster) Description() string {
	return "Do not use a cluster of more than 3 nouns."
}

// Check examines every sentence for consecutive nouns.
func (r NounCluster) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		run := 0
		var runStart ste.Word
		flush := func(end ste.Word) {
			if run > env.Opts.NounClusterWords {
				diags = append(diags, ste.Diagnostic{
					Rule:     r.ID(),
					Severity: ste.SeverityWarning,
					Message: fmt.Sprintf("noun cluster of %d nouns starting at %q; the limit is %d",
						run, runStart.Text, env.Opts.NounClusterWords),
					Suggestion: "split the cluster: use a preposition or a hyphenated technical name",
					Line:       runStart.Line, Column: runStart.Column,
				})
			}
			run = 0
		}
		for _, w := range s.Words {
			if isNoun(env.Dict, w.Text) && !hasDigit(w.Text) {
				if run == 0 {
					runStart = w
				}
				run++
			} else {
				flush(w)
			}
		}
		if len(s.Words) > 0 {
			flush(s.Words[len(s.Words)-1])
		}
	}
	return diags
}
