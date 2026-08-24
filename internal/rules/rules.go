// Package rules holds the catalog of deterministic ASD-STE100 checkers. Each
// rule examines a Document and emits Diagnostics.
package rules

import (
	"github.com/probelabs/ste"
)

// Implements: SYS-REQ-005, SW-REQ-008

// Catalog returns every rule of the default catalog in stable order. A new
// rule is added here and in its own file; the engine needs no change.
func Catalog() []ste.Rule {
	return []ste.Rule{
		SentenceLength{},
		ApprovedWords{},
		PassiveVoice{},
	}
}
