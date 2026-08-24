package dictionary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Verifies: SW-REQ-004, INT-REQ-002

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "dict.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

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

func TestLoadWrongSchema(t *testing.T) {
	p := writeTemp(t, `{"schema":"other/v9","entries":[]}`)
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), "ste-dictionary/v1") {
		t.Errorf("error must name the wanted schema: %v", err)
	}
}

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
