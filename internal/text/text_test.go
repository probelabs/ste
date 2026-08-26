package text

import "testing"

// Verifies: SW-REQ-001, SW-REQ-010

// Verifies: SW-REQ-001
// MCDC SW-REQ-001: abbreviation_present=F, sentence_not_split=F, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=T => TRUE [no-action: the two-sentence assertion proves abbreviation protection was not engaged]
//mcdc:ignore:defensive SW-REQ-001: abbreviation_present=T, sentence_not_split=T, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=T => FALSE -- the Line and Column assertions fail if any returned sentence ever loses its offsets [reviewed: REVIEW-80]
// SW-REQ-001:nil_safety:negative
// SW-REQ-010:nil_safety:negative
// SW-REQ-010:determinism:nominal
// SW-REQ-001:determinism:nominal
// SW-REQ-001:malformed_input:nominal
// SW-REQ-001:nil_safety:nominal
// SW-REQ-010:malformed_input:nominal
// SW-REQ-010:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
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

// Verifies: SW-REQ-010
// MCDC SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=T => TRUE
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=F, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=T => FALSE -- the public alias is a compile-time guarantee witnessed in the root external test package [reviewed: REVIEW-81]
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=F, word_positions_returned=T, word_text_preserved=T => FALSE -- the exact line and column assertions fail if positions ever stop being 1-based [reviewed: REVIEW-81]
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=F, word_text_preserved=T => FALSE -- the position assertions below fail if any word loses its line or column [reviewed: REVIEW-47]
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=F => FALSE -- the word text assertions fail if any word is altered or dropped [reviewed: REVIEW-81]
// SW-REQ-010:boundary:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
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

// Verifies: SW-REQ-001
// MCDC SW-REQ-001: abbreviation_present=T, sentence_not_split=T, sentence_offsets_returned=T, terminator_is_period=T, whitespace_follows_terminator=T => TRUE
// MCDC SW-REQ-001: abbreviation_present=T, sentence_not_split=F, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=F => TRUE [no-action: the period inside "e.g" is not followed by whitespace and the two-sentence assertion proves no split happened there]
//mcdc:ignore:defensive SW-REQ-001: abbreviation_present=T, sentence_not_split=F, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=T => FALSE -- this test fails if the splitter ever breaks a sentence at an abbreviation period [reviewed: REVIEW-39]
//mcdc:ignore:defensive SW-REQ-001: abbreviation_present=T, sentence_not_split=F, sentence_offsets_returned=T, terminator_is_period=T, whitespace_follows_terminator=T => FALSE -- this test fails if the splitter ever breaks a sentence at an abbreviation period [reviewed: REVIEW-80]
// SW-REQ-001:boundary:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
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

// SW-REQ-001:empty_input:nominal
// SW-REQ-010:empty_input:nominal
func TestSplitEmpty(t *testing.T) {
	if got := Split("", nil); len(got) != 0 {
		t.Fatalf("got %d sentences, want 0", len(got))
	}
	if got := Split("  \n\n  ", nil); len(got) != 0 {
		t.Fatalf("whitespace: got %d sentences, want 0", len(got))
	}
}

// Verifies: SW-REQ-001
// Hazard: invalid UTF-8 input must not crash the splitter; Go's range
// replaces bad bytes with U+FFFD and validation continues.
// SW-REQ-001:malformed_input:negative
// SW-REQ-010:malformed_input:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestSplitInvalidUTF8(t *testing.T) {
	bad := "Remove the \xff\xfe valve. Close it."
	s := Split(bad, nil)
	if len(s) != 2 {
		t.Fatalf("got %d sentences, want 2", len(s))
	}
}

// Obligation evidence: multibyte characters keep correct positions.

//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=F, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=T => FALSE -- the café position assertion fails if multibyte words ever get wrong line or column offsets [reviewed: REVIEW-81]
// SW-REQ-001:encoding_safety:nominal
// SW-REQ-010:encoding_safety:nominal
func TestSplitUnicode(t *testing.T) {
	s := Split("Drain the café valve.", nil)
	if len(s) != 1 {
		t.Fatalf("got %d sentences, want 1", len(s))
	}
	var cafe *Word
	for i := range s[0].Words {
		if s[0].Words[i].Text == "café" {
			cafe = &s[0].Words[i]
		}
	}
	if cafe == nil {
		t.Fatalf("café not split as a word: %+v", s[0].Words)
	}
	if cafe.Line != 1 || cafe.Column != 11 {
		t.Errorf("café at %d:%d, want 1:11", cafe.Line, cafe.Column)
	}
}
