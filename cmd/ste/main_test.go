package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Verifies: SW-REQ-006, INT-REQ-003

// buildCLI compiles the ste binary once per test run.
func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "ste")
	cmd := exec.Command("go", "build", "-o", bin, ".")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

func run(t *testing.T, bin string, stdin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if exitErr, ok := err.(*exec.ExitError); ok {
		code = exitErr.ExitCode()
	} else if err != nil {
		t.Fatalf("run: %v", err)
	}
	return stdout.String(), stderr.String(), code
}

func TestExitClean(t *testing.T) {
	bin := buildCLI(t)
	_, _, code := run(t, bin, "Remove the valve.\n", "check", "-", "--sample-dictionary")
	if code != 0 {
		t.Errorf("exit = %d, want 0", code)
	}
}

func TestExitFindings(t *testing.T) {
	bin := buildCLI(t)
	stdout, _, code := run(t, bin, "Utilize the valve.\n", "check", "-", "--sample-dictionary", "--format", "json")
	if code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Fatalf("stdout is not JSON: %v", err)
	}
	if parsed["schema"] != "ste-diagnostics/v1" {
		t.Errorf("schema = %v", parsed["schema"])
	}
}

func TestExitErrorMissingFile(t *testing.T) {
	bin := buildCLI(t)
	_, stderr, code := run(t, bin, "", "check", "does-not-exist.md")
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr, "error:") || !strings.Contains(stderr, "hint:") {
		t.Errorf("stderr must carry error and hint: %q", stderr)
	}
}

func TestExitErrorBadDictionary(t *testing.T) {
	bin := buildCLI(t)
	bad := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(bad, []byte("{bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, code := run(t, bin, "text\n", "check", "-", "--dictionary", bad)
	if code != 2 {
		t.Errorf("exit = %d, want 2", code)
	}
}

func TestRulesJSON(t *testing.T) {
	bin := buildCLI(t)
	stdout, _, code := run(t, bin, "", "rules", "--format", "json")
	if code != 0 {
		t.Fatalf("exit = %d", code)
	}
	var parsed struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
	}
	if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Rules) != 13 {
		t.Errorf("got %d rules, want 13", len(parsed.Rules))
	}
}

func TestDictionaryInspect(t *testing.T) {
	bin := buildCLI(t)
	_, _, code := run(t, bin, "", "dictionary", "inspect", "../../internal/dictionary/sample.json")
	if code != 0 {
		t.Errorf("exit = %d, want 0", code)
	}
}
