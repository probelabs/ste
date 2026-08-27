// Numbers rule, Node.js port of internal/rules/numbers.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-016

// Numbers checks numerals and units: a sentence must not start with a
// numeral, a numeral and its unit need a space, and units must come from the
// approved list in Env.Opts.
class Numbers {
  // id returns the rule identifier.
  id() {
    return "numbers";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "1";
  }

  // description states what the rule checks.
  description() {
    return "Do not start a sentence with a numeral. Put a space before a unit. Use approved units.";
  }

  // check examines every sentence.
  check(d, env) {
    const diags = [];
    const unitOK = (u) => {
      for (const approved of env.opts.units) {
        if (u === approved) {
          return true;
        }
      }
      return false;
    };
    for (const s of d.sentences) {
      if (s.words.length === 0) {
        continue;
      }
      const first = s.words[0].text;
      if (engine.isDigitRune(Array.from(first)[0])) {
        diags.push({
          rule: this.id(),
          severity: engine.SeverityError,
          message: `sentence starts with the numeral ${engine.quote(first)}`,
          suggestion: "write the number in full or rewrite the sentence",
          line: s.words[0].line,
          column: s.words[0].column,
          length: engine.runeLen(first),
        });
      }
      for (let i = 0; i < s.words.length; i++) {
        const w = s.words[i];
        const m = digitUnitRe.exec(w.text);
        if (m !== null) {
          const diag = {
            rule: this.id(),
            severity: engine.SeverityWarning,
            message: `put a space between the numeral and the unit in ${engine.quote(w.text)}`,
            suggestion: `write ${engine.quote(w.text)} as ${engine.quote(m[1] + " " + m[2])}`,
            line: w.line,
            column: w.column,
            length: engine.runeLen(w.text),
          };
          if (!unitOK(m[2])) {
            diag.message = `${engine.quote(w.text)} holds the unapproved unit ${engine.quote(m[2])}`;
            diag.suggestion = "use an approved unit: " + env.opts.units.join(", ");
          }
          diags.push(diag);
          continue;
        }
        // "<numeral> <unit>": flag an unapproved unit candidate.
        if (isNumeric(w.text) && i + 1 < s.words.length) {
          const next = s.words[i + 1].text;
          if (looksLikeUnit(next) && !unitOK(next)) {
            diags.push({
              rule: this.id(),
              severity: engine.SeverityWarning,
              message: `unit ${engine.quote(next)} is not in the approved list`,
              suggestion: "use an approved unit: " + env.opts.units.join(", "),
              line: s.words[i + 1].line,
              column: s.words[i + 1].column,
              length: engine.runeLen(next),
            });
          }
        }
      }
    }
    return diags;
  }
}

const digitUnitRe = /^(\d+(?:\.\d+)?)([A-Za-z°]+)$/u;

function isNumeric(w) {
  for (const r of Array.from(w)) {
    if (!engine.isDigitRune(r) && r !== ".") {
      return false;
    }
  }
  return engine.hasDigit(w);
}

// looksLikeUnit reports whether a word is a plausible unit: short, letters
// and degree signs only.
function looksLikeUnit(w) {
  if (engine.byteLen(w) === 0 || engine.byteLen(w) > 4) { // proof:domain-exempt: unit heuristic caps units at four letters like mm or kg; STE gives no length bound
    return false;
  }
  for (const r of Array.from(w)) {
    if (!engine.isLetterRune(r) && r !== "°") {
      return false;
    }
  }
  return true;
}

module.exports = { Numbers, isNumeric, looksLikeUnit };
