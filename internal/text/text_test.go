package text

import "testing"

// Verifies: SW-REQ-001

func TestSplitBasicSentences(t *testing.T) {
	s := Split("Remove the valve. Close the switch.")
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2", len(s))
	}
	if s[0].Text != "Remove the valve." {
		t.Errorf("sentence 0 = %q", s[0].Text)
	}
	if s[1].Line != 1 {
		t.Errorf("sentence 1 line = %d, want 1", s[1].Line)
	}
}

func TestSplitAbbreviationNoSplit(t *testing.T) {
	// A period that closes a known abbreviation must not end the sentence.
	s := Split("Use e.g. a valve. Close it.")
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2: %#v", len(s), s)
	}
}

func TestSplitBlankLineEndsSentence(t *testing.T) {
	s := Split("First line\n\nSecond line")
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2", len(s))
	}
	if s[1].Line != 3 {
		t.Errorf("sentence 1 line = %d, want 3", s[1].Line)
	}
}

func TestSplitNewlineInsideSentence(t *testing.T) {
	s := Split("one two\nthree four.")
	if len(s) != 1 {
		t.Fatalf("got %d sentences, want 1", len(s))
	}
}

func TestSplitEmpty(t *testing.T) {
	if got := Split(""); len(got) != 0 {
		t.Fatalf("got %d sentences, want 0", len(got))
	}
	if got := Split("  \n\n  "); len(got) != 0 {
		t.Fatalf("whitespace: got %d sentences, want 0", len(got))
	}
}

func TestWords(t *testing.T) {
	got := Words("Remove the valve (carefully).")
	want := []string{"Remove", "the", "valve", "carefully"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("word %d = %q, want %q", i, got[i], want[i])
		}
	}
}
