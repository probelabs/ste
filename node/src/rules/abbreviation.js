// Abbreviation rule, Node.js port of internal/rules/abbreviation.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");
const { quotedOr } = require("./approved_words.js");

// Implements: SW-REQ-019

// Abbreviation flags an abbreviation the dictionary does not approve. A token
// counts as an abbreviation when it is two or more capital letters or holds an
// internal period ("e.g."). Approved abbreviations are dictionary entries with
// the abbreviation flag.
//
// An ALL-CAPS token that is NOT sentence-initial is exempt: mid-sentence caps
// are technical names or caps emphasis ("EOF", "JSON", "WPT"), which
// ASD-STE100 accepts without expansion, not abbreviations. Sentence-initial
// caps keep their finding: there caps can be an emphasized sentence word.
// Abbreviations the dictionary explicitly declares unapproved still report at
// any position and capitalization.
class Abbreviation {
  // id returns the rule identifier.
  id() {
    return "abbreviation";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "1";
  }

  // description states what the rule checks.
  description() {
    return "Use only approved abbreviations.";
  }

  // check examines every word. Without a dictionary the rule reports nothing.
  check(d, env) {
    if (env.dict == null) {
      return null;
    }
    const diags = [];
    for (const s of d.sentences) {
      for (let si = 0; si < s.words.length; si++) {
        const w = s.words[si];
        if (!allCapsRe.test(w.text) && !innerDotRe.test(w.text)) {
          continue;
        }
        if (env.dict.isApprovedAbbreviation(w.text)) {
          continue;
        }
        const [entry, known] = env.dict.lookupAbbreviation(w.text);
        if (known && !entry.approved) {
          const diag = {
            rule: this.id(),
            severity: engine.SeverityError,
            message: `abbreviation ${engine.quote(w.text)} is not approved`,
            suggestion: "",
            line: w.line,
            column: w.column,
            length: engine.runeLen(w.text),
          };
          if ((entry.alternatives || []).length > 0) {
            diag.suggestion = `use ${quotedOr(entry.alternatives)}`;
          }
          diags.push(diag);
        //mcdc:ignore:defensive entry.Approved=F => F -- the case above (known && !entry.Approved) catches every known unapproved entry first, so this row never evaluates here [reviewed: REVIEW-67]
        //mcdc:ignore:defensive !entry.Abbreviation=F => F -- an approved abbreviation never reaches this case: IsApprovedAbbreviation above already continued [reviewed: REVIEW-67]
        } else if (known && entry.approved && !entry.abbreviation) {
          // A real word in all caps is not an abbreviation.
        } else {
          // Mid-sentence ALL-CAPS is a technical name or caps
          // emphasis, not an abbreviation needing expansion.
          if (allCapsRe.test(w.text) && si > 0) { // proof:domain-exempt: caps-position heuristic; ASD-STE100 names no sentence-position bound
            continue;
          }
          diags.push({
            rule: this.id(),
            severity: engine.SeverityWarning,
            message: `abbreviation ${engine.quote(w.text)} is not in the dictionary; ` +
              "approved abbreviations only",
            suggestion: "write the words in full or add the abbreviation to the dictionary",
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

const allCapsRe = /^[A-Z]{2,}s?$/u;
const innerDotRe = /^[A-Za-z](\.[A-Za-z])+\.?$/u;

module.exports = { Abbreviation };
