package ste

import "testing"

// Verifies: SYS-REQ-004

type fakeRule struct {
	id    string
	diags []Diagnostic
	ran   *bool
}

func (f fakeRule) ID() string          { return f.id }
func (f fakeRule) Description() string { return "fake" }
func (f fakeRule) Section() string     { return "9" }
func (f fakeRule) Check(d *Document, env *Env) []Diagnostic {
	*f.ran = true
	return f.diags
}

func TestValidateRunsAllRulesInOrder(t *testing.T) {
	var ranA, ranB bool
	a := fakeRule{id: "a", ran: &ranA, diags: []Diagnostic{{Rule: "a", Line: 5}}}
	b := fakeRule{id: "b", ran: &ranB, diags: []Diagnostic{{Rule: "b", Line: 1}}}
	v := NewValidator(&Env{Opts: DefaultOptions()}, a, b)
	diags := v.Validate(Parse("One. Two."))
	if !ranA || !ranB {
		t.Fatal("every registered rule must run")
	}
	// Diagnostics sort by position, not by rule order.
	if diags[0].Rule != "b" || diags[1].Rule != "a" {
		t.Errorf("order = %v, %v; want b then a", diags[0].Rule, diags[1].Rule)
	}
}

func TestValidateDeterministic(t *testing.T) {
	v := NewValidator(&Env{Opts: DefaultOptions()})
	d := Parse("One. Two.")
	first := v.Validate(d)
	second := v.Validate(d)
	if len(first) != len(second) {
		t.Fatal("repeated validation differs")
	}
}

func TestSeverityRoundTrip(t *testing.T) {
	for _, s := range []Severity{SeverityError, SeverityWarning, SeverityInfo} {
		parsed, ok := SeverityFromString(s.String())
		if !ok || parsed != s {
			t.Errorf("round trip failed for %v", s)
		}
	}
	if _, ok := SeverityFromString("bogus"); ok {
		t.Error("bogus severity must not parse")
	}
}

func TestParseEmpty(t *testing.T) {
	if d := Parse(""); len(d.Sentences) != 0 {
		t.Errorf("empty source: got %d sentences", len(d.Sentences))
	}
}
