// Public library API of the ste validator, Node.js port of ste.go. The
// module exposes a small stable API: build a Document from source text,
// configure a Validator with rules and an Env, and read the resulting
// Diagnostics. The CLI is a thin wrapper over this API.
//
// Mirror: MIR-7 target (source ste.go, Go).
"use strict";

// Implements: SW-REQ-029

const dictionary = require("./dictionary.js");
const markup = require("./markup.js");
const text = require("./text.js");
const { dedupeWordForms } = require("./wordform.js");

// Implements: SYS-REQ-004, INT-REQ-001, SW-REQ-008

// Severity ranks a Diagnostic.
const SeverityError = 0; // a hard STE violation
const SeverityWarning = 1; // a likely violation or a heuristic finding
const SeverityInfo = 2; // advisory

// severityString returns the lowercase severity name used in machine output.
function severityString(s) {
  switch (s) {
    case SeverityError:
      return "error";
    case SeverityWarning:
      return "warning";
    default:
      return "info";
  }
}

// severityFromString parses a severity name. Returns [severity, ok].
function severityFromString(s) {
  switch (s) {
    case "error":
      return [SeverityError, true];
    case "warning":
      return [SeverityWarning, true];
    case "info":
      return [SeverityInfo, true];
    default:
      return [SeverityError, false];
  }
}

// A Diagnostic is one rule finding with a 1-based source location:
// {rule, severity, message, suggestion, line, column, length}. suggestion is
// an imperative fix when the rule knows one; length is the span width in
// runes for caret highlighting (0 = 1).
//
// A Word is one token with its 1-based source position; a Sentence is one
// sentence of source text (see text.js).

// parse splits plain source text into sentences. Returns a Document
// {source, sentences}.
function parse(source) {
  return { source, sentences: text.split(source, null) };
}

// parseSteps splits plain source text into sentences, marking sentences that
// start on one of the given 1-based lines as procedure steps. Hosts whose
// fields are procedure-shaped (acceptance-criterion text governed as one
// instruction per step) mark every line, which scopes the imperative rules
// the way a list-item document would. Positions refer to the source.
// stepLines is a Set (or Map) of 1-based line numbers.
function parseSteps(source, stepLines) {
  return { source, sentences: text.split(source, stepLines) };
}

// parseMarkdown strips markdown syntax, then splits into sentences. List
// items become procedure steps. Positions refer to the original source.
function parseMarkdown(source) {
  const cleaned = markup.clean(source);
  return { source, sentences: text.split(cleaned.text, cleaned.stepLines) };
}

// Dictionary is the approved-word dictionary type (see dictionary.js).
const Dictionary = dictionary.Dictionary;

// An Entry is one dictionary word: its part of speech, approval status,
// approved alternatives, and approved inflected forms. Hosts build entries
// in memory to overlay project vocabulary on a loaded dictionary; see
// Dictionary.mergeEntries. In JavaScript an entry is a plain object
// {word, part_of_speech, approved, alternatives, forms}.

// loadDictionary reads a ste-dictionary/v1 JSON dictionary file.
function loadDictionary(path) {
  return dictionary.load(path);
}

// sampleDictionary returns the embedded sample dictionary for tests and
// demos.
function sampleDictionary() {
  return dictionary.sample();
}

// fullDictionary returns the embedded ASD-STE100 Issue 9 dictionary. It is
// the default dictionary of the CLI. See THIRD_PARTY_NOTICES.md for
// provenance and attribution.
function fullDictionary() {
  return dictionary.full();
}

// Options tune the rule catalog: {instructionWords, descriptiveWords,
// nounClusterWords, paragraphSentences, units, allowedPunctuation}.
// instructionWords is the word limit for an instruction sentence;
// descriptiveWords is the word limit for a descriptive sentence;
// nounClusterWords is the limit for consecutive nouns; paragraphSentences is
// the sentence limit for a descriptive paragraph; units are the approved
// units of measurement; allowedPunctuation lists the approved punctuation
// marks.

// defaultOptions returns the ASD-STE100 default limits and lists.
function defaultOptions() {
  return {
    instructionWords: 20,
    descriptiveWords: 25,
    nounClusterWords: 3,
    paragraphSentences: 10,
    units: ["mm", "cm", "m", "km", "kg", "g", "N", "kPa", "MPa",
      "V", "A", "W", "°C", "min", "s", "h", "l", "ml"],
    allowedPunctuation: [".", ",", ":", "-", "'", "(", ")", "\"", "?", "/"],
  };
}

// An Env carries the run context every rule sees: {dict, opts}.
//
// A Rule is one deterministic ASD-STE100 checker: an object with id(),
// section(), description(), and check(d, env). Rules register with the
// catalog in rules/; the engine executes every registered rule. env.dict may
// be null; rules that need a dictionary must report nothing when it is null.

// Validator runs a set of rules over Documents.
class Validator {
  constructor(env, rules) {
    this.env = env;
    this.rules = rules;
  }

  // validate runs every registered rule and returns diagnostics sorted by
  // source position, then rule id. The result is deterministic. Findings of
  // the word-form rule family (approved-words, approved-form, ing-form) are
  // folded to one per token: they describe a single defect — a word outside
  // its approved dictionary entry — from three angles.
  validate(d) {
    let diags = [];
    for (const r of this.rules) {
      // A rule may return null, like a nil slice in Go.
      const out = r.check(d, this.env);
      if (out) {
        diags.push(...out);
      }
    }
    diags = dedupeWordForms(diags);
    // Array.prototype.sort is stable, matching Go's sort.SliceStable.
    diags.sort((a, b) => {
      if (a.line !== b.line) {
        return a.line - b.line;
      }
      if (a.column !== b.column) {
        return a.column - b.column;
      }
      return a.rule < b.rule ? -1 : a.rule > b.rule ? 1 : 0;
    });
    return diags;
  }
}

// newValidator builds a Validator. Rules execute in the order given.
function newValidator(env, ...rules) {
  return new Validator(env, rules);
}

// catalog returns every rule of the default catalog in stable order, the
// public re-export of the rule catalog. Feed it to newValidator, or filter
// it first when a host scopes rules per field class. The require is lazy:
// the rules engine module imports this module for severities.
function catalog() {
  return require("./rules/rules.js").catalog();
}

module.exports = {
  SeverityError,
  SeverityWarning,
  SeverityInfo,
  severityString,
  severityFromString,
  parse,
  parseSteps,
  parseMarkdown,
  Dictionary,
  loadDictionary,
  sampleDictionary,
  fullDictionary,
  defaultOptions,
  Validator,
  newValidator,
  catalog,
};
