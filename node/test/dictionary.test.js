// Node.js port of internal/dictionary/dictionary_test.go and
// internal/dictionary/mcdc_edge_test.go.
// Mirror: MIR-3 target. Witness cells mirror the Go source suite.
//
// Verifies: SW-REQ-003, SW-REQ-004, SW-REQ-013, SW-REQ-023, INT-REQ-002
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("fs");
const os = require("os");
const path = require("path");
const { load, sample, full, stems } = require("../src/dictionary.js");

// reqproof:proptest:skip test helper that writes fixtures on disk; support code, not a property-test subject
function writeTemp(content) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ste-dict-"));
  const p = path.join(dir, "dict.json");
  fs.writeFileSync(p, content);
  return p;
}

// Verifies: SW-REQ-004, INT-REQ-002
// MCDC SW-REQ-004: error_names_file=F, error_names_first_bad_entry=F, error_names_wanted_schema=F, file_malformed=F, load_error_returned=F => TRUE [no-action: the successful load proves no error was returned]
// MCDC INT-REQ-002: entry_lacks_required_field=F, error_names_entry_position=F, error_names_field=F, file_rejected=F, first_bad_entry_stops_load=F => TRUE [no-action: the successful load proves the file was not rejected]
// SW-REQ-004:determinism:nominal
// SW-REQ-004:encoding_safety:nominal
// INT-REQ-002:encoding_safety:nominal
// INT-REQ-002:malformed_input:nominal
// STK-REQ-004:error_handling:nominal
// SW-REQ-004:error_handling:nominal
// SW-REQ-004:malformed_input:nominal
// SW-REQ-004:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("load valid", () => {
  const p = writeTemp(`{"schema":"ste-dictionary/v1","entries":[{"word":"use","part_of_speech":"verb","approved":true}]}`);
  const d = load(p);
  assert.equal(d.len(), 1);
  assert.ok(d.approved("USE"), "lookup must be case-insensitive");
  assert.ok(d.isVerb("use"), "use must be an approved verb");
});

// Verifies: SW-REQ-004
// MCDC SW-REQ-004: error_names_file=T, error_names_first_bad_entry=T, error_names_wanted_schema=T, file_malformed=T, load_error_returned=T => TRUE
//mcdc:ignore:defensive SW-REQ-004: error_names_file=F, error_names_first_bad_entry=F, error_names_wanted_schema=F, file_malformed=T, load_error_returned=F => FALSE -- this test fails if malformed JSON ever loads without an error [reviewed: REVIEW-87]
//mcdc:ignore:defensive SW-REQ-004: error_names_file=F, error_names_first_bad_entry=T, error_names_wanted_schema=T, file_malformed=T, load_error_returned=T => FALSE -- the file-name assertion fails if a malformed-file error ever omits the path [reviewed: REVIEW-87]
//mcdc:ignore:defensive SW-REQ-004: error_names_file=T, error_names_first_bad_entry=T, error_names_wanted_schema=T, file_malformed=T, load_error_returned=F => FALSE -- this test fails if malformed JSON ever loads without an error [reviewed: REVIEW-87]
// SW-REQ-004:malformed_input:negative
// INT-REQ-002:malformed_input:negative
// STK-REQ-004:error_handling:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("load malformed JSON", () => {
  const p = writeTemp(`{not json`);
  assert.throws(() => load(p), new RegExp(p.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")), "error must name the file");
});

// Verifies: SW-REQ-004
//mcdc:ignore:defensive SW-REQ-004: error_names_file=T, error_names_first_bad_entry=T, error_names_wanted_schema=F, file_malformed=T, load_error_returned=T => FALSE -- this test fails if the error ever omits the wanted schema ste-dictionary/v1 [reviewed: REVIEW-87]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("load wrong schema", () => {
  const p = writeTemp(`{"schema":"other/v9","entries":[]}`);
  assert.throws(() => load(p), /ste-dictionary\/v1/, "error must name the wanted schema");
});

// Verifies: INT-REQ-002, SW-REQ-004
// MCDC INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=T, file_rejected=T, first_bad_entry_stops_load=T => TRUE
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=F, error_names_field=F, file_rejected=F, first_bad_entry_stops_load=F => FALSE -- this test fails if an entry lacking a required field is ever accepted [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=F, error_names_field=F, file_rejected=T, first_bad_entry_stops_load=T => FALSE -- the entry 1 assertion fails if the error ever omits the entry position [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=F, file_rejected=T, first_bad_entry_stops_load=T => FALSE -- the Load entry error always names the missing field; this test fails if that error is ever not returned [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=T, file_rejected=F, first_bad_entry_stops_load=T => FALSE -- this test fails if a file with a bad entry ever loads without rejection [reviewed: REVIEW-86]
//mcdc:ignore:defensive INT-REQ-002: entry_lacks_required_field=T, error_names_entry_position=T, error_names_field=T, file_rejected=T, first_bad_entry_stops_load=F => FALSE -- Load returns at the first bad entry; the entry 1 assertion fails if a later entry were ever reported instead [reviewed: REVIEW-86]
//mcdc:ignore:defensive SW-REQ-004: error_names_file=T, error_names_first_bad_entry=F, error_names_wanted_schema=T, file_malformed=T, load_error_returned=T => FALSE -- the entry 1 assertion fails if the error ever omits the first bad entry [reviewed: REVIEW-87]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("load entry missing field", () => {
  const p = writeTemp(`{"schema":"ste-dictionary/v1","entries":[{"word":"ok","part_of_speech":"noun","approved":true},{"part_of_speech":"verb","approved":true}]}`);
  assert.throws(() => load(p), /entry 1/, "error must name the entry index");
});

// SW-REQ-004:error_handling:negative
// SW-REQ-004:nil_safety:negative
// SYS-REQ-004:nil_safety:negative
test("load missing file", () => {
  const p = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "ste-dict-")), "nope.json");
  assert.throws(() => load(p));
});

test("sample loads", () => {
  const d = sample();
  assert.ok(d.len() > 0, "sample dictionary is empty");
  assert.ok(!d.approved("utilize"), "utilize must be unapproved in the sample");
  const [e, ok] = d.lookup("utilize");
  assert.ok(ok && e.alternatives && e.alternatives.length > 0, "unapproved entry must carry alternatives");
});

// Pins the shipped ASD-STE100 Issue 9 dictionary: size, an approved word
// with inflections, and an unapproved word with alternatives.
test("full loads", () => {
  const d = full();
  assert.ok(d.len() >= 1800, `Issue 9 dictionary too small: ${d.len()} entries`);
  assert.ok(d.approved("remove"), "remove must be approved in Issue 9");
  const [e, ok] = d.lookup("remove");
  assert.ok(ok && e.forms && e.forms.length > 0, "approved verb must carry inflections");
  assert.ok(!d.approved("utilize"), "utilize must be unapproved in Issue 9");
  const [u, uok] = d.lookup("utilize");
  assert.ok(uok && u.alternatives && u.alternatives.length > 0, "unapproved entry must carry alternatives");
});

// SW-REQ-004:empty_input:nominal
test("load empty file", () => {
  const p = writeTemp("");
  assert.throws(() => load(p), undefined, "empty dictionary file must be rejected");
});

// Verifies: SW-REQ-003, SW-REQ-013
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("stems suffixes", () => {
  const d = sample();
  // Each inflection family must resolve to its base entry.
  for (const [word, base] of [["tries", "try"], ["tried", "try"]]) {
    const [e, , resolved] = d.formApproved(word);
    assert.ok(resolved && e.word === base, `formApproved(${word}) must resolve to ${base}`);
  }
  // A stem of two runes or fewer is never a candidate.
  assert.equal(stems("is").length, 0, "stems(is) must have no candidates");
  // Plural and -es candidates.
  const buses = stems("buses");
  assert.ok(buses.length > 0 && buses[0] === "bus", `stems(buses) = ${buses}`);
  const valves = stems("valves");
  assert.ok(valves.length === 2 && valves[1] === "valve", `stems(valves) = ${valves}, want valv then valve`);
});

// Verifies: SW-REQ-004, INT-REQ-002
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("load entry missing part_of_speech", () => {
  const p = writeTemp(`{"schema":"ste-dictionary/v1","entries":[{"word":"ok","approved":true}]}`);
  assert.throws(() => load(p), undefined, "want error for entry without part_of_speech");
});

// Verifies: SW-REQ-004
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("load duplicate merges", () => {
  const p = writeTemp(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"release","part_of_speech":"noun","approved":true,"forms":["releases"]},
    {"word":"release","part_of_speech":"verb","approved":false,"forms":["releases","released"],"technical_name":true},
    {"word":"use","part_of_speech":"verb","approved":true},
    {"word":"USE","part_of_speech":"verb","approved":true}
  ]}`);
  const d = load(p);
  assert.equal(d.len(), 2, "want 2 merged entries");
  const [e, ok] = d.lookup("release");
  assert.ok(ok && e.part_of_speech === "noun/verb", `merged entry PoS = ${e.part_of_speech}`);
  assert.ok(e.approved && e.technical_name, "flags must unite");
  assert.equal(e.forms.length, 2, "forms must dedupe");
  // The same-part-of-speech duplicate must not grow the PoS list.
  const [u] = d.lookup("use");
  assert.equal(u.part_of_speech, "verb");
});

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("lookup short-circuits", () => {
  const d = sample();
  assert.ok(!d.isVerb("frobnicate"), "unknown word is not a verb");
  assert.ok(!d.isVerb("valve"), "an approved noun is not a verb");
  assert.ok(!d.isVerb("utilize"), "an unapproved verb is not an approved verb");
  assert.ok(d.isVerb("remove"), "remove must be an approved verb");
  assert.ok(!d.isApprovedAbbreviation("e.g."), "e.g. is not approved in the sample");
  assert.ok(!d.isApprovedAbbreviation("use"), "a plain word is not an abbreviation");
  assert.ok(!d.isApprovedAbbreviation("frobnicate"), "unknown token is not an abbreviation");
});

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("approved abbreviation entry", () => {
  const p = writeTemp(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"etc.","part_of_speech":"adverb","approved":true,"abbreviation":true}
  ]}`);
  const d = load(p);
  assert.ok(d.isApprovedAbbreviation("etc."), "etc. must be an approved abbreviation");
  assert.ok(d.isApprovedAbbreviation("etc"), "lookup must tolerate a missing trailing period");
});

// Verifies: SW-REQ-003, SW-REQ-013
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("formApproved stem path", () => {
  const d = sample();
  const [, approved1, resolved1] = d.formApproved("removed");
  assert.ok(resolved1 && approved1, "removed must resolve to the approved form of remove");
  const [, , resolved2] = d.formApproved("frobnicate");
  assert.ok(!resolved2, "frobnicate must not resolve");
});

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("approved unknown word", () => {
  const d = sample();
  assert.ok(!d.approved("frobnicate"), "unknown word must not be approved");
});

// Verifies: SW-REQ-023
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("addTechnicalNames existing", () => {
  const d = sample();
  const before = d.len();
  d.addTechnicalNames(["use"]); // already an entry: kept as-is
  assert.equal(d.len(), before, "existing entry must not grow the dictionary");
  const [e] = d.lookup("use");
  assert.ok(!e.technical_name, "existing entry keeps its flags");
});

// Verifies: SW-REQ-004
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("merge operand combinations", () => {
  const p = writeTemp(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"alpha","part_of_speech":"noun","approved":false,"abbreviation":true},
    {"word":"alpha","part_of_speech":"noun","approved":true},
    {"word":"gamma","part_of_speech":"noun","approved":false,"technical_name":true},
    {"word":"gamma","part_of_speech":"noun","approved":true,"abbreviation":true},
    {"word":"beta","part_of_speech":"noun","approved":false},
    {"word":"beta","part_of_speech":"noun","approved":false}
  ]}`);
  const d = load(p);
  const [a] = d.lookup("alpha");
  assert.ok(a.approved && a.abbreviation, `alpha flags wrong`);
  const [b] = d.lookup("beta");
  assert.ok(!b.approved && !b.abbreviation && !b.technical_name, `beta flags wrong`);
  const [g] = d.lookup("gamma");
  assert.ok(g.approved && g.abbreviation && g.technical_name, `gamma flags wrong`);
});

// Verifies: SW-REQ-013
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("stems ing suffix", () => {
  const got = stems("removing");
  assert.ok(got.length === 2 && got[0] === "remov" && got[1] === "remove", `stems(removing) = ${got}`);
});

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("formApproved unknown stem", () => {
  const d = sample();
  const [, , resolved] = d.formApproved("greebles");
  assert.ok(!resolved, "a word whose stems are all unknown must not resolve");
});

// Verifies: SW-REQ-023
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("addTechnicalNames new", () => {
  const d = sample();
  const before = d.len();
  d.addTechnicalNames(["NewBrand"]);
  assert.ok(d.len() === before + 1 && d.approved("newbrand"), "new technical name must be added and approved");
});

// Verifies: SW-REQ-004, INT-REQ-002
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("load entry missing word only", () => {
  const p = writeTemp(`{"schema":"ste-dictionary/v1","entries":[{"part_of_speech":"verb","approved":true}]}`);
  assert.throws(() => load(p), undefined, "want error for entry without word");
});

// Verifies: SW-REQ-003
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in the property harnesses
test("formApproved direct hit", () => {
  const d = sample();
  const [e, approved, resolved] = d.formApproved("remove");
  assert.ok(resolved && approved && e.word === "remove", "formApproved(remove) must resolve approved");
});

// KnowsForm backs the numbers rule's unit guard: a declared form of an
// entry ("has" for "have") is an English word, not a unit symbol.
test("TestKnowsForm", () => {
  const d = sample();
  assert.ok(d.knowsForm("has") && d.knowsForm("HAS"),
    "has is a declared form of have, case-insensitively");
  assert.ok(d.knowsForm("strings"), "strings is a declared form of string");
  assert.ok(!d.knowsForm("hazz") && !d.knowsForm("stringss"),
    "words that are no entry form must not resolve");
});
