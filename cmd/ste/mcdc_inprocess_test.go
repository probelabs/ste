package main

// In-process MC/DC tests for the CLI wiring. The subprocess tests in
// main_test.go and acceptance_test.go cannot produce in-process coverage
// samples, so every decision in the command layer is exercised here by
// calling the command constructors and helpers directly.

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/probelabs/ste"
	"github.com/probelabs/ste/internal/rules"
)

// captureStdout swaps os.Stdout and os.Stderr for pipes while fn runs and
// returns what fn wrote to each.
func captureOutput(t *testing.T, fn func() error) (string, string, error) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = wOut, wErr
	var outBuf, errBuf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&outBuf, rOut)
		_, _ = io.Copy(&errBuf, rErr)
		close(done)
	}()
	runErr := fn()
	_ = wOut.Close()
	_ = wErr.Close()
	<-done
	os.Stdout, os.Stderr = oldOut, oldErr
	_ = rOut.Close()
	_ = rErr.Close()
	return outBuf.String(), errBuf.String(), runErr
}

// withStdin feeds content to anything that reads os.Stdin.
func withStdin(t *testing.T, content string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(content); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = old
		_ = r.Close()
	})
}

// execCheck runs the check command in-process with the given args.
func execCheck(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	return captureOutput(t, func() error {
		cmd := newCheckCmd()
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		cmd.SetArgs(args)
		return cmd.Execute()
	})
}

// writeFile writes content to a temp file and returns its path.
func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

const sampleDictPath = "../../internal/dictionary/sample.json"

// --- check RunE: config and dictionary loading (check.go:43-60) ---

// SW-REQ-024:malformed_input:negative
// SW-REQ-024:error_handling:negative
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F, config_flag_given=T, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=F => FALSE -- this test fails if an explicit --config file is ever silently ignored [reviewed: REVIEW-91]
func TestCheckConfigLoadError(t *testing.T) {
	bad := writeFile(t, "ste.yaml", ":\n\t: [")
	if _, _, err := execCheck(t, "check.go", "--config", bad); err == nil {
		t.Fatal("want config load error")
	} else if !strings.Contains(err.Error(), "ste.yaml") {
		t.Errorf("error must name the config file: %v", err)
	}
}

func TestCheckConfigApplied(t *testing.T) {
	cfg := writeFile(t, "ste.yaml", "")
	src := writeFile(t, "doc.md", "Remove the valve.\n")
	_, _, err := execCheck(t, src, "--config", cfg, "--sample-dictionary")
	if err != nil {
		t.Fatalf("clean run with config: %v", err)
	}
}

// Verifies: SW-REQ-006, SW-REQ-027, SYS-REQ-004
// INT-REQ-002:integration:integration
// SW-REQ-006:malformed_input:negative
// SW-REQ-027:malformed_input:negative
// SYS-REQ-004:error_handling:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestCheckDictionaryLoadError(t *testing.T) {
	bad := writeFile(t, "bad.json", "{bad")
	if _, _, err := execCheck(t, "-", "--dictionary", bad, "--no-config"); err == nil {
		t.Fatal("want dictionary load error")
	}
}

func TestCheckNoDictionaryNoteOnTextFormat(t *testing.T) {
	src := writeFile(t, "doc.md", "Remove the valve.\n")
	_, stderr, err := execCheck(t, src, "--format", "text", "--no-config", "--no-dictionary")
	if err != nil {
		t.Fatalf("clean run: %v", err)
	}
	if !strings.Contains(stderr, "dictionary disabled") {
		t.Errorf("stderr must note the disabled dictionary: %q", stderr)
	}
}

func TestCheckNoDictionarySilentOnPrettyFormat(t *testing.T) {
	src := writeFile(t, "doc.md", "Remove the valve.\n")
	_, stderr, err := execCheck(t, src, "--format", "pretty", "--no-config", "--no-dictionary")
	if err != nil {
		t.Fatalf("clean run: %v", err)
	}
	if strings.Contains(stderr, "dictionary disabled") {
		t.Errorf("pretty format must not print the dictionary note: %q", stderr)
	}
}

func TestCheckDictionaryWithTextFormatNoNote(t *testing.T) {
	src := writeFile(t, "doc.md", "Remove the component.\n")
	_, stderr, err := execCheck(t, src, "--format", "text", "--no-config")
	if err != nil {
		t.Fatalf("clean run: %v", err)
	}
	if strings.Contains(stderr, "dictionary disabled") {
		t.Errorf("dictionary present, note must not print: %q", stderr)
	}
}

// SW-REQ-023:determinism:nominal
func TestCheckTechnicalNamesFromConfig(t *testing.T) {
	cfg := writeFile(t, "ste.yaml", "technical_names: [Widgetron]\n")
	src := writeFile(t, "doc.md", "Remove the Widgetron.\n")
	// dict != nil && cfg != nil: AddTechnicalNames marks Widgetron approved,
	// so the approved-words rule stays quiet for it.
	_, _, err := execCheck(t, src, "--config", cfg, "--sample-dictionary")
	if err != nil {
		t.Fatalf("technical name from config must be accepted: %v", err)
	}
}

// --- check RunE: input reading, diagnostics, output (check.go:69-112) ---

func TestCheckMissingFile(t *testing.T) {
	_, _, err := execCheck(t, "no-such-file.md", "--no-config")
	if err == nil {
		t.Fatal("want missing-file error")
	}
	ce, ok := err.(*cliError)
	if !ok {
		t.Fatalf("want cliError, got %T", err)
	}
	if !strings.Contains(ce.msg, "file not found") || ce.hint == "" {
		t.Errorf("missing-file error must carry a hint: %+v", ce)
	}
}

func TestCheckReadDirectoryError(t *testing.T) {
	// Reading a directory fails with an error that is not IsNotExist.
	_, _, err := execCheck(t, t.TempDir(), "--no-config")
	if err == nil {
		t.Fatal("want read error for a directory path")
	}
	if strings.Contains(err.Error(), "file not found") {
		t.Errorf("directory read error must not be reported as not-found: %v", err)
	}
}

// SW-REQ-027:empty_input:nominal
// Verifies: SW-REQ-006
// SW-REQ-006:determinism:nominal
// SW-REQ-006:empty_input:nominal
// SW-REQ-006:error_handling:nominal
// SW-REQ-006:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestCheckCleanReturnsNilDiagnostics(t *testing.T) {
	src := writeFile(t, "doc.md", "Remove the valve.\n")
	stdout, _, err := execCheck(t, src, "--format", "json", "--no-config", "--sample-dictionary")
	if err != nil {
		t.Fatalf("clean run: %v", err)
	}
	if !strings.Contains(stdout, `"diagnostics": []`) {
		t.Errorf("clean file must serialize an empty diagnostics array: %q", stdout)
	}
}

func TestCheckFindingsExit(t *testing.T) {
	src := writeFile(t, "doc.md", "Utilize the valve.\n")
	_, _, err := execCheck(t, src, "--format", "json", "--no-config", "--sample-dictionary")
	fe, ok := err.(*findingsError)
	if !ok {
		t.Fatalf("want findingsError, got %T (%v)", err, err)
	}
	if fe.ExitCode() != exitFindings {
		t.Errorf("exit = %d, want %d", fe.ExitCode(), exitFindings)
	}
}

func TestCheckStdinNamedStdin(t *testing.T) {
	withStdin(t, "Remove the valve.\n")
	stdout, _, err := execCheck(t, "-", "--format", "json", "--no-config", "--sample-dictionary")
	if err != nil {
		t.Fatalf("stdin run: %v", err)
	}
	if !strings.Contains(stdout, `"path": "stdin"`) {
		t.Errorf("stdin input must be named stdin: %q", stdout)
	}
}

func TestCheckFormats(t *testing.T) {
	src := writeFile(t, "doc.md", "Remove the valve.\n")
	for _, format := range []string{"pretty", "text", "json", "sarif"} {
		t.Run(format, func(t *testing.T) {
			stdout, _, err := execCheck(t, src, "--format", format, "--no-config", "--sample-dictionary")
			if err != nil {
				t.Fatalf("format %s: %v", format, err)
			}
			if stdout == "" {
				t.Errorf("format %s wrote nothing", format)
			}
		})
	}
}

func TestCheckUnknownFormat(t *testing.T) {
	src := writeFile(t, "doc.md", "Remove the valve.\n")
	_, _, err := execCheck(t, src, "--format", "yaml", "--no-config")
	ce, ok := err.(*cliError)
	if !ok {
		t.Fatalf("want cliError, got %T", err)
	}
	if !strings.Contains(ce.msg, `unknown format "yaml"`) || !strings.Contains(ce.hint, "sarif") {
		t.Errorf("unknown-format error must list valid formats: %+v", ce)
	}
}

// TestCheckFormatWriteErrors forces each renderer to fail by pointing
// os.Stdout at a pipe with no reader.
func TestCheckFormatWriteErrors(t *testing.T) {
	src := writeFile(t, "doc.md", "Remove the valve.\n")
	for _, format := range []string{"pretty", "text", "json", "sarif"} {
		t.Run(format, func(t *testing.T) {
			_, _, err := captureOutput(t, func() error {
				r, w, pipeErr := os.Pipe()
				if pipeErr != nil {
					t.Fatal(pipeErr)
				}
				_ = r.Close() // no reader: writes fail
				old := os.Stdout
				os.Stdout = w
				defer func() { os.Stdout = old; _ = w.Close() }()
				cmd := newCheckCmd()
				cmd.SilenceUsage = true
				cmd.SilenceErrors = true
				cmd.SetArgs([]string{src, "--format", format, "--no-config", "--sample-dictionary"})
				return cmd.Execute()
			})
			if err == nil {
				t.Errorf("format %s: want write error", format)
			}
		})
	}
}

// --- loadConfig (check.go:129-150) ---

// Verifies: SW-REQ-024
// MCDC SW-REQ-024: config_discovery_deterministic=T, config_flag_given=T, config_found_upward=T, config_loading_disabled=T, no_config_flag_given=T => TRUE
// MCDC SW-REQ-024: config_discovery_deterministic=F, config_flag_given=F, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=F => TRUE [no-action: the discover-none subtest gives neither --config nor --no-config and asserts no config is loaded]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F, config_flag_given=F, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=T => FALSE -- the disabled subtest fails if --no-config ever loads a config or returns an error [reviewed: REVIEW-91]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F, config_flag_given=T, config_found_upward=T, config_loading_disabled=T, no_config_flag_given=T => FALSE -- the discover subtests fail if upward discovery ever becomes nondeterministic [reviewed: REVIEW-91]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=T, config_flag_given=T, config_found_upward=F, config_loading_disabled=T, no_config_flag_given=T => FALSE -- the discover-found subtest fails if an upward ste.yaml is ever missed [reviewed: REVIEW-91]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=T, config_flag_given=T, config_found_upward=T, config_loading_disabled=F, no_config_flag_given=T => FALSE -- the disabled subtest fails if --no-config ever stops disabling config loading [reviewed: REVIEW-91]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()

	t.Run("disabled", func(t *testing.T) {
		cfg, err := loadConfig("", true)
		if cfg != nil || err != nil {
			t.Errorf("disabled: got %v, %v", cfg, err)
		}
	})

	t.Run("explicit valid", func(t *testing.T) {
		p := writeFile(t, "ste.yaml", "")
		cfg, err := loadConfig(p, false)
		if cfg == nil || err != nil {
			t.Errorf("explicit: got %v, %v", cfg, err)
		}
	})

	t.Run("explicit malformed", func(t *testing.T) {
		p := writeFile(t, "ste.yaml", ":\n\t: [")
		if _, err := loadConfig(p, false); err == nil {
			t.Error("malformed: want error")
		}
	})

	t.Run("discover none", func(t *testing.T) {
		t.Chdir(dir)
		cfg, err := loadConfig("", false)
		if cfg != nil || err != nil {
			t.Errorf("no ste.yaml upward: got %v, %v", cfg, err)
		}
	})

	t.Run("discover found", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(dir, "ste.yaml"), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Chdir(dir)
		cfg, err := loadConfig("", false)
		if cfg == nil || err != nil {
			t.Errorf("discovered ste.yaml: got %v, %v", cfg, err)
		}
	})
}

// --- filterRules (check.go:156) ---

func TestFilterRulesMCDC(t *testing.T) {
	catalog := testCatalog()
	all := filterRules(catalog, nil)
	if len(all) != len(catalog) {
		t.Errorf("nil disabled map must keep all %d rules, got %d", len(catalog), len(all))
	}
	kept := filterRules(catalog, map[string]bool{catalog[0].ID(): true})
	if len(kept) != len(catalog)-1 {
		t.Errorf("one disabled rule must drop one rule, got %d", len(kept))
	}
}

func testCatalog() []ste.Rule {
	// A fresh slice per call: filterRules filters in place.
	return append([]ste.Rule(nil), rules.Catalog()...)
}

// --- applySeverityOverrides (check.go:166-172) ---

func TestApplySeverityOverridesMCDC(t *testing.T) {
	diags := []ste.Diagnostic{
		{Rule: "approved-words", Severity: ste.SeverityWarning},
		{Rule: "sentence-length", Severity: ste.SeverityWarning},
		{Rule: "plain-verbs", Severity: ste.SeverityWarning},
	}
	out := applySeverityOverrides(diags, map[string]string{
		"approved-words":  "error", // rule in map, valid severity
		"sentence-length": "bogus", // rule in map, invalid severity
		// plain-verbs not in map
	})
	if out[0].Severity != ste.SeverityError {
		t.Errorf("valid override must apply: %v", out[0].Severity)
	}
	if out[1].Severity != ste.SeverityWarning {
		t.Errorf("invalid override must be ignored: %v", out[1].Severity)
	}
	if out[2].Severity != ste.SeverityWarning {
		t.Errorf("unmapped rule must keep its severity: %v", out[2].Severity)
	}
}

// --- parseInput (check.go:178-185) ---

func TestParseInputMCDC(t *testing.T) {
	// A code fence distinguishes the parsers: markdown drops the fenced
	// sentence (1 sentence), plain text keeps it (2 sentences).
	md := "```\nFake sentence in code.\n```\n\nRemove the valve.\n"
	cases := []struct {
		name                   string
		path                   string
		forceMarkdown, forcePl bool
		wantSentences          int
	}{
		{"forced markdown", "doc.txt", true, false, 1},
		{"forced plain", "doc.md", false, true, 3},
		{"ext md", "doc.md", false, false, 1},
		{"ext markdown", "doc.markdown", false, false, 1},
		{"ext txt", "doc.txt", false, false, 3},
		{"ext upper", "DOC.MD", false, false, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := parseInput(tc.path, md, tc.forceMarkdown, tc.forcePl)
			if len(doc.Sentences) != tc.wantSentences {
				t.Errorf("sentences = %d, want %d", len(doc.Sentences), tc.wantSentences)
			}
		})
	}
}

// --- loadDictionary (check.go:190-208) ---

// Verifies: SW-REQ-028, SW-REQ-030, SW-REQ-031, SW-REQ-032, SYS-REQ-011
func TestLoadDictionaryMCDC(t *testing.T) {
	t.Run("sample", func(t *testing.T) {
		d, err := loadDictionary("", true, false)
		if d == nil || err != nil {
			t.Errorf("sample: got %v, %v", d, err)
		}
	})
	t.Run("no dictionary flag", func(t *testing.T) {
		// MCDC SW-REQ-030: dictionary_rules_disabled=T, no_dictionary_flag_given=T => TRUE
		d, err := loadDictionary("", false, true)
		if d != nil || err != nil {
			t.Errorf("no dictionary: got %v, %v", d, err)
		}
	})
	t.Run("no dictionary wins over sample", func(t *testing.T) {
		d, err := loadDictionary("", true, true)
		if d != nil || err != nil {
			t.Errorf("no dictionary over sample: got %v, %v", d, err)
		}
	})
	t.Run("default embedded", func(t *testing.T) {
		// MCDC SW-REQ-030: dictionary_rules_disabled=F, no_dictionary_flag_given=F => TRUE [no-action: this subtest asserts a live dictionary loads, so dictionary rules stay enabled when the flag is absent]
		// MCDC SW-REQ-031: dictionary_flag_given=F, dictionary_loads_through_public_api=F => TRUE [no-action: this subtest passes no path, so the file-loading branch cannot run; the assertion proves the embedded dictionary answered instead]
		// MCDC SW-REQ-032: embedded_dictionary_loaded=T => TRUE
		// MCDC SYS-REQ-011: dictionary_disable_supported=T, dictionary_override_supported=T, embedded_dictionary_default=T => TRUE
		d, err := loadDictionary("", false, false)
		if d == nil || err != nil {
			t.Fatalf("default embedded: got %v, %v", d, err)
		}
		if d.Len() < 1800 {
			t.Errorf("embedded Issue 9 dictionary too small: %d entries", d.Len())
		}
	})
	t.Run("bad file", func(t *testing.T) {
		p := writeFile(t, "bad.json", "{bad")
		if _, err := loadDictionary(p, false, false); err == nil {
			t.Error("bad file: want error")
		}
	})
	t.Run("valid file", func(t *testing.T) {
		// MCDC SW-REQ-031: dictionary_flag_given=T, dictionary_loads_through_public_api=T => TRUE
		d, err := loadDictionary(sampleDictPath, false, false)
		if d == nil || err != nil {
			t.Errorf("valid file: got %v, %v", d, err)
		}
	})
}

// Violation-row dispositions for the dictionary-resolution requirements. Each
// names the subtest above that fails if the violation ever becomes reachable.
//
//mcdc:ignore:defensive SW-REQ-030: dictionary_rules_disabled=F, no_dictionary_flag_given=T => FALSE -- the no-dictionary-flag subtest fails if --no-dictionary ever returns a live dictionary [reviewed: REVIEW-104]
//mcdc:ignore:defensive SW-REQ-031: dictionary_flag_given=T, dictionary_loads_through_public_api=F => FALSE -- check.go:215 reaches files only through the exported ste.LoadDictionary; the valid-file subtest fails if that path breaks [reviewed: REVIEW-105]
//mcdc:ignore:defensive SW-REQ-032: embedded_dictionary_loaded=F => FALSE -- the default-embedded subtest fails if the embedded dictionary ever stops loading [reviewed: REVIEW-108]
//mcdc:ignore:defensive SYS-REQ-011: dictionary_disable_supported=F, dictionary_override_supported=T, embedded_dictionary_default=T => FALSE -- the no-dictionary-flag subtest fails if the disable path breaks [reviewed: REVIEW-104]
//mcdc:ignore:defensive SYS-REQ-011: dictionary_disable_supported=T, dictionary_override_supported=F, embedded_dictionary_default=T => FALSE -- the valid-file subtest fails if the override path breaks [reviewed: REVIEW-105]
//mcdc:ignore:defensive SYS-REQ-011: dictionary_disable_supported=T, dictionary_override_supported=T, embedded_dictionary_default=F => FALSE -- the default-embedded subtest fails if the embedded default breaks [reviewed: REVIEW-108]

// --- readInput (check.go:213-230) ---

func TestReadInputMCDC(t *testing.T) {
	t.Run("stdin", func(t *testing.T) {
		withStdin(t, "hello\n")
		s, err := readInput("-")
		if s != "hello\n" || err != nil {
			t.Errorf("stdin: got %q, %v", s, err)
		}
	})
	t.Run("stdin BOM stripped", func(t *testing.T) {
		withStdin(t, "\ufeffhello")
		s, err := readInput("-")
		if s != "hello" || err != nil {
			t.Errorf("BOM: got %q, %v", s, err)
		}
	})
	t.Run("stdin error", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		_ = w.Close()
		_ = r.Close() // closed reader: ReadAll fails
		old := os.Stdin
		os.Stdin = r
		defer func() { os.Stdin = old }()
		if _, err := readInput("-"); err == nil {
			t.Error("stdin error: want error")
		} else if !strings.Contains(err.Error(), "reading stdin") {
			t.Errorf("stdin error must name stdin: %v", err)
		}
	})
	t.Run("file", func(t *testing.T) {
		p := writeFile(t, "doc.txt", "body")
		s, err := readInput(p)
		if s != "body" || err != nil {
			t.Errorf("file: got %q, %v", s, err)
		}
	})
	t.Run("missing", func(t *testing.T) {
		if _, err := readInput(filepath.Join(t.TempDir(), "nope.txt")); err == nil {
			t.Error("missing: want error")
		}
	})
	t.Run("directory", func(t *testing.T) {
		if _, err := readInput(t.TempDir()); err == nil {
			t.Error("directory: want error")
		}
	})
}

// --- dictionary inspect (dictionary.go:24-47) ---

func execDictionary(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	return captureOutput(t, func() error {
		cmd := newDictionaryCmd()
		cmd.SilenceUsage = true
		cmd.SilenceErrors = true
		cmd.SetArgs(args)
		return cmd.Execute()
	})
}

func TestDictionaryInspectMCDC(t *testing.T) {
	t.Run("valid text", func(t *testing.T) {
		stdout, _, err := execDictionary(t, "inspect", sampleDictPath)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stdout, "valid ste-dictionary/v1") {
			t.Errorf("text output: %q", stdout)
		}
	})
	t.Run("valid json", func(t *testing.T) {
		stdout, _, err := execDictionary(t, "inspect", sampleDictPath, "--format", "json")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stdout, `"schema": "ste-dictionary/v1"`) {
			t.Errorf("json output: %q", stdout)
		}
	})
	t.Run("invalid file", func(t *testing.T) {
		p := writeFile(t, "bad.json", "{bad")
		_, _, err := execDictionary(t, "inspect", p)
		ce, ok := err.(*cliError)
		if !ok {
			t.Fatalf("want cliError, got %T", err)
		}
		if ce.hint == "" {
			t.Error("inspect error must carry a fix hint")
		}
	})
	t.Run("unknown format", func(t *testing.T) {
		_, _, err := execDictionary(t, "inspect", sampleDictPath, "--format", "yaml")
		if err == nil || !strings.Contains(err.Error(), "unknown format") {
			t.Errorf("unknown format: %v", err)
		}
	})
}

// --- rules and version commands (misc.go) ---

func TestRulesCmdMCDC(t *testing.T) {
	t.Run("text", func(t *testing.T) {
		stdout, _, err := captureOutput(t, func() error {
			cmd := newRulesCmd()
			cmd.SetArgs([]string{})
			return cmd.Execute()
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stdout, "approved-words") {
			t.Errorf("text output must list rules: %q", stdout)
		}
	})
	t.Run("json", func(t *testing.T) {
		stdout, _, err := captureOutput(t, func() error {
			cmd := newRulesCmd()
			cmd.SetArgs([]string{"--format", "json"})
			return cmd.Execute()
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stdout, `"rules"`) {
			t.Errorf("json output: %q", stdout)
		}
	})
	t.Run("unknown format", func(t *testing.T) {
		_, _, err := captureOutput(t, func() error {
			cmd := newRulesCmd()
			cmd.SetArgs([]string{"--format", "yaml"})
			return cmd.Execute()
		})
		if err == nil || !strings.Contains(err.Error(), "unknown format") {
			t.Errorf("unknown format: %v", err)
		}
	})
}

func TestVersionCmdMCDC(t *testing.T) {
	t.Run("text", func(t *testing.T) {
		stdout, _, err := captureOutput(t, func() error {
			cmd := newVersionCmd()
			cmd.SetArgs([]string{})
			return cmd.Execute()
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stdout, "ste version") {
			t.Errorf("text output: %q", stdout)
		}
	})
	t.Run("json", func(t *testing.T) {
		stdout, _, err := captureOutput(t, func() error {
			cmd := newVersionCmd()
			cmd.SetArgs([]string{"--format", "json"})
			return cmd.Execute()
		})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(stdout, `"tool": "ste"`) {
			t.Errorf("json output: %q", stdout)
		}
	})
	t.Run("unknown format", func(t *testing.T) {
		_, _, err := captureOutput(t, func() error {
			cmd := newVersionCmd()
			cmd.SetArgs([]string{"--format", "yaml"})
			return cmd.Execute()
		})
		if err == nil || !strings.Contains(err.Error(), "unknown format") {
			t.Errorf("unknown format: %v", err)
		}
	})
}

// --- runCLI (main.go:36-51) ---

// withArgs sets os.Args while fn runs.
func withArgs(t *testing.T, args ...string) {
	t.Helper()
	old := os.Args
	os.Args = append([]string{"ste"}, args...)
	t.Cleanup(func() { os.Args = old })
}

func TestRunCLIClean(t *testing.T) {
	withArgs(t, "version")
	_, _, _ = captureOutput(t, func() error {
		if code := runCLI(); code != exitClean {
			t.Errorf("exit = %d, want %d", code, exitClean)
		}
		return nil
	})
}

// Verifies: SW-REQ-006, SW-REQ-027
// SW-REQ-006:error_handling:negative
// SW-REQ-027:error_handling:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestRunCLIErrorWithHint(t *testing.T) {
	t.Chdir(t.TempDir()) // no ste.yaml upward
	withArgs(t, "check", "no-such-file.md")
	_, stderr, _ := captureOutput(t, func() error {
		if code := runCLI(); code != exitError {
			t.Errorf("exit = %d, want %d", code, exitError)
		}
		return nil
	})
	if !strings.Contains(stderr, "error:") || !strings.Contains(stderr, "hint:") {
		t.Errorf("stderr must carry error and hint lines: %q", stderr)
	}
}

func TestRunCLIErrorWithoutHint(t *testing.T) {
	// A directory path fails with a cliError that has no hint.
	withArgs(t, "check", t.TempDir(), "--no-config")
	_, stderr, _ := captureOutput(t, func() error {
		if code := runCLI(); code != exitError {
			t.Errorf("exit = %d, want %d", code, exitError)
		}
		return nil
	})
	if !strings.Contains(stderr, "error:") || strings.Contains(stderr, "hint:") {
		t.Errorf("stderr must carry error and no hint line: %q", stderr)
	}
}

// Verifies: SYS-REQ-001, SYS-REQ-002, SW-REQ-027
// SYS-REQ-001:nominal:nominal
// SYS-REQ-002:nominal:nominal
// SW-REQ-027:determinism:nominal
// SW-REQ-027:error_handling:nominal
// SW-REQ-027:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestRunCLIFindingsExitCode(t *testing.T) {
	// findingsError is not a *cliError (hint check short-circuits) and
	// carries ExitCode() = 1.
	withStdin(t, "Utilize the valve.\n")
	withArgs(t, "check", "-", "--no-config", "--sample-dictionary", "--format", "json")
	captureOutput(t, func() error {
		if code := runCLI(); code != exitFindings {
			t.Errorf("exit = %d, want %d", code, exitFindings)
		}
		return nil
	})
}
