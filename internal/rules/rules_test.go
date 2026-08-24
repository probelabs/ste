package rules

import (
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Verifies: SW-REQ-002, SW-REQ-003, SW-REQ-009, SW-REQ-012, SW-REQ-013,
// SW-REQ-014, SW-REQ-015, SW-REQ-016, SW-REQ-017, SW-REQ-018, SW-REQ-019,
// SW-REQ-020, SW-REQ-021

func testEnv(t *testing.T) *ste.Env {
	t.Helper()
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	return &ste.Env{Dict: d, Opts: ste.DefaultOptions()}
}

func check(t *testing.T, r ste.Rule, src string) []ste.Diagnostic {
	t.Helper()
	return r.Check(ste.Parse(src), testEnv(t))
}

func TestSentenceLengthInstruction(t *testing.T) {
	diags := check(t, SentenceLength{}, "Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.")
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
	diags := check(t, SentenceLength{}, "The one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty twentyone twentytwo twentythree twentyfour twentyfive.")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if !strings.Contains(diags[0].Message, "descriptive") {
		t.Errorf("message = %q", diags[0].Message)
	}
}

func TestSentenceLengthUnderLimit(t *testing.T) {
	if got := check(t, SentenceLength{}, "Remove the valve."); len(got) != 0 {
		t.Fatalf("got %d diagnostics, want 0", len(got))
	}
}

func TestSentenceLengthNilDictionary(t *testing.T) {
	env := &ste.Env{Dict: nil, Opts: ste.DefaultOptions()}
	doc := ste.Parse("Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.")
	if got := (SentenceLength{}).Check(doc, env); len(got) != 0 {
		t.Fatalf("21 words is within the descriptive limit; got %v", got)
	}
}

func TestApprovedWordsUnapproved(t *testing.T) {
	diags := check(t, ApprovedWords{}, "Utilize the valve.")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %v", len(diags), diags)
	}
	if diags[0].Severity != ste.SeverityError || !strings.Contains(diags[0].Message, "use") {
		t.Errorf("diagnostic = %+v", diags[0])
	}
	if diags[0].Column != 1 {
		t.Errorf("column = %d, want 1", diags[0].Column)
	}
}

func TestApprovedWordsUnknown(t *testing.T) {
	diags := check(t, ApprovedWords{}, "Remove the frobnicate.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
}

func TestApprovedWordsApprovedFormOK(t *testing.T) {
	// "removed" is a listed form of "remove": no finding.
	if got := check(t, ApprovedWords{}, "The valve removed."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestApprovedWordsSkipsNumbers(t *testing.T) {
	if got := check(t, ApprovedWords{}, "Remove the valve 12345."); len(got) != 0 {
		t.Fatalf("numbers are skipped; got %v", got)
	}
}

func TestApprovedWordsNilDictionary(t *testing.T) {
	env := &ste.Env{Dict: nil, Opts: ste.DefaultOptions()}
	if got := (ApprovedWords{}).Check(ste.Parse("Utilize the frobnicate."), env); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
}

func TestApprovedForm(t *testing.T) {
	// "turned" resolves to "turn" but is not a listed form.
	diags := check(t, ApprovedForm{}, "Turn the valve. Turned the valve.")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %v", len(diags), diags)
	}
	if !strings.Contains(diags[0].Message, "Turned") || !strings.Contains(diags[0].Message, "turn") {
		t.Errorf("message = %q", diags[0].Message)
	}
}

func TestAbbreviation(t *testing.T) {
	diags := check(t, Abbreviation{}, "Use e.g. a valve.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
	if !strings.Contains(diags[0].Message, "for example") {
		t.Errorf("message = %q", diags[0].Message)
	}
}

func TestAbbreviationAllCapsUnknown(t *testing.T) {
	diags := check(t, Abbreviation{}, "Remove the XYZZY valve.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
}

func TestNumbersStartWithNumeral(t *testing.T) {
	diags := check(t, Numbers{}, "5 valves are in the unit.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
}

func TestNumbersUnitSpacing(t *testing.T) {
	diags := check(t, Numbers{}, "Set the pressure to 5kPa.")
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
}

func TestNumbersApprovedUnit(t *testing.T) {
	if got := check(t, Numbers{}, "Set the pressure to 5 kPa."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestNumbersUnapprovedUnit(t *testing.T) {
	diags := check(t, Numbers{}, "Set the pressure to 5 psi.")
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
}

func TestNounCluster(t *testing.T) {
	// valve, switch, power, unit, system are dictionary nouns.
	diags := check(t, NounCluster{}, "The valve switch power unit is off.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, NounCluster{}, "The valve switch power is off."); len(got) != 0 {
		t.Fatalf("3 nouns is the limit; got %v", got)
	}
}

func TestIngForm(t *testing.T) {
	diags := check(t, IngForm{}, "Removing the valve.")
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, IngForm{}, "Remove the valve."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestModalVerb(t *testing.T) {
	diags := check(t, ModalVerb{}, "You shall remove the valve.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
	if !strings.Contains(diags[0].Message, "must") {
		t.Errorf("message = %q", diags[0].Message)
	}
	if got := check(t, ModalVerb{}, "You must remove the valve."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestPassiveVoice(t *testing.T) {
	diags := check(t, PassiveVoice{}, "The valve is removed.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, PassiveVoice{}, "Remove the valve."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestOneInstruction(t *testing.T) {
	src := "- Remove the valve and close the switch."
	doc := ste.ParseMarkdown(src)
	diags := (OneInstruction{}).Check(doc, testEnv(t))
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
	if got := (OneInstruction{}).Check(ste.ParseMarkdown("- Remove the valve."), testEnv(t)); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestProcedureStep(t *testing.T) {
	doc := ste.ParseMarkdown("- The valve is removed.")
	diags := (ProcedureStep{}).Check(doc, testEnv(t))
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
	if got := (ProcedureStep{}).Check(ste.ParseMarkdown("- Remove the valve."), testEnv(t)); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestParagraphLength(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 11; i++ {
		b.WriteString("This is sentence.\n")
	}
	diags := check(t, ParagraphLength{}, b.String())
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
}

func TestPunctuation(t *testing.T) {
	diags := check(t, Punctuation{}, "Remove the valve; close the switch.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, Punctuation{}, "Remove the valve, then close the switch."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestCatalogStable(t *testing.T) {
	c := Catalog()
	if len(c) != 13 {
		t.Fatalf("catalog has %d rules, want 13", len(c))
	}
	ids := map[string]bool{}
	for _, r := range c {
		if ids[r.ID()] {
			t.Errorf("duplicate rule id %q", r.ID())
		}
		ids[r.ID()] = true
		if r.Description() == "" || r.Section() == "" {
			t.Errorf("rule %q lacks description or section", r.ID())
		}
	}
}
