package markup

import (
	"strings"
	"testing"
)

// Verifies: SW-REQ-011, SYS-REQ-006

// Verifies: SYS-REQ-006
// MCDC SYS-REQ-006: markup_excluded_from_text=T, markup_token_present=T => TRUE
//mcdc:ignore:defensive SYS-REQ-006: markup_excluded_from_text=F, markup_token_present=T => FALSE -- this test fails if fenced code survives into the checked text [reviewed: REVIEW-34]
// SW-REQ-011:determinism:nominal
// SW-REQ-011:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestCleanCodeFence(t *testing.T) {
	src := "Real sentence.\n```go\nvar x = 1\n```\nAnother sentence."
	out := Clean(src)
	if strings.Contains(out.Text, "var x") {
		t.Error("fenced code must be blanked")
	}
	if !strings.Contains(out.Text, "Real sentence.") || !strings.Contains(out.Text, "Another sentence.") {
		t.Error("prose must survive")
	}
	// Positions must not move: lines stay aligned.
	if len(strings.Split(out.Text, "\n")) != len(strings.Split(src, "\n")) {
		t.Error("line count changed")
	}
}

func TestCleanInlineCode(t *testing.T) {
	src := "Run `go test` now."
	out := Clean(src)
	if strings.Contains(out.Text, "go test") {
		t.Error("inline code must be blanked")
	}
	// Column preservation: "now" must sit at its original column.
	if strings.Index(out.Text, "now") != strings.Index(src, "now") {
		t.Error("columns moved")
	}
}

// MCDC SW-REQ-011: list_item_present=T, list_marker_blanked=T, sentence_marked_as_step=T => TRUE
// Verifies: SW-REQ-011
// MCDC SW-REQ-011: list_item_present=F, list_marker_blanked=F, sentence_marked_as_step=F => TRUE [no-action: the StepLines check on line 3 proves the plain line was not marked]
//mcdc:ignore:defensive SW-REQ-011: list_item_present=T, list_marker_blanked=F, sentence_marked_as_step=F => FALSE -- the StepLines and marker-blanking assertions fail if a list item is neither marked as a step nor blanked [reviewed: REVIEW-82]
//mcdc:ignore:defensive SW-REQ-011: list_item_present=T, list_marker_blanked=F, sentence_marked_as_step=T => FALSE -- the marker-blanking assertion fails if a step line ever keeps its list marker [reviewed: REVIEW-82]
//mcdc:ignore:defensive SW-REQ-011: list_item_present=T, list_marker_blanked=T, sentence_marked_as_step=F => FALSE -- the StepLines assertions fail if a list item is not marked as a step [reviewed: REVIEW-48]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestCleanListSteps(t *testing.T) {
	src := "- Remove the valve.\n1. Close the switch.\nPlain line."
	out := Clean(src)
	if !out.StepLines[1] || !out.StepLines[2] {
		t.Errorf("step lines = %v", out.StepLines)
	}
	if out.StepLines[3] {
		t.Error("plain line must not be a step")
	}
	if strings.Contains(strings.Split(out.Text, "\n")[0], "-") {
		t.Error("list marker must be blanked")
	}
}

func TestCleanHeadingAndLinks(t *testing.T) {
	src := "## Heading\nSee [the guide](https://example.com) now."
	out := Clean(src)
	if strings.Contains(out.Text, "##") || strings.Contains(out.Text, "](http") {
		t.Error("markup must be blanked")
	}
	if !strings.Contains(out.Text, "the guide") {
		t.Error("link text must survive")
	}
}

func TestCleanHTMLComment(t *testing.T) {
	out := Clean("Keep this. <!-- drop this --> Done.")
	if strings.Contains(out.Text, "drop this") {
		t.Error("HTML comment must be blanked")
	}
}

// Verifies: SYS-REQ-006
// MCDC SYS-REQ-006: markup_excluded_from_text=F, markup_token_present=F => TRUE [no-action: the unchanged-text assertion proves nothing was blanked]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestCleanPlainText(t *testing.T) {
	src := "Plain prose without markup."
	out := Clean(src)
	if out.Text != src {
		t.Errorf("plain text changed: %q", out.Text)
	}
	if len(out.StepLines) != 0 {
		t.Errorf("no step lines expected: %v", out.StepLines)
	}
}
