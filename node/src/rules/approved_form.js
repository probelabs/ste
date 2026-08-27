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
        if (resolved && !approved && base.word !== "") {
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

module.exports = { ApprovedForm, formsList };
