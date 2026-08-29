package rules

import (
	"fmt"
	"strings"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-013

// IngForm flags an -ing word the dictionary does not approve. ASD-STE100 does
// not permit the -ing form as a verb or gerund; approved technical names and
// dictionary-approved -ing words are exempt.
//
// A word ending in -ing that no verb evidence supports is read as a noun or
// technical name — both permitted — and stays silent. Verb evidence is:
//   - the dictionary knows the word's stem as a verb entry, approved or not
//     ("dropping" of the verb "drop"), or
//   - an auxiliary or the infinitive marker "to" introduces the word in its
//     sentence ("is parsing", "to parse" rewritten as "to parsing").
//
// Calibration on a requirements corpus showed the unguarded check misreads
// technical nouns ("string", "sibling") and identifiers as gerunds.
type IngForm struct{}

// ID returns the rule identifier.
func (IngForm) ID() string { return "ing-form" }

// Section returns the ASD-STE100 section the rule maps to.
func (IngForm) Section() string { return "3" }

// Description states what the rule checks.
func (IngForm) Description() string {
	return "Do not use the -ing form unless the dictionary approves the word."
}

// Check examines every word. Without a dictionary the rule reports nothing.
func (r IngForm) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	if env.Dict == nil {
		return nil
	}
	var diags []ste.Diagnostic
	for _, s := range d.Sentences {
		for i, w := range s.Words {
			lw := strings.ToLower(w.Text)
			if !strings.HasSuffix(lw, "ing") || len(lw) <= 5 { // proof:domain-exempt: heuristic false-positive guard for short ing words like ring; STE gives no length bound
				continue
			}
			//mcdc:ignore:defensive isTechnicalName(env.Dict, w.Text)=T => T -- technical-name entries are always approved, so Approved above short-circuits before this can be true [reviewed: REVIEW-69]
			if env.Dict.Approved(w.Text) || isTechnicalName(env.Dict, w.Text) {
				continue
			}
			// No dictionary approval: only verb evidence makes the word an
			// -ing verb form; otherwise it reads as a permitted noun or
			// technical name.
			if !ingVerbEvidence(env.Dict, s, i) {
				continue
			}
			diags = append(diags, ste.Diagnostic{
				Rule:       r.ID(),
				Severity:   ste.SeverityWarning,
				Message:    fmt.Sprintf("%q uses the -ing form", w.Text),
				Suggestion: "use the infinitive or an approved form",
				Line:       w.Line, Column: w.Column, Length: len([]rune(w.Text)),
			})
		}
	}
	return diags
}

// ingAuxiliaries are the closed-class verbs and the infinitive marker that
// introduce a progressive -ing form ("is parsing", "kept parsing").
// proof:domain-exempt: ASD-STE100 names no auxiliary list; the class is
// closed Standard English grammar.
var ingAuxiliaries = map[string]bool{
	"am": true, "is": true, "are": true, "was": true, "were": true,
	"be": true, "been": true, "being": true,
	"have": true, "has": true, "had": true,
	"do": true, "does": true, "did": true,
	"will": true, "would": true, "shall": true, "should": true,
	"can": true, "could": true, "may": true, "might": true, "must": true,
	"to": true,
}

// ingVerbEvidence reports whether the sentence gives verb evidence for the
// -ing word at index i: the dictionary knows a verb stem of the word, or an
// auxiliary introduces it.
func ingVerbEvidence(dict *ste.Dictionary, s ste.Sentence, i int) bool {
	if ingOfVerbStem(dict, s.Words[i].Text) {
		return true
	}
	return i > 0 && ingAuxiliaries[strings.ToLower(s.Words[i-1].Text)]
}

// ingOfVerbStem reports whether the word is the -ing form of a dictionary
// verb entry ("dropping" of "drop"), approved or not: such a word IS a verb
// form. The candidates mirror stem generation, including the doubled final
// consonant ("dropp" to "drop").
func ingOfVerbStem(dict *ste.Dictionary, word string) bool {
	if dict == nil {
		return false
	}
	lw := strings.ToLower(word)
	if !strings.HasSuffix(lw, "ing") || len(lw) <= len("ing") {
		return false
	}
	stem := lw[:len(lw)-3]
	candidates := []string{stem, stem + "e"}
	if len(stem) >= 3 && stem[len(stem)-1] == stem[len(stem)-2] { // proof:domain-exempt: doubled-consonant stem guard needs two letters to compare; English orthography, not an STE bound
		single := stem[:len(stem)-1]
		candidates = append(candidates, single, single+"e")
	}
	for _, base := range candidates {
		if e, ok := dict.Lookup(base); ok && strings.Contains(e.PartOfSpeech, "verb") {
			return true
		}
	}
	return false
}
