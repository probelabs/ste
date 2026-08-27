// One-instruction rule, Node.js port of internal/rules/one_instruction.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-017

// OneInstruction flags a procedure step that holds more than one imperative
// verb. ASD-STE100 permits one instruction per sentence. The imperative check
// is dictionary-based, so findings are warnings.
class OneInstruction {
  // id returns the rule identifier.
  id() {
    return "one-instruction";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "4";
  }

  // description states what the rule checks.
  description() {
    return "Write only one instruction in a procedure step.";
  }

  // check examines every step sentence.
  check(d, env) {
    if (env.dict == null) {
      return null;
    }
    const diags = [];
    for (const s of d.sentences) {
      if (!s.step) {
        continue;
      }
      let imperatives = 0;
      let expectVerb = true; // a step must start with a verb; "and" restarts
      let first = null;
      for (const w of s.words) {
        if (expectVerb && engine.isVerb(env.dict, w.text)) {
          imperatives++;
          if (first === null) {
            first = w;
          }
        }
        const lw = w.text;
        //mcdc:ignore:defensive len(lw) > 0=F => F -- splitter Words are never empty [reviewed: REVIEW-70]
        //mcdc:ignore:defensive unicode.IsPunct(rune(lw[0]))=T => T -- splitter Words never start with punctuation: edges are trimmed [reviewed: REVIEW-70]
        expectVerb = lw === "and" || lw === "then" ||
          (lw.length > 0 && engine.isPunctRune(Array.from(lw)[0]));
      }
      if (imperatives > 1) {
        diags.push({
          rule: this.id(),
          severity: engine.SeverityWarning,
          message: `step holds ${imperatives} instructions`,
          suggestion: "write one instruction per sentence; split the step",
          line: first.line,
          column: first.column,
          length: 0,
        });
      }
    }
    return diags;
  }
}

module.exports = { OneInstruction };
