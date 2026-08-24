package markup

import (
	"strings"
	"testing"
)

// Verifies: SW-REQ-011, SYS-REQ-006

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
