package dictionary

import (
	"testing"
)

// Edge vectors for code-level MC/DC: stem candidates, entry merging, and
// lookup short-circuits.

// Verifies: SW-REQ-003, SW-REQ-013
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestStemsSuffixes(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	// Each inflection family must resolve to its base entry.
	for word, base := range map[string]string{
		"tries": "try",
		"tried": "try",
	} {
		e, _, resolved := d.FormApproved(word)
		if !resolved || e.Word != base {
			t.Errorf("FormApproved(%q) = %q, resolved=%v; want base %q", word, e.Word, resolved, base)
		}
	}
	// A stem of two runes or fewer is never a candidate.
	if got := stems("is"); len(got) != 0 {
		t.Errorf("stems(is) = %v, want no candidates", got)
	}
	// Plural and -es candidates.
	if got := stems("buses"); len(got) == 0 || got[0] != "bus" {
		t.Errorf("stems(buses) = %v", got)
	}
	if got := stems("valves"); len(got) != 2 || got[1] != "valve" {
		t.Errorf("stems(valves) = %v, want valv then valve", got)
	}
}

// Verifies: SW-REQ-004, INT-REQ-002
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadEntryMissingPartOfSpeech(t *testing.T) {
	p := writeTemp(t, `{"schema":"ste-dictionary/v1","entries":[{"word":"ok","approved":true}]}`)
	if _, err := Load(p); err == nil {
		t.Fatal("want error for entry without part_of_speech")
	}
}

// Verifies: SW-REQ-004
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadDuplicateMerges(t *testing.T) {
	p := writeTemp(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"release","part_of_speech":"noun","approved":true,"forms":["releases"]},
		{"word":"release","part_of_speech":"verb","approved":false,"forms":["releases","released"],"technical_name":true},
		{"word":"use","part_of_speech":"verb","approved":true},
		{"word":"USE","part_of_speech":"verb","approved":true}
	]}`)
	d, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() != 2 {
		t.Fatalf("Len = %d, want 2 merged entries", d.Len())
	}
	e, ok := d.Lookup("release")
	if !ok || e.PartOfSpeech != "noun/verb" {
		t.Errorf("merged entry = %+v", e)
	}
	if !e.Approved || !e.TechnicalName {
		t.Errorf("flags must unite: %+v", e)
	}
	if len(e.Forms) != 2 {
		t.Errorf("forms must dedupe: %v", e.Forms)
	}
	// The same-part-of-speech duplicate must not grow the PoS list.
	u, _ := d.Lookup("use")
	if u.PartOfSpeech != "verb" {
		t.Errorf("use part_of_speech = %q", u.PartOfSpeech)
	}
}

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLookupShortCircuits(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	if d.IsVerb("frobnicate") {
		t.Error("unknown word is not a verb")
	}
	if d.IsVerb("valve") {
		t.Error("an approved noun is not a verb")
	}
	if d.IsVerb("utilize") {
		t.Error("an unapproved verb is not an approved verb")
	}
	if !d.IsVerb("remove") {
		t.Error("remove must be an approved verb")
	}
	if d.IsApprovedAbbreviation("e.g.") {
		t.Error("e.g. is not approved in the sample")
	}
	if d.IsApprovedAbbreviation("use") {
		t.Error("a plain word is not an abbreviation")
	}
	if d.IsApprovedAbbreviation("frobnicate") {
		t.Error("unknown token is not an abbreviation")
	}
}

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestApprovedAbbreviationEntry(t *testing.T) {
	p := writeTemp(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"etc.","part_of_speech":"adverb","approved":true,"abbreviation":true}
	]}`)
	d, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if !d.IsApprovedAbbreviation("etc.") {
		t.Error("etc. must be an approved abbreviation")
	}
	if !d.IsApprovedAbbreviation("etc") {
		t.Error("lookup must tolerate a missing trailing period")
	}
}

// Verifies: SW-REQ-003, SW-REQ-013
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestFormApprovedStemPath(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	if _, approved, resolved := d.FormApproved("removed"); !resolved || !approved {
		t.Error("removed must resolve to the approved form of remove")
	}
	if _, _, resolved := d.FormApproved("frobnicate"); resolved {
		t.Error("frobnicate must not resolve")
	}
}

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestApprovedUnknownWord(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	if d.Approved("frobnicate") {
		t.Error("unknown word must not be approved")
	}
}

// Verifies: SW-REQ-023
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestAddTechnicalNamesExisting(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	before := d.Len()
	d.AddTechnicalNames([]string{"use"}) // already an entry: kept as-is
	if d.Len() != before {
		t.Errorf("existing entry must not grow the dictionary: %d -> %d", before, d.Len())
	}
	e, _ := d.Lookup("use")
	if e.TechnicalName {
		t.Error("existing entry keeps its flags")
	}
}

// Verifies: SW-REQ-004
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestMergeOperandCombinations(t *testing.T) {
	p := writeTemp(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"alpha","part_of_speech":"noun","approved":false,"abbreviation":true},
		{"word":"alpha","part_of_speech":"noun","approved":true},
		{"word":"gamma","part_of_speech":"noun","approved":false,"technical_name":true},
		{"word":"gamma","part_of_speech":"noun","approved":true,"abbreviation":true},
		{"word":"beta","part_of_speech":"noun","approved":false},
		{"word":"beta","part_of_speech":"noun","approved":false}
	]}`)
	d, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := d.Lookup("alpha")
	if !a.Approved || !a.Abbreviation {
		t.Errorf("alpha flags = %+v", a)
	}
	b, _ := d.Lookup("beta")
	if b.Approved || b.Abbreviation || b.TechnicalName {
		t.Errorf("beta flags = %+v", b)
	}
	g, _ := d.Lookup("gamma")
	if !g.Approved || !g.Abbreviation || !g.TechnicalName {
		t.Errorf("gamma flags = %+v", g)
	}
}

// Verifies: SW-REQ-013
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestStemsIngSuffix(t *testing.T) {
	got := stems("removing")
	if len(got) != 2 || got[0] != "remov" || got[1] != "remove" {
		t.Errorf("stems(removing) = %v", got)
	}
}

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestFormApprovedUnknownStem(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, resolved := d.FormApproved("greebles"); resolved {
		t.Error("a word whose stems are all unknown must not resolve")
	}
}

// Verifies: SW-REQ-023
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestAddTechnicalNamesNew(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	before := d.Len()
	d.AddTechnicalNames([]string{"NewBrand"})
	if d.Len() != before+1 || !d.Approved("newbrand") {
		t.Error("new technical name must be added and approved")
	}
}

// Verifies: SW-REQ-004, INT-REQ-002
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadEntryMissingWordOnly(t *testing.T) {
	p := writeTemp(t, `{"schema":"ste-dictionary/v1","entries":[{"part_of_speech":"verb","approved":true}]}`)
	if _, err := Load(p); err == nil {
		t.Fatal("want error for entry without word")
	}
}

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestFormApprovedDirectHit(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	e, approved, resolved := d.FormApproved("remove")
	if !resolved || !approved || e.Word != "remove" {
		t.Errorf("FormApproved(remove) = %+v, %v, %v", e, approved, resolved)
	}
}
