// Package dictionary loads and queries an ASD-STE100 approved-word dictionary
// in the ste-dictionary/v1 JSON format. An ASD-STE100 Issue 9 dictionary is
// embedded as the default (see THIRD_PARTY_NOTICES.md); users can supply
// their own file. A small sample dictionary ships for tests and demos.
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
	// Forms lists the approved inflected forms (plurals, verb forms). An
	// empty list means only the base form is approved.
	Forms []string `json:"forms,omitempty"`
	// Abbreviation marks an approved abbreviation entry.
	Abbreviation bool `json:"abbreviation,omitempty"`
	// TechnicalName marks a project technical name merged from the config.
	TechnicalName bool   `json:"technical_name,omitempty"`
	Note          string `json:"note,omitempty"`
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
		if prev, dup := d.entries[key]; dup {
			// A word approved as more than one part of speech merges into
			// one entry: parts of speech and forms unite.
			e = mergeEntries(prev, e)
			d.count--
		}
		d.entries[key] = e
	}
	d.count = len(d.entries)
	return d, nil
}

// MergeFile reads a ste-dictionary/v1 JSON file and overlays its entries onto
// the dictionary: each file entry replaces the entry of its word, and absent
// words are added. It is the merge loader for domain dictionaries that extend
// the shipped vocabulary. A malformed file returns an error that names the
// file and the first invalid entry; the dictionary is unchanged.
func (d *Dictionary) MergeFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("dictionary %s: %w", path, err)
	}
	var f fileFormat
	if err := json.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("dictionary %s: invalid JSON: %w", path, err)
	}
	if f.Schema != Schema {
		return fmt.Errorf("dictionary %s: schema is %q, want %q", path, f.Schema, Schema)
	}
	return d.MergeEntries(f.Entries...)
}

// mergeEntries combines two entries for one word.
func mergeEntries(a, b Entry) Entry {
	out := a
	if !strings.Contains(out.PartOfSpeech, b.PartOfSpeech) {
		out.PartOfSpeech += "/" + b.PartOfSpeech
	}
	out.Approved = a.Approved || b.Approved
	seen := map[string]bool{}
	forms := out.Forms[:0:0]
	for _, f := range append(append([]string{}, a.Forms...), b.Forms...) {
		if !seen[f] {
			seen[f] = true
			forms = append(forms, f)
		}
	}
	out.Forms = forms
	out.Alternatives = append(append([]string{}, a.Alternatives...), b.Alternatives...)
	out.Abbreviation = a.Abbreviation || b.Abbreviation
	out.TechnicalName = a.TechnicalName || b.TechnicalName
	return out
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
	return ok && e.Approved && strings.Contains(e.PartOfSpeech, "verb")
}

// sampleJSON is the embedded sample dictionary. It is a demo and test
// fixture, not the licensed ASD-STE100 dictionary.
//
//go:embed sample.json
var sampleJSON []byte

// fullJSON is the embedded ASD-STE100 Issue 9 dictionary, converted to
// ste-dictionary/v1 from the extraction published by
// github.com/sourdough-bread/asd-ste100-checker. See THIRD_PARTY_NOTICES.md.
//
//go:embed ste100.json
var fullJSON []byte

// loadEmbedded parses an embedded dictionary file.
func loadEmbedded(data []byte, name string) (*Dictionary, error) {
	var f fileFormat
	//mcdc:ignore:defensive err != nil=T => T -- the JSON is embedded at build time; a corrupt embed cannot occur at runtime and dictionary tests pin the bytes [reviewed: REVIEW-66]
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("embedded %s dictionary: %w", name, err)
	}
	d := &Dictionary{entries: make(map[string]Entry, len(f.Entries))}
	for i, e := range f.Entries {
		//mcdc:ignore:defensive e.Word == ""=T, e.PartOfSpeech == ""=T => T -- the embedded JSON is validated at conversion time and pinned by TestFullLoads and TestSampleLoads; a bad entry cannot occur at runtime [reviewed: REVIEW-66]
		if e.Word == "" || e.PartOfSpeech == "" {
			return nil, fmt.Errorf("embedded %s dictionary: entry %d lacks word or part_of_speech", name, i)
		}
		key := strings.ToLower(e.Word)
		if prev, dup := d.entries[key]; dup {
			e = mergeEntries(prev, e)
			d.count--
		}
		d.entries[key] = e
	}
	d.count = len(d.entries)
	return d, nil
}

// Sample returns the embedded sample dictionary.
func Sample() (*Dictionary, error) {
	return loadEmbedded(sampleJSON, "sample")
}

// Full returns the embedded ASD-STE100 Issue 9 dictionary. It is the default
// dictionary for the CLI.
func Full() (*Dictionary, error) {
	return loadEmbedded(fullJSON, "ste100")
}

// MergeEntries overlays entries onto the dictionary, replacing the entry of
// every overlaid word. An overlay is a project decision about a word: it wins
// over the shipped entry wholesale, so alternatives and forms of the replaced
// entry do not survive. A word absent from the dictionary is added. Each
// entry needs a word and a part of speech, like dictionary files do.
//
// Implements: SW-REQ-023
func (d *Dictionary) MergeEntries(entries ...Entry) error {
	for i, e := range entries {
		if e.Word == "" || e.PartOfSpeech == "" {
			return fmt.Errorf("overlay entry %d lacks word or part_of_speech", i)
		}
		key := strings.ToLower(e.Word)
		if _, exists := d.entries[key]; !exists {
			d.count++
		}
		d.entries[key] = e
	}
	return nil
}

// AddTechnicalNames merges project technical names into the dictionary as
// approved noun entries. A name that already exists keeps its entry.
func (d *Dictionary) AddTechnicalNames(names []string) {
	for _, n := range names {
		key := strings.ToLower(n)
		if _, ok := d.entries[key]; ok {
			continue
		}
		d.entries[key] = Entry{Word: n, PartOfSpeech: "noun", Approved: true, TechnicalName: true}
		d.count++
	}
}

// IsApprovedAbbreviation reports whether the token is an approved abbreviation.
func (d *Dictionary) IsApprovedAbbreviation(token string) bool {
	if e, ok := d.LookupAbbreviation(token); ok {
		return e.Approved && e.Abbreviation
	}
	return false
}

// LookupAbbreviation finds an abbreviation entry with or without the trailing
// period.
func (d *Dictionary) LookupAbbreviation(token string) (Entry, bool) {
	t := strings.ToLower(token)
	for _, key := range []string{t, t + ".", strings.TrimSuffix(t, ".")} {
		if e, ok := d.entries[key]; ok {
			return e, true
		}
	}
	return Entry{}, false
}

// KnowsForm reports whether the word is a declared inflected form of an
// entry ("has" for "have"), whatever the approval status. Short words such
// as "has" have no strippable stem, so only the declared forms prove them.
// The numbers rule uses this to tell English words from unit symbols.
func (d *Dictionary) KnowsForm(word string) bool {
	for _, e := range d.entries {
		for _, f := range e.Forms {
			if strings.EqualFold(f, word) {
				return true
			}
		}
	}
	return false
}

// FormApproved reports whether word is an approved form: either the base entry
// or a form listed on the entry. The second return value is the base entry
// when the word resolves to one.
func (d *Dictionary) FormApproved(word string) (Entry, bool, bool) {
	if e, ok := d.Lookup(word); ok {
		return e, e.Approved, true
	}
	for _, base := range stems(word) {
		e, ok := d.Lookup(base)
		if !ok {
			continue
		}
		for _, f := range e.Forms {
			if strings.EqualFold(f, word) {
				return e, e.Approved, true
			}
		}
		return e, false, true
	}
	return Entry{}, false, false
}

// stems generates candidate base forms for an inflected word, most specific
// first.
func stems(word string) []string {
	w := strings.ToLower(word)
	var out []string
	add := func(b string) {
		if len(b) > 2 { // proof:domain-exempt: stem quality guard rejects degenerate two-letter stems; a dictionary heuristic, not a spec domain
			out = append(out, b)
		}
	}
	switch {
	case strings.HasSuffix(w, "ies"):
		add(w[:len(w)-3] + "y")
		add(w[:len(w)-1])
	case strings.HasSuffix(w, "ied"):
		add(w[:len(w)-3] + "y")
		add(w[:len(w)-2])
	case strings.HasSuffix(w, "es"):
		add(w[:len(w)-2])
		add(w[:len(w)-1])
	case strings.HasSuffix(w, "s"):
		add(w[:len(w)-1])
	case strings.HasSuffix(w, "ing"):
		add(w[:len(w)-3])
		add(w[:len(w)-3] + "e")
	case strings.HasSuffix(w, "ed"):
		add(w[:len(w)-2])
		add(w[:len(w)-1])
		add(w[:len(w)-2] + "e")
	}
	return out
}
