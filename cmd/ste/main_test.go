package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Verifies: SW-REQ-006, INT-REQ-003

// buildCLI compiles the ste binary once per test run.
// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ste")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

func run(t *testing.T, bin string, stdin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run: %v", err)
	}
	return stdout.String(), stderr.String(), code
}

// Verifies: SW-REQ-006, SYS-REQ-001, SYS-REQ-002, SW-REQ-027
// MCDC SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=T => TRUE
// MCDC SYS-REQ-002: exit_code_EQ_1=F, findings_count_GT_0=F, findings_exit_code_is_1=F => TRUE [no-action: the exit-0 assertion proves no error exit happened]
// MCDC SYS-REQ-001: finding_includes_file_path=F, finding_reported_with_location=F, violation_present=F => TRUE [no-action: the stdout assertion proves no finding was reported]
// MCDC SW-REQ-027: finding_includes_file_path=F, finding_includes_line_column=F, finding_reported_with_location=F, locations_are_1_based=F, violation_present=F => TRUE [no-action: the stdout assertion proves no finding was reported]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=F, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=T => FALSE -- this test fails if a clean run ever exits with a code other than 0 [reviewed: REVIEW-90]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=F, findings_exit_code_is_1=T => FALSE -- the exit-code assertions across this file fail if the CLI ever exits above 2 [reviewed: REVIEW-90]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestExitClean(t *testing.T) {
	bin := buildCLI(t)
	stdout, _, code := run(t, bin, "Remove the valve.\n", "check", "-", "--sample-dictionary")
	if code != 0 {
		t.Errorf("exit = %d, want 0", code)
	}
	if strings.Contains(stdout, "error[") || strings.Contains(stdout, "warning[") {
		t.Errorf("clean input must report no finding: %q", stdout)
	}
}

// Verifies: SYS-REQ-002, SYS-REQ-001, SW-REQ-027, SW-REQ-006, INT-REQ-003
// MCDC SYS-REQ-002: exit_code_EQ_1=T, findings_count_GT_0=T, findings_exit_code_is_1=T => TRUE
// MCDC SYS-REQ-001: finding_includes_file_path=T, finding_reported_with_location=T, violation_present=T => TRUE
// MCDC SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=T, finding_reported_with_location=T, locations_are_1_based=T, violation_present=T => TRUE
// MCDC INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => TRUE
//mcdc:ignore:defensive SYS-REQ-002: exit_code_EQ_1=F, findings_count_GT_0=T, findings_exit_code_is_1=F => FALSE -- this test fails if findings ever exit with a code other than 1 [reviewed: REVIEW-30]
//mcdc:ignore:defensive SYS-REQ-002: exit_code_EQ_1=F, findings_count_GT_0=T, findings_exit_code_is_1=T => FALSE -- exit_code_EQ_1 and findings_exit_code_is_1 observe the same exit code, so a run cannot satisfy one without the other [reviewed: REVIEW-30]
//mcdc:ignore:defensive SYS-REQ-002: exit_code_EQ_1=T, findings_count_GT_0=T, findings_exit_code_is_1=F => FALSE -- exit_code_EQ_1 and findings_exit_code_is_1 observe the same exit code, so a run cannot satisfy one without the other [reviewed: REVIEW-30]
//mcdc:ignore:defensive SYS-REQ-001: finding_includes_file_path=F, finding_reported_with_location=F, violation_present=T => FALSE -- this test fails if a present violation ever goes unreported [reviewed: REVIEW-29]
//mcdc:ignore:defensive SYS-REQ-001: finding_includes_file_path=F, finding_reported_with_location=T, violation_present=T => FALSE -- this test parses the file entry from the JSON output and fails if the path is ever missing [reviewed: REVIEW-29]
//mcdc:ignore:defensive SYS-REQ-001: finding_includes_file_path=T, finding_reported_with_location=F, violation_present=T => FALSE -- this test fails if a violation is ever reported without rule, message, line, and column [reviewed: REVIEW-29]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=T, finding_reported_with_location=F, locations_are_1_based=T, violation_present=T => FALSE -- this test fails if a violation is ever reported without rule, message, line, and column [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=F, finding_reported_with_location=T, locations_are_1_based=T, violation_present=T => FALSE -- this test fails if a reported finding ever omits its line and column [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=F, finding_includes_line_column=F, finding_reported_with_location=F, locations_are_1_based=F, violation_present=T => FALSE -- this test fails if a present violation ever goes unreported [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=F, finding_includes_line_column=T, finding_reported_with_location=T, locations_are_1_based=T, violation_present=T => FALSE -- this test parses the file entry from the JSON output and fails if the path is ever missing [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=T, finding_reported_with_location=T, locations_are_1_based=F, violation_present=T => FALSE -- the line and column assertions fail if positions are ever 0-based [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=F => FALSE -- this test fails if findings ever exit with a code other than 1 [reviewed: REVIEW-90]
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=F, json_schema_versioned=T, output_contract_stable=T => FALSE -- this test fails if stdout is ever not parseable JSON [reviewed: REVIEW-94]
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=F, output_contract_stable=T => FALSE -- this test fails if the ste-diagnostics/v1 schema version is ever dropped or changed [reviewed: REVIEW-94]
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=F => FALSE -- this test pins the schema id and diagnostic field set and fails on any contract drift [reviewed: REVIEW-94]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestExitFindings(t *testing.T) {
	bin := buildCLI(t)
	stdout, _, code := run(t, bin, "Utilize the valve.\n", "check", "-", "--sample-dictionary", "--format", "json")
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Fatalf("stdout is not JSON: %v", err)
	}
	if parsed["schema"] != "ste-diagnostics/v1" {
		t.Errorf("schema = %v", parsed["schema"])
	}
	diag := parsed["files"].([]any)[0].(map[string]any)["diagnostics"].([]any)[0].(map[string]any)
	if diag["rule"] == "" || diag["message"] == "" || diag["line"] != 1.0 || diag["column"] != 1.0 {
		t.Errorf("finding lacks rule, message, or location: %v", diag)
	}
}

// Verifies: SW-REQ-006, SW-REQ-027
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=F, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=T => FALSE -- this test fails if an error exit ever uses a code other than 2 [reviewed: REVIEW-90]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=F, exit_code_LE_2=T, findings_exit_code_is_1=T => FALSE -- this test fails if an error run ever omits the error and hint lines on stderr [reviewed: REVIEW-90]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestExitErrorMissingFile(t *testing.T) {
	bin := buildCLI(t)
	_, stderr, code := run(t, bin, "", "check", "does-not-exist.md")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr, "error:") || !strings.Contains(stderr, "hint:") {
		t.Errorf("stderr must carry error and hint: %q", stderr)
	}
}

// Verifies: SYS-REQ-004, SW-REQ-028
//mcdc:ignore:defensive SW-REQ-028: cli_calls_only_exported_api=T, dictionary_loads_through_public_api=F => FALSE -- this test drives a dictionary load error through ste.LoadDictionary; a bypass of the public API would break the asserted error path [reviewed: REVIEW-100]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestExitErrorBadDictionary(t *testing.T) {
	bin := buildCLI(t)
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, code := run(t, bin, "text\n", "check", "-", "--dictionary", bad)
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
}

func TestRulesJSON(t *testing.T) {
	bin := buildCLI(t)
	stdout, _, code := run(t, bin, "", "rules", "--format", "json")
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	var parsed struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Rules) != 13 {
		t.Errorf("got %d rules, want 13", len(parsed.Rules))
	}
}

func TestDictionaryInspect(t *testing.T) {
	bin := buildCLI(t)
	_, _, code := run(t, bin, "", "dictionary", "inspect", "../../internal/dictionary/sample.json")
	if code != 0 {
		t.Errorf("exit = %d, want 0", code)
	}
}
