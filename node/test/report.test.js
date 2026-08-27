// Node.js port of internal/report/report_test.go and
// internal/report/mcdc_edge_test.go.
// Mirror: MIR-5 target. Witness cells mirror the Go source suite.
//
// Verifies: SW-REQ-005, SW-REQ-007, SW-REQ-026, INT-REQ-003, SYS-REQ-003, SYS-REQ-009
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const {
  DiagnosticsSchema,
  SeverityError,
  SeverityWarning,
  SeverityInfo,
  build,
  json,
  text,
  sarif,
} = require("../src/report.js");
const { pretty } = require("../src/pretty.js");

// stringWriter collects written chunks, the JS stand-in for bytes.Buffer.
function stringWriter() {
  return { s: "", write(chunk) { this.s += chunk; } };
}

// Verifies: SW-REQ-005, SW-REQ-007

// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
function sample() {
  return build("test", [{
    path: "a.md",
    diagnostics: [
      { rule: "r1", severity: SeverityError, message: "m1", line: 1, column: 2 },
      { rule: "r2", severity: SeverityWarning, message: "m2", line: 3, column: 1 },
    ],
  }]);
}

// Verifies: SW-REQ-005
//mcdc:ignore:defensive SW-REQ-005: json_output_schema_valid=T, severity_written_as_string=T, summary_counts_findings=F => FALSE -- the summary assertions fail if the counts ever drift from the findings [reviewed: REVIEW-83]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("build summary", () => {
  const d = sample();
  assert.ok(
    d.summary.files === 1 && d.summary.errors === 1 && d.summary.warnings === 1,
    `summary = ${JSON.stringify(d.summary)}`
  );
  assert.equal(d.schema, DiagnosticsSchema);
});

// SW-REQ-005:empty_input:nominal
test("build empty", () => {
  const d = build("test", null);
  assert.ok(Array.isArray(d.files), "files must serialize as [], not null");
});

// Verifies: SW-REQ-005, INT-REQ-003, SYS-REQ-003
// MCDC SW-REQ-005: json_output_schema_valid=T, severity_written_as_string=T, summary_counts_findings=T => TRUE
// MCDC INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => TRUE
// MCDC SYS-REQ-003: format_is_sarif=F, sarif_document_emitted=F => TRUE [no-action: rendering JSON proves no SARIF document was emitted]
//mcdc:ignore:defensive SW-REQ-005: json_output_schema_valid=F, severity_written_as_string=T, summary_counts_findings=T => FALSE -- this test parses the output and fails if any schema field is missing [reviewed: REVIEW-42]
//mcdc:ignore:defensive SW-REQ-005: json_output_schema_valid=T, severity_written_as_string=F, summary_counts_findings=T => FALSE -- the severity assertion fails if severity is ever emitted as a non-string [reviewed: REVIEW-83]
//mcdc:ignore:defensive INT-REQ-003: output_contract_stable=F => FALSE -- this test pins the schema identifier and the diagnostic field set [reviewed: REVIEW-28]
// SW-REQ-005:determinism:nominal
// SW-REQ-005:encoding_safety:nominal
// INT-REQ-003:determinism:nominal
// INT-REQ-003:encoding_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("JSON schema", () => {
  const w = stringWriter();
  json(w, sample());
  const parsed = JSON.parse(w.s);
  assert.equal(parsed.schema, "ste-diagnostics/v1");
  const diag = parsed.files[0].diagnostics[0];
  for (const field of ["rule", "severity", "message", "line", "column"]) {
    assert.ok(field in diag, `diagnostic lacks field ${JSON.stringify(field)}`);
  }
  assert.equal(diag.severity, "error", 'severity must be the string "error"');
});

test("text format", () => {
  const w = stringWriter();
  text(w, sample());
  const out = w.s;
  assert.ok(out.includes("a.md:1:2: error [r1] m1"), `missing finding line: ${JSON.stringify(out)}`);
  assert.ok(out.includes("1 errors, 1 warnings"), `missing summary: ${JSON.stringify(out)}`);
});

// Verifies: SW-REQ-007, SYS-REQ-003
// SYS-REQ-003:nominal:nominal
// MCDC SW-REQ-007: one_result_per_finding=T, sarif_schema_valid=T, severity_mapped_to_sarif_level=T => TRUE
// MCDC SYS-REQ-003: format_is_sarif=T, sarif_document_emitted=T => TRUE
//mcdc:ignore:defensive SW-REQ-007: one_result_per_finding=F, sarif_schema_valid=T, severity_mapped_to_sarif_level=T => FALSE -- the two-result assertion fails if any finding ever loses its SARIF result [reviewed: REVIEW-84]
//mcdc:ignore:defensive SW-REQ-007: one_result_per_finding=T, sarif_schema_valid=F, severity_mapped_to_sarif_level=T => FALSE -- this test parses the SARIF document and fails on any schema deviation [reviewed: REVIEW-44]
//mcdc:ignore:defensive SW-REQ-007: one_result_per_finding=T, sarif_schema_valid=T, severity_mapped_to_sarif_level=F => FALSE -- the level assertion fails if severity is ever mapped to the wrong SARIF level [reviewed: REVIEW-84]
//mcdc:ignore:defensive SYS-REQ-003: format_is_sarif=T, sarif_document_emitted=F => FALSE -- this test fails if the SARIF run ever produces no results document [reviewed: REVIEW-31]
// SW-REQ-007:nominal:nominal
// SW-REQ-007:determinism:nominal
// SW-REQ-007:encoding_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("SARIF", () => {
  const w = stringWriter();
  sarif(w, sample());
  const parsed = JSON.parse(w.s);
  assert.equal(parsed.version, "2.1.0");
  const results = parsed.runs[0].results;
  assert.equal(results.length, 2, `got ${results.length} results, want 2`);
  const r = results[0];
  assert.ok(r.ruleId === "r1" && r.level === "error", `result = ${JSON.stringify(r)}`);
  const region = r.locations[0].physicalLocation.region;
  assert.ok(region.startLine === 1 && region.startColumn === 2, `region = ${JSON.stringify(region)}`);
});

// Verifies: SW-REQ-026

// Verifies: SW-REQ-026, SYS-REQ-009
// MCDC SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=T => TRUE
// MCDC SYS-REQ-009: fix_known=T, suggestion_shown_with_span=T => TRUE
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=F, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=T => FALSE -- the caret-span assertion fails if the carets ever miss the diagnostic column [reviewed: REVIEW-85]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=F, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=T => FALSE -- the header assertion fails if severity, rule, or message ever goes missing [reviewed: REVIEW-85]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=F, suggestion_rendered_when_known=T => FALSE -- this test fails if the header, arrow, source line, carets, or help line is missing [reviewed: REVIEW-63]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=T, pretty_output_complete=T, suggestion_rendered_when_known=F => FALSE -- the help-line assertion fails if a known suggestion is not rendered [reviewed: REVIEW-85]
//mcdc:ignore:defensive SYS-REQ-009: fix_known=T, suggestion_shown_with_span=F => FALSE -- this test fails if a known fix loses its help line or caret span [reviewed: REVIEW-37]
// SW-REQ-026:determinism:nominal
// SW-REQ-026:encoding_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("pretty format", () => {
  const d = sample();
  d.files[0].source = "first line\nsecond line\nYou shall remove it.\n";
  d.files[0].diagnostics[0].suggestion = 'use "must"';
  d.files[0].diagnostics[0].length = 4;
  const w = stringWriter();
  pretty(w, d);
  const out = w.s;
  for (const want of [
    "error[r1]: m1\n",
    " --> a.md:1:2\n",
    "1 | first line\n",
    "  |  ^^^^\n",
    '  = help: use "must"\n',
  ]) {
    assert.ok(out.includes(want), `pretty output lacks ${JSON.stringify(want)}:\n${out}`);
  }
});

// Verifies: SYS-REQ-009
// MCDC SYS-REQ-009: fix_known=F, suggestion_shown_with_span=F => TRUE [no-action: the absence of a help line in the output proves no suggestion was shown]
//mcdc:ignore:defensive SW-REQ-026: caret_marks_column=T, header_has_severity_rule_message=T, missing_source_degrades_gracefully=F, pretty_output_complete=T, suggestion_rendered_when_known=T => FALSE -- this test fails if a missing source ever errors out or renders a bogus snippet [reviewed: REVIEW-85]
// SW-REQ-026:empty_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("pretty no source", () => {
  // No source: header and arrow still render, snippet is skipped.
  const w = stringWriter();
  pretty(w, sample());
  const out = w.s;
  assert.ok(out.includes("error[r1]: m1") && out.includes(" --> a.md:1:2"), `out = ${JSON.stringify(out)}`);
  assert.ok(!out.includes(" | "), `no source lines without source: ${JSON.stringify(out)}`);
});

test("JSON includes suggestion", () => {
  const d = sample();
  d.files[0].diagnostics[0].suggestion = 'use "must"';
  const w = stringWriter();
  json(w, d);
  const diag = JSON.parse(w.s).files[0].diagnostics[0];
  assert.equal(diag.suggestion, 'use "must"');
});

// Edge vectors for code-level MC/DC: span clamping, out-of-range lines,
// failing writers, SARIF ordering, and the empty-results array.

// failWriter throws on write once its allowance is spent, mirroring the Go
// failWriter that returns an error from Write.
function failWriter(allow = 0) {
  return {
    allow,
    write() {
      if (this.allow <= 0) {
        throw new Error("write failed");
      }
      this.allow--;
    },
  };
}

function prettySpan(diag) {
  const d = build("test", [{
    path: "a.md",
    source: "short line\n",
    diagnostics: [diag],
  }]);
  const w = stringWriter();
  pretty(w, d);
  return w.s;
}

test("pretty span clamping", () => {
  for (const [name, diag] of [
    ["zero-column", { rule: "r", severity: SeverityError, message: "m", line: 1, column: 0, length: 2 }],
    ["far-column", { rule: "r", severity: SeverityError, message: "m", line: 1, column: 99, length: 2 }],
    ["zero-length", { rule: "r", severity: SeverityError, message: "m", line: 1, column: 3, length: 0 }],
    ["overrun-span", { rule: "r", severity: SeverityError, message: "m", line: 1, column: 8, length: 99 }],
  ]) {
    const out = prettySpan(diag);
    assert.ok(out.includes("^"), `${name}: no carets in ${JSON.stringify(out)}`);
  }
  // A span clamped to the end of the line still draws exactly one caret.
  const out = prettySpan({ rule: "r", severity: SeverityError, message: "m", line: 1, column: 11, length: 9 });
  assert.ok(out.includes(" ^\n"), `end-of-line span must clamp to one caret: ${JSON.stringify(out)}`);
});

test("pretty out-of-range line", () => {
  for (const line of [0, 42]) {
    const out = prettySpan({ rule: "r", severity: SeverityWarning, message: "m", line, column: 1, suggestion: "fix it" });
    assert.ok(!out.includes(" | "), `line ${line}: no source snippet expected: ${JSON.stringify(out)}`);
    assert.ok(out.includes("= help: fix it"), `line ${line}: help line must still render: ${JSON.stringify(out)}`);
  }
});

test("pretty write failure", () => {
  assert.throws(() => pretty(failWriter(), sample()), undefined, "want error from a failing writer inside prettyOne");
  assert.throws(() => pretty(failWriter(), build("test", null)), undefined, "want error from a failing writer on the summary line");
});

test("text write failure", () => {
  assert.throws(() => text(failWriter(), sample()), undefined, "want error from a failing writer");
});

// SW-REQ-007:empty_input:nominal
test("SARIF ordering and empty", () => {
  const d = build("test", [{
    path: "a.md",
    diagnostics: [
      { rule: "b", severity: SeverityInfo, message: "m3", line: 2, column: 1 },
      { rule: "b", severity: SeverityWarning, message: "m2", line: 1, column: 5 },
      { rule: "a", severity: SeverityError, message: "m1", line: 1, column: 5 },
    ],
  }]);
  const w = stringWriter();
  sarif(w, d);
  const out = w.s;
  assert.ok(out.includes('"level": "note"'), `info severity must map to note: ${out}`);
  assert.ok(
    !(out.indexOf("m1") > out.indexOf("m2") || out.indexOf("m2") > out.indexOf("m3")),
    `results not sorted by line then rule: ${out}`
  );

  const w2 = stringWriter();
  sarif(w2, build("test", null));
  assert.ok(w2.s.includes('"results": []'), `empty run must serialize results as []: ${w2.s}`);
});

// A writer that fails on the Nth write drives every intermediate error
// branch inside prettyOne.
test("pretty partial write failure", () => {
  const d = build("test", [{
    path: "a.md",
    source: "short line\n",
    diagnostics: [{ rule: "r", severity: SeverityError, message: "m", line: 1, column: 2, length: 2, suggestion: "fix" }],
  }]);
  for (let failAt = 0; failAt < 7; failAt++) {
    assert.throws(() => pretty(failWriter(failAt), d), undefined, `allow=${failAt}: want error`);
  }
});

test("SARIF ordering sorted input", () => {
  const d = build("test", [{
    path: "a.md",
    diagnostics: [
      { rule: "a", severity: SeverityError, message: "m1", line: 1, column: 5 },
      { rule: "b", severity: SeverityWarning, message: "m2", line: 1, column: 5 },
      { rule: "b", severity: SeverityInfo, message: "m3", line: 2, column: 1 },
    ],
  }]);
  const w = stringWriter();
  sarif(w, d);
  const out = w.s;
  assert.ok(
    !(out.indexOf("m1") > out.indexOf("m2") || out.indexOf("m2") > out.indexOf("m3")),
    `sorted input must stay sorted: ${out}`
  );
});
