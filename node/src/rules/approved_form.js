// Approved-form rule, Node.js port of internal/rules/approved_form.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");
const { skippable } = require("./approved_words.js");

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
// keep matching first (Dictionary.formApproved); unlisted regular plurals are
// then resolved by a conservative morphological strip whose singular must be
// an APPROVED NOUN entry. Verb/adverb forms ("activates", "turned") and
// irregular plurals ("children") are unaffected: without an approved-noun
// singular they keep reporting exactly as before.
class ApprovedForm {
  // id returns the rule identifier.
  id() {
    return "approved-form";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "1";
  }

  // description states what the rule checks.
  description() {
    return "Use only the approved forms of an approved word.";
  }

  // check examines every word. Without a dictionary the rule reports nothing.
  check(d, env) {
    if (env.dict == null) {
      return null;
    }
    const diags = [];
    for (const s of d.sentences) {
      for (const w of s.words) {
        if (skippable(w.text)) {
          continue;
        }
        const [, known] = env.dict.lookup(w.text);
        if (known) {
          continue; // the base form itself
        }
        const [base, approved, resolved] = env.dict.formApproved(w.text);
        //mcdc:ignore:defensive base.Word != ""=F => F -- FormApproved only reports resolved with a real base entry, so base.Word is never empty here [reviewed: REVIEW-68]
        // The base must be an approved word: an unapproved base family is
        // the approved-words rule's report, not a second finding here.
        if (resolved && !approved && base.approved && base.word !== "") {
          if (pluralOfApprovedNoun(env.dict, w.text)) {
            continue; // regular plural of an approved noun: acceptable
          }
          diags.push({
            rule: this.id(),
            severity: engine.SeverityWarning,
            message: `${engine.quote(w.text)} is an unapproved form of ${engine.quote(base.word)}`,
            suggestion: `use an approved form of ${engine.quote(base.word)}: ` +
              formsList([base.word, ...(base.forms || [])]),
            line: w.line,
            column: w.column,
            length: engine.runeLen(w.text),
          });
        }
      }
    }
    return diags;
  }
}

function formsList(forms) {
  //mcdc:ignore:defensive len(forms) == 0=T => T -- the only caller prepends the base word, so the slice is never empty [reviewed: REVIEW-68]
  if (forms.length === 0) {
    return "base form only";
  }
  let out = "base form";
  for (const f of forms) {
    out += ", " + f;
  }
  return out;
}

// pluralOfApprovedNoun reports whether word is a regular English plural whose
// singular is an approved NOUN entry. The strip only GENERATES candidates;
// the dictionary confirms them, so irregular plurals ("children") and
// non-noun stems (verb "activate" behind "activates") never pass.
function pluralOfApprovedNoun(dict, word) {
  for (const singular of regularNounSingulars(word)) {
    const [e, ok] = dict.lookup(singular);
    if (ok && e.approved && e.part_of_speech.includes("noun")) {
      return true;
    }
  }
  return false;
}

// regularNounSingulars returns conservative singular candidates for a regular
// plural, most specific first. Only words ending in "s" produce candidates:
// ies→y ("entries"→"entry"), es→""/"e" ("boxes"→"box", "statuses"→"status",
// "notes"→"note"), s→"" ("values"→"value"). Length and "ss" guards reject
// degenerate strips ("ies" alone, "class"); anything left is still subject to
// the approved-noun dictionary check in pluralOfApprovedNoun.
function regularNounSingulars(word) {
  const w = word.toLowerCase();
  if (w.endsWith("ies") && w.length >= 4) {
    return [w.slice(0, -3) + "y"];
  }
  if (w.endsWith("es") && w.length >= 3) {
    return [w.slice(0, -2), w.slice(0, -1)];
  }
  if (w.endsWith("s") && !w.endsWith("ss") && w.length >= 3) {
    return [w.slice(0, -1)];
  }
  return [];
}

module.exports = { ApprovedForm, formsList, pluralOfApprovedNoun, regularNounSingulars };
