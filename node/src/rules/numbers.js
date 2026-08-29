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
    const lines = d.source.split("\n"); // source layout for context lookups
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
          if (looksLikeUnit(next) && !unitOK(next) && unitCandidate(env, lines, s, i)) {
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

// unitCandidate reports whether the word after a numeral is a plausible unit
// symbol rather than an ordinary word. Two guards keep plain words out of the
// unapproved-unit report:
//
//   - Dictionary evidence: a word the dictionary knows — as an entry, as a
//     declared form ("has" for "have"), or through a strippable stem ("keys"
//     for "key") — is an English word, not a unit symbol. Approved units are
//     symbols handled by Env.Opts.Units, never dictionary entries.
//   - Enumeration context: a numeral whose source text runs directly into ","
//     or ")" is a list item or a parenthetical reference ("0, 1, or 17",
//     "section 3.3.2)"), not a quantity, so the next word is not its unit.
//
// proof:domain-exempt: unit heuristics are the library's guess at ASD-STE100
// approved units; the standard names no word-class test.
function unitCandidate(env, lines, s, i) {
  if (isPlainWord(env.dict, s.words[i + 1].text)) {
    return false;
  }
  return !numeralEndsListPunct(lines, s.words[i]);
}

// isPlainWord reports whether the dictionary knows the word as an English
// word: an entry, a declared form of one, or an inflection of one. Without a
// dictionary nothing is provable and the guard stays open.
function isPlainWord(dict, w) {
  if (dict == null) {
    return false;
  }
  const [, ok] = dict.lookup(w);
  if (ok) {
    return true;
  }
  const [, , resolved] = dict.formApproved(w);
  if (resolved) {
    return true;
  }
  return dict.knowsForm(w);
}

// numeralEndsListPunct reports whether the source character right after the
// numeral token is "," or ")". Positions are 1-based; the token text is
// trimmed of punctuation, so the checked offset is the trimmed length.
function numeralEndsListPunct(lines, w) {
  if (w.line < 1 || w.line > lines.length) {
    return false;
  }
  const runes = Array.from(lines[w.line - 1]);
  const pos = w.column - 1 + Array.from(w.text).length;
  return pos >= 0 && pos < runes.length && (runes[pos] === "," || runes[pos] === ")");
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

module.exports = { Numbers, isNumeric, looksLikeUnit, unitCandidate, isPlainWord, numeralEndsListPunct };
