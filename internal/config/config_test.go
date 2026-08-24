package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Verifies: SW-REQ-022, SW-REQ-023, SW-REQ-024

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadValid(t *testing.T) {
	p := writeTemp(t, "ste.yaml", `
limits:
  instruction_words: 18
technical_names: [ReqProof, SARIF]
units: [mm, kg]
punctuation_allowed: [".", ","]
rules:
  disable: [passive-voice]
  severity:
    noun-cluster: info
`)
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	opts := ste.DefaultOptions()
	disabled, sev := f.Apply(&opts)
	if opts.InstructionWords != 18 {
		t.Errorf("instruction_words = %d", opts.InstructionWords)
	}
	if !disabled["passive-voice"] {
		t.Error("passive-voice must be disabled")
	}
	if sev["noun-cluster"] != "info" {
		t.Error("severity override missing")
	}
	if len(opts.AllowedPunctuation) != 2 {
		t.Errorf("punctuation = %v", opts.AllowedPunctuation)
	}
}

func TestLoadMalformed(t *testing.T) {
	p := writeTemp(t, "ste.yaml", "limits: [broken")
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), p) {
		t.Errorf("error must name the file: %v", err)
	}
}

func TestLoadBadSeverity(t *testing.T) {
	p := writeTemp(t, "ste.yaml", "rules:\n  severity:\n    noun-cluster: fatal\n")
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), "severity") {
		t.Errorf("error must name the key: %v", err)
	}
}

func TestDiscover(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Discover(nested); got != "" {
		t.Errorf("got %q, want empty", got)
	}
	if err := os.WriteFile(filepath.Join(root, "ste.yaml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Discover(nested); got != filepath.Join(root, "ste.yaml") {
		t.Errorf("got %q", got)
	}
}

func TestTechnicalNamesMerge(t *testing.T) {
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	before := d.Len()
	d.AddTechnicalNames([]string{"ReqProof", "reqproof", "SARIF"})
	if d.Len() != before+2 {
		t.Errorf("Len = %d, want %d (case-insensitive dedupe)", d.Len(), before+2)
	}
	if !d.Approved("reqproof") {
		t.Error("technical name must be approved")
	}
	e, _ := d.Lookup("ReqProof")
	if !e.TechnicalName {
		t.Error("entry must carry the technical-name flag")
	}
}
