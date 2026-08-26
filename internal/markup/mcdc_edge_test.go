package markup

import (
	"strings"
	"testing"
)

// Edge vectors for code-level MC/DC: tables, horizontal rules, blockquote
// markers, and image syntax.
func TestCleanTableAndRule(t *testing.T) {
	src := "| a | b |\n|---|---|\nProse line.\n---\nMore prose."
	out := Clean(src)
	lines := strings.Split(out.Text, "\n")
	if strings.TrimSpace(lines[0]) != "" || strings.TrimSpace(lines[1]) != "" {
		t.Error("table lines must be blanked")
	}
	if strings.TrimSpace(lines[3]) != "" {
		t.Error("horizontal rule must be blanked")
	}
	if lines[2] != "Prose line." || lines[4] != "More prose." {
		t.Errorf("prose must survive: %q", out.Text)
	}
}

func TestCleanBlockquoteAndImage(t *testing.T) {
	src := "> Quoted text.\nSee ![diagram](img.png) now."
	out := Clean(src)
	lines := strings.Split(out.Text, "\n")
	if strings.HasPrefix(lines[0], ">") {
		t.Error("blockquote marker must be blanked")
	}
	if !strings.Contains(lines[0], "Quoted text.") {
		t.Error("blockquote text must survive")
	}
	if strings.Contains(lines[1], "diagram") || strings.Contains(lines[1], "img.png") {
		t.Error("image syntax must be blanked entirely")
	}
	if !strings.Contains(lines[1], "now.") {
		t.Error("surrounding text must survive")
	}
}

// SW-REQ-011:empty_input:nominal
func TestCleanEmpty(t *testing.T) {
	out := Clean("")
	if strings.TrimSpace(out.Text) != "" || len(out.StepLines) != 0 {
		t.Errorf("empty input must produce empty output: %q %v", out.Text, out.StepLines)
	}
}

// SW-REQ-011:malformed_input:negative
func TestCleanUnterminatedFence(t *testing.T) {
	// An unterminated fence blanks to end of input: the lexer must not
	// crash or leak fence content into prose.
	out := Clean("```\nsecret code here.\n")
	if strings.Contains(out.Text, "secret") {
		t.Errorf("unterminated fence content must stay blanked: %q", out.Text)
	}
}
