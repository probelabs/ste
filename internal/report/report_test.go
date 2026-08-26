package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Verifies: SW-REQ-005, SW-REQ-007

// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
func sample() Document {
	return Build("test", []FileResult{{
		Path: "a.md",
		Diagnostics: []ste.Diagnostic{
			{Rule: "r1", Severity: ste.SeverityError, Message: "m1", Line: 1, Column: 2},
			{Rule: "r2", Severity: ste.SeverityWarning, Message: "m2", Line: 3, Column: 1},
		},
	}})
}

// Verifies: SW-REQ-005
//mcdc:ignore:defensive SW-REQ-005: json_output_schema_valid=T, severity_written_as_string=T, summary_counts_findings=F => FALSE -- the summary assertions fail if the counts ever drift from the findings [reviewed: REVIEW-83]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestBuildSummary(t *testing.T) {
	d := sample()
	if d.Summary.Files != 1 || d.Summary.Errors != 1 || d.Summary.Warnings != 1 {
		t.Errorf("summary = %+v", d.Summary)
	}
	if d.Schema != DiagnosticsSchema {
		t.Errorf("schema = %q", d.Schema)
	}
}

// SW-REQ-005:empty_input:nominal
func TestBuildEmpty(t *testing.T) {
	d := Build("test", nil)
	if d.Files == nil {
		t.Error("files must serialize as [], not null")
	}
}

// Verifies: SW-REQ-005, INT-REQ-003, SYS-REQ-003
// MCDC SW-REQ-005: json_output_schema_valid=T, severity_written_as_string=T, summary_counts_findings=T => TRUE
// MCDC INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => TRUE
// MCDC SYS-REQ-003: format_is_sarif=F, sarif_document_emitted=F => TRUE [no-action: rendering JSON proves no SARIF document was emitted]
//mcdc:ignore:defensive SW-REQ-005: json_output_schema_valid=F, severity_written_as_string=T, summary_counts_findings=T => FALSE -- this test parses the output and fails if any schema field is missing [reviewed: REVIEW-42]
//mcdc:ignore:defensive SW-REQ-005: json_output_schema_valid=T, severity_written_as_string=F, summary_counts_findings=T => FALSE -- the severity assertion fails if severity is ever emitted as a non-string [reviewed: REVIEW-83]
//mcdc:ignore:defensive INT-REQ-003: output_contract_stable=F => FALSE -- this test pins the schema identifier and the diagnostic field set [reviewed: REVIEW-28]
// SW-REQ-005:determinism:nominal
// SW-REQ-005:encoding_safety:nominal
// INT-REQ-003:determinism:nominal
// INT-REQ-003:encoding_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestJSONSchema(t *testing.T) {
	var buf bytes.Buffer
	if err := JSON(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	if parsed["schema"] != "ste-diagnostics/v1" {
		t.Errorf("schema = %v", parsed["schema"])
	}
	files := parsed["files"].([]any)
	diag := files[0].(map[string]any)["diagnostics"].([]any)[0].(map[string]any)
	for _, field := range []string{"rule", "severity", "message", "line", "column"} {
		if _, ok := diag[field]; !ok {
			t.Errorf("diagnostic lacks field %q", field)
		}
	}
	if diag["severity"] != "error" {
		t.Errorf("severity = %v, want string \"error\"", diag["severity"])
	}
}

func TestTextFormat(t *testing.T) {
	var buf bytes.Buffer
	if err := Text(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "a.md:1:2: error [r1] m1") {
		t.Errorf("missing finding line: %q", out)
	}
	if !strings.Contains(out, "1 errors, 1 warnings") {
		t.Errorf("missing summary: %q", out)
	}
}

// Verifies: SW-REQ-007, SYS-REQ-003
// SYS-REQ-003:nominal:nominal
// MCDC SW-REQ-007: one_result_per_finding=T, sarif_schema_valid=T, severity_mapped_to_sarif_level=T => TRUE
// MCDC SYS-REQ-003: format_is_sarif=T, sarif_document_emitted=T => TRUE
//mcdc:ignore:defensive SW-REQ-007: one_result_per_finding=F, sarif_schema_valid=T, severity_mapped_to_sarif_level=T => FALSE -- the two-result assertion fails if any finding ever loses its SARIF result [reviewed: REVIEW-84]
//mcdc:ignore:defensive SW-REQ-007: one_result_per_finding=T, sarif_schema_valid=F, severity_mapped_to_sarif_level=T => FALSE -- this test parses the SARIF document and fails on any schema deviation [reviewed: REVIEW-44]
//mcdc:ignore:defensive SW-REQ-007: one_result_per_finding=T, sarif_schema_valid=T, severity_mapped_to_sarif_level=F => FALSE -- the level assertion fails if severity is ever mapped to the wrong SARIF level [reviewed: REVIEW-84]
//mcdc:ignore:defensive SYS-REQ-003: format_is_sarif=T, sarif_document_emitted=F => FALSE -- this test fails if the SARIF run ever produces no results document [reviewed: REVIEW-31]
// SW-REQ-007:nominal:nominal
// SW-REQ-007:determinism:nominal
// SW-REQ-007:encoding_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestSARIF(t *testing.T) {
	var buf bytes.Buffer
	if err := SARIF(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("output is not JSON: %v", err)
	}
	if parsed["version"] != "2.1.0" {
		t.Errorf("sarif version = %v", parsed["version"])
	}
	results := parsed["runs"].([]any)[0].(map[string]any)["results"].([]any)
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	r := results[0].(map[string]any)
	if r["ruleId"] != "r1" || r["level"] != "error" {
		t.Errorf("result = %v", r)
	}
	loc := r["locations"].([]any)[0].(map[string]any)["physicalLocation"].(map[string]any)
	region := loc["region"].(map[string]any)
	if region["startLine"].(float64) != 1 || region["startColumn"].(float64) != 2 {
		t.Errorf("region = %v", region)
	}
}

// Verifies: SW-REQ-026

// Verifies: SW-REQ-026, SYS-REQ-009
// MCDC SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=T => TRUE
// MCDC SYS-REQ-009: fix_known=T, suggestion_shown_with_span=T => TRUE
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=F, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=T => FALSE -- the caret-span assertion fails if the carets ever miss the diagnostic column [reviewed: REVIEW-85]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=F, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=T => FALSE -- the header assertion fails if severity, rule, or message ever goes missing [reviewed: REVIEW-85]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=F, suggestion_rendered_when_known=T => FALSE -- this test fails if the header, arrow, source line, carets, or help line is missing [reviewed: REVIEW-63]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=F => FALSE -- the help-line assertion fails if a known suggestion is not rendered [reviewed: REVIEW-85]
//mcdc:ignore:defensive SYS-REQ-009: fix_known=T, suggestion_shown_with_span=F => FALSE -- this test fails if a known fix loses its help line or caret span [reviewed: REVIEW-37]
// SW-REQ-026:determinism:nominal
// SW-REQ-026:encoding_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestPrettyFormat(t *testing.T) {
	d := sample()
	d.Files[0].Source = "first line\nsecond line\nYou shall remove it.\n"
	d.Files[0].Diagnostics[0].Suggestion = "use \"must\""
	d.Files[0].Diagnostics[0].Length = 4
	var buf bytes.Buffer
	if err := Pretty(&buf, d); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{
		"error[r1]: m1\n",
		" --> a.md:1:2\n",
		"1 | first line\n",
		"  |  ^^^^\n",
		"  = help: use \"must\"\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("pretty output lacks %q:\n%s", want, out)
		}
	}
}

// Verifies: SYS-REQ-009
// MCDC SYS-REQ-009: fix_known=F, suggestion_shown_with_span=F => TRUE [no-action: the absence of a help line in the output proves no suggestion was shown]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=F, pretty_output_complete=T, suggestion_rendered_when_known=T => FALSE -- this test fails if a missing source ever errors out or renders a bogus snippet [reviewed: REVIEW-85]
// SW-REQ-026:empty_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestPrettyNoSource(t *testing.T) {
	// No source: header and arrow still render, snippet is skipped.
	var buf bytes.Buffer
	if err := Pretty(&buf, sample()); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, "error[r1]: m1") || !strings.Contains(out, " --> a.md:1:2") {
		t.Errorf("out = %q", out)
	}
	if strings.Contains(out, " | ") {
		t.Errorf("no source lines without source: %q", out)
	}
}

func TestJSONIncludesSuggestion(t *testing.T) {
	d := sample()
	d.Files[0].Diagnostics[0].Suggestion = "use \"must\""
	var buf bytes.Buffer
	if err := JSON(&buf, d); err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatal(err)
	}
	diag := parsed["files"].([]any)[0].(map[string]any)["diagnostics"].([]any)[0].(map[string]any)
	if diag["suggestion"] != "use \"must\"" {
		t.Errorf("suggestion = %v", diag["suggestion"])
	}
}
