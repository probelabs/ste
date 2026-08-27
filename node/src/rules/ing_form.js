// -ing-form rule, Node.js port of internal/rules/ing_form.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-013

// IngForm flags an -ing word the dictionary does not approve. ASD-STE100 does
// not permit the -ing form as a verb or gerund; approved technical names and
// dictionary-approved -ing words are exempt.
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
      for (const w of s.words) {
        const lw = w.text.toLowerCase();
        if (!lw.endsWith("ing") || engine.byteLen(lw) <= 5) { // proof:domain-exempt: heuristic false-positive guard for short ing words like ring; STE gives no length bound
          continue;
        }
        //mcdc:ignore:defensive isTechnicalName(env.Dict, w.Text)=T => T -- technical-name entries are always approved, so Approved above short-circuits before this can be true [reviewed: REVIEW-69]
        if (env.dict.approved(w.text) || engine.isTechnicalName(env.dict, w.text)) {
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

module.exports = { IngForm };
