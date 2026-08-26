package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Verifies: SW-REQ-022, SW-REQ-023, SW-REQ-024

// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// Verifies: SW-REQ-022, SYS-REQ-008
// MCDC SW-REQ-022: config_error_names_file=F, config_error_names_key=F, config_error_returned=F, config_malformed=F => TRUE [no-action: the successful load proves no error was returned]
// MCDC SYS-REQ-008: config_applied_to_run=T, config_file_present=T => TRUE
//mcdc:ignore:defensive SYS-REQ-008: config_applied_to_run=F, config_file_present=T => FALSE -- the Apply assertions below fail if a present config is not applied [reviewed: REVIEW-36]
// SW-REQ-022:determinism:nominal
// SW-REQ-022:error_handling:nominal
// SW-REQ-022:malformed_input:nominal
// SW-REQ-022:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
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

// Verifies: SW-REQ-022
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=F, config_error_names_key=F, config_error_returned=F, config_malformed=T => FALSE -- this test fails if broken YAML ever loads without an error [reviewed: REVIEW-88]
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=F, config_error_names_key=T, config_error_returned=T, config_malformed=T => FALSE -- the file-name assertion fails if a malformed-config error ever omits the path [reviewed: REVIEW-88]
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=T, config_error_names_key=F, config_error_returned=T, config_malformed=T => FALSE -- raw YAML syntax errors name the file but have no single offending key; key naming is witnessed by TestLoadBadSeverity [reviewed: REVIEW-88]
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=T, config_error_names_key=T, config_error_returned=F, config_malformed=T => FALSE -- this test fails if broken YAML ever loads without an error [reviewed: REVIEW-88]
// SW-REQ-022:malformed_input:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadMalformed(t *testing.T) {
	p := writeTemp(t, "ste.yaml", "limits: [broken")
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), p) {
		t.Errorf("error must name the file: %v", err)
	}
}

// Verifies: SW-REQ-022
// MCDC SW-REQ-022: config_error_names_file=T, config_error_names_key=T, config_error_returned=T, config_malformed=T => TRUE
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadBadSeverity(t *testing.T) {
	p := writeTemp(t, "ste.yaml", "rules:\n  severity:\n    noun-cluster: fatal\n")
	_, err := Load(p)
	if err == nil || !strings.Contains(err.Error(), "severity") {
		t.Errorf("error must name the key: %v", err)
	}
}

// SW-REQ-024:error_handling:nominal
// SW-REQ-024:malformed_input:nominal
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

// Verifies: SW-REQ-023
// MCDC SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=T => TRUE
// MCDC SW-REQ-023: case_insensitive_dedupe=F, technical_name_declared=F, technical_names_become_approved_nouns=F, technical_names_exempt_from_ing_rule=F, word_treated_as_approved=F => TRUE [no-action: the frobnicate assertion proves an undeclared word stays unapproved]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=F, technical_name_declared=T, technical_names_become_approved_nouns=F, technical_names_exempt_from_ing_rule=F, word_treated_as_approved=F => FALSE -- the Approved assertions fail if a declared technical name is ever rejected [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=F, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=T => FALSE -- the Len assertion fails if ReqProof and reqproof ever stop deduping case-insensitively [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=F, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=T => FALSE -- the TechnicalName flag assertion fails if technical names ever stop becoming approved noun entries [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=F, word_treated_as_approved=T => FALSE -- the ing-rule exemption is witnessed by internal/rules TestIngFormEdges; no config test drives it [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=F => FALSE -- the Approved assertions fail if a declared technical name is ever not treated as approved [reviewed: REVIEW-89]
// SW-REQ-023:boundary:nominal
// SW-REQ-023:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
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
	if d.Approved("frobnicate") {
		t.Error("undeclared word must not become approved")
	}
}

// Verifies: SW-REQ-022
// Hazard: hostile config values (negative limits) must not apply.
// SW-REQ-022:boundary:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestNegativeLimitsIgnored(t *testing.T) {
	p := writeTemp(t, "ste.yaml", "limits:\n  instruction_words: -5\n  noun_cluster_words: 0\n")
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	opts := ste.DefaultOptions()
	f.Apply(&opts)
	if opts.InstructionWords != 20 || opts.NounClusterWords != 3 {
		t.Errorf("negative limits applied: %+v", opts)
	}
}

// Verifies: SW-REQ-024, SYS-REQ-010
// MCDC SW-REQ-024: config_discovery_deterministic=F, config_flag_given=F, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=F => TRUE [no-action: two identical flag-free discovery runs agree, so no flag override was in play]
// MCDC SYS-REQ-010: config_discovery_deterministic=T => TRUE
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F => FALSE -- this test fails if two identical discovery runs ever disagree [reviewed: REVIEW-61]
//mcdc:ignore:defensive SYS-REQ-010: config_discovery_deterministic=F => FALSE -- this test fails if two identical discovery runs ever disagree [reviewed: REVIEW-38]
// SW-REQ-024:determinism:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestDiscoverDeterministic(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(root, "ste.yaml")
	if err := os.WriteFile(cfg, []byte("limits:\n  instruction_words: 18\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	first, second := Discover(nested), Discover(nested)
	if first != cfg || second != cfg {
		t.Fatalf("discovery not deterministic or wrong: %q %q", first, second)
	}
	opts1, opts2 := ste.DefaultOptions(), ste.DefaultOptions()
	f1, err1 := Load(first)
	f2, err2 := Load(second)
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	f1.Apply(&opts1)
	f2.Apply(&opts2)
	if !reflect.DeepEqual(opts1, opts2) {
		t.Errorf("identical configs applied differently: %+v vs %+v", opts1, opts2)
	}
}

// Verifies: SYS-REQ-008
// MCDC SYS-REQ-008: config_applied_to_run=F, config_file_present=F => TRUE [no-action: the DeepEqual assertion proves no config was applied]
// SW-REQ-024:empty_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestEmptyFileLeavesDefaults(t *testing.T) {
	opts := ste.DefaultOptions()
	(&File{}).Apply(&opts)
	if !reflect.DeepEqual(opts, ste.DefaultOptions()) {
		t.Errorf("empty config changed defaults: %+v", opts)
	}
}

// Edge vectors for code-level MC/DC: missing file error and every positive
// limit branch in Apply.
// SW-REQ-022:error_handling:negative
// SW-REQ-022:nil_safety:negative
func TestLoadMissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("want error for a missing file")
	}
}

func TestApplyAllLimits(t *testing.T) {
	p := writeTemp(t, "ste.yaml", `
limits:
  instruction_words: 21
  descriptive_words: 26
  noun_cluster_words: 4
  paragraph_sentences: 7
`)
	f, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	opts := ste.DefaultOptions()
	f.Apply(&opts)
	if opts.InstructionWords != 21 || opts.DescriptiveWords != 26 ||
		opts.NounClusterWords != 4 || opts.ParagraphSentences != 7 {
		t.Errorf("limits not applied: %+v", opts)
	}
}

// SW-REQ-023:malformed_input:negative
func TestLoadMalformedTechnicalNames(t *testing.T) {
	p := writeTemp(t, "ste.yaml", "technical_names:\n  name: Widgetron\n")
	if _, err := Load(p); err == nil {
		t.Error("non-string technical name must be rejected")
	}
}
