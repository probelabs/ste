// Node.js port of internal/markup/markup_test.go and mcdc_edge_test.go.
// Mirror: MIR-2 target. Witness cells mirror the Go source suite.
//
// Verifies: SW-REQ-011, SYS-REQ-006
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { clean } = require("../src/markup.js");

// Verifies: SYS-REQ-006
// MCDC SYS-REQ-006: markup_excluded_from_text=T, markup_token_present=T => TRUE
//mcdc:ignore:defensive SYS-REQ-006: markup_excluded_from_text=F, markup_token_present=T => FALSE -- this test fails if fenced code survives into the checked text [reviewed: REVIEW-34]
// SW-REQ-011:determinism:nominal
// SW-REQ-011:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("code fence is blanked", () => {
  const src = "Real sentence.\n```go\nvar x = 1\n```\nAnother sentence.";
  const out = clean(src);
  assert.ok(!out.text.includes("var x"), "fenced code must be blanked");
  assert.ok(out.text.includes("Real sentence."));
  assert.ok(out.text.includes("Another sentence."));
  // Positions must not move: lines stay aligned.
  assert.equal(out.text.split("\n").length, src.split("\n").length);
});

test("inline code is blanked", () => {
  const src = "Run `go test` now.";
  const out = clean(src);
  assert.ok(!out.text.includes("go test"), "inline code must be blanked");
  // Column preservation: "now" must sit at its original column.
  assert.equal(out.text.indexOf("now"), src.indexOf("now"));
});

// MCDC SW-REQ-011: list_item_present=T, list_marker_blanked=T, sentence_marked_as_step=T => TRUE
// Verifies: SW-REQ-011
// MCDC SW-REQ-011: list_item_present=F, list_marker_blanked=F, sentence_marked_as_step=F => TRUE [no-action: the StepLines check on line 3 proves the plain line was not marked]
//mcdc:ignore:defensive SW-REQ-011: list_item_present=T, list_marker_blanked=F, sentence_marked_as_step=F => FALSE -- the StepLines and marker-blanking assertions fail if a list item is neither marked as a step nor blanked [reviewed: REVIEW-82]
//mcdc:ignore:defensive SW-REQ-011: list_item_present=T, list_marker_blanked=F, sentence_marked_as_step=T => FALSE -- the marker-blanking assertion fails if a step line ever keeps its list marker [reviewed: REVIEW-82]
//mcdc:ignore:defensive SW-REQ-011: list_item_present=T, list_marker_blanked=T, sentence_marked_as_step=F => FALSE -- the StepLines assertions fail if a list item is not marked as a step [reviewed: REVIEW-48]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("list items are steps and markers blanked", () => {
  const src = "- Remove the valve.\n1. Close the switch.\nPlain line.";
  const out = clean(src);
  assert.ok(out.stepLines.has(1));
  assert.ok(out.stepLines.has(2));
  assert.ok(!out.stepLines.has(3), "plain line must not be a step");
  assert.ok(!out.text.split("\n")[0].includes("-"), "list marker must be blanked");
});

test("headings and links", () => {
  const src = "## Heading\nSee [the guide](https://example.com) now.";
  const out = clean(src);
  assert.ok(!out.text.includes("##"));
  assert.ok(!out.text.includes("](http"));
  assert.ok(out.text.includes("the guide"), "link text must survive");
});

test("HTML comment is blanked", () => {
  const out = clean("Keep this. <!-- drop this --> Done.");
  assert.ok(!out.text.includes("drop this"));
});

// Verifies: SYS-REQ-006
// MCDC SYS-REQ-006: markup_excluded_from_text=F, markup_token_present=F => TRUE [no-action: the unchanged-text assertion proves nothing was blanked]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("plain text is unchanged", () => {
  const src = "Plain prose without markup.";
  const out = clean(src);
  assert.equal(out.text, src);
  assert.equal(out.stepLines.size, 0);
});

// Edge vectors: tables, horizontal rules, blockquote markers, image syntax.
test("tables and horizontal rules are blanked", () => {
  const src = "| a | b |\n|---|---|\nProse line.\n---\nMore prose.";
  const out = clean(src);
  const lines = out.text.split("\n");
  assert.equal(lines[0].trim(), "");
  assert.equal(lines[1].trim(), "");
  assert.equal(lines[3].trim(), "");
  assert.equal(lines[2], "Prose line.");
  assert.equal(lines[4], "More prose.");
});

test("blockquote and image syntax", () => {
  const src = "> Quoted text.\nSee ![diagram](img.png) now.";
  const out = clean(src);
  const lines = out.text.split("\n");
  assert.ok(!lines[0].startsWith(">"));
  assert.ok(lines[0].includes("Quoted text."));
  assert.ok(!lines[1].includes("diagram"));
  assert.ok(!lines[1].includes("img.png"));
  assert.ok(lines[1].includes("now."));
});

// SW-REQ-011:empty_input:nominal
test("empty input", () => {
  const out = clean("");
  assert.equal(out.text.trim(), "");
  assert.equal(out.stepLines.size, 0);
});

// SW-REQ-011:malformed_input:negative
test("unterminated fence", () => {
  // An unterminated fence blanks to end of input: the lexer must not
  // crash or leak fence content into prose.
  const out = clean("```\nsecret code here.\n");
  assert.ok(!out.text.includes("secret"));
});
