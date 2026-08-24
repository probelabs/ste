package rules

import (
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Verifies: SW-REQ-002, SW-REQ-003, SW-REQ-009

func sampleDict(t *testing.T) *ste.Dictionary {
	t.Helper()
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestSentenceLengthInstruction(t *testing.T) {
	// 21 words starting with an approved verb -> instruction over the limit.
	doc := ste.Parse("Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.")
	diags := SentenceLength{}.Check(doc, sampleDict(t))
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if !strings.Contains(diags[0].Message, "instruction") || !strings.Contains(diags[0].Message, "20") {
		t.Errorf("message = %q", diags[0].Message)
	}
	if diags[0].Severity != ste.SeverityError {
		t.Errorf("severity = %v, want error", diags[0].Severity)
	}
}

func TestSentenceLengthDescriptive(t *testing.T) {
	// 26 words not starting with an approved verb -> descriptive over 25.
	doc := ste.Parse("The one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty twentyone twentytwo twentythree twentyfour twentyfive twentysix.")
	diags := SentenceLength{}.Check(doc, sampleDict(t))
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if !strings.Contains(diags[0].Message, "descriptive") || !strings.Contains(diags[0].Message, "25") {
		t.Errorf("message = %q", diags[0].Message)
	}
}

func TestSentenceLengthUnderLimit(t *testing.T) {
	doc := ste.Parse("Remove the valve.")
	if got := (SentenceLength{}).Check(doc, sampleDict(t)); len(got) != 0 {
		t.Fatalf("got %d diagnostics, want 0", len(got))
	}
}

func TestSentenceLengthNilDictionary(t *testing.T) {
	// Without a dictionary the descriptive limit applies.
	doc := ste.Parse("Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.")
	if got := (SentenceLength{}).Check(doc, nil); len(got) != 0 {
		t.Fatalf("21 words is within the descriptive limit; got %v", got)
	}
}

func TestApprovedWordsUnapproved(t *testing.T) {
	doc := ste.Parse("Utilize the valve.")
	diags := ApprovedWords{}.Check(doc, sampleDict(t))
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %v", len(diags), diags)
	}
	if diags[0].Severity != ste.SeverityError {
		t.Errorf("severity = %v, want error", diags[0].Severity)
	}
	if !strings.Contains(diags[0].Message, "use") {
		t.Errorf("message must name the alternative: %q", diags[0].Message)
	}
}

func TestApprovedWordsUnknown(t *testing.T) {
	doc := ste.Parse("Remove the frobnicate.")
	diags := ApprovedWords{}.Check(doc, sampleDict(t))
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if diags[0].Severity != ste.SeverityWarning {
		t.Errorf("severity = %v, want warning", diags[0].Severity)
	}
}

func TestApprovedWordsSkipsNumbers(t *testing.T) {
	doc := ste.Parse("Remove the valve 12345.")
	if got := (ApprovedWords{}).Check(doc, sampleDict(t)); len(got) != 0 {
		t.Fatalf("numbers are skipped; got %v", got)
	}
}

func TestApprovedWordsNilDictionary(t *testing.T) {
	doc := ste.Parse("Utilize the frobnicate.")
	if got := (ApprovedWords{}).Check(doc, nil); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
}

func TestPassiveVoice(t *testing.T) {
	doc := ste.Parse("The valve is removed.")
	diags := PassiveVoice{}.Check(doc, nil)
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if diags[0].Severity != ste.SeverityWarning {
		t.Errorf("severity = %v, want warning", diags[0].Severity)
	}
}

func TestPassiveVoiceActive(t *testing.T) {
	doc := ste.Parse("Remove the valve.")
	if got := (PassiveVoice{}).Check(doc, nil); len(got) != 0 {
		t.Fatalf("got %d diagnostics, want 0", len(got))
	}
}

func TestCatalogStable(t *testing.T) {
	c := Catalog()
	if len(c) != 3 {
		t.Fatalf("catalog has %d rules, want 3", len(c))
	}
	ids := map[string]bool{}
	for _, r := range c {
		if ids[r.ID()] {
			t.Errorf("duplicate rule id %q", r.ID())
		}
		ids[r.ID()] = true
		if r.Description() == "" {
			t.Errorf("rule %q has no description", r.ID())
		}
	}
}
