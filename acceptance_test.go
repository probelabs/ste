package ste_test

// Acceptance tests for the library-level stakeholder criteria.

import (
	"strings"
	"testing"

	"github.com/probelabs/ste"
	"github.com/probelabs/ste/internal/rules"
)

// Verifies: STK-REQ-004:AC-001:acceptance
// reqproof:proptest:skip is itself a test harness, not a property-test subject
func TestAcceptanceEmbedInTenLines(t *testing.T) {
	dict, _ := ste.SampleDictionary()                       // 1
	env := &ste.Env{Dict: dict, Opts: ste.DefaultOptions()} // 2
	v := ste.NewValidator(env, rules.Catalog()...)          // 3
	doc := ste.Parse("You shall remove the valve.")         // 4
	diags := v.Validate(doc)                                // 5
	if len(diags) == 0 {                                    // 6
		t.Fatal("want findings") // 7
	} // 8
}

// Verifies: SYS-REQ-004, INT-REQ-001, SW-REQ-028, SW-REQ-029
// INT-REQ-001:integration:integration
// MCDC SYS-REQ-004: public_types_exported=T => TRUE
// MCDC INT-REQ-001: only_exported_api_used=T, root_pkg_free_of_cmd_imports=T => TRUE
// MCDC SW-REQ-028: cli_calls_only_exported_api=T, dictionary_loads_through_public_api=T => TRUE
// MCDC SW-REQ-029: root_free_of_cmd_imports=T, root_importable_standalone=T => TRUE
//mcdc:ignore:defensive SYS-REQ-004: public_types_exported=F => FALSE -- this external test package would stop compiling if a needed type were not exported [reviewed: REVIEW-32]
//mcdc:ignore:defensive INT-REQ-001: only_exported_api_used=F, root_pkg_free_of_cmd_imports=T => FALSE -- this package imports only the exported module API; an unexported dependency would fail compilation [reviewed: REVIEW-93]
//mcdc:ignore:defensive INT-REQ-001: only_exported_api_used=T, root_pkg_free_of_cmd_imports=F => FALSE -- a root->cmd import cycle would fail compilation, so this row is structurally unreachable [reviewed: REVIEW-93]
//mcdc:ignore:defensive SW-REQ-028: cli_calls_only_exported_api=F, dictionary_loads_through_public_api=T => FALSE -- an unexported-symbol dependency in cmd/ste would fail compilation [reviewed: REVIEW-100]
//mcdc:ignore:defensive SW-REQ-029: root_free_of_cmd_imports=F, root_importable_standalone=T => FALSE -- a root->cmd import cycle would fail compilation [reviewed: REVIEW-101]
//mcdc:ignore:defensive SW-REQ-029: root_free_of_cmd_imports=T, root_importable_standalone=F => FALSE -- this external test package imports the root package alone; a hidden cmd dependency would fail compilation [reviewed: REVIEW-101]
// Compile-time witness: the public API surface referenced here must not
// break within a major version. This file fails to compile if it does.
// INT-REQ-001:determinism:nominal
// SW-REQ-028:determinism:nominal
// SW-REQ-029:determinism:nominal
// SYS-REQ-004:nominal:nominal
// SYS-REQ-004:error_handling:nominal
// STK-REQ-004:nominal:nominal
// reqproof:proptest:skip is itself a test harness, not a property-test subject
func TestAcceptancePublicAPISurface(t *testing.T) {
	var _ *ste.Document = ste.Parse("x")
	var _ *ste.Document = ste.ParseMarkdown("x")
	var _ ste.Severity = ste.SeverityError
	var _ func(string) (*ste.Dictionary, error) = ste.LoadDictionary
	var _ func() (*ste.Dictionary, error) = ste.SampleDictionary
	var _ func() ste.Options = ste.DefaultOptions
	var diag ste.Diagnostic
	_ = diag.Suggestion
	var s ste.Sentence
	_ = s.Step
	var w ste.Word
	_, _ = w.Line, w.Column
}

// customRule proves a maintainer adds a rule in one type and one
// registration argument.
type customRule struct{ ran *bool }

func (c customRule) ID() string          { return "custom" }
func (c customRule) Section() string     { return "9" }
func (c customRule) Description() string { return "custom rule" }
func (c customRule) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	*c.ran = true
	return []ste.Diagnostic{{Rule: "custom", Severity: ste.SeverityInfo, Message: "m", Line: 1, Column: 1}}
}

// Verifies: STK-REQ-005:AC-001:acceptance
// Verifies: STK-REQ-005:AC-002:acceptance
// STK-REQ-005:nominal:nominal
// STK-REQ-005:totality:nominal
// reqproof:proptest:skip is itself a test harness, not a property-test subject
func TestAcceptanceCustomRuleNoEngineChange(t *testing.T) {
	var ran bool
	v := ste.NewValidator(&ste.Env{Opts: ste.DefaultOptions()}, customRule{ran: &ran})
	diags := v.Validate(ste.Parse("One."))
	if !ran || len(diags) != 1 || diags[0].Rule != "custom" {
		t.Fatalf("engine ran the new rule without modification: ran=%v diags=%v", ran, diags)
	}
}

// Verifies: STK-REQ-004:AC-002:acceptance
// reqproof:proptest:skip is itself a test harness, not a property-test subject
func TestAcceptanceSTKPublicAPIStable(t *testing.T) {
	// Pure acceptance witness: a downstream integrator compiles against the
	// public API surface. This external test package fails to build if any
	// referenced symbol breaks within a major version.
	var _ func(string) *ste.Document = ste.Parse
	var _ func(string) *ste.Document = ste.ParseMarkdown
	var _ func() (*ste.Dictionary, error) = ste.SampleDictionary
	var _ func() (*ste.Dictionary, error) = ste.FullDictionary
	var _ func(string) (*ste.Dictionary, error) = ste.LoadDictionary
	var _ func() ste.Options = ste.DefaultOptions
	var _ func(*ste.Env, ...ste.Rule) *ste.Validator = ste.NewValidator
}

// Verifies: SW-REQ-008, SW-REQ-003, SW-REQ-013, SW-REQ-020
// (calibration FP cluster 3: one finding per token per word-form rule family)
// The word-form rules (approved-words, approved-form, ing-form) describe one
// defect — a word outside its approved dictionary entry — from three angles.
// The engine keeps a single finding per token for the family; at equal
// severity the most specific rule wins.
// reqproof:proptest:skip example-based calibration regression witness
func TestAcceptanceOneWordFormFindingPerToken(t *testing.T) {
	dict, _ := ste.SampleDictionary()
	env := &ste.Env{Dict: dict, Opts: ste.DefaultOptions()}
	v := ste.NewValidator(env, rules.Catalog()...)
	diags := v.Validate(ste.Parse("The engine keeps ingesting events."))
	var found []ste.Diagnostic
	for _, d := range diags {
		if strings.Contains(d.Message, "ingesting") {
			found = append(found, d)
		}
	}
	if len(found) != 1 {
		t.Fatalf("got %d findings for the token ingesting, want 1: %v", len(found), diags)
	}
	if found[0].Rule != "approved-form" {
		t.Fatalf("kept finding rule = %q, want approved-form (names the base entry and its approved forms)", found[0].Rule)
	}
}
