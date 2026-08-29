// -ing-form rule, Node.js port of internal/rules/ing_form.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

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
class IngForm {
  // id returns the rule identifier.
  id() {
    return "ing-form";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "3";
  }

  // description states what the rule checks.
  description() {
    return "Do not use the -ing form unless the dictionary approves the word.";
  }

  // check examines every word. Without a dictionary the rule reports nothing.
  check(d, env) {
    if (env.dict == null) {
      return null;
    }
    const diags = [];
    for (const s of d.sentences) {
      for (let i = 0; i < s.words.length; i++) {
        const w = s.words[i];
        const lw = w.text.toLowerCase();
        if (!lw.endsWith("ing") || engine.byteLen(lw) <= 5) { // proof:domain-exempt: heuristic false-positive guard for short ing words like ring; STE gives no length bound
          continue;
        }
        //mcdc:ignore:defensive isTechnicalName(env.Dict, w.Text)=T => T -- technical-name entries are always approved, so Approved above short-circuits before this can be true [reviewed: REVIEW-69]
        if (env.dict.approved(w.text) || engine.isTechnicalName(env.dict, w.text)) {
          continue;
        }
        // No dictionary approval: only verb evidence makes the word an
        // -ing verb form; otherwise it reads as a permitted noun or
        // technical name.
        if (!ingVerbEvidence(env.dict, s, i)) {
          continue;
        }
        diags.push({
          rule: this.id(),
          severity: engine.SeverityWarning,
          message: `${engine.quote(w.text)} uses the -ing form`,
          suggestion: "use the infinitive or an approved form",
          line: w.line,
          column: w.column,
          length: engine.runeLen(w.text),
        });
      }
    }
    return diags;
  }
}

// ingAuxiliaries are the closed-class verbs and the infinitive marker that
// introduce a progressive -ing form ("is parsing", "kept parsing").
// proof:domain-exempt: ASD-STE100 names no auxiliary list; the class is
// closed Standard English grammar.
const ingAuxiliaries = new Set([
  "am", "is", "are", "was", "were",
  "be", "been", "being",
  "have", "has", "had",
  "do", "does", "did",
  "will", "would", "shall", "should",
  "can", "could", "may", "might", "must",
  "to",
]);

// ingVerbEvidence reports whether the sentence gives verb evidence for the
// -ing word at index i: the dictionary knows a verb stem of the word, or an
// auxiliary introduces it.
function ingVerbEvidence(dict, s, i) {
  if (ingOfVerbStem(dict, s.words[i].text)) {
    return true;
  }
  return i > 0 && ingAuxiliaries.has(s.words[i - 1].text.toLowerCase());
}

// ingOfVerbStem reports whether the word is the -ing form of a dictionary
// verb entry ("dropping" of "drop"), approved or not: such a word IS a verb
// form. The candidates mirror stem generation, including the doubled final
// consonant ("dropp" to "drop").
function ingOfVerbStem(dict, word) {
  if (dict == null) {
    return false;
  }
  const lw = word.toLowerCase();
  if (!lw.endsWith("ing") || lw.length <= "ing".length) {
    return false;
  }
  const stem = lw.slice(0, -3);
  const candidates = [stem, stem + "e"];
  if (stem.length >= 3 && stem[stem.length - 1] === stem[stem.length - 2]) {
    const single = stem.slice(0, -1);
    candidates.push(single, single + "e");
  }
  for (const base of candidates) {
    const [e, ok] = dict.lookup(base);
    if (ok && e.part_of_speech.includes("verb")) {
      return true;
    }
  }
  return false;
}

module.exports = { IngForm };
