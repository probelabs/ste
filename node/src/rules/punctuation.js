// Punctuation rule, Node.js port of internal/rules/punctuation.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-015

// Punctuation flags punctuation marks outside the approved set in
// Env.Opts.AllowedPunctuation. Semicolons are always errors; other
// unapproved marks are warnings.
class Punctuation {
  // id returns the rule identifier.
  id() {
    return "punctuation";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "8";
  }

  // description states what the rule checks.
  description() {
    return "Use only approved punctuation marks.";
  }

  // check scans the raw sentence text for unapproved marks.
  check(d, env) {
    const allowed = new Set();
    for (const c of env.opts.allowedPunctuation) {
      allowed.add(c);
    }
    const diags = [];
    const seen = new Set();
    for (const s of d.sentences) {
      for (const c of Array.from(s.text)) {
        if (engine.isLetterRune(c) || engine.isDigitRune(c) || engine.isSpaceRune(c) || allowed.has(c)) {
          continue;
        }
        // Report each unapproved mark once per sentence.
        const key = `${s.line}:${c}`;
        if (seen.has(key)) {
          continue;
        }
        seen.add(key);
        let sev = engine.SeverityWarning;
        if (c === ";") {
          sev = engine.SeverityError;
        }
        diags.push({
          rule: this.id(),
          severity: sev,
          message: `punctuation mark ${engine.quote(c)} is not approved`,
          suggestion: "remove the mark or rewrite the sentence with approved punctuation",
          line: s.line,
          column: s.column,
          length: 0,
        });
      }
    }
    return diags;
  }
}

module.exports = { Punctuation };
