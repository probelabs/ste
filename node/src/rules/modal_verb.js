// Modal-verb rule, Node.js port of internal/rules/modal_verb.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-014

// ModalVerb flags modal verbs outside the approved set. ASD-STE100 approves
// "can", "may", and "must" with specific meanings. Other modals are errors.
class ModalVerb {
  // id returns the rule identifier.
  id() {
    return "modal-verb";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "3";
  }

  // description states what the rule checks.
  description() {
    return "Use only the approved modal verbs: can, may, must.";
  }

  // check examines every word. When the dictionary already marks the modal as
  // unapproved, the approved-words rule reports it and this rule stays silent.
  check(d, env) {
    const diags = [];
    for (const s of d.sentences) {
      for (const w of s.words) {
        const replacement = unapprovedModals[w.text.toLowerCase()];
        if (replacement !== undefined) {
          if (env.dict != null) {
            const [e, known] = env.dict.lookup(w.text);
            if (known && !e.approved) {
              continue;
            }
          }
          diags.push({
            rule: this.id(),
            severity: engine.SeverityError,
            message: `modal verb ${engine.quote(w.text)} is not approved`,
            suggestion: `use ${engine.quote(replacement)}, or one of: can, may, must`,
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

// unapprovedModals maps a banned modal to the approved replacement.
const unapprovedModals = {
  shall: "must", should: "must", would: "will",
  might: "may", could: "can", ought: "must",
};

module.exports = { ModalVerb, unapprovedModals };
