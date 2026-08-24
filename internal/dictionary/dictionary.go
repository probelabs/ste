// Package dictionary loads and queries an ASD-STE100 approved-word dictionary
// in the ste-dictionary/v1 JSON format. The official ASD dictionary is
// licensed; users supply their own file. A small sample dictionary ships for
// tests and demos.
package dictionary

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Implements: SW-REQ-004, INT-REQ-002

// Schema is the dictionary file format identifier.
const Schema = "ste-dictionary/v1"

// Entry is one dictionary word.
type Entry struct {
	Word         string   `json:"word"`
	PartOfSpeech string   `json:"part_of_speech"`
	Approved     bool     `json:"approved"`
	Alternatives []string `json:"alternatives,omitempty"`
	Note         string   `json:"note,omitempty"`
}

// Dictionary answers approved-word queries.
type Dictionary struct {
	entries map[string]Entry // lowercase word -> entry
	count   int
}

type fileFormat struct {
	Schema  string  `json:"schema"`
	Entries []Entry `json:"entries"`
}

// Load reads a ste-dictionary/v1 JSON file. A malformed file returns an error
// that names the file and the first invalid entry.
func Load(path string) (*Dictionary, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("dictionary %s: %w", path, err)
	}
	var f fileFormat
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("dictionary %s: invalid JSON: %w", path, err)
	}
	if f.Schema != Schema {
		return nil, fmt.Errorf("dictionary %s: schema is %q, want %q", path, f.Schema, Schema)
	}
	d := &Dictionary{entries: make(map[string]Entry, len(f.Entries))}
	for i, e := range f.Entries {
		if e.Word == "" || e.PartOfSpeech == "" {
			return nil, fmt.Errorf("dictionary %s: entry %d lacks word or part_of_speech", path, i)
		}
		key := strings.ToLower(e.Word)
		d.entries[key] = e
	}
	d.count = len(f.Entries)
	return d, nil
}

// Len returns the number of entries.
func (d *Dictionary) Len() int { return d.count }

// Lookup finds an entry by word, case-insensitively. The second return value
// reports whether the word is in the dictionary at all.
func (d *Dictionary) Lookup(word string) (Entry, bool) {
	e, ok := d.entries[strings.ToLower(word)]
	return e, ok
}

// Approved reports whether the word is an approved dictionary word.
func (d *Dictionary) Approved(word string) bool {
	e, ok := d.Lookup(word)
	return ok && e.Approved
}

// IsVerb reports whether the word is an approved verb. The sentence-length
// rule uses this to tell an instruction sentence from a descriptive one.
func (d *Dictionary) IsVerb(word string) bool {
	e, ok := d.Lookup(word)
	return ok && e.Approved && e.PartOfSpeech == "verb"
}

// sampleJSON is the embedded sample dictionary. It is a demo and test
// fixture, not the licensed ASD-STE100 dictionary.
//
//go:embed sample.json
var sampleJSON []byte

// Sample returns the embedded sample dictionary.
func Sample() (*Dictionary, error) {
	var f fileFormat
	if err := json.Unmarshal(sampleJSON, &f); err != nil {
		return nil, fmt.Errorf("embedded sample dictionary: %w", err)
	}
	d := &Dictionary{entries: make(map[string]Entry, len(f.Entries))}
	for _, e := range f.Entries {
		d.entries[strings.ToLower(e.Word)] = e
	}
	d.count = len(f.Entries)
	return d, nil
}
