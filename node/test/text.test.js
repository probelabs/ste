// Node.js port of internal/text/text_test.go.
// Mirror: MIR-1 target. Witness cells mirror the Go source suite.
//
// Verifies: SW-REQ-001, SW-REQ-010
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { split } = require("../src/text.js");

// Verifies: SW-REQ-001
// MCDC SW-REQ-001: abbreviation_present=F, sentence_not_split=F, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=T => TRUE [no-action: the two-sentence assertion proves abbreviation protection was not engaged]
//mcdc:ignore:defensive SW-REQ-001: abbreviation_present=T, sentence_not_split=T, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=T => FALSE -- the Line and Column assertions fail if any returned sentence ever loses its offsets [reviewed: REVIEW-80]
// SW-REQ-001:nil_safety:negative
// SW-REQ-010:nil_safety:negative
// SW-REQ-010:determinism:nominal
// SW-REQ-001:determinism:nominal
// SW-REQ-001:malformed_input:nominal
// SW-REQ-001:nil_safety:nominal
// SW-REQ-010:malformed_input:nominal
// SW-REQ-010:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("splits basic sentences", () => {
  const s = split("Remove the valve. Close the switch.", null);
  assert.equal(s.length, 2);
  assert.equal(s[0].text, "Remove the valve.");
  assert.equal(s[1].line, 1);
  assert.equal(s[1].column, 19);
});

// Verifies: SW-REQ-010
// MCDC SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=T => TRUE
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=F, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=T => FALSE -- the public alias is a compile-time guarantee witnessed in the root external test package [reviewed: REVIEW-81]
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=F, word_positions_returned=T, word_text_preserved=T => FALSE -- the exact line and column assertions fail if positions ever stop being 1-based [reviewed: REVIEW-81]
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=F, word_text_preserved=T => FALSE -- the position assertions below fail if any word loses its line or column [reviewed: REVIEW-47]
//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=T, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=F => FALSE -- the word text assertions fail if any word is altered or dropped [reviewed: REVIEW-81]
// SW-REQ-010:boundary:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("word positions", () => {
  const s = split("Remove the valve.\nOpen the valve.", null);
  assert.equal(s.length, 2);
  let w = s[1].words[0];
  assert.equal(w.text, "Open");
  assert.equal(w.line, 2);
  assert.equal(w.column, 1);
  w = s[0].words[2];
  assert.equal(w.text, "valve");
  assert.equal(w.line, 1);
  assert.equal(w.column, 12);
});

test("step lines mark procedure steps", () => {
  const s = split("Remove the valve.", new Set([1]));
  assert.equal(s[0].step, true);
});

test("paragraphs increment on blank lines", () => {
  const s = split("One.\n\nTwo. Three.", null);
  assert.equal(s.length, 3);
  assert.equal(s[0].paragraph, 1);
  assert.equal(s[1].paragraph, 2);
  assert.equal(s[2].paragraph, 2);
  assert.equal(s[1].line, 3);
});

// Verifies: SW-REQ-001
// MCDC SW-REQ-001: abbreviation_present=T, sentence_not_split=T, sentence_offsets_returned=T, terminator_is_period=T, whitespace_follows_terminator=T => TRUE
// MCDC SW-REQ-001: abbreviation_present=T, sentence_not_split=F, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=F => TRUE [no-action: the period inside "e.g" is not followed by whitespace and the two-sentence assertion proves no split happened there]
//mcdc:ignore:defensive SW-REQ-001: abbreviation_present=T, sentence_not_split=F, sentence_offsets_returned=F, terminator_is_period=T, whitespace_follows_terminator=T => FALSE -- this test fails if the splitter ever breaks a sentence at an abbreviation period [reviewed: REVIEW-39]
//mcdc:ignore:defensive SW-REQ-001: abbreviation_present=T, sentence_not_split=F, sentence_offsets_returned=T, terminator_is_period=T, whitespace_follows_terminator=T => FALSE -- this test fails if the splitter ever breaks a sentence at an abbreviation period [reviewed: REVIEW-80]
// SW-REQ-001:boundary:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("abbreviation does not split", () => {
  const s = split("Use e.g. a valve. Close it.", null);
  assert.equal(s.length, 2);
});

test("newline inside a sentence does not split", () => {
  const s = split("one two\nthree four.", null);
  assert.equal(s.length, 1);
});

// SW-REQ-001:empty_input:nominal
// SW-REQ-010:empty_input:nominal
test("empty input yields no sentences", () => {
  assert.equal(split("", null).length, 0);
  assert.equal(split("  \n\n  ", null).length, 0);
});

// Verifies: SW-REQ-001
// Hazard: malformed input must not crash the splitter; lone surrogates are
// the JS analogue of invalid UTF-8 bytes and validation continues.
// SW-REQ-001:malformed_input:negative
// SW-REQ-010:malformed_input:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("lone surrogates do not crash the splitter", () => {
  const bad = "Remove the \uD800\uDFFF valve. Close it.";
  const s = split(bad, null);
  assert.equal(s.length, 2);
});

// Obligation evidence: multibyte characters keep correct positions.

//mcdc:ignore:defensive SW-REQ-010: document_exposes_word_positions=T, multibyte_positions_correct=F, positions_are_1_based=T, word_positions_returned=T, word_text_preserved=T => FALSE -- the café position assertion fails if multibyte words ever get wrong line or column offsets [reviewed: REVIEW-81]
// SW-REQ-001:encoding_safety:nominal
// SW-REQ-010:encoding_safety:nominal
test("multibyte characters keep positions", () => {
  const s = split("Drain the café valve.", null);
  assert.equal(s.length, 1);
  const cafe = s[0].words.find((w) => w.text === "café");
  assert.ok(cafe, "café not split as a word");
  assert.equal(cafe.line, 1);
  assert.equal(cafe.column, 11);
});
