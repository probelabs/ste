package report

import (
	"errors"
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Edge vectors for code-level MC/DC: span clamping, out-of-range lines,
// failing writers, SARIF ordering, and the empty-results array.

type failWriter struct{ allow int }

func (f *failWriter) Write(p []byte) (int, error) {
	if f.allow <= 0 {
		return 0, errors.New("write failed")
	}
	f.allow--
	return len(p), nil
}

func prettySpan(t *testing.T, diag ste.Diagnostic) string {
	t.Helper()
	d := Build("test", []FileResult{{
		Path:        "a.md",
		Source:      "short line\n",
		Diagnostics: []ste.Diagnostic{diag},
	}})
	var buf strings.Builder
	if err := Pretty(&buf, d); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestPrettySpanClamping(t *testing.T) {
	base := ste.Diagnostic{Rule: "r", Severity: ste.SeverityError, Message: "m", Line: 1}
	for name, diag := range map[string]ste.Diagnostic{
		"zero-column":  {Rule: "r", Severity: ste.SeverityError, Message: "m", Line: 1, Column: 0, Length: 2},
		"far-column":   {Rule: "r", Severity: ste.SeverityError, Message: "m", Line: 1, Column: 99, Length: 2},
		"zero-length":  {Rule: "r", Severity: ste.SeverityError, Message: "m", Line: 1, Column: 3, Length: 0},
		"overrun-span": {Rule: "r", Severity: ste.SeverityError, Message: "m", Line: 1, Column: 8, Length: 99},
	} {
		out := prettySpan(t, diag)
		if !strings.Contains(out, "^") {
			t.Errorf("%s: no carets in %q", name, out)
		}
	}
	// A span clamped to the end of the line still draws exactly one caret.
	out := prettySpan(t, ste.Diagnostic{Rule: "r", Severity: ste.SeverityError, Message: "m", Line: 1, Column: 11, Length: 9})
	if !strings.Contains(out, " ^\n") {
		t.Errorf("end-of-line span must clamp to one caret: %q", out)
	}
	_ = base
}

func TestPrettyOutOfRangeLine(t *testing.T) {
	for _, line := range []int{0, 42} {
		out := prettySpan(t, ste.Diagnostic{Rule: "r", Severity: ste.SeverityWarning, Message: "m", Line: line, Column: 1, Suggestion: "fix it"})
		if strings.Contains(out, " | ") {
			t.Errorf("line %d: no source snippet expected: %q", line, out)
		}
		if !strings.Contains(out, "= help: fix it") {
			t.Errorf("line %d: help line must still render: %q", line, out)
		}
	}
}

func TestPrettyWriteFailure(t *testing.T) {
	d := sample()
	if err := Pretty(&failWriter{}, d); err == nil {
		t.Error("want error from a failing writer inside prettyOne")
	}
	if err := Pretty(&failWriter{}, Build("test", nil)); err == nil {
		t.Error("want error from a failing writer on the summary line")
	}
}

func TestTextWriteFailure(t *testing.T) {
	if err := Text(&failWriter{}, sample()); err == nil {
		t.Error("want error from a failing writer")
	}
}

// SW-REQ-007:empty_input:nominal
func TestSARIFOrderingAndEmpty(t *testing.T) {
	d := Build("test", []FileResult{{
		Path: "a.md",
		Diagnostics: []ste.Diagnostic{
			{Rule: "b", Severity: ste.SeverityInfo, Message: "m3", Line: 2, Column: 1},
			{Rule: "b", Severity: ste.SeverityWarning, Message: "m2", Line: 1, Column: 5},
			{Rule: "a", Severity: ste.SeverityError, Message: "m1", Line: 1, Column: 5},
		},
	}})
	var buf strings.Builder
	if err := SARIF(&buf, d); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if !strings.Contains(out, `"level": "note"`) {
		t.Errorf("info severity must map to note: %s", out)
	}
	if strings.Index(out, "m1") > strings.Index(out, "m2") || strings.Index(out, "m2") > strings.Index(out, "m3") {
		t.Errorf("results not sorted by line then rule: %s", out)
	}

	buf.Reset()
	if err := SARIF(&buf, Build("test", nil)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"results": []`) {
		t.Errorf("empty run must serialize results as []: %s", buf.String())
	}
}

// A writer that fails on the Nth write drives every intermediate error
// branch inside prettyOne.
func TestPrettyPartialWriteFailure(t *testing.T) {
	d := Build("test", []FileResult{{
		Path:        "a.md",
		Source:      "short line\n",
		Diagnostics: []ste.Diagnostic{{Rule: "r", Severity: ste.SeverityError, Message: "m", Line: 1, Column: 2, Length: 2, Suggestion: "fix"}},
	}})
	for failAt := 0; failAt < 7; failAt++ {
		if err := Pretty(&failWriter{allow: failAt}, d); err == nil {
			t.Errorf("allow=%d: want error", failAt)
		}
	}
}

func TestSARIFOrderingSortedInput(t *testing.T) {
	d := Build("test", []FileResult{{
		Path: "a.md",
		Diagnostics: []ste.Diagnostic{
			{Rule: "a", Severity: ste.SeverityError, Message: "m1", Line: 1, Column: 5},
			{Rule: "b", Severity: ste.SeverityWarning, Message: "m2", Line: 1, Column: 5},
			{Rule: "b", Severity: ste.SeverityInfo, Message: "m3", Line: 2, Column: 1},
		},
	}})
	var buf strings.Builder
	if err := SARIF(&buf, d); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	if strings.Index(out, "m1") > strings.Index(out, "m2") || strings.Index(out, "m2") > strings.Index(out, "m3") {
		t.Errorf("sorted input must stay sorted: %s", out)
	}
}
