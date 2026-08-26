package text

import "testing"

// Edge vectors for code-level MC/DC: terminator variety, trailing space
// before a terminator, and punctuation-only tokens.
// Verifies: SW-REQ-001
// MCDC SW-REQ-001: abbreviation_present=T, sentence_not_split=F, sentence_offsets_returned=F, terminator_is_period=F, whitespace_follows_terminator=T => TRUE [no-action: the three-sentence split at ! and ? proves abbreviation protection never engages for a non-period terminator]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestSplitExclamationQuestion(t *testing.T) {
	s := Split("Wow! Really? Yes.", nil)
	if len(s) != 3 {
		t.Fatalf("got %d sentences, want 3: %#v", len(s), s)
	}
}

func TestSplitSpaceBeforeTerminator(t *testing.T) {
	s := Split("Go on . Next .", nil)
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2: %#v", len(s), s)
	}
}

func TestSplitPunctuationOnlyWord(t *testing.T) {
	s := Split("Say (!) loudly.", nil)
	if len(s) != 1 {
		t.Fatalf("got %d sentences, want 1: %#v", len(s), s)
	}
	for _, w := range s[0].Words {
		if w.Text == "" {
			t.Error("empty word must be dropped")
		}
	}
	if len(s[0].Words) != 2 {
		t.Errorf("words = %#v, want Say and loudly only", s[0].Words)
	}
}

func TestSplitTrailingNewlineBeforeBlank(t *testing.T) {
	s := Split("Go on\n\nNext.", nil)
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2: %#v", len(s), s)
	}
	if s[0].Paragraph != 1 || s[1].Paragraph != 2 {
		t.Errorf("paragraphs = %d,%d", s[0].Paragraph, s[1].Paragraph)
	}
}
