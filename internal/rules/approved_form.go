package rules

import (
	"fmt"
	"strings"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-020

// ApprovedForm flags an inflected form that the dictionary entry does not
// list. Dictionary entries declare their approved forms; a form that resolves
// to an approved base but is not listed is a warning.
//
// An inflection whose BASE is unapproved or unknown is not a form finding:
// the base word family is already the approved-words rule's report, and a
// second finding for the same defect is double reporting. Only an approved
// base with an unlisted form is reported here.
//
// STE convention: a REGULAR plural of an approved noun stays acceptable even
// when the entry does not list it. Entries that declare explicit plural Forms
// keep matching first (Dictionary.FormApproved); unlisted regular plurals are
// then resolved by a conservative morphological strip whose singular must be
// an APPROVED NOUN entry. Verb/adverb forms ("activates", "turned") and
// irregular plurals ("children") are unaffected: without an approved-noun
// singular they keep reporting exactly as before.
type ApprovedForm struct{}

// ID returns the rule identifier.
func (ApprovedForm) ID() string { return "approved-form" }

// Section returns the ASD-STE100 section the rule maps to.
func (ApprovedForm) Section() string { return "1" }

// Description states what the rule checks.
func (ApprovedForm) Description() string {
	return "Use only the approved forms of an approved word."
}

// Check examines every word. Without a dictionary the rule reports nothing.
func (r ApprovedForm) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for _, w := range s.Words {
			if skippable(w.Text) {
				continue
			}
			if _, known := env.Dict.Lookup(w.Text); known {
				continue // the base form itself
			}
			base, approved, resolved := env.Dict.FormApproved(w.Text)
			// The base must be an approved word: an unapproved base family is
			// the approved-words rule's report, not a second finding here.
			//mcdc:ignore:defensive resolved=T, !approved=T, base.Approved=T, base.Word != ""=F => F -- FormApproved only reports resolved with a real base entry, so base.Word is never empty here [reviewed: REVIEW-109]
			if resolved && !approved && base.Approved && base.Word != "" {
				if pluralOfApprovedNoun(env.Dict, w.Text) {
					continue // regular plural of an approved noun: acceptable
				}
				diags = append(diags, ste.Diagnostic{
					Rule:     r.ID(),
					Severity: ste.SeverityWarning,
					Message: fmt.Sprintf("%q is an unapproved form of %q",
						w.Text, base.Word),
					Suggestion: fmt.Sprintf("use an approved form of %q: %s",
						base.Word, formsList(append([]string{base.Word}, base.Forms...))),
					Line: w.Line, Column: w.Column, Length: len([]rune(w.Text)),
				})
			}
		}
	}
	return diags
}

func formsList(forms []string) string {
	//mcdc:ignore:defensive len(forms) == 0=T => T -- the only caller prepends the base word, so the slice is never empty [reviewed: REVIEW-68]
	if len(forms) == 0 {
		return "base form only"
	}
	out := "base form"
	for _, f := range forms {
		out += ", " + f
	}
	return out
}

// pluralOfApprovedNoun reports whether word is a regular English plural whose
// singular is an approved NOUN entry. The strip only GENERATES candidates;
// the dictionary confirms them, so irregular plurals ("children") and
// non-noun stems (verb "activate" behind "activates") never pass.
func pluralOfApprovedNoun(dict *ste.Dictionary, word string) bool {
	for _, singular := range regularNounSingulars(word) {
		if e, ok := dict.Lookup(singular); ok && e.Approved && strings.Contains(e.PartOfSpeech, "noun") {
			return true
		}
	}
	return false
}

// regularNounSingulars returns conservative singular candidates for a regular
// plural, most specific first. Only words ending in "s" produce candidates:
// ies→y ("entries"→"entry"), es→""/"e" ("boxes"→"box", "statuses"→"status",
// "notes"→"note"), s→"" ("values"→"value"). Length and "ss" guards reject
// degenerate strips ("ies" alone, "class"); anything left is still subject to
// the approved-noun dictionary check in pluralOfApprovedNoun.
func regularNounSingulars(word string) []string {
	w := strings.ToLower(word)
	switch {
	case strings.HasSuffix(w, "ies") && len(w) >= 4: // proof:domain-exempt: plural strip quality guard rejects degenerate one-letter stems like ies itself; a morphology heuristic, not a spec domain
		return []string{w[:len(w)-3] + "y"}
	case strings.HasSuffix(w, "es") && len(w) >= 3: // proof:domain-exempt: plural strip quality guard rejects degenerate empty stems like es itself; a morphology heuristic, not a spec domain
		return []string{w[:len(w)-2], w[:len(w)-1]}
	case strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") && len(w) >= 3: // proof:domain-exempt: plural strip quality guard rejects degenerate empty stems like s itself; a morphology heuristic, not a spec domain
		return []string{w[:len(w)-1]}
	}
	return nil
}
