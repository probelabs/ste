package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Acceptance tests: each witnesses one stakeholder acceptance criterion
// end to end through the built CLI or the public library API.

// writeText creates a temp file with the given content.
func writeText(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "input.md")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Verifies: STK-REQ-001:AC-001:acceptance
// STK-REQ-001:nominal:nominal
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceWriterFindsViolations(t *testing.T) {
	bin := buildCLI(t)
	file := writeText(t, "You shall remove the valve.\n")
	stdout, _, code := run(t, bin, "", "check", "--sample-dictionary", file)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(stdout, "approved-words") || !strings.Contains(stdout, "--> ") || !strings.Contains(stdout, "^^^^^") {
		t.Errorf("finding must carry rule id, arrow, and carets: %q", stdout)
	}
}

// Verifies: STK-REQ-001:AC-002:acceptance
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceWriterFixesAndRechecks(t *testing.T) {
	bin := buildCLI(t)
	file := writeText(t, "You shall remove the valve.\n")
	if _, _, code := run(t, bin, "", "check", "--sample-dictionary", file); code != 1 {
		t.Fatalf("before fix: exit = %d, want 1", code)
	}
	if err := os.WriteFile(file, []byte("You must remove the valve.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, code := run(t, bin, "", "check", "--sample-dictionary", file); code != 0 {
		t.Fatalf("after fix: exit = %d, want 0", code)
	}
}

// Verifies: INT-REQ-003
// INT-REQ-003:integration:integration
// STK-REQ-002:nominal:nominal
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=F, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => FALSE -- diagnostics are sorted by construction before serialization, so no reachable build emits them unsorted [reviewed: REVIEW-94]
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceAgentReadsJSON(t *testing.T) {
	bin := buildCLI(t)
	file := writeText(t, "You shall remove the valve.\n")
	stdout, _, _ := run(t, bin, "", "check", "--sample-dictionary", "--format", "json", file)
	var doc struct {
		Schema string `json:"schema"`
		Files  []struct {
			Diagnostics []struct {
				Rule   string `json:"rule"`
				Line   int    `json:"line"`
				Column int    `json:"column"`
			} `json:"diagnostics"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("an agent must parse this without prose: %v", err)
	}
	if doc.Schema != "ste-diagnostics/v1" || len(doc.Files) != 1 || len(doc.Files[0].Diagnostics) == 0 {
		t.Errorf("unexpected document: %+v", doc)
	}
}

// Verifies: INT-REQ-003
// INT-REQ-003:integration:integration
// STK-REQ-002:error_handling:negative
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=F, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => FALSE -- this test fails if the 0/1/2 exit-code convention is ever broken [reviewed: REVIEW-94]
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceAgentUsesExitCode(t *testing.T) {
	bin := buildCLI(t)
	clean := writeText(t, "You must remove the valve.\n")
	dirty := writeText(t, "You shall remove the valve.\n")
	if _, _, code := run(t, bin, "", "check", "--sample-dictionary", clean); code != 0 {
		t.Errorf("clean exit = %d, want 0", code)
	}
	if _, _, code := run(t, bin, "", "check", "--sample-dictionary", dirty); code != 1 {
		t.Errorf("dirty exit = %d, want 1", code)
	}
	if _, _, code := run(t, bin, "", "check", "no-such-file.md"); code != 2 {
		t.Errorf("error exit = %d, want 2", code)
	}
}

// Verifies: STK-REQ-003:AC-001:acceptance
// STK-REQ-003:error_handling:negative
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceCIGatesBuild(t *testing.T) {
	bin := buildCLI(t)
	dirty := writeText(t, "You shall remove the valve.\n")
	cmd := exec.Command(bin, "check", "--sample-dictionary", dirty)
	if err := cmd.Run(); err == nil {
		t.Error("a CI job must fail when violations exist")
	}
}

// Verifies: STK-REQ-003:AC-002:acceptance
// STK-REQ-003:error_handling:nominal
// STK-REQ-003:nominal:nominal
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceCIArchivesSARIF(t *testing.T) {
	bin := buildCLI(t)
	dirty := writeText(t, "You shall remove the valve.\n")
	stdout, _, _ := run(t, bin, "", "check", "--sample-dictionary", "--format", "sarif", dirty)
	var log struct {
		Version string `json:"version"`
		Runs    []struct {
			Results []struct {
				RuleID string `json:"ruleId"`
			} `json:"results"`
		} `json:"runs"`
	}
	if err := json.Unmarshal([]byte(stdout), &log); err != nil {
		t.Fatalf("SARIF artifact must parse: %v", err)
	}
	if log.Version != "2.1.0" || len(log.Runs) != 1 || len(log.Runs[0].Results) == 0 {
		t.Errorf("unexpected SARIF: %+v", log)
	}
}

// Verifies: STK-REQ-001, STK-REQ-002
// STK-REQ-001:malformed_input:negative
// STK-REQ-002:malformed_input:negative
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceMalformedInput(t *testing.T) {
	bin := buildCLI(t)
	// Invalid UTF-8 and control bytes: the CLI must terminate with a
	// defined exit code (0, 1, or 2), never crash or hang.
	_, _, code := run(t, bin, "\xff\xfe garbage \x00\x01\n", "check", "-", "--sample-dictionary")
	if code < 0 || code > 2 {
		t.Errorf("malformed input exit = %d, want a defined code 0..2", code)
	}
}

// Verifies: STK-REQ-002:AC-001:acceptance
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceSTKAgentReadsJSONOnly(t *testing.T) {
	// Pure acceptance witness: an agent consumes check output as JSON and
	// never reads prose. No derived requirement is verified here.
	bin := buildCLI(t)
	file := writeText(t, "You shall remove the valve.\n")
	stdout, _, code := run(t, bin, "", "check", "--sample-dictionary", "--format", "json", file)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	var doc struct {
		Schema string `json:"schema"`
		Files  []struct {
			Diagnostics []struct {
				Rule string `json:"rule"`
			} `json:"diagnostics"`
		} `json:"files"`
	}
	if err := json.Unmarshal([]byte(stdout), &doc); err != nil {
		t.Fatalf("an agent must parse this output as JSON: %v", err)
	}
	if doc.Schema != "ste-diagnostics/v1" || len(doc.Files) != 1 || len(doc.Files[0].Diagnostics) == 0 {
		t.Errorf("unexpected document: %+v", doc)
	}
}

// Verifies: STK-REQ-002:AC-002:acceptance
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
func TestAcceptanceSTKAgentDecidesByExitCode(t *testing.T) {
	// Pure acceptance witness: pass or fail comes from the exit code alone.
	bin := buildCLI(t)
	clean := writeText(t, "You must remove the valve.\n")
	dirty := writeText(t, "You shall remove the valve.\n")
	if _, _, code := run(t, bin, "", "check", "--sample-dictionary", clean); code != 0 {
		t.Errorf("clean exit = %d, want 0", code)
	}
	if _, _, code := run(t, bin, "", "check", "--sample-dictionary", dirty); code != 1 {
		t.Errorf("dirty exit = %d, want 1", code)
	}
}
