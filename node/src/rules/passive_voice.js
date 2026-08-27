// Passive-voice rule, Node.js port of internal/rules/passive_voice.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-009

// PassiveVoice flags likely passive voice with a heuristic: a form of "be"
// followed by a word that ends in "ed". The heuristic has false positives, so
// findings are warnings. ASD-STE100 requires the active voice.
class PassiveVoice {
  // id returns the rule identifier.
  id() {
    return "passive-voice";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "3";
  }

  // description states what the rule checks.
  description() {
    return "Use the active voice. This heuristic checks for a be-verb with an -ed form.";
  }

  // check examines every sentence for the be-verb + -ed pattern.
  check(d, env) {
    const diags = [];
    for (const s of d.sentences) {
      for (let i = 0; i < s.words.length; i++) {
        const w = s.words[i];
        if (!beVerbs.has(w.text.toLowerCase()) || i + 1 >= s.words.length) {
          continue;
        }
        const next = s.words[i + 1];
        if (next.text.toLowerCase().endsWith("ed") && engine.byteLen(next.text) > 3) { // proof:domain-exempt: suffix guard needs a non-empty stem before the ed test; structural, not a spec domain
          diags.push({
            rule: this.id(),
            severity: engine.SeverityWarning,
            message: `possible passive voice ${engine.quote(w.text + " " + next.text)}`,
            suggestion: "rewrite in the active voice: name the actor before the verb",
            line: w.line,
            column: w.column,
            length: engine.runeLen(w.text + " " + next.text),
          });
        }
      }
    }
    return diags;
  }
}

const beVerbs = new Set([
  "is", "are", "was", "were",
  "be", "been", "being",
]);

module.exports = { PassiveVoice, beVerbs };
