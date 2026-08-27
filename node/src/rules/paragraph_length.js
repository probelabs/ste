// Paragraph-length rule, Node.js port of internal/rules/paragraph_length.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-021

// ParagraphLength flags a descriptive paragraph with more sentences than
// Env.Opts.ParagraphSentences (ASD-STE100: 10). Procedure steps are exempt.
class ParagraphLength {
  // id returns the rule identifier.
  id() {
    return "paragraph-length";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "6";
  }

  // description states what the rule checks.
  description() {
    return "Keep a descriptive paragraph to 10 sentences or fewer.";
  }

  // check counts the sentences of each paragraph.
  check(d, env) {
    const counts = new Map();
    const first = new Map();
    for (const s of d.sentences) {
      if (s.step) {
        continue;
      }
      counts.set(s.paragraph, (counts.get(s.paragraph) || 0) + 1);
      if (!first.has(s.paragraph)) {
        first.set(s.paragraph, s);
      }
    }
    const diags = [];
    for (const [p, n] of counts) {
      if (n > env.opts.paragraphSentences) {
        const s = first.get(p);
        diags.push({
          rule: this.id(),
          severity: engine.SeverityWarning,
          message: `paragraph ${p} has ${n} sentences; the limit is ${env.opts.paragraphSentences}`,
          suggestion: "split the paragraph",
          line: s.line,
          column: s.column,
          length: 0,
        });
      }
    }
    return diags;
  }
}

module.exports = { ParagraphLength };
