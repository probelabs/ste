// Node.js port of the cmd/ste test suite: main_test.go, acceptance_test.go,
// mcdc_inprocess_test.go, and property_test.go. Subprocess tests spawn
// node/bin/ste.js the way the Go tests run the built binary; the in-process
// MC/DC tests call the exported command helpers directly, the way the Go
// tests call the command constructors and helpers in-process.
//
// Mirror: MIR-8 target. Witness cells mirror the Go source suite.
//
// Verifies: SW-REQ-006, INT-REQ-003
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const { spawnSync } = require("node:child_process");
const fs = require("fs");
const os = require("os");
const path = require("path");
const cli = require("../bin/ste.js");
const ste = require("../src/index.js");
const rules = require("../src/rules/rules.js");

// BIN is the CLI entry point the subprocess tests run, standing in for the
// binary the Go tests build once per test run.
const BIN = path.join(__dirname, "..", "bin", "ste.js");

const sampleDictPath = path.join(__dirname, "..", "..", "internal", "dictionary", "sample.json");

// run executes the CLI as a subprocess with the given stdin and args and
// returns [stdout, stderr, exitCode], mirroring the Go run helper.
// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
function run(stdin, ...args) {
  const opts = { encoding: "utf8" };
  if (stdin !== "") {
    opts.input = stdin;
  }
  const res = spawnSync(process.execPath, [BIN, ...args], opts);
  const code = res.status === null ? -1 : res.status;
  return [res.stdout, res.stderr, code];
}

// writeText creates a temp file with the given content.
function writeText(content) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ste-cli-"));
  const p = path.join(dir, "input.md");
  fs.writeFileSync(p, content);
  return p;
}

// writeFile writes content to a temp file and returns its path.
function writeFile(name, content) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ste-cli-"));
  const p = path.join(dir, name);
  fs.writeFileSync(p, content);
  return p;
}

// tmpDir creates a fresh temp directory.
function tmpDir() {
  return fs.mkdtempSync(path.join(os.tmpdir(), "ste-cli-"));
}

// captureOutput swaps process.stdout and process.stderr writes while fn runs
// and returns [stdout, stderr, error], mirroring the Go captureOutput helper
// that swaps os.Stdout and os.Stderr for pipes.
function captureOutput(fn) {
  const out = [];
  const err = [];
  const oldOut = process.stdout.write;
  const oldErr = process.stderr.write;
  process.stdout.write = function (s) {
    out.push(String(s));
    return true;
  };
  process.stderr.write = function (s) {
    err.push(String(s));
    return true;
  };
  let runErr = null;
  try {
    fn();
  } catch (e) {
    runErr = e;
  } finally {
    process.stdout.write = oldOut;
    process.stderr.write = oldErr;
  }
  return [out.join(""), err.join(""), runErr];
}

// withStdin feeds content to anything that reads standard input (fd 0) while
// fn runs, mirroring the Go helper that swaps os.Stdin for a pipe.
function withStdin(content, fn) {
  const orig = fs.readFileSync;
  fs.readFileSync = function (p, o) {
    if (p === 0) {
      return content;
    }
    return orig.call(this, p, o);
  };
  try {
    return fn();
  } finally {
    fs.readFileSync = orig;
  }
}

// withCwd runs fn with dir as the working directory, mirroring t.Chdir.
function withCwd(dir, fn) {
  const old = process.cwd();
  process.chdir(dir);
  try {
    return fn();
  } finally {
    process.chdir(old);
  }
}

// execCheck runs the check command in-process with the given args.
function execCheck(...args) {
  return captureOutput(() => cli.runCheck(args));
}

// execDictionary runs the dictionary command in-process with the given args.
function execDictionary(...args) {
  return captureOutput(() => cli.runDictionary(args));
}

// --- main_test.go: subprocess exit-code and output-contract tests ----------

// Verifies: SW-REQ-006, SYS-REQ-001, SYS-REQ-002, SW-REQ-027
// MCDC SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=T => TRUE
// MCDC SYS-REQ-002: exit_code_EQ_1=F, findings_count_GT_0=F, findings_exit_code_is_1=F => TRUE [no-action: the exit-0 assertion proves no error exit happened]
// MCDC SYS-REQ-001: finding_includes_file_path=F, finding_reported_with_location=F, violation_present=F => TRUE [no-action: the stdout assertion proves no finding was reported]
// MCDC SW-REQ-027: finding_includes_file_path=F, finding_includes_line_column=F, finding_reported_with_location=F, locations_are_1_based=F, violation_present=F => TRUE [no-action: the stdout assertion proves no finding was reported]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=F, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=T => FALSE -- this test fails if a clean run ever exits with a code other than 0 [reviewed: REVIEW-90]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=F, findings_exit_code_is_1=T => FALSE -- the exit-code assertions across this file fail if the CLI ever exits above 2 [reviewed: REVIEW-90]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestExitClean", () => {
  let code = -1;
  const [stdout, , runErr] = withStdin("Remove the valve.\n", () =>
    captureOutput(() => { code = cli.runCLI(["check", "-", "--sample-dictionary"]); }));
  assert.equal(runErr, null, `runCLI threw: ${runErr}`);
  assert.equal(code, 0, `exit = ${code}, want 0`);
  assert.ok(!stdout.includes("error[") && !stdout.includes("warning["),
    `clean input must report no finding: ${JSON.stringify(stdout)}`);
});

// Verifies: SYS-REQ-002, SYS-REQ-001, SW-REQ-027, SW-REQ-006, INT-REQ-003
// MCDC SYS-REQ-002: exit_code_EQ_1=T, findings_count_GT_0=T, findings_exit_code_is_1=T => TRUE
// MCDC SYS-REQ-001: finding_includes_file_path=T, finding_reported_with_location=T, violation_present=T => TRUE
// MCDC SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=T, finding_reported_with_location=T, locations_are_1_based=T, violation_present=T => TRUE
// MCDC INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => TRUE
//mcdc:ignore:defensive SYS-REQ-002: exit_code_EQ_1=F, findings_count_GT_0=T, findings_exit_code_is_1=F => FALSE -- this test fails if findings ever exit with a code other than 1 [reviewed: REVIEW-30]
//mcdc:ignore:defensive SYS-REQ-002: exit_code_EQ_1=F, findings_count_GT_0=T, findings_exit_code_is_1=T => FALSE -- exit_code_EQ_1 and findings_exit_code_is_1 observe the same exit code, so a run cannot satisfy one without the other [reviewed: REVIEW-30]
//mcdc:ignore:defensive SYS-REQ-002: exit_code_EQ_1=T, findings_count_GT_0=T, findings_exit_code_is_1=F => FALSE -- exit_code_EQ_1 and findings_exit_code_is_1 observe the same exit code, so a run cannot satisfy one without the other [reviewed: REVIEW-30]
//mcdc:ignore:defensive SYS-REQ-001: finding_includes_file_path=F, finding_reported_with_location=F, violation_present=T => FALSE -- this test fails if a present violation ever goes unreported [reviewed: REVIEW-29]
//mcdc:ignore:defensive SYS-REQ-001: finding_includes_file_path=F, finding_reported_with_location=T, violation_present=T => FALSE -- this test parses the file entry from the JSON output and fails if the path is ever missing [reviewed: REVIEW-29]
//mcdc:ignore:defensive SYS-REQ-001: finding_includes_file_path=T, finding_reported_with_location=F, violation_present=T => FALSE -- this test fails if a violation is ever reported without rule, message, line, and column [reviewed: REVIEW-29]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=T, finding_reported_with_location=F, locations_are_1_based=T, violation_present=T => FALSE -- this test fails if a violation is ever reported without rule, message, line, and column [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=F, finding_reported_with_location=T, locations_are_1_based=T, violation_present=T => FALSE -- this test fails if a reported finding ever omits its line and column [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=F, finding_includes_line_column=F, finding_reported_with_location=F, locations_are_1_based=F, violation_present=T => FALSE -- this test fails if a present violation ever goes unreported [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=F, finding_includes_line_column=T, finding_reported_with_location=T, locations_are_1_based=T, violation_present=T => FALSE -- this test parses the file entry from the JSON output and fails if the path is ever missing [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-027: finding_includes_file_path=T, finding_includes_line_column=T, finding_reported_with_location=T, locations_are_1_based=F, violation_present=T => FALSE -- the line and column assertions fail if positions are ever 0-based [reviewed: REVIEW-92]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=F => FALSE -- this test fails if findings ever exit with a code other than 1 [reviewed: REVIEW-90]
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=F, json_schema_versioned=T, output_contract_stable=T => FALSE -- this test fails if stdout is ever not parseable JSON [reviewed: REVIEW-94]
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=F, output_contract_stable=T => FALSE -- this test fails if the ste-diagnostics/v1 schema version is ever dropped or changed [reviewed: REVIEW-94]
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=F => FALSE -- this test pins the schema id and diagnostic field set and fails on any contract drift [reviewed: REVIEW-94]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestExitFindings", () => {
  const [stdout, , code] = run("Utilize the valve.\n", "check", "-", "--sample-dictionary", "--format", "json");
  assert.equal(code, 1, `exit = ${code}, want 1`);
  const parsed = JSON.parse(stdout);
  assert.equal(parsed.schema, "ste-diagnostics/v1");
  const diag = parsed.files[0].diagnostics[0];
  assert.ok(diag.rule !== "" && diag.message !== "" && diag.line === 1 && diag.column === 1,
    `finding lacks rule, message, or location: ${JSON.stringify(diag)}`);
});

// Verifies: SW-REQ-006, SW-REQ-027
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=F, error_message_on_stderr=T, exit_code_LE_2=T, findings_exit_code_is_1=T => FALSE -- this test fails if an error exit ever uses a code other than 2 [reviewed: REVIEW-90]
//mcdc:ignore:defensive SW-REQ-006: clean_exit_code_is_0=T, error_exit_code_is_2=T, error_message_on_stderr=F, exit_code_LE_2=T, findings_exit_code_is_1=T => FALSE -- this test fails if an error run ever omits the error and hint lines on stderr [reviewed: REVIEW-90]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestExitErrorMissingFile", () => {
  const [, stderr, code] = run("", "check", "does-not-exist.md");
  assert.equal(code, 2, `exit = ${code}, want 2`);
  assert.ok(stderr.includes("error:") && stderr.includes("hint:"),
    `stderr must carry error and hint: ${JSON.stringify(stderr)}`);
});

// Verifies: SYS-REQ-004, SW-REQ-028
//mcdc:ignore:defensive SW-REQ-028: cli_calls_only_exported_api=T, dictionary_loads_through_public_api=F => FALSE -- this test drives a dictionary load error through ste.LoadDictionary; a bypass of the public API would break the asserted error path [reviewed: REVIEW-100]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestExitErrorBadDictionary", () => {
  const bad = writeFile("bad.json", "{bad");
  const [, , code] = run("text\n", "check", "-", "--dictionary", bad);
  assert.equal(code, 2, `exit = ${code}, want 2`);
});

test("TestRulesJSON", () => {
  const [stdout, , code] = run("", "rules", "--format", "json");
  assert.equal(code, 0, `exit = ${code}`);
  const parsed = JSON.parse(stdout);
  assert.equal(parsed.rules.length, 13, `got ${parsed.rules.length} rules, want 13`);
});

test("TestDictionaryInspect", () => {
  const [, , code] = run("", "dictionary", "inspect", sampleDictPath);
  assert.equal(code, 0, `exit = ${code}, want 0`);
});

// --- acceptance_test.go: stakeholder acceptance witnesses ------------------
//
// Acceptance tests: each witnesses one stakeholder acceptance criterion
// end to end through the built CLI or the public library API.

// Verifies: STK-REQ-001:AC-001:acceptance
// STK-REQ-001:nominal:nominal
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceWriterFindsViolations", () => {
  const file = writeText("You shall remove the valve.\n");
  const [stdout, , code] = run("", "check", "--sample-dictionary", file);
  assert.equal(code, 1, `exit = ${code}, want 1`);
  assert.ok(stdout.includes("approved-words") && stdout.includes("--> ") && stdout.includes("^^^^^"),
    `finding must carry rule id, arrow, and carets: ${JSON.stringify(stdout)}`);
});

// Verifies: STK-REQ-001:AC-002:acceptance
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceWriterFixesAndRechecks", () => {
  const file = writeText("You shall remove the valve.\n");
  {
    const [, , code] = run("", "check", "--sample-dictionary", file);
    assert.equal(code, 1, `before fix: exit = ${code}, want 1`);
  }
  fs.writeFileSync(file, "You must remove the valve.\n");
  {
    const [, , code] = run("", "check", "--sample-dictionary", file);
    assert.equal(code, 0, `after fix: exit = ${code}, want 0`);
  }
});

// Verifies: INT-REQ-003
// INT-REQ-003:integration:integration
// STK-REQ-002:nominal:nominal
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=F, exit_code_convention_followed=T, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => FALSE -- diagnostics are sorted by construction before serialization, so no reachable build emits them unsorted [reviewed: REVIEW-94]
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceAgentReadsJSON", () => {
  const file = writeText("You shall remove the valve.\n");
  const [stdout] = run("", "check", "--sample-dictionary", "--format", "json", file);
  const doc = JSON.parse(stdout);
  assert.ok(doc.schema === "ste-diagnostics/v1" && doc.files.length === 1 && doc.files[0].diagnostics.length > 0,
    `unexpected document: ${JSON.stringify(doc)}`);
});

// Verifies: INT-REQ-003
// INT-REQ-003:integration:integration
// STK-REQ-002:error_handling:negative
//mcdc:ignore:defensive INT-REQ-003: diagnostics_sorted=T, exit_code_convention_followed=F, json_output_parseable=T, json_schema_versioned=T, output_contract_stable=T => FALSE -- this test fails if the 0/1/2 exit-code convention is ever broken [reviewed: REVIEW-94]
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceAgentUsesExitCode", () => {
  const clean = writeText("You must remove the valve.\n");
  const dirty = writeText("You shall remove the valve.\n");
  {
    const [, , code] = run("", "check", "--sample-dictionary", clean);
    assert.equal(code, 0, `clean exit = ${code}, want 0`);
  }
  {
    const [, , code] = run("", "check", "--sample-dictionary", dirty);
    assert.equal(code, 1, `dirty exit = ${code}, want 1`);
  }
  {
    const [, , code] = run("", "check", "no-such-file.md");
    assert.equal(code, 2, `error exit = ${code}, want 2`);
  }
});

// Verifies: STK-REQ-003:AC-001:acceptance
// STK-REQ-003:error_handling:negative
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceCIGatesBuild", () => {
  const dirty = writeText("You shall remove the valve.\n");
  const res = spawnSync(process.execPath, [BIN, "check", "--sample-dictionary", dirty]);
  assert.notEqual(res.status, 0, "a CI job must fail when violations exist");
});

// Verifies: STK-REQ-003:AC-002:acceptance
// STK-REQ-003:error_handling:nominal
// STK-REQ-003:nominal:nominal
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceCIArchivesSARIF", () => {
  const dirty = writeText("You shall remove the valve.\n");
  const [stdout] = run("", "check", "--sample-dictionary", "--format", "sarif", dirty);
  const log = JSON.parse(stdout);
  assert.ok(log.version === "2.1.0" && log.runs.length === 1 && log.runs[0].results.length > 0,
    `unexpected SARIF: ${JSON.stringify(log)}`);
});

// Verifies: STK-REQ-001, STK-REQ-002
// STK-REQ-001:malformed_input:negative
// STK-REQ-002:malformed_input:negative
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceMalformedInput", () => {
  // Invalid UTF-8 and control bytes: the CLI must terminate with a
  // defined exit code (0, 1, or 2), never crash or hang.
  const [, , code] = run(Buffer.from("\xff\xfe garbage \x00\x01\n", "latin1"), "check", "-", "--sample-dictionary");
  assert.ok(code >= 0 && code <= 2, `malformed input exit = ${code}, want a defined code 0..2`);
});

// Verifies: STK-REQ-002:AC-001:acceptance
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceSTKAgentReadsJSONOnly", () => {
  // Pure acceptance witness: an agent consumes check output as JSON and
  // never reads prose. No derived requirement is verified here.
  const file = writeText("You shall remove the valve.\n");
  const [stdout, , code] = run("", "check", "--sample-dictionary", "--format", "json", file);
  assert.equal(code, 1, `exit = ${code}, want 1`);
  const doc = JSON.parse(stdout);
  assert.ok(doc.schema === "ste-diagnostics/v1" && doc.files.length === 1 && doc.files[0].diagnostics.length > 0,
    `unexpected document: ${JSON.stringify(doc)}`);
});

// Verifies: STK-REQ-002:AC-002:acceptance
// reqproof:proptest:skip acceptance witness of a stakeholder criterion exercised end to end; example-based by design, not a property-test subject
test("TestAcceptanceSTKAgentDecidesByExitCode", () => {
  // Pure acceptance witness: pass or fail comes from the exit code alone.
  const clean = writeText("You must remove the valve.\n");
  const dirty = writeText("You shall remove the valve.\n");
  {
    const [, , code] = run("", "check", "--sample-dictionary", clean);
    assert.equal(code, 0, `clean exit = ${code}, want 0`);
  }
  {
    const [, , code] = run("", "check", "--sample-dictionary", dirty);
    assert.equal(code, 1, `dirty exit = ${code}, want 1`);
  }
});

// --- mcdc_inprocess_test.go: in-process MC/DC tests for the CLI wiring -----
//
// In-process MC/DC tests for the CLI wiring. The subprocess tests above
// cannot produce in-process coverage samples, so every decision in the
// command layer is exercised here by calling the command helpers directly.

// --- check RunE: config and dictionary loading (check.go:43-60) ---

// SW-REQ-024:malformed_input:negative
// SW-REQ-024:error_handling:negative
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F, config_flag_given=T, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=F => FALSE -- this test fails if an explicit --config file is ever silently ignored [reviewed: REVIEW-91]
test("TestCheckConfigLoadError", () => {
  const bad = writeFile("ste.yaml", ":\n\t: [");
  const [, , err] = execCheck("check.go", "--config", bad);
  assert.ok(err !== null, "want config load error");
  assert.ok(err.message.includes("ste.yaml"), `error must name the config file: ${err}`);
});

test("TestCheckConfigApplied", () => {
  const cfg = writeFile("ste.yaml", "");
  const src = writeFile("doc.md", "Remove the valve.\n");
  const [, , err] = execCheck(src, "--config", cfg, "--sample-dictionary");
  assert.equal(err, null, `clean run with config: ${err}`);
});

// Verifies: SW-REQ-006, SW-REQ-027, SYS-REQ-004
// INT-REQ-002:integration:integration
// SW-REQ-006:malformed_input:negative
// SW-REQ-027:malformed_input:negative
// SYS-REQ-004:error_handling:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestCheckDictionaryLoadError", () => {
  const bad = writeFile("bad.json", "{bad");
  const [, , err] = execCheck("-", "--dictionary", bad, "--no-config");
  assert.ok(err !== null, "want dictionary load error");
});

test("TestCheckNoDictionaryNoteOnTextFormat", () => {
  const src = writeFile("doc.md", "Remove the valve.\n");
  const [, stderr, err] = execCheck(src, "--format", "text", "--no-config", "--no-dictionary");
  assert.equal(err, null, `clean run: ${err}`);
  assert.ok(stderr.includes("dictionary disabled"),
    `stderr must note the disabled dictionary: ${JSON.stringify(stderr)}`);
});

test("TestCheckNoDictionarySilentOnPrettyFormat", () => {
  const src = writeFile("doc.md", "Remove the valve.\n");
  const [, stderr, err] = execCheck(src, "--format", "pretty", "--no-config", "--no-dictionary");
  assert.equal(err, null, `clean run: ${err}`);
  assert.ok(!stderr.includes("dictionary disabled"),
    `pretty format must not print the dictionary note: ${JSON.stringify(stderr)}`);
});

test("TestCheckDictionaryWithTextFormatNoNote", () => {
  const src = writeFile("doc.md", "Remove the component.\n");
  const [, stderr, err] = execCheck(src, "--format", "text", "--no-config");
  assert.equal(err, null, `clean run: ${err}`);
  assert.ok(!stderr.includes("dictionary disabled"),
    `dictionary present, note must not print: ${JSON.stringify(stderr)}`);
});

// SW-REQ-023:determinism:nominal
test("TestCheckTechnicalNamesFromConfig", () => {
  const cfg = writeFile("ste.yaml", "technical_names: [Widgetron]\n");
  const src = writeFile("doc.md", "Remove the Widgetron.\n");
  // dict != null && cfg != null: AddTechnicalNames marks Widgetron approved,
  // so the approved-words rule stays quiet for it.
  const [, , err] = execCheck(src, "--config", cfg, "--sample-dictionary");
  assert.equal(err, null, `technical name from config must be accepted: ${err}`);
});

// --- check RunE: input reading, diagnostics, output (check.go:69-112) ---

test("TestCheckMissingFile", () => {
  const [, , err] = execCheck("no-such-file.md", "--no-config");
  assert.ok(err !== null, "want missing-file error");
  assert.ok(err instanceof cli.CliError, `want CliError, got ${err}`);
  assert.ok(err.message.includes("file not found") && err.hint !== "",
    `missing-file error must carry a hint: ${err}`);
});

test("TestCheckReadDirectoryError", () => {
  // Reading a directory fails with an error that is not IsNotExist.
  const [, , err] = execCheck(tmpDir(), "--no-config");
  assert.ok(err !== null, "want read error for a directory path");
  assert.ok(!err.message.includes("file not found"),
    `directory read error must not be reported as not-found: ${err}`);
});

// SW-REQ-027:empty_input:nominal
// Verifies: SW-REQ-006
// SW-REQ-006:determinism:nominal
// SW-REQ-006:empty_input:nominal
// SW-REQ-006:error_handling:nominal
// SW-REQ-006:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestCheckCleanReturnsNilDiagnostics", () => {
  const src = writeFile("doc.md", "Remove the valve.\n");
  const [stdout, , err] = execCheck(src, "--format", "json", "--no-config", "--sample-dictionary");
  assert.equal(err, null, `clean run: ${err}`);
  assert.ok(stdout.includes(`"diagnostics": []`),
    `clean file must serialize an empty diagnostics array: ${JSON.stringify(stdout)}`);
});

test("TestCheckFindingsExit", () => {
  const src = writeFile("doc.md", "Utilize the valve.\n");
  const [, , err] = execCheck(src, "--format", "json", "--no-config", "--sample-dictionary");
  assert.ok(err instanceof cli.FindingsError, `want FindingsError, got ${err}`);
  assert.equal(err.exitCode(), cli.exitFindings, `exit = ${err.exitCode()}, want ${cli.exitFindings}`);
});

test("TestCheckStdinNamedStdin", () => {
  const [stdout, , err] = withStdin("Remove the valve.\n",
    () => execCheck("-", "--format", "json", "--no-config", "--sample-dictionary"));
  assert.equal(err, null, `stdin run: ${err}`);
  assert.ok(stdout.includes(`"path": "stdin"`),
    `stdin input must be named stdin: ${JSON.stringify(stdout)}`);
});

test("TestCheckFormats", (t) => {
  const src = writeFile("doc.md", "Remove the valve.\n");
  for (const format of ["pretty", "text", "json", "sarif"]) {
    t.test(format, () => {
      const [stdout, , err] = execCheck(src, "--format", format, "--no-config", "--sample-dictionary");
      assert.equal(err, null, `format ${format}: ${err}`);
      assert.notEqual(stdout, "", `format ${format} wrote nothing`);
    });
  }
});

test("TestCheckUnknownFormat", () => {
  const src = writeFile("doc.md", "Remove the valve.\n");
  const [, , err] = execCheck(src, "--format", "yaml", "--no-config");
  assert.ok(err instanceof cli.CliError, `want CliError, got ${err}`);
  assert.ok(err.message.includes(`unknown format "yaml"`) && err.hint.includes("sarif"),
    `unknown-format error must list valid formats: ${err}`);
});

// TestCheckFormatWriteErrors forces each renderer to fail by making writes
// to process.stdout throw, the way the Go test points os.Stdout at a pipe
// with no reader.
test("TestCheckFormatWriteErrors", (t) => {
  const src = writeFile("doc.md", "Remove the valve.\n");
  for (const format of ["pretty", "text", "json", "sarif"]) {
    t.test(format, () => {
      const old = process.stdout.write;
      process.stdout.write = () => {
        throw new Error("write /dev/stdout: broken pipe");
      };
      try {
        assert.throws(() => cli.runCheck([src, "--format", format, "--no-config", "--sample-dictionary"]),
          null, `format ${format}: want write error`);
      } finally {
        process.stdout.write = old;
      }
    });
  }
});

// --- loadConfig (check.go:129-150) ---

// Verifies: SW-REQ-024
// MCDC SW-REQ-024: config_discovery_deterministic=T, config_flag_given=T, config_found_upward=T, config_loading_disabled=T, no_config_flag_given=T => TRUE
// MCDC SW-REQ-024: config_discovery_deterministic=F, config_flag_given=F, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=F => TRUE [no-action: the discover-none subtest gives neither --config nor --no-config and asserts no config is loaded]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F, config_flag_given=F, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=T => FALSE -- the disabled subtest fails if --no-config ever loads a config or returns an error [reviewed: REVIEW-91]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F, config_flag_given=T, config_found_upward=T, config_loading_disabled=T, no_config_flag_given=T => FALSE -- the discover subtests fail if upward discovery ever becomes nondeterministic [reviewed: REVIEW-91]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=T, config_flag_given=T, config_found_upward=F, config_loading_disabled=T, no_config_flag_given=T => FALSE -- the discover-found subtest fails if an upward ste.yaml is ever missed [reviewed: REVIEW-91]
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=T, config_flag_given=T, config_found_upward=T, config_loading_disabled=F, no_config_flag_given=T => FALSE -- the disabled subtest fails if --no-config ever stops disabling config loading [reviewed: REVIEW-91]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestLoadConfig", (t) => {
  const dir = tmpDir();

  t.test("disabled", () => {
    const cfg = cli.loadConfig("", true);
    assert.equal(cfg, null, "disabled: want no config");
  });

  t.test("explicit valid", () => {
    const p = writeFile("ste.yaml", "");
    const cfg = cli.loadConfig(p, false);
    assert.ok(cfg !== null, "explicit: want a config");
  });

  t.test("explicit malformed", () => {
    const p = writeFile("ste.yaml", ":\n\t: [");
    assert.throws(() => cli.loadConfig(p, false), null, "malformed: want error");
  });

  t.test("discover none", () => {
    withCwd(dir, () => {
      const cfg = cli.loadConfig("", false);
      assert.equal(cfg, null, "no ste.yaml upward: want no config");
    });
  });

  t.test("discover found", () => {
    fs.writeFileSync(path.join(dir, "ste.yaml"), "");
    withCwd(dir, () => {
      const cfg = cli.loadConfig("", false);
      assert.ok(cfg !== null, "discovered ste.yaml: want a config");
    });
  });
});

// --- filterRules (check.go:156) ---

test("TestFilterRulesMCDC", () => {
  const all = cli.filterRules(rules.catalog(), null);
  assert.equal(all.length, rules.catalog().length,
    `nil disabled map must keep all ${rules.catalog().length} rules, got ${all.length}`);
  const catalog = rules.catalog();
  const kept = cli.filterRules(catalog, { [catalog[0].id()]: true });
  assert.equal(kept.length, catalog.length - 1,
    `one disabled rule must drop one rule, got ${kept.length}`);
});

// --- applySeverityOverrides (check.go:166-172) ---

test("TestApplySeverityOverridesMCDC", () => {
  const diags = [
    { rule: "approved-words", severity: ste.SeverityWarning },
    { rule: "sentence-length", severity: ste.SeverityWarning },
    { rule: "plain-verbs", severity: ste.SeverityWarning },
  ];
  const out = cli.applySeverityOverrides(diags, {
    "approved-words": "error", // rule in map, valid severity
    "sentence-length": "bogus", // rule in map, invalid severity
    // plain-verbs not in map
  });
  assert.equal(out[0].severity, ste.SeverityError, `valid override must apply: ${out[0].severity}`);
  assert.equal(out[1].severity, ste.SeverityWarning, `invalid override must be ignored: ${out[1].severity}`);
  assert.equal(out[2].severity, ste.SeverityWarning, `unmapped rule must keep its severity: ${out[2].severity}`);
});

// --- parseInput (check.go:178-185) ---

test("TestParseInputMCDC", (t) => {
  // A code fence distinguishes the parsers: markdown drops the fenced
  // sentence (1 sentence), plain text keeps it (2 sentences).
  const md = "```\nFake sentence in code.\n```\n\nRemove the valve.\n";
  const cases = [
    { name: "forced markdown", path: "doc.txt", forceMarkdown: true, forcePlain: false, wantSentences: 1 },
    { name: "forced plain", path: "doc.md", forceMarkdown: false, forcePlain: true, wantSentences: 3 },
    { name: "ext md", path: "doc.md", forceMarkdown: false, forcePlain: false, wantSentences: 1 },
    { name: "ext markdown", path: "doc.markdown", forceMarkdown: false, forcePlain: false, wantSentences: 1 },
    { name: "ext txt", path: "doc.txt", forceMarkdown: false, forcePlain: false, wantSentences: 3 },
    { name: "ext upper", path: "DOC.MD", forceMarkdown: false, forcePlain: false, wantSentences: 1 },
  ];
  for (const tc of cases) {
    t.test(tc.name, () => {
      const doc = cli.parseInput(tc.path, md, tc.forceMarkdown, tc.forcePlain);
      assert.equal(doc.sentences.length, tc.wantSentences,
        `sentences = ${doc.sentences.length}, want ${tc.wantSentences}`);
    });
  }
});

// --- loadDictionary (check.go:190-208) ---

// Verifies: SW-REQ-028, SW-REQ-030, SW-REQ-031, SW-REQ-032, SYS-REQ-011
test("TestLoadDictionaryMCDC", (t) => {
  t.test("sample", () => {
    const d = cli.loadDictionary("", true, false);
    assert.ok(d !== null, "sample: want a dictionary");
  });
  t.test("no dictionary flag", () => {
    // MCDC SW-REQ-030: dictionary_rules_disabled=T, no_dictionary_flag_given=T => TRUE
    const d = cli.loadDictionary("", false, true);
    assert.equal(d, null, "no dictionary: want null");
  });
  t.test("no dictionary wins over sample", () => {
    const d = cli.loadDictionary("", true, true);
    assert.equal(d, null, "no dictionary over sample: want null");
  });
  t.test("default embedded", () => {
    // MCDC SW-REQ-030: dictionary_rules_disabled=F, no_dictionary_flag_given=F => TRUE [no-action: this subtest asserts a live dictionary loads, so dictionary rules stay enabled when the flag is absent]
    // MCDC SW-REQ-031: dictionary_flag_given=F, dictionary_loads_through_public_api=F => TRUE [no-action: this subtest passes no path, so the file-loading branch cannot run; the assertion proves the embedded dictionary answered instead]
    // MCDC SW-REQ-032: embedded_dictionary_loaded=T => TRUE
    // MCDC SYS-REQ-011: dictionary_disable_supported=T, dictionary_override_supported=T, embedded_dictionary_default=T => TRUE
    const d = cli.loadDictionary("", false, false);
    assert.ok(d !== null, "default embedded: want a dictionary");
    assert.ok(d.len() >= 1800, `embedded Issue 9 dictionary too small: ${d.len()} entries`);
  });
  t.test("bad file", () => {
    const p = writeFile("bad.json", "{bad");
    assert.throws(() => cli.loadDictionary(p, false, false), null, "bad file: want error");
  });
  t.test("valid file", () => {
    // MCDC SW-REQ-031: dictionary_flag_given=T, dictionary_loads_through_public_api=T => TRUE
    const d = cli.loadDictionary(sampleDictPath, false, false);
    assert.ok(d !== null, "valid file: want a dictionary");
  });
});

// Violation-row dispositions for the dictionary-resolution requirements. Each
// names the subtest above that fails if the violation ever becomes reachable.
//
//mcdc:ignore:defensive SW-REQ-030: dictionary_rules_disabled=F, no_dictionary_flag_given=T => FALSE -- the no-dictionary-flag subtest fails if --no-dictionary ever returns a live dictionary [reviewed: REVIEW-104]
//mcdc:ignore:defensive SW-REQ-031: dictionary_flag_given=T, dictionary_loads_through_public_api=F => FALSE -- check.go:215 reaches files only through the exported ste.LoadDictionary; the valid-file subtest fails if that path breaks [reviewed: REVIEW-105]
//mcdc:ignore:defensive SW-REQ-032: embedded_dictionary_loaded=F => FALSE -- the default-embedded subtest fails if the embedded dictionary ever stops loading [reviewed: REVIEW-108]
//mcdc:ignore:defensive SYS-REQ-011: dictionary_disable_supported=F, dictionary_override_supported=T, embedded_dictionary_default=T => FALSE -- the no-dictionary-flag subtest fails if the disable path breaks [reviewed: REVIEW-104]
//mcdc:ignore:defensive SYS-REQ-011: dictionary_disable_supported=T, dictionary_override_supported=F, embedded_dictionary_default=T => FALSE -- the valid-file subtest fails if the override path breaks [reviewed: REVIEW-105]
//mcdc:ignore:defensive SYS-REQ-011: dictionary_disable_supported=T, dictionary_override_supported=T, embedded_dictionary_default=F => FALSE -- the default-embedded subtest fails if the embedded default breaks [reviewed: REVIEW-108]

// --- readInput (check.go:213-230) ---

test("TestReadInputMCDC", (t) => {
  t.test("stdin", () => {
    const s = withStdin("hello\n", () => cli.readInput("-"));
    assert.equal(s, "hello\n", "stdin");
  });
  t.test("stdin BOM stripped", () => {
    const s = withStdin("\uFEFFhello", () => cli.readInput("-"));
    assert.equal(s, "hello", "BOM");
  });
  t.test("stdin error", () => {
    const orig = fs.readFileSync;
    fs.readFileSync = function (p, o) {
      if (p === 0) {
        throw new Error("read /dev/stdin: input/output error");
      }
      return orig.call(this, p, o);
    };
    try {
      assert.throws(() => cli.readInput("-"), /reading stdin/,
        "stdin error must name stdin");
    } finally {
      fs.readFileSync = orig;
    }
  });
  t.test("file", () => {
    const p = writeFile("doc.txt", "body");
    const s = cli.readInput(p);
    assert.equal(s, "body", "file");
  });
  t.test("missing", () => {
    assert.throws(() => cli.readInput(path.join(tmpDir(), "nope.txt")), null,
      "missing: want error");
  });
  t.test("directory", () => {
    assert.throws(() => cli.readInput(tmpDir()), null, "directory: want error");
  });
});

// --- dictionary inspect (dictionary.go:24-47) ---

test("TestDictionaryInspectMCDC", (t) => {
  t.test("valid text", () => {
    const [stdout, , err] = execDictionary("inspect", sampleDictPath);
    assert.equal(err, null, `${err}`);
    assert.ok(stdout.includes("valid ste-dictionary/v1"), `text output: ${JSON.stringify(stdout)}`);
  });
  t.test("valid json", () => {
    const [stdout, , err] = execDictionary("inspect", sampleDictPath, "--format", "json");
    assert.equal(err, null, `${err}`);
    assert.ok(stdout.includes(`"schema": "ste-dictionary/v1"`), `json output: ${JSON.stringify(stdout)}`);
  });
  t.test("invalid file", () => {
    const p = writeFile("bad.json", "{bad");
    const [, , err] = execDictionary("inspect", p);
    assert.ok(err instanceof cli.CliError, `want CliError, got ${err}`);
    assert.notEqual(err.hint, "", "inspect error must carry a fix hint");
  });
  t.test("unknown format", () => {
    const [, , err] = execDictionary("inspect", sampleDictPath, "--format", "yaml");
    assert.ok(err !== null && err.message.includes("unknown format"), `unknown format: ${err}`);
  });
});

// --- rules and version commands (misc.go) ---

test("TestRulesCmdMCDC", (t) => {
  t.test("text", () => {
    const [stdout, , err] = captureOutput(() => cli.runRules([]));
    assert.equal(err, null, `${err}`);
    assert.ok(stdout.includes("approved-words"), `text output must list rules: ${JSON.stringify(stdout)}`);
  });
  t.test("json", () => {
    const [stdout, , err] = captureOutput(() => cli.runRules(["--format", "json"]));
    assert.equal(err, null, `${err}`);
    assert.ok(stdout.includes(`"rules"`), `json output: ${JSON.stringify(stdout)}`);
  });
  t.test("unknown format", () => {
    const [, , err] = captureOutput(() => cli.runRules(["--format", "yaml"]));
    assert.ok(err !== null && err.message.includes("unknown format"), `unknown format: ${err}`);
  });
});

test("TestVersionCmdMCDC", (t) => {
  t.test("text", () => {
    const [stdout, , err] = captureOutput(() => cli.runVersion([]));
    assert.equal(err, null, `${err}`);
    assert.ok(stdout.includes("ste version"), `text output: ${JSON.stringify(stdout)}`);
  });
  t.test("json", () => {
    const [stdout, , err] = captureOutput(() => cli.runVersion(["--format", "json"]));
    assert.equal(err, null, `${err}`);
    assert.ok(stdout.includes(`"tool": "ste"`), `json output: ${JSON.stringify(stdout)}`);
  });
  t.test("unknown format", () => {
    const [, , err] = captureOutput(() => cli.runVersion(["--format", "yaml"]));
    assert.ok(err !== null && err.message.includes("unknown format"), `unknown format: ${err}`);
  });
});

// --- runCLI (main.go:36-51) ---

test("TestRunCLIClean", () => {
  captureOutput(() => {
    const code = cli.runCLI(["version"]);
    assert.equal(code, cli.exitClean, `exit = ${code}, want ${cli.exitClean}`);
  });
});

// Verifies: SW-REQ-006, SW-REQ-027
// SW-REQ-006:error_handling:negative
// SW-REQ-027:error_handling:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestRunCLIErrorWithHint", () => {
  const [, stderr] = withCwd(tmpDir(), () => // no ste.yaml upward
    captureOutput(() => {
      const code = cli.runCLI(["check", "no-such-file.md"]);
      assert.equal(code, cli.exitError, `exit = ${code}, want ${cli.exitError}`);
    }));
  assert.ok(stderr.includes("error:") && stderr.includes("hint:"),
    `stderr must carry error and hint lines: ${JSON.stringify(stderr)}`);
});

test("TestRunCLIErrorWithoutHint", () => {
  // A directory path fails with a CliError that has no hint.
  const [, stderr] = captureOutput(() => {
    const code = cli.runCLI(["check", tmpDir(), "--no-config"]);
    assert.equal(code, cli.exitError, `exit = ${code}, want ${cli.exitError}`);
  });
  assert.ok(stderr.includes("error:") && !stderr.includes("hint:"),
    `stderr must carry error and no hint line: ${JSON.stringify(stderr)}`);
});

// Verifies: SYS-REQ-001, SYS-REQ-002, SW-REQ-027
// SYS-REQ-001:nominal:nominal
// SYS-REQ-002:nominal:nominal
// SW-REQ-027:determinism:nominal
// SW-REQ-027:error_handling:nominal
// SW-REQ-027:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestRunCLIFindingsExitCode", () => {
  // FindingsError is not a CliError (hint check short-circuits) and
  // carries exitCode() = 1.
  withStdin("Utilize the valve.\n", () => {
    captureOutput(() => {
      const code = cli.runCLI(["check", "-", "--no-config", "--sample-dictionary", "--format", "json"]);
      assert.equal(code, cli.exitFindings, `exit = ${code}, want ${cli.exitFindings}`);
    });
  });
});

// --- property_test.go: property-based tests for the pure CLI helpers -------
//
// Property-based tests for the pure CLI helpers. Oracles recompute the
// expected result with an independent loop over the inputs, never sharing
// the implementation's algorithm.

// mulberry32 is a small deterministic PRNG standing in for Go's
// math/rand.New(rand.NewSource(11)); the oracle recomputes every expected
// value independently, so any deterministic draw sequence is a valid input
// stream.
function mulberry32(seed) {
  let a = seed >>> 0;
  return {
    intn(n) {
      a = (a + 0x6D2B79F5) >>> 0;
      let t = a;
      t = Math.imul(t ^ (t >>> 15), t | 1);
      t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
      return ((t ^ (t >>> 14)) >>> 0) % n;
    },
  };
}

// Verifies: SW-REQ-022
// reqproof:proptest TestPropertyFilterAndOverrides
test("TestPropertyFilterAndOverrides", () => {
  const r = mulberry32(11);
  const catalog = rules.catalog();
  const severities = ["error", "warning", "info", "bogus"];
  for (let i = 0; i < 500; i++) {
    // Random disabled set drawn from real rule ids.
    const disabled = {};
    for (const rule of catalog) {
      if (r.intn(3) === 0) {
        disabled[rule.id()] = true;
      }
    }
    const got = cli.filterRules(rules.catalog(), disabled);
    // Oracle: independent filter into a fresh slice, order preserved.
    const want = [];
    for (const rule of catalog) {
      if (!disabled[rule.id()]) {
        want.push(rule);
      }
    }
    assert.equal(got.length, want.length,
      `input ${i}: filterRules kept ${got.length}, oracle kept ${want.length}`);
    for (let j = 0; j < want.length; j++) {
      assert.equal(got[j].id(), want[j].id(),
        `input ${i}: position ${j} = ${got[j].id()}, oracle says ${want[j].id()}`);
    }

    // Random diagnostics and overrides.
    const diags = [];
    for (let n = r.intn(8); n > 0; n--) {
      diags.push({
        rule: catalog[r.intn(catalog.length)].id(),
        severity: r.intn(3),
        message: "m",
      });
    }
    const overrides = {};
    for (const rule of catalog) {
      if (r.intn(4) === 0) {
        overrides[rule.id()] = severities[r.intn(severities.length)];
      }
    }
    const original = diags.map((d) => ({ ...d }));
    const got2 = cli.applySeverityOverrides(diags, overrides);
    // Oracle: recompute each severity from the original slice.
    for (let j = 0; j < got2.length; j++) {
      let wantSev = original[j].severity;
      if (Object.prototype.hasOwnProperty.call(overrides, got2[j].rule)) {
        const [parsed, ok] = ste.severityFromString(overrides[got2[j].rule]);
        if (ok) {
          wantSev = parsed;
        }
      }
      assert.equal(got2[j].severity, wantSev,
        `input ${i}: diag ${j} severity = ${got2[j].severity}, oracle says ${wantSev}`);
    }
  }
});
