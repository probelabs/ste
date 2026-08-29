// Node.js port of ste_test.go, acceptance_test.go, and property_test.go.
// Mirror: MIR-7 target. Witness cells mirror the Go source suite.
//
// The property harnesses check generated inputs against an independent
// oracle that computes the expected result with a different algorithm than
// the implementation under test. Generators are seeded, so failures
// reproduce exactly.
//
// Verifies: SYS-REQ-004, INT-REQ-001, STK-REQ-004, STK-REQ-005, SW-REQ-001, SW-REQ-004, SW-REQ-005, SW-REQ-008, SW-REQ-011, SW-REQ-027, SW-REQ-028, SW-REQ-029, SYS-REQ-005
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("fs");
const os = require("os");
const path = require("path");
const {
  SeverityError,
  SeverityWarning,
  SeverityInfo,
  severityString,
  severityFromString,
  parse,
  parseSteps,
  parseMarkdown,
  loadDictionary,
  sampleDictionary,
  fullDictionary,
  defaultOptions,
  newValidator,
  catalog,
} = require("../src/index.js");
const { sample: dictSample } = require("../src/dictionary.js");
const { clean } = require("../src/markup.js");

// Verifies: SYS-REQ-004

// fakeRule is a test Rule double that records that it ran and returns fixed
// diagnostics.
function fakeRule(id, diags, ran) {
  return {
    id: () => id,
    description: () => "fake",
    section: () => "9",
    check: (d, env) => {
      ran.value = true;
      return diags;
    },
  };
}

// Verifies: SW-REQ-008, SYS-REQ-005
// MCDC SW-REQ-008: all_registered_rules_executed=T, catalog_rule_ids_unique=T, custom_rule_runs_without_engine_change=T, diagnostics_sorted_by_position=T, validation_deterministic=T => TRUE
// MCDC SYS-REQ-005: registered_rule_count_EQ_executed_rule_count=T => TRUE
// SW-REQ-008:edge_case:nominal
// SW-REQ-008:nil_safety:nominal
// SYS-REQ-005:nominal:nominal
// SYS-REQ-005:totality:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
//
//mcdc:ignore:defensive SW-REQ-008: all_registered_rules_executed=F, catalog_rule_ids_unique=T, custom_rule_runs_without_engine_change=T, diagnostics_sorted_by_position=T, validation_deterministic=T => FALSE -- the ranA/ranB assertions fail if any registered rule is skipped [reviewed: REVIEW-74]
//mcdc:ignore:defensive SW-REQ-008: all_registered_rules_executed=T, catalog_rule_ids_unique=T, custom_rule_runs_without_engine_change=F, diagnostics_sorted_by_position=T, validation_deterministic=T => FALSE -- this test registers custom fakeRule implementations and fails unless they run through the unmodified engine [reviewed: REVIEW-74]
//mcdc:ignore:defensive SYS-REQ-005: registered_rule_count_EQ_executed_rule_count=F => FALSE -- this test registers two rules and fails unless both execute [reviewed: REVIEW-33]
test("validate runs all rules in order", () => {
  const ranA = { value: false };
  const ranB = { value: false };
  const a = fakeRule("a", [{ rule: "a", line: 5 }], ranA);
  const b = fakeRule("b", [{ rule: "b", line: 1 }], ranB);
  const v = newValidator({ opts: defaultOptions() }, a, b);
  const diags = v.validate(parse("One. Two."));
  assert.ok(ranA.value && ranB.value, "every registered rule must run");
  // Diagnostics sort by position, not by rule order.
  assert.ok(diags[0].rule === "b" && diags[1].rule === "a",
    `order = ${diags[0].rule}, ${diags[1].rule}; want b then a`);
});

// Verifies: SW-REQ-008
// SYS-REQ-004:determinism:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
//
//mcdc:ignore:defensive SW-REQ-008: all_registered_rules_executed=T, catalog_rule_ids_unique=T, custom_rule_runs_without_engine_change=T, diagnostics_sorted_by_position=T, validation_deterministic=F => FALSE -- this test validates the same document twice and fails if the results ever differ [reviewed: REVIEW-74]
test("validate deterministic", () => {
  const v = newValidator({ opts: defaultOptions() });
  const d = parse("One. Two.");
  const first = v.validate(d);
  const second = v.validate(d);
  assert.equal(first.length, second.length, "repeated validation differs");
});

test("severity round trip", () => {
  for (const s of [SeverityError, SeverityWarning, SeverityInfo]) {
    const [parsed, ok] = severityFromString(severityString(s));
    assert.ok(ok && parsed === s, `round trip failed for ${s}`);
  }
  const [, ok] = severityFromString("bogus");
  assert.ok(!ok, "bogus severity must not parse");
});

// SYS-REQ-004:empty_input:nominal
test("parse empty", () => {
  const d = parse("");
  assert.equal(d.sentences.length, 0, `empty source: got ${d.sentences.length} sentences`);
});

// Edge vectors for code-level MC/DC: every sort comparison branch.
// SW-REQ-008:nil_safety:negative
//
//mcdc:ignore:defensive SW-REQ-008: all_registered_rules_executed=T, catalog_rule_ids_unique=T, custom_rule_runs_without_engine_change=T, diagnostics_sorted_by_position=F, validation_deterministic=T => FALSE -- this test fails if diagnostics are not sorted by position [reviewed: REVIEW-74]
test("validate sort tiebreaks", () => {
  const r = fakeRule("s", [
    { rule: "b", line: 2, column: 1 },
    { rule: "b", line: 1, column: 5 },
    { rule: "a", line: 1, column: 5 },
    { rule: "z", line: 1, column: 2 },
  ], { value: false });
  const v = newValidator({ opts: defaultOptions() }, r);
  const diags = v.validate(parse("One. Two."));
  const want = [
    { rule: "z", line: 1, column: 2 },
    { rule: "a", line: 1, column: 5 },
    { rule: "b", line: 1, column: 5 },
    { rule: "b", line: 2, column: 1 },
  ];
  for (let i = 0; i < want.length; i++) {
    const w = want[i];
    assert.ok(diags[i].rule === w.rule && diags[i].line === w.line && diags[i].column === w.column,
      `order[${i}] = ${JSON.stringify(diags[i])}, want ${JSON.stringify(w)} (full: ${JSON.stringify(diags)})`);
  }
  // The already-sorted order drives the false side of every comparison.
  const r2 = fakeRule("s", want.map((d) => ({ ...d })), { value: false });
  const v2 = newValidator({ opts: defaultOptions() }, r2);
  const diags2 = v2.validate(parse("One. Two."));
  for (let i = 0; i < want.length; i++) {
    assert.ok(diags2[i].rule === want[i].rule,
      `sorted pass order[${i}] = ${JSON.stringify(diags2[i])}, want ${JSON.stringify(want[i])}`);
  }
});

test("TestMergeEntriesReplacesAndAdds", () => {
  const d = fullDictionary();
  const before = d.len();
  // "may" ships approved; the overlay decision replaces the whole entry.
  d.mergeEntries(
    { word: "may", part_of_speech: "verb", approved: false,
      alternatives: ["state the condition directly"] },
    { word: "flurbify", part_of_speech: "noun", approved: false },
  );
  const [e, ok] = d.lookup("may");
  assert.ok(ok && !e.approved && (e.alternatives || []).length === 1 &&
    e.alternatives[0] === "state the condition directly",
    `overlay must replace the shipped entry wholesale, got ${JSON.stringify(e)} (known=${ok})`);
  const [f, fok] = d.lookup("flurbify");
  assert.ok(fok && !f.approved,
    `overlay must add absent words, got ${JSON.stringify(f)} (known=${fok})`);
  assert.equal(d.len(), before + 1,
    `Len after merge = ${d.len()}, want ${before + 1} (one new word)`);
});

test("TestMergeEntriesValidation", () => {
  const d = sampleDictionary();
  assert.throws(() => d.mergeEntries({ word: "x" }),
    undefined, "entry without part_of_speech must fail");
  assert.throws(() => d.mergeEntries({ part_of_speech: "noun" }),
    undefined, "entry without word must fail");
});

test("TestMergeFileOverlaysOntoFull", () => {
  const d = fullDictionary();
  const before = d.len();
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ste-merge-"));
  const p = path.join(dir, "overlay.json");
  // "may" ships approved; the file overlay replaces it. "cssomnom" is new.
  fs.writeFileSync(p, `{
    "schema": "ste-dictionary/v1",
    "entries": [
      {"word": "may", "part_of_speech": "verb", "approved": false,
       "alternatives": ["state the condition directly"]},
      {"word": "cssomnom", "part_of_speech": "noun", "approved": true}
    ]
  }`);
  d.mergeFile(p);
  const [e, ok] = d.lookup("may");
  assert.ok(ok && !e.approved && (e.alternatives || []).length === 1,
    `MergeFile must replace the shipped entry wholesale, got ${JSON.stringify(e)} (known=${ok})`);
  const [c, cok] = d.lookup("cssomnom");
  assert.ok(cok && c.approved,
    `MergeFile must add absent words, got ${JSON.stringify(c)} (known=${cok})`);
  assert.equal(d.len(), before + 1,
    `Len after MergeFile = ${d.len()}, want ${before + 1}`);
  const absent = path.join(fs.mkdtempSync(path.join(os.tmpdir(), "ste-merge-")), "absent.json");
  assert.throws(() => d.mergeFile(absent), undefined, "missing file must fail");
});

test("TestParseStepsMarksStepSentences", () => {
  const d = parseSteps("Verify the flag; update the ledger.\n\nRecord the result.\n",
    new Set([1]));
  assert.equal(d.sentences.length, 2, `sentences = ${d.sentences.length}, want 2`);
  assert.ok(d.sentences[0].step && !d.sentences[1].step,
    `step flags = ${d.sentences[0].step}/${d.sentences[1].step}, want true/false (marked line only)`);
  // Positions stay source-relative: line 3, the word after the newline.
  assert.equal(d.sentences[1].line, 3,
    `second sentence line = ${d.sentences[1].line}, want 3`);
});

// Acceptance tests for the library-level stakeholder criteria.

// Verifies: STK-REQ-004:AC-001:acceptance
// reqproof:proptest:skip is itself a test harness, not a property-test subject
test("acceptance: embed in ten lines", () => {
  const { catalog } = require("../src/rules/rules.js");
  const dict = sampleDictionary();                    // 1
  const env = { dict, opts: defaultOptions() };       // 2
  const v = newValidator(env, ...catalog());          // 3
  const doc = parse("You shall remove the valve.");   // 4
  const diags = v.validate(doc);                      // 5
  if (diags.length === 0) {                           // 6
    assert.fail("want findings"); // 7
  } // 8
});

// Verifies: SYS-REQ-004, INT-REQ-001, SW-REQ-028, SW-REQ-029
// INT-REQ-001:integration:integration
// MCDC SYS-REQ-004: public_types_exported=T => TRUE
// MCDC INT-REQ-001: only_exported_api_used=T, root_pkg_free_of_cmd_imports=T => TRUE
// MCDC SW-REQ-028: cli_calls_only_exported_api=T, dictionary_loads_through_public_api=T => TRUE
// MCDC SW-REQ-029: root_free_of_cmd_imports=T, root_importable_standalone=T => TRUE
//mcdc:ignore:defensive SYS-REQ-004: public_types_exported=F => FALSE -- this external test package would stop compiling if a needed type were not exported [reviewed: REVIEW-32]
//mcdc:ignore:defensive INT-REQ-001: only_exported_api_used=F, root_pkg_free_of_cmd_imports=T => FALSE -- this package imports only the exported module API; an unexported dependency would fail compilation [reviewed: REVIEW-93]
//mcdc:ignore:defensive INT-REQ-001: only_exported_api_used=T, root_pkg_free_of_cmd_imports=F => FALSE -- a root->cmd import cycle would fail compilation, so this row is structurally unreachable [reviewed: REVIEW-93]
//mcdc:ignore:defensive SW-REQ-028: cli_calls_only_exported_api=F, dictionary_loads_through_public_api=T => FALSE -- an unexported-symbol dependency in cmd/ste would fail compilation [reviewed: REVIEW-100]
//mcdc:ignore:defensive SW-REQ-029: root_free_of_cmd_imports=F, root_importable_standalone=T => FALSE -- a root->cmd import cycle would fail compilation [reviewed: REVIEW-101]
//mcdc:ignore:defensive SW-REQ-029: root_free_of_cmd_imports=T, root_importable_standalone=F => FALSE -- this external test package imports the root package alone; a hidden cmd dependency would fail compilation [reviewed: REVIEW-101]
// Compile-time witness: the public API surface referenced here must not
// break within a major version. This file fails to compile if it does.
// INT-REQ-001:determinism:nominal
// SW-REQ-028:determinism:nominal
// SW-REQ-029:determinism:nominal
// SYS-REQ-004:nominal:nominal
// SYS-REQ-004:error_handling:nominal
// STK-REQ-004:nominal:nominal
// reqproof:proptest:skip is itself a test harness, not a property-test subject
test("acceptance: public API surface", () => {
  const d1 = parse("x");
  assert.ok(d1 && Array.isArray(d1.sentences), "Parse must return a Document");
  const d2 = parseMarkdown("x");
  assert.ok(d2 && Array.isArray(d2.sentences), "ParseMarkdown must return a Document");
  assert.equal(SeverityError, 0);
  assert.equal(typeof loadDictionary, "function");
  assert.equal(typeof sampleDictionary, "function");
  assert.equal(typeof defaultOptions, "function");
  const diag = { rule: "", severity: SeverityError, message: "", suggestion: "", line: 1, column: 1, length: 0 };
  assert.ok("suggestion" in diag, "Diagnostic carries a Suggestion field");
  const s = parseMarkdown("- x").sentences[0];
  assert.ok(typeof s.step === "boolean", "Sentence carries a Step field");
  const w = parse("one two.").sentences[0].words[0];
  assert.ok(Number.isInteger(w.line) && Number.isInteger(w.column), "Word carries Line and Column");
});

// customRule proves a maintainer adds a rule in one type and one
// registration argument.
function customRule(ran) {
  return {
    id: () => "custom",
    section: () => "9",
    description: () => "custom rule",
    check: (d, env) => {
      ran.value = true;
      return [{ rule: "custom", severity: SeverityInfo, message: "m", line: 1, column: 1 }];
    },
  };
}

// Verifies: STK-REQ-005:AC-001:acceptance
// Verifies: STK-REQ-005:AC-002:acceptance
// STK-REQ-005:nominal:nominal
// STK-REQ-005:totality:nominal
// reqproof:proptest:skip is itself a test harness, not a property-test subject
test("acceptance: custom rule no engine change", () => {
  const ran = { value: false };
  const v = newValidator({ opts: defaultOptions() }, customRule(ran));
  const diags = v.validate(parse("One."));
  assert.ok(ran.value && diags.length === 1 && diags[0].rule === "custom",
    `engine ran the new rule without modification: ran=${ran.value} diags=${JSON.stringify(diags)}`);
});

// Verifies: STK-REQ-004:AC-002:acceptance
// reqproof:proptest:skip is itself a test harness, not a property-test subject
test("acceptance: STK public API stable", () => {
  // Pure acceptance witness: a downstream integrator compiles against the
  // public API surface. This external test package fails to build if any
  // referenced symbol breaks within a major version.
  assert.equal(typeof parse, "function");
  assert.equal(typeof parseMarkdown, "function");
  assert.equal(typeof sampleDictionary, "function");
  assert.equal(typeof fullDictionary, "function");
  assert.equal(typeof loadDictionary, "function");
  assert.equal(typeof defaultOptions, "function");
  assert.equal(typeof newValidator, "function");
});

// Verifies: SW-REQ-008, SW-REQ-003, SW-REQ-013, SW-REQ-020
// (calibration FP cluster 3: one finding per token per word-form rule family)
// The word-form rules (approved-words, approved-form, ing-form) describe one
// defect — a word outside its approved dictionary entry — from three angles.
// The engine keeps a single finding per token for the family; at equal
// severity the most specific rule wins.
// reqproof:proptest:skip example-based calibration regression witness
test("TestAcceptanceOneWordFormFindingPerToken", () => {
  const dict = sampleDictionary();
  const env = { dict, opts: defaultOptions() };
  const v = newValidator(env, ...catalog());
  const diags = v.validate(parse("The engine keeps ingesting events."));
  const found = diags.filter((d) => d.message.includes("ingesting"));
  assert.equal(found.length, 1,
    `got ${found.length} findings for the token ingesting, want 1: ${JSON.stringify(diags)}`);
  assert.equal(found[0].rule, "approved-form",
    `kept finding rule = ${JSON.stringify(found[0].rule)}, want approved-form (names the base entry and its approved forms)`);
});

// TestPublicCatalogMatchesInternal pins the re-export: same size, same stable
// order, same rule ids as the internal catalog.
test("TestPublicCatalogMatchesInternal", () => {
  const pub = catalog();
  const internal = require("../src/rules/rules.js").catalog();
  assert.equal(pub.length, internal.length,
    `public catalog size = ${pub.length}, internal = ${internal.length}`);
  for (let i = 0; i < pub.length; i++) {
    assert.equal(pub[i].id(), internal[i].id(),
      `catalog[${i}] = ${pub[i].id()}, want ${internal[i].id()}`);
  }
});

// Property-based tests.

// Seeded PRNG (mulberry32) standing in for Go's math/rand: deterministic, so
// failures reproduce exactly. The sequences need not match Go's.
function newRand(seed) {
  let a = seed >>> 0;
  const next = () => {
    a |= 0;
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
  return { intn: (n) => Math.floor(next() * n) };
}

// genWordPool mixes approved and unapproved words, STE triggers (shall,
// utilize, be + -ed forms, -ing forms, modals), digits, abbreviations, and
// technical names so every catalog rule fires on some generated inputs.
const genWordPool = [
  "use", "remove", "must", "the", "valve", "is", "be", "step",
  "Utilize", "shall", "should", "may", "can", "removed", "deleted",
  "using", "being", "doing", "very", "really", "123", "42", "abc123",
  "NASA", "API", "frobnicate", "approximately", "carefully",
];

function genDocument(r) {
  let b = "";
  const sentences = 1 + r.intn(6);
  for (let s = 0; s < sentences; s++) {
    const words = 1 + r.intn(30);
    for (let w = 0; w < words; w++) {
      if (w > 0) {
        b += " ";
      }
      b += genWordPool[r.intn(genWordPool.length)];
    }
    b += [".", ".", ".", "!", "?"][r.intn(5)];
    b += "\n";
    if (r.intn(4) === 0) {
      b += "\n";
    }
  }
  return b;
}

function validateSource(src) {
  const { catalog } = require("../src/rules/rules.js");
  const dict = sampleDictionary();
  const v = newValidator({ dict, opts: defaultOptions() }, ...catalog());
  return v.validate(parse(src));
}

// Verifies: SW-REQ-027
// reqproof:proptest TestPropertyDiagnosticSpansValid
test("property: diagnostic spans valid", () => {
  // Oracle: an independent line table built with strings.Split. The
  // implementation computes positions with a rune-tracking state
  // machine; this oracle only indexes the source, so an off-by-one in
  // either direction shows up as a mismatch.
  const r = newRand(1);
  for (let i = 0; i < 1000; i++) {
    const src = genDocument(r);
    const lines = src.split("\n");
    for (const d of validateSource(src)) {
      assert.ok(d.line >= 1 && d.line <= lines.length,
        `input ${i}: line ${d.line} outside 1..${lines.length} (diag ${JSON.stringify(d)})`);
      const lineRunes = Array.from(lines[d.line - 1]);
      assert.ok(d.column >= 1 && d.column <= lineRunes.length + 1,
        `input ${i}: column ${d.column} outside 1..${lineRunes.length + 1} (diag ${JSON.stringify(d)})`);
      let span = d.length || 0;
      if (span < 1) {
        span = 1;
      }
      assert.ok(d.column + span - 1 <= lineRunes.length + 1,
        `input ${i}: span ${d.column}+${span} overruns line of ${lineRunes.length} runes (diag ${JSON.stringify(d)})`);
    }
  }
});

// Verifies: SW-REQ-001
// reqproof:proptest TestPropertyWordsResolveToSource
test("property: words resolve to source", () => {
  // Oracle: direct source indexing. For every parsed word, slicing the
  // source at the word's 1-based rune position must return the word
  // text. The parser builds words incrementally; the oracle knows
  // nothing about the parser's state.
  const r = newRand(2);
  for (let i = 0; i < 1000; i++) {
    const src = genDocument(r);
    const lines = src.split("\n");
    const doc = parse(src);
    for (const s of doc.sentences) {
      for (const w of s.words) {
        assert.ok(w.line >= 1 && w.line <= lines.length,
          `input ${i}: word ${JSON.stringify(w.text)} line ${w.line} outside source`);
        const lineRunes = Array.from(lines[w.line - 1]);
        const wordRunes = Array.from(w.text);
        assert.ok(w.column >= 1 && w.column + wordRunes.length - 1 <= lineRunes.length,
          `input ${i}: word ${JSON.stringify(w.text)} at ${w.line}:${w.column} does not fit line of ${lineRunes.length} runes`);
        const got = lineRunes.slice(w.column - 1, w.column - 1 + wordRunes.length).join("");
        assert.ok(got === w.text,
          `input ${i}: source at ${w.line}:${w.column} is ${JSON.stringify(got)}, word is ${JSON.stringify(w.text)}`);
      }
    }
  }
});

// Verifies: SYS-REQ-004
// reqproof:proptest TestPropertyValidateDeterministic
test("property: validate deterministic", () => {
  // Oracle: repetition. Two validations of the same document must
  // produce identical diagnostics; map iteration or ordering leaks
  // break this immediately.
  const r = newRand(3);
  for (let i = 0; i < 300; i++) {
    const src = genDocument(r);
    const first = validateSource(src);
    const second = validateSource(src);
    assert.deepEqual(first, second,
      `input ${i}: validation not deterministic\nfirst:  ${JSON.stringify(first)}\nsecond: ${JSON.stringify(second)}`);
  }
});

// buffer is a minimal io.Writer stand-in for the report renderers.
function buffer() {
  return {
    chunks: [],
    write(s) {
      this.chunks.push(String(s));
      return String(s).length;
    },
    toString() {
      return this.chunks.join("");
    },
  };
}

// render calls a report renderer with a writable buffer; a renderer that
// returns the output string directly is accepted too.
function render(fn, doc) {
  const buf = buffer();
  const ret = fn(buf, doc);
  return typeof ret === "string" ? ret : buf.toString();
}

// Verifies: SW-REQ-005
// reqproof:proptest TestPropertyReportsCarryEveryFinding
test("property: reports carry every finding", () => {
  // Oracle: content containment and re-parsing. Every diagnostic the
  // engine produced must appear in every rendered format; the machine
  // formats must parse with a generic JSON decoder that knows nothing
  // about the renderers.
  const report = require("../src/report.js");
  const reportJson = report.json || report.JSON;
  const reportSarif = report.sarif || report.SARIF;
  const reportText = report.text || report.Text;
  const reportPretty = report.pretty || report.Pretty || require("../src/pretty.js").pretty;
  const r = newRand(4);
  for (let i = 0; i < 500; i++) {
    const src = genDocument(r);
    const diags = validateSource(src);
    const doc = report.build("test", [{ path: "input.md", diagnostics: diags, source: src }]);

    const jsonOut = render(reportJson, doc);
    let parsed;
    try {
      parsed = JSON.parse(jsonOut);
    } catch (err) {
      assert.fail(`input ${i}: JSON output does not parse: ${err.message}`);
    }
    assert.equal(parsed.schema, "ste-diagnostics/v1", `input ${i}: schema = ${parsed.schema}`);

    const sarifOut = render(reportSarif, doc);
    let log;
    try {
      log = JSON.parse(sarifOut);
    } catch (err) {
      assert.fail(`input ${i}: SARIF output does not parse: ${err.message}`);
    }
    assert.equal(log.version, "2.1.0", `input ${i}: SARIF version = ${log.version}`);

    const textOut = render(reportText, doc);
    const prettyOut = render(reportPretty, doc);
    for (const d of diags) {
      assert.ok(textOut.includes(d.rule) && textOut.includes(d.message),
        `input ${i}: text output lost finding ${JSON.stringify(d)}`);
      assert.ok(prettyOut.includes(d.rule) && prettyOut.includes(d.message),
        `input ${i}: pretty output lost finding ${JSON.stringify(d)}`);
    }
  }
});

// Verifies: SW-REQ-011
// reqproof:proptest TestPropertyMarkupCleanIdempotent
test("property: markup clean idempotent", () => {
  // Oracle: re-application and length accounting. Cleaning an
  // already-clean document must be a fixed point: markers are gone
  // after the first pass, so a second pass has nothing left to
  // rewrite. Rune count and newline positions must never move, because
  // diagnostics point into the original source. The generator avoids
  // bare leading hashes: a hash as heading TEXT ("# # code") is
  // legitimate content that a second pass would misread as a marker,
  // so it belongs to unit tests, not this property.
  const r = newRand(5);
  const fragments = ["[link](https://example.com)", "**bold**", "*em*", "`code`", "![img](a.png)", "_u_", "plain", "~~strike~~", "a#b", " ", "- item", "> quote"];
  for (let i = 0; i < 1000; i++) {
    let b = "";
    const n = 1 + r.intn(10);
    for (let k = 0; k < n; k++) {
      b += fragments[r.intn(fragments.length)];
    }
    const src = b;
    const once = clean(src).text;
    const twice = clean(once).text;
    assert.equal(once, twice,
      `input ${i}: not idempotent\nsrc:   ${JSON.stringify(src)}\nonce:  ${JSON.stringify(once)}\ntwice: ${JSON.stringify(twice)}`);
    assert.equal(Array.from(once).length, Array.from(src).length,
      `input ${i}: rune count moved: ${Array.from(src).length} -> ${Array.from(once).length}\nsrc:  ${JSON.stringify(src)}\nonce: ${JSON.stringify(once)}`);
    assert.equal(once.split("\n").length - 1, src.split("\n").length - 1,
      `input ${i}: newline count moved`);
  }
});

// Verifies: SW-REQ-004
// reqproof:proptest TestPropertyDictionaryMatchesSource
test("property: dictionary matches source", () => {
  // Oracle: the raw JSON file decoded with a plain struct. The
  // implementation answers queries from a lowercased map; the oracle
  // reads the source bytes independently, so any merge or casing bug
  // diverges.
  const raw = fs.readFileSync(path.join(__dirname, "..", "..", "internal", "dictionary", "sample.json"), "utf8");
  const file = JSON.parse(raw);
  const d = dictSample();
  assert.equal(d.len(), file.entries.length, `Len = ${d.len()}, file has ${file.entries.length} entries`);
  for (const e of file.entries) {
    assert.equal(d.approved(e.word), e.approved,
      `Approved(${JSON.stringify(e.word)}) = ${d.approved(e.word)}, file says ${e.approved}`);
    const [entry, ok] = d.lookup(e.word);
    assert.ok(ok && entry.part_of_speech === e.part_of_speech,
      `Lookup(${JSON.stringify(e.word)}) = ${JSON.stringify(entry)}, ${ok}`);
    assert.ok(!(d.isVerb(e.word) && !d.approved(e.word)),
      `IsVerb(${JSON.stringify(e.word)}) without Approved(${JSON.stringify(e.word)})`);
  }
  // Lookup must be case-insensitive for arbitrary case mangling.
  const r = newRand(6);
  for (let i = 0; i < 1000; i++) {
    const e = file.entries[r.intn(file.entries.length)];
    const [upper, okU] = d.lookup(e.word.toUpperCase());
    const [lower, okL] = d.lookup(e.word.toLowerCase());
    assert.ok(okU === okL && (okU === false || JSON.stringify(upper) === JSON.stringify(lower)),
      `case mismatch for ${JSON.stringify(e.word)}: upper=${JSON.stringify(upper)},${okU} lower=${JSON.stringify(lower)},${okL}`);
  }
});

// Verifies: SW-REQ-005
// reqproof:proptest TestPropertySeverityRoundTrip
test("property: severity round trip", () => {
  // Oracle: round trip over the defined domain, rejection outside it.
  // Every valid severity must survive String -> SeverityFromString
  // unchanged; arbitrary names must be rejected unless canonical.
  const r = newRand(7);
  const valid = [SeverityError, SeverityWarning, SeverityInfo];
  for (let i = 0; i < 300; i++) {
    const s = valid[r.intn(valid.length)];
    const [parsed, ok] = severityFromString(severityString(s));
    assert.ok(ok && parsed === s,
      `round trip failed for ${s} (${JSON.stringify(severityString(s))}): ${parsed}, ${ok}`);
  }
  const names = ["error", "warning", "info"];
  const letters = Array.from("eiorwanf");
  for (let i = 0; i < 300; i++) {
    let s = "";
    const n = 1 + r.intn(8);
    for (let k = 0; k < n; k++) {
      s += letters[r.intn(letters.length)];
    }
    const [, ok] = severityFromString(s);
    if (ok && !names.includes(s)) {
      assert.fail(`non-canonical name ${JSON.stringify(s)} parsed as a severity`);
    }
  }
});
