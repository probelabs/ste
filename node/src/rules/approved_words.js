// Approved-words rule, Node.js port of internal/rules/approved_words.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-003, SW-REQ-025

// ApprovedWords flags words that the dictionary does not approve. A word that
// is in the dictionary as unapproved is an error; the diagnostic names the
// approved alternatives. A word that is absent from the dictionary is a
// warning: it can be a permitted technical name. Numbers, tokens with digits,
// and single letters are skipped.
class ApprovedWords {
  // id returns the rule identifier.
  id() {
    return "approved-words";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "1";
  }

  // description states what the rule checks.
  description() {
    return "Use only dictionary-approved words with their approved meaning.";
  }

  // check examines every word in the document. Without a dictionary the rule
  // reports nothing.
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
        const [entry, known] = env.dict.lookup(w.text);
        const span = engine.runeLen(w.text);
        if (known && !entry.approved) {
          const diag = {
            rule: this.id(),
            severity: engine.SeverityError,
            message: `${engine.quote(w.text)} is not an approved word`,
            suggestion: "",
            line: w.line,
            column: w.column,
            length: span,
          };
          if ((entry.alternatives || []).length > 0) {
            diag.suggestion = `use ${quotedOr(entry.alternatives)}`;
          }
          diags.push(diag);
        } else if (!known) {
          const [, approved, resolved] = env.dict.formApproved(w.text);
          if (resolved && approved) {
            continue; // an approved inflected form of a known word
          }
          diags.push({
            rule: this.id(),
            severity: engine.SeverityWarning,
            message: `${engine.quote(w.text)} is not in the dictionary; approved words and ` +
              "technical names only",
            suggestion: `add ${engine.quote(w.text)} to the project technical names or replace it`,
            line: w.line,
            column: w.column,
            length: span,
          });
        }
      }
    }
    return diags;
  }
}

// quotedOr joins alternatives as "a" or "b".
function quotedOr(alts) {
  let out = "";
  for (let i = 0; i < alts.length; i++) {
    if (i > 0) {
      out += " or ";
    }
    out += engine.quote(alts[i]);
  }
  return out;
}

// skippable reports whether a token is outside word checking: numbers, part
// numbers, and single letters.
function skippable(w) {
  if (engine.byteLen(w) === 1) {
    return true;
  }
  return engine.hasDigit(w);
}

module.exports = { ApprovedWords, quotedOr, skippable };
