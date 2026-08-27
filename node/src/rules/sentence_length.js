// Sentence-length rule, Node.js port of internal/rules/sentence_length.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-002

// SentenceLength flags sentences that exceed the ASD-STE100 word limits: 20
// words for an instruction, 25 words for a descriptive sentence. A procedure
// step, or a sentence that starts with an approved verb, counts as an
// instruction. The limits come from Env.Opts.
class SentenceLength {
  // id returns the rule identifier.
  id() {
    return "sentence-length";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "4";
  }

  // description states what the rule checks.
  description() {
    return "Keep sentences short: 20 words for an instruction, 25 for a descriptive sentence.";
  }

  // check examines every sentence in the document.
  check(d, env) {
    const diags = [];
    for (const s of d.sentences) {
      let limit = env.opts.descriptiveWords;
      let kind = "descriptive";
      if (s.step || (env.dict != null && s.words.length > 0 && env.dict.isVerb(s.words[0].text))) {
        limit = env.opts.instructionWords;
        kind = "instruction";
      }
      if (s.words.length > limit) {
        diags.push({
          rule: this.id(),
          severity: engine.SeverityError,
          message: `${kind} sentence has ${s.words.length} words; the limit is ${limit}`,
          suggestion: "split the sentence into shorter sentences",
          line: s.line,
          column: s.column,
          length: engine.runeLen(s.text),
        });
      }
    }
    return diags;
  }
}

module.exports = { SentenceLength };
