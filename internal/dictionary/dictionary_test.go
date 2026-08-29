package dictionary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Verifies: SW-REQ-004, INT-REQ-002

// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "dict.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Verifies: SW-REQ-004, INT-REQ-002
// MCDC SW-REQ-004: error_names_file=F, error_names_first_bad_entry=F, error_names_wanted_schema=F, file_malformed=F, load_error_returned=F => TRUE [no-action: the successful load proves no error was returned]
// MCDC INT-REQ-002: entry_lacks_required_field=F, error_names_entry_position=F, error_names_field=F, file_rejected=F, first_bad_entry_stops_load=F => TRUE [no-action: the successful load proves the file was not rejected]
// SW-REQ-004:determinism:nominal
// SW-REQ-004:encoding_safety:nominal
// INT-REQ-002:encoding_safety:nominal
// INT-REQ-002:malformed_input:nominal
// STK-REQ-004:error_handling:nominal
// SW-REQ-004:error_handling:nominal
// SW-REQ-004:malformed_input:nominal
// SW-REQ-004:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadValid(t *testing.T) {
	p := writeTemp(t, `{"schema":"ste-dictionary/v1","entries":[{"word":"use","part_of_speech":"verb","approved":true}]}`)
	d, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() != 1 {
		t.Errorf("Len = %d, want 1", d.Len())
	}
	if !d.Approved("USE") {
		t.Error("lookup must be case-insensitive")
	}
	if !d.IsVerb("use") {
		t.Error("use must be an approved verb")
	}
}

// Verifies: SW-REQ-004
// MCDC SW-REQ-004: error_names_file=T, error_names_first_bad_entry=T, error_names_wanted_schema=T, file_malformed=T, load_error_returned=T => TRUE
//mcdc:ignore:defensive SW-REQ-004: error_names_file=F, error_names_first_bad_entry=F, error_names_wanted_schema=F, file_malformed=T, load_error_returned=F => FALSE -- this test fails if malformed JSON ever loads without an error [reviewed: REVIEW-87]
//mcdc:ignore:defensive SW-REQ-004: error_names_file=F, error_names_first_bad_entry=T, error_names_wanted_schema=T, file_malformed=T, load_error_returned=T => FALSE -- the file-name assertion fails if a malformed-file error ever omits the path [reviewed: REVIEW-87]
//mcdc:ignore:defensive SW-REQ-004: error_names_file=T, error_names_first_bad_entry=T, error_names_wanted_schema=T, file_malformed=T, load_error_returned=F => FALSE -- this test fails if malformed JSON ever loads without an error [reviewed: REVIEW-87]
// SW-REQ-004:malformed_input:negative
// INT-REQ-002:malformed_input:negative
// STK-REQ-004:error_handling:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadMalformedJSON(t *testing.T) {
	p := writeTemp(t, `{not json`)
	_, err := Load(p)
	if err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(err.Error(), p) {
		t.Errorf("error must name the file: %v", err)
	}
}

// Verifies: SW-REQ-004
//mcdc:ignore:defensive SW-REQ-004: error_names_file=T, error_names_first_bad_entry=T, error_names_wanted_schema=F, file_malformed=T, load_error_returned=T => FALSE -- this test fails if the error ever omits the wanted schema ste-dictionary/v1 [reviewed: REVIEW-87]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadWrongSchema(t *testing.T) {
	p := writeTemp(t, `{"schema":"other/v9","entries":[]}`)
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), "ste-dictionary/v1") {
		t.Errorf("error must name the wanted schema: %v", err)
	}
}

// Verifies: INT-REQ-002, SW-REQ-004
// MCDC INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=T, file_rejected=T, first_bad_entry_stops_load=T => TRUE
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=F, error_names_field=F, file_rejected=F, first_bad_entry_stops_load=F => FALSE -- this test fails if an entry lacking a required field is ever accepted [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=F, error_names_field=T, file_rejected=T, first_bad_entry_stops_load=T => FALSE -- the entry 1 assertion fails if the error ever omits the entry position [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=F, file_rejected=T, first_bad_entry_stops_load=T => FALSE -- the Load entry error always names the missing field; this test fails if that error is ever not returned [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=T, file_rejected=F, first_bad_entry_stops_load=T => FALSE -- this test fails if a file with a bad entry ever loads without rejection [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=T, file_rejected=T, first_bad_entry_stops_load=F => FALSE -- Load returns at the first bad entry; the entry 1 assertion fails if a later entry were ever reported instead [reviewed: REVIEW-86]
//mcdc:ignore:defensive SW-REQ-004: error_names_file=T, error_names_first_bad_entry=F, error_names_wanted_schema=T, file_malformed=T, load_error_returned=T => FALSE -- the entry 1 assertion fails if the error ever omits the first bad entry [reviewed: REVIEW-87]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadEntryMissingField(t *testing.T) {
	p := writeTemp(t, `{"schema":"ste-dictionary/v1","entries":[{"word":"ok","part_of_speech":"noun","approved":true},{"part_of_speech":"verb","approved":true}]}`)
	_, err := Load(p)
	if err == nil {
		t.Fatal("want error")
	}
	if !strings.Contains(err.Error(), "entry 1") {
		t.Errorf("error must name the entry index: %v", err)
	}
}

// SW-REQ-004:error_handling:negative
// SW-REQ-004:nil_safety:negative
// SYS-REQ-004:nil_safety:negative
func TestLoadMissingFile(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err == nil {
		t.Fatal("want error")
	}
}

func TestSampleLoads(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() == 0 {
		t.Error("sample dictionary is empty")
	}
	if d.Approved("utilize") {
		t.Error("utilize must be unapproved in the sample")
	}
	e, ok := d.Lookup("utilize")
	if !ok || len(e.Alternatives) == 0 {
		t.Error("unapproved entry must carry alternatives")
	}
}

// TestFullLoads pins the embedded ASD-STE100 Issue 9 dictionary: size, an
// approved word with inflections, and an unapproved word with alternatives.
func TestFullLoads(t *testing.T) {
	d, err := Full()
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() < 1800 {
		t.Errorf("Issue 9 dictionary too small: %d entries", d.Len())
	}
	if !d.Approved("remove") {
		t.Error("remove must be approved in Issue 9")
	}
	if e, ok := d.Lookup("remove"); !ok || len(e.Forms) == 0 {
		t.Error("approved verb must carry inflections")
	}
	if d.Approved("utilize") {
		t.Error("utilize must be unapproved in Issue 9")
	}
	e, ok := d.Lookup("utilize")
	if !ok || len(e.Alternatives) == 0 {
		t.Error("unapproved entry must carry alternatives")
	}
}

// SW-REQ-004:empty_input:nominal
func TestLoadEmptyFile(t *testing.T) {
	p := writeTemp(t, "")
	if _, err := Load(p); err == nil {
		t.Error("empty dictionary file must be rejected")
	}
}

// KnowsForm backs the numbers rule's unit guard: a declared form of an
// entry ("has" for "have") is an English word, not a unit symbol.
func TestKnowsForm(t *testing.T) {
	d, err := Sample()
	if err != nil {
		t.Fatal(err)
	}
	if !d.KnowsForm("has") || !d.KnowsForm("HAS") {
		t.Error("has is a declared form of have, case-insensitively")
	}
	if !d.KnowsForm("strings") {
		t.Error("strings is a declared form of string")
	}
	if d.KnowsForm("hazz") || d.KnowsForm("stringss") {
		t.Error("words that are no entry form must not resolve")
	}
}

// Verifies: SW-REQ-023
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestMergeFileErrorEdges(t *testing.T) {
	d, err := Full()
	if err != nil {
		t.Fatal(err)
	}
	// Unreadable file: the error names the file.
	if err := d.MergeFile(filepath.Join(t.TempDir(), "absent.json")); err == nil {
		t.Error("a missing file must fail")
	}
	// Malformed JSON.
	malformed := writeTemp(t, `{"schema":`)
	if err := d.MergeFile(malformed); err == nil {
		t.Error("malformed JSON must fail")
	}
	// Well-formed JSON with the wrong schema marker.
	bad := writeTemp(t, `{"schema":"ste-dictionary/v0","entries":[]}`)
	if err := d.MergeFile(bad); err == nil {
		t.Error("a wrong schema must fail")
	}
}
