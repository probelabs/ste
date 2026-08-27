// Procedure-step rule, Node.js port of internal/rules/procedure_step.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-018

// ProcedureStep flags a step sentence that does not start with an approved
// imperative verb. ASD-STE100 requires the imperative form in procedures. The
// dictionary can be incomplete, so findings are warnings.
class ProcedureStep {
  // id returns the rule identifier.
  id() {
    return "procedure-step";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "5";
  }

  // description states what the rule checks.
  description() {
    return "Start each procedure step with an approved verb in the imperative form.";
  }

  // check examines every step sentence. Without a dictionary the rule reports
  // nothing.
  check(d, env) {
    if (env.dict == null) {
      return null;
    }
    const diags = [];
    for (const s of d.sentences) {
      if (!s.step || s.words.length === 0) {
        continue;
      }
      const first = s.words[0];
      if (!env.dict.isVerb(first.text)) {
        diags.push({
          rule: this.id(),
          severity: engine.SeverityWarning,
          message: `step starts with ${engine.quote(first.text)}`,
          suggestion: "start the step with an approved verb in the imperative form",
          line: first.line,
          column: first.column,
          length: engine.runeLen(first.text),
        });
      }
    }
    return diags;
  }
}

module.exports = { ProcedureStep };
