// Rules engine for the ste validator, Node.js port of internal/rules/rules.go.
// Holds the rule catalog and the helpers every rule shares. Rules that use a
// heuristic (part-of-speech guessing, passive voice) emit warnings; rules
// that decide from the dictionary alone emit errors.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

// Implements: SYS-REQ-005, SW-REQ-008, SYS-REQ-007, SW-REQ-025

// Severity ranks a diagnostic. The Go rules package imports ste.Severity
// from the root package; the port mirrors that import direction.
const { SeverityError, SeverityWarning, SeverityInfo } = require("../index.js");

// catalog returns every rule of the default catalog in stable order. A new
// rule is added here and in its own file; the engine needs no change. The
// requires are lazy so the per-rule modules can require this engine module
// for the shared helpers without a load-time cycle.
function catalog() {
  const { ApprovedWords } = require("./approved_words.js");
  const { ApprovedForm } = require("./approved_form.js");
  const { Abbreviation } = require("./abbreviation.js");
  const { Numbers } = require("./numbers.js");
  const { NounCluster } = require("./noun_cluster.js");
  const { PassiveVoice } = require("./passive_voice.js");
  const { IngForm } = require("./ing_form.js");
  const { ModalVerb } = require("./modal_verb.js");
  const { SentenceLength } = require("./sentence_length.js");
  const { OneInstruction } = require("./one_instruction.js");
  const { ProcedureStep } = require("./procedure_step.js");
  const { ParagraphLength } = require("./paragraph_length.js");
  const { Punctuation } = require("./punctuation.js");
  return [
    new ApprovedWords(),
    new ApprovedForm(),
    new Abbreviation(),
    new Numbers(),
    new NounCluster(),
    new PassiveVoice(),
    new IngForm(),
    new ModalVerb(),
    new SentenceLength(),
    new OneInstruction(),
    new ProcedureStep(),
    new ParagraphLength(),
    new Punctuation(),
  ];
}

// wordTexts flattens a sentence's words to strings.
function wordTexts(s) {
  return s.words.map((w) => w.text);
}

// nounSuffixes mark a likely noun when the dictionary does not know the word.
const nounSuffixes = ["tion", "sion", "ness", "ment", "ity", "ance", "ence", "er", "or", "ist", "ism", "age", "ure"];

// isNoun reports whether a word is a noun: dictionary noun, technical name,
// or a suffix heuristic match.
function isNoun(dict, w) {
  if (dict != null) {
    const [e, ok] = dict.lookup(w);
    if (ok) {
      return e.part_of_speech === "noun";
    }
  }
  const lw = w.toLowerCase();
  for (const s of nounSuffixes) {
    if (lw.endsWith(s) && lw.length > s.length + 2) {
      return true;
    }
  }
  return false;
}

// isVerb reports whether a word is a verb: dictionary verb, or a stemmed
// form of a dictionary verb.
function isVerb(dict, w) {
  if (dict == null) {
    return false;
  }
  if (dict.isVerb(w)) {
    return true;
  }
  const [e, approved, resolved] = dict.formApproved(w);
  if (resolved && approved) {
    return e.part_of_speech === "verb";
  }
  return false;
}

// isTechnicalName reports whether the dictionary marks the word as a project
// technical name.
function isTechnicalName(dict, w) {
  if (dict == null) {
    return false;
  }
  const [e, ok] = dict.lookup(w);
  return ok && !!e.technical_name;
}

// isDigitRune reports whether a code point is a Unicode decimal digit,
// matching Go's unicode.IsDigit.
function isDigitRune(r) {
  return /^\p{Nd}$/u.test(r);
}

// isLetterRune reports whether a code point is a Unicode letter, matching
// Go's unicode.IsLetter.
function isLetterRune(r) {
  return /^\p{L}$/u.test(r);
}

// isPunctRune reports whether a code point is Unicode punctuation, matching
// Go's unicode.IsPunct.
function isPunctRune(r) {
  return /^\p{P}$/u.test(r);
}

// isSpaceRune reports whether a code point is Unicode white space, matching
// Go's unicode.IsSpace.
function isSpaceRune(r) {
  return /^\s$/u.test(r);
}

// hasDigit reports whether a word contains a digit.
function hasDigit(w) {
  for (const r of Array.from(w)) {
    if (isDigitRune(r)) {
      return true;
    }
  }
  return false;
}

// runeLen counts code points, matching Go's len([]rune(s)).
function runeLen(s) {
  return Array.from(s).length;
}

// byteLen counts UTF-8 bytes, matching Go's len(s) on strings.
function byteLen(s) {
  return Buffer.byteLength(s, "utf8");
}

// quote formats a string the way Go's %q verb does for the tokens the rules
// report: wrapped in double quotes.
function quote(s) {
  return JSON.stringify(s);
}

module.exports = {
  SeverityError,
  SeverityWarning,
  SeverityInfo,
  catalog,
  wordTexts,
  nounSuffixes,
  isNoun,
  isVerb,
  isTechnicalName,
  isDigitRune,
  isLetterRune,
  isPunctRune,
  isSpaceRune,
  hasDigit,
  runeLen,
  byteLen,
  quote,
};
