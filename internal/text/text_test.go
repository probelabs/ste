package text

import "testing"

// Verifies: SW-REQ-001, SW-REQ-010

func TestSplitBasicSentences(t *testing.T) {
	s := Split("Remove the valve. Close the switch.", nil)
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2", len(s))
	}
	if s[0].Text != "Remove the valve." {
		t.Errorf("sentence 0 = %q", s[0].Text)
	}
	if s[1].Line != 1 || s[1].Column != 19 {
		t.Errorf("sentence 1 at %d:%d, want 1:19", s[1].Line, s[1].Column)
	}
}

func TestSplitWordPositions(t *testing.T) {
	s := Split("Remove the valve.\nOpen the valve.", nil)
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2", len(s))
	}
	w := s[1].Words[0]
	if w.Text != "Open" || w.Line != 2 || w.Column != 1 {
		t.Errorf("word = %q at %d:%d, want Open at 2:1", w.Text, w.Line, w.Column)
	}
	w = s[0].Words[2]
	if w.Text != "valve" || w.Line != 1 || w.Column != 12 {
		t.Errorf("word = %q at %d:%d, want valve at 1:12", w.Text, w.Line, w.Column)
	}
}

func TestSplitStepLines(t *testing.T) {
	s := Split("Remove the valve.", map[int]bool{1: true})
	if !s[0].Step {
		t.Error("sentence on a step line must be a step")
	}
}

func TestSplitParagraphs(t *testing.T) {
	s := Split("One.\n\nTwo. Three.", nil)
	if len(s) != 3 {
		t.Fatalf("got %d sentences, want 3", len(s))
	}
	if s[0].Paragraph != 1 || s[1].Paragraph != 2 || s[2].Paragraph != 2 {
		t.Errorf("paragraphs = %d,%d,%d, want 1,2,2",
			s[0].Paragraph, s[1].Paragraph, s[2].Paragraph)
	}
	if s[1].Line != 3 {
		t.Errorf("sentence 1 line = %d, want 3", s[1].Line)
	}
}

func TestSplitAbbreviationNoSplit(t *testing.T) {
	s := Split("Use e.g. a valve. Close it.", nil)
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2: %#v", len(s), s)
	}
}

func TestSplitNewlineInsideSentence(t *testing.T) {
	s := Split("one two\nthree four.", nil)
	if len(s) != 1 {
		t.Fatalf("got %d sentences, want 1", len(s))
	}
}

func TestSplitEmpty(t *testing.T) {
	if got := Split("", nil); len(got) != 0 {
		t.Fatalf("got %d sentences, want 0", len(got))
	}
	if got := Split("  \n\n  ", nil); len(got) != 0 {
		t.Fatalf("whitespace: got %d sentences, want 0", len(got))
	}
}
