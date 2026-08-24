// Package ste validates text against ASD-STE100 Simplified Technical English.
//
// The package exposes a small stable API: build a Document from source text,
// configure a Validator with rules and a Dictionary, and read the resulting
// Diagnostics. The CLI in cmd/ste is a thin wrapper over this API.
package ste

import (
	"sort"

	"github.com/probelabs/ste/internal/dictionary"
	"github.com/probelabs/ste/internal/text"
)

// Implements: SYS-REQ-004, INT-REQ-001

// Severity ranks a Diagnostic.
type Severity int

const (
	// SeverityError is a hard STE violation.
	SeverityError Severity = iota
	// SeverityWarning is a likely violation or a heuristic finding.
	SeverityWarning
	// SeverityInfo is advisory.
	SeverityInfo
)

// String returns the lowercase severity name used in machine output.
func (s Severity) String() string {
	switch s {
	case SeverityError:
		return "error"
	case SeverityWarning:
		return "warning"
	default:
		return "info"
	}
}

// SeverityFromString parses a severity name.
func SeverityFromString(s string) (Severity, bool) {
	switch s {
	case "error":
		return SeverityError, true
	case "warning":
		return SeverityWarning, true
	case "info":
		return SeverityInfo, true
	default:
		return SeverityError, false
	}
}

// Diagnostic is one rule finding with a 1-based source location.
type Diagnostic struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"-"`
	Message  string   `json:"message"`
	Line     int      `json:"line"`
	Column   int      `json:"column"`
}

// Sentence is one sentence of source text.
type Sentence = text.Sentence

// Document is parsed source text ready for validation.
type Document struct {
	Source    string
	Sentences []Sentence
}

// Parse splits source text into sentences.
func Parse(source string) *Document {
	return &Document{Source: source, Sentences: text.Split(source)}
}

// Dictionary is the approved-word dictionary type.
type Dictionary = dictionary.Dictionary

// LoadDictionary reads a ste-dictionary/v1 JSON dictionary file.
func LoadDictionary(path string) (*Dictionary, error) {
	return dictionary.Load(path)
}

// SampleDictionary returns the embedded sample dictionary for tests and demos.
func SampleDictionary() (*Dictionary, error) {
	return dictionary.Sample()
}

// Rule is one deterministic ASD-STE100 checker. Rules register with the
// catalog in internal/rules; the engine executes every registered rule.
type Rule interface {
	// ID is the stable rule identifier, for example "sentence-length".
	ID() string
	// Description is one STE sentence that states what the rule checks.
	Description() string
	// Check examines a Document. dict may be nil; rules that need a
	// dictionary must report nothing when it is nil.
	Check(d *Document, dict *Dictionary) []Diagnostic
}

// Validator runs a set of rules over Documents.
type Validator struct {
	dict  *Dictionary
	rules []Rule
}

// NewValidator builds a Validator. Rules execute in the order given.
func NewValidator(dict *Dictionary, rules ...Rule) *Validator {
	return &Validator{dict: dict, rules: rules}
}

// Validate runs every registered rule and returns diagnostics sorted by
// source position, then rule id. The result is deterministic.
func (v *Validator) Validate(d *Document) []Diagnostic {
	var diags []Diagnostic
	for _, r := range v.rules {
		diags = append(diags, r.Check(d, v.dict)...)
	}
	sort.SliceStable(diags, func(i, j int) bool {
		if diags[i].Line != diags[j].Line {
			return diags[i].Line < diags[j].Line
		}
		if diags[i].Column != diags[j].Column {
			return diags[i].Column < diags[j].Column
		}
		return diags[i].Rule < diags[j].Rule
	})
	return diags
}
