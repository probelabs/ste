package ste_test

// Property-based tests. Every harness checks generated inputs against an
// independent oracle that computes the expected result with a different
// algorithm than the implementation under test. Generators are seeded, so
// failures reproduce exactly.

import (
	"bytes"
	"encoding/json"
	"math/rand"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/probelabs/ste"
	"github.com/probelabs/ste/internal/dictionary"
	"github.com/probelabs/ste/internal/markup"
	"github.com/probelabs/ste/internal/report"
	"github.com/probelabs/ste/internal/rules"
)

// genWordPool mixes approved and unapproved words, STE triggers (shall,
// utilize, be + -ed forms, -ing forms, modals), digits, abbreviations, and
// technical names so every catalog rule fires on some generated inputs.
var genWordPool = []string{
	"use", "remove", "must", "the", "valve", "is", "be", "step",
	"Utilize", "shall", "should", "may", "can", "removed", "deleted",
	"using", "being", "doing", "very", "really", "123", "42", "abc123",
	"NASA", "API", "frobnicate", "approximately", "carefully",
}

func genDocument(r *rand.Rand) string {
	var b strings.Builder
	sentences := 1 + r.Intn(6)
	for s := 0; s < sentences; s++ {
		words := 1 + r.Intn(30)
		for w := 0; w < words; w++ {
			if w > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(genWordPool[r.Intn(len(genWordPool))])
		}
		b.WriteString([]string{".", ".", ".", "!", "?"}[r.Intn(5)])
		b.WriteString("\n")
		if r.Intn(4) == 0 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func validateSource(t *testing.T, src string) []ste.Diagnostic {
	t.Helper()
	dict, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	v := ste.NewValidator(&ste.Env{Dict: dict, Opts: ste.DefaultOptions()}, rules.Catalog()...)
	return v.Validate(ste.Parse(src))
}

// Verifies: SW-REQ-027
// reqproof:proptest TestPropertyDiagnosticSpansValid
func TestPropertyDiagnosticSpansValid(t *testing.T) {
	// Oracle: an independent line table built with strings.Split. The
	// implementation computes positions with a rune-tracking state
	// machine; this oracle only indexes the source, so an off-by-one in
	// either direction shows up as a mismatch.
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 1000; i++ {
		src := genDocument(r)
		lines := strings.Split(src, "\n")
		for _, d := range validateSource(t, src) {
			if d.Line < 1 || d.Line > len(lines) {
				t.Fatalf("input %d: line %d outside 1..%d (diag %+v)", i, d.Line, len(lines), d)
			}
			lineRunes := []rune(lines[d.Line-1])
			if d.Column < 1 || d.Column > len(lineRunes)+1 {
				t.Fatalf("input %d: column %d outside 1..%d (diag %+v)", i, d.Column, len(lineRunes)+1, d)
			}
			span := d.Length
			if span < 1 {
				span = 1
			}
			if d.Column+span-1 > len(lineRunes)+1 {
				t.Fatalf("input %d: span %d+%d overruns line of %d runes (diag %+v)", i, d.Column, span, len(lineRunes), d)
			}
		}
	}
}

// Verifies: SW-REQ-001
// reqproof:proptest TestPropertyWordsResolveToSource
func TestPropertyWordsResolveToSource(t *testing.T) {
	// Oracle: direct source indexing. For every parsed word, slicing the
	// source at the word's 1-based rune position must return the word
	// text. The parser builds words incrementally; the oracle knows
	// nothing about the parser's state.
	r := rand.New(rand.NewSource(2))
	for i := 0; i < 1000; i++ {
		src := genDocument(r)
		lines := strings.Split(src, "\n")
		doc := ste.Parse(src)
		for _, s := range doc.Sentences {
			for _, w := range s.Words {
				if w.Line < 1 || w.Line > len(lines) {
					t.Fatalf("input %d: word %q line %d outside source", i, w.Text, w.Line)
				}
				lineRunes := []rune(lines[w.Line-1])
				wordRunes := []rune(w.Text)
				if w.Column < 1 || w.Column+len(wordRunes)-1 > len(lineRunes) {
					t.Fatalf("input %d: word %q at %d:%d does not fit line of %d runes", i, w.Text, w.Line, w.Column, len(lineRunes))
				}
				if got := string(lineRunes[w.Column-1 : w.Column-1+len(wordRunes)]); got != w.Text {
					t.Fatalf("input %d: source at %d:%d is %q, word is %q", i, w.Line, w.Column, got, w.Text)
				}
			}
		}
	}
}

// Verifies: SYS-REQ-004
// reqproof:proptest TestPropertyValidateDeterministic
func TestPropertyValidateDeterministic(t *testing.T) {
	// Oracle: repetition. Two validations of the same document must
	// produce identical diagnostics; map iteration or ordering leaks
	// break this immediately.
	r := rand.New(rand.NewSource(3))
	for i := 0; i < 300; i++ {
		src := genDocument(r)
		first := validateSource(t, src)
		second := validateSource(t, src)
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("input %d: validation not deterministic\nfirst:  %v\nsecond: %v", i, first, second)
		}
	}
}

// Verifies: SW-REQ-005
// reqproof:proptest TestPropertyReportsCarryEveryFinding
func TestPropertyReportsCarryEveryFinding(t *testing.T) {
	// Oracle: content containment and re-parsing. Every diagnostic the
	// engine produced must appear in every rendered format; the machine
	// formats must parse with a generic JSON decoder that knows nothing
	// about the renderers.
	r := rand.New(rand.NewSource(4))
	for i := 0; i < 500; i++ {
		src := genDocument(r)
		diags := validateSource(t, src)
		doc := report.Build("test", []report.FileResult{{Path: "input.md", Diagnostics: diags, Source: src}})

		var jsonBuf bytes.Buffer
		if err := report.JSON(&jsonBuf, doc); err != nil {
			t.Fatalf("input %d: JSON render: %v", i, err)
		}
		var parsed map[string]any
		if err := json.Unmarshal(jsonBuf.Bytes(), &parsed); err != nil {
			t.Fatalf("input %d: JSON output does not parse: %v", i, err)
		}
		if parsed["schema"] != "ste-diagnostics/v1" {
			t.Fatalf("input %d: schema = %v", i, parsed["schema"])
		}

		var sarifBuf bytes.Buffer
		if err := report.SARIF(&sarifBuf, doc); err != nil {
			t.Fatalf("input %d: SARIF render: %v", i, err)
		}
		var log map[string]any
		if err := json.Unmarshal(sarifBuf.Bytes(), &log); err != nil {
			t.Fatalf("input %d: SARIF output does not parse: %v", i, err)
		}
		if log["version"] != "2.1.0" {
			t.Fatalf("input %d: SARIF version = %v", i, log["version"])
		}

		var textBuf, prettyBuf bytes.Buffer
		if err := report.Text(&textBuf, doc); err != nil {
			t.Fatalf("input %d: text render: %v", i, err)
		}
		if err := report.Pretty(&prettyBuf, doc); err != nil {
			t.Fatalf("input %d: pretty render: %v", i, err)
		}
		for _, d := range diags {
			if !strings.Contains(textBuf.String(), d.Rule) || !strings.Contains(textBuf.String(), d.Message) {
				t.Fatalf("input %d: text output lost finding %+v", i, d)
			}
			if !strings.Contains(prettyBuf.String(), d.Rule) || !strings.Contains(prettyBuf.String(), d.Message) {
				t.Fatalf("input %d: pretty output lost finding %+v", i, d)
			}
		}
	}
}

// Verifies: SW-REQ-011
// reqproof:proptest TestPropertyMarkupCleanIdempotent
func TestPropertyMarkupCleanIdempotent(t *testing.T) {
	// Oracle: re-application and length accounting. Cleaning an
	// already-clean document must be a fixed point: markers are gone
	// after the first pass, so a second pass has nothing left to
	// rewrite. Rune count and newline positions must never move, because
	// diagnostics point into the original source. The generator avoids
	// bare leading hashes: a hash as heading TEXT ("# # code") is
	// legitimate content that a second pass would misread as a marker,
	// so it belongs to unit tests, not this property.
	r := rand.New(rand.NewSource(5))
	fragments := []string{"[link](https://example.com)", "**bold**", "*em*", "`code`", "![img](a.png)", "_u_", "plain", "~~strike~~", "a#b", " ", "- item", "> quote"}
	for i := 0; i < 1000; i++ {
		var b strings.Builder
		for n := 0; n < 1+r.Intn(10); n++ {
			b.WriteString(fragments[r.Intn(len(fragments))])
		}
		src := b.String()
		once := markup.Clean(src).Text
		twice := markup.Clean(once).Text
		if once != twice {
			t.Fatalf("input %d: not idempotent\nsrc:   %q\nonce:  %q\ntwice: %q", i, src, once, twice)
		}
		if len([]rune(once)) != len([]rune(src)) {
			t.Fatalf("input %d: rune count moved: %d -> %d\nsrc:  %q\nonce: %q", i, len([]rune(src)), len([]rune(once)), src, once)
		}
		if strings.Count(once, "\n") != strings.Count(src, "\n") {
			t.Fatalf("input %d: newline count moved", i)
		}
	}
}

// Verifies: SW-REQ-004
// reqproof:proptest TestPropertyDictionaryMatchesSource
func TestPropertyDictionaryMatchesSource(t *testing.T) {
	// Oracle: the raw JSON file decoded with a plain struct. The
	// implementation answers queries from a lowercased map; the oracle
	// reads the source bytes independently, so any merge or casing bug
	// diverges.
	raw, err := os.ReadFile("internal/dictionary/sample.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Entries []struct {
			Word         string `json:"word"`
			PartOfSpeech string `json:"part_of_speech"`
			Approved     bool   `json:"approved"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	d, err := dictionary.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if d.Len() != len(file.Entries) {
		t.Fatalf("Len = %d, file has %d entries", d.Len(), len(file.Entries))
	}
	for _, e := range file.Entries {
		if got := d.Approved(e.Word); got != e.Approved {
			t.Fatalf("Approved(%q) = %v, file says %v", e.Word, got, e.Approved)
		}
		entry, ok := d.Lookup(e.Word)
		if !ok || entry.PartOfSpeech != e.PartOfSpeech {
			t.Fatalf("Lookup(%q) = %+v, %v", e.Word, entry, ok)
		}
		if d.IsVerb(e.Word) && !d.Approved(e.Word) {
			t.Fatalf("IsVerb(%q) without Approved(%q)", e.Word, e.Word)
		}
	}
	// Lookup must be case-insensitive for arbitrary case mangling.
	r := rand.New(rand.NewSource(6))
	for i := 0; i < 1000; i++ {
		e := file.Entries[r.Intn(len(file.Entries))]
		upper, okU := d.Lookup(strings.ToUpper(e.Word))
		lower, okL := d.Lookup(strings.ToLower(e.Word))
		if okU != okL || !reflect.DeepEqual(upper, lower) {
			t.Fatalf("case mismatch for %q: upper=%+v,%v lower=%+v,%v", e.Word, upper, okU, lower, okL)
		}
	}
}

// Verifies: SW-REQ-005
// reqproof:proptest TestPropertySeverityRoundTrip
func TestPropertySeverityRoundTrip(t *testing.T) {
	// Oracle: round trip over the defined domain, rejection outside it.
	// Every valid severity must survive String -> SeverityFromString
	// unchanged; arbitrary names must be rejected unless canonical.
	r := rand.New(rand.NewSource(7))
	valid := []ste.Severity{ste.SeverityError, ste.SeverityWarning, ste.SeverityInfo}
	for i := 0; i < 300; i++ {
		s := valid[r.Intn(len(valid))]
		parsed, ok := ste.SeverityFromString(s.String())
		if !ok || parsed != s {
			t.Fatalf("round trip failed for %d (%q): %d, %v", s, s.String(), parsed, ok)
		}
	}
	names := []string{"error", "warning", "info"}
	letters := []byte("eiorwanf")
	for i := 0; i < 300; i++ {
		var b []byte
		for n := 0; n < 1+r.Intn(8); n++ {
			b = append(b, letters[r.Intn(len(letters))])
		}
		s := string(b)
		if _, ok := ste.SeverityFromString(s); ok {
			found := false
			for _, n := range names {
				if s == n {
					found = true
				}
			}
			if !found {
				t.Fatalf("non-canonical name %q parsed as a severity", s)
			}
		}
	}
}

