package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Verifies: SW-REQ-005, SW-REQ-007

func sample() Document {
	return Build("test", []FileResult{{
		Path: "a.md",
		Diagnostics: []ste.Diagnostic{
			{Rule: "r1", Severity: ste.SeverityError, Message: "m1", Line: 1, Column: 2},
			{Rule: "r2", Severity: ste.SeverityWarning, Message: "m2", Line: 3, Column: 1},
		},
	}})
}

func TestBuildSummary(t *testing.T) {
	d := sample()
	if d.Summary.Files != 1 || d.Summary.Errors != 1 || d.Summary.Warnings != 1 {
		t.Errorf("summary = %+v", d.Summary)
	}
	if d.Schema != DiagnosticsSchema {
		t.Errorf("schema = %q", d.Schema)
	}
}

func TestBuildEmpty(t *testing.T) {
	d := Build("test", nil)
	if d.Files == nil {
		t.Error("files must serialize as [], not null")
	}
}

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
