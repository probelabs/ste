package main

// Property-based tests for the pure CLI helpers. Oracles recompute the
// expected result with an independent loop over the inputs, never sharing
// the implementation's algorithm.

import (
	"math/rand"
	"testing"

	"github.com/probelabs/ste"
	"github.com/probelabs/ste/internal/rules"
)

// Verifies: SW-REQ-022
// reqproof:proptest TestPropertyFilterAndOverrides
func TestPropertyFilterAndOverrides(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	catalog := rules.Catalog()
	severities := []string{"error", "warning", "info", "bogus"}
	for i := 0; i < 500; i++ {
		// Random disabled set drawn from real rule ids.
		disabled := map[string]bool{}
		for _, rule := range catalog {
			if r.Intn(3) == 0 {
				disabled[rule.ID()] = true
			}
		}
		got := filterRules(append([]ste.Rule(nil), catalog...), disabled)
		// Oracle: independent filter into a fresh slice, order preserved.
		var want []ste.Rule
		for _, rule := range catalog {
			if !disabled[rule.ID()] {
				want = append(want, rule)
			}
		}
		if len(got) != len(want) {
			t.Fatalf("input %d: filterRules kept %d, oracle kept %d", i, len(got), len(want))
		}
		for j := range want {
			if got[j].ID() != want[j].ID() {
				t.Fatalf("input %d: position %d = %s, oracle says %s", i, j, got[j].ID(), want[j].ID())
			}
		}

		// Random diagnostics and overrides.
		var diags []ste.Diagnostic
		for n := 0; n < r.Intn(8); n++ {
			diags = append(diags, ste.Diagnostic{
				Rule:     catalog[r.Intn(len(catalog))].ID(),
				Severity: ste.Severity(r.Intn(3)),
				Message:  "m",
			})
		}
		overrides := map[string]string{}
		for _, rule := range catalog {
			if r.Intn(4) == 0 {
				overrides[rule.ID()] = severities[r.Intn(len(severities))]
			}
		}
		original := append([]ste.Diagnostic(nil), diags...)
		got2 := applySeverityOverrides(diags, overrides)
		// Oracle: recompute each severity from the original slice.
		for j, d := range got2 {
			want := original[j].Severity
			if sev, ok := overrides[d.Rule]; ok {
				if parsed, ok := ste.SeverityFromString(sev); ok {
					want = parsed
				}
			}
			if d.Severity != want {
				t.Fatalf("input %d: diag %d severity = %v, oracle says %v", i, j, d.Severity, want)
			}
		}
	}
}
