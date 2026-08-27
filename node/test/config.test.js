// Node.js port of internal/config/config_test.go.
// Mirror: MIR-4 target. Witness cells mirror the Go source suite.
//
// Verifies: SW-REQ-022, SW-REQ-023, SW-REQ-024
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("fs");
const os = require("os");
const path = require("path");
const { ConfigFile, load, discover, defaultOptions } = require("../src/config.js");
const { sample } = require("../src/dictionary.js");

// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
function writeTemp(name, content) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ste-config-"));
  const p = path.join(dir, name);
  fs.writeFileSync(p, content);
  return p;
}

function tempDir() {
  return fs.mkdtempSync(path.join(os.tmpdir(), "ste-config-"));
}

// Verifies: SW-REQ-022, SYS-REQ-008
// MCDC SW-REQ-022: config_error_names_file=F, config_error_names_key=F, config_error_returned=F, config_malformed=F => TRUE [no-action: the successful load proves no error was returned]
// MCDC SYS-REQ-008: config_applied_to_run=T, config_file_present=T => TRUE
//mcdc:ignore:defensive SYS-REQ-008: config_applied_to_run=F, config_file_present=T => FALSE -- the Apply assertions below fail if a present config is not applied [reviewed: REVIEW-36]
// SW-REQ-022:determinism:nominal
// SW-REQ-022:error_handling:nominal
// SW-REQ-022:malformed_input:nominal
// SW-REQ-022:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("load valid", () => {
  const p = writeTemp("ste.yaml", `
limits:
  instruction_words: 18
technical_names: [ReqProof, SARIF]
units: [mm, kg]
punctuation_allowed: [".", ","]
rules:
  disable: [passive-voice]
  severity:
    noun-cluster: info
`);
  const f = load(p);
  const opts = defaultOptions();
  const [disabled, sev] = f.apply(opts);
  assert.equal(opts.instructionWords, 18, `instruction_words = ${opts.instructionWords}`);
  assert.ok(disabled["passive-voice"], "passive-voice must be disabled");
  assert.equal(sev["noun-cluster"], "info", "severity override missing");
  assert.equal(opts.allowedPunctuation.length, 2, `punctuation = ${opts.allowedPunctuation}`);
});

// Verifies: SW-REQ-022
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=F, config_error_names_key=F, config_error_returned=F, config_malformed=T => FALSE -- this test fails if broken YAML ever loads without an error [reviewed: REVIEW-88]
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=F, config_error_names_key=T, config_error_returned=T, config_malformed=T => FALSE -- the file-name assertion fails if a malformed-config error ever omits the path [reviewed: REVIEW-88]
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=T, config_error_names_key=F, config_error_returned=T, config_malformed=T => FALSE -- raw YAML syntax errors name the file but have no single offending key; key naming is witnessed by TestLoadBadSeverity [reviewed: REVIEW-88]
//mcdc:ignore:defensive SW-REQ-022: config_error_names_file=T, config_error_names_key=T, config_error_returned=F, config_malformed=T => FALSE -- this test fails if broken YAML ever loads without an error [reviewed: REVIEW-88]
// SW-REQ-022:malformed_input:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("load malformed", () => {
  const p = writeTemp("ste.yaml", "limits: [broken");
  assert.throws(() => load(p), new RegExp(p.replace(/[.*+?^${}()|[\]\\]/g, "\\$&")), "error must name the file");
});

// Verifies: SW-REQ-022
// MCDC SW-REQ-022: config_error_names_file=T, config_error_names_key=T, config_error_returned=T, config_malformed=T => TRUE
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("load bad severity", () => {
  const p = writeTemp("ste.yaml", "rules:\n  severity:\n    noun-cluster: fatal\n");
  assert.throws(() => load(p), /severity/, "error must name the key");
});

// SW-REQ-024:error_handling:nominal
// SW-REQ-024:malformed_input:nominal
test("discover", () => {
  const root = tempDir();
  const nested = path.join(root, "a", "b");
  fs.mkdirSync(nested, { recursive: true });
  assert.equal(discover(nested), "", "want empty when no ste.yaml exists");
  fs.writeFileSync(path.join(root, "ste.yaml"), "");
  assert.equal(discover(nested), path.join(root, "ste.yaml"));
});

// Verifies: SW-REQ-023
// MCDC SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=T => TRUE
// MCDC SW-REQ-023: case_insensitive_dedupe=F, technical_name_declared=F, technical_names_become_approved_nouns=F, technical_names_exempt_from_ing_rule=F, word_treated_as_approved=F => TRUE [no-action: the frobnicate assertion proves an undeclared word stays unapproved]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=F, technical_name_declared=T, technical_names_become_approved_nouns=F, technical_names_exempt_from_ing_rule=F, word_treated_as_approved=F => FALSE -- the Approved assertions fail if a declared technical name is ever rejected [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=F, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=T => FALSE -- the Len assertion fails if ReqProof and reqproof ever stop deduping case-insensitively [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=F, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=T => FALSE -- the TechnicalName flag assertion fails if technical names ever stop becoming approved noun entries [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=F, word_treated_as_approved=T => FALSE -- the ing-rule exemption is witnessed by internal/rules TestIngFormEdges; no config test drives it [reviewed: REVIEW-89]
//mcdc:ignore:defensive SW-REQ-023: case_insensitive_dedupe=T, technical_name_declared=T, technical_names_become_approved_nouns=T, technical_names_exempt_from_ing_rule=T, word_treated_as_approved=F => FALSE -- the Approved assertions fail if a declared technical name is ever not treated as approved [reviewed: REVIEW-89]
// SW-REQ-023:boundary:nominal
// SW-REQ-023:malformed_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("technical names merge", () => {
  const d = sample();
  const before = d.len();
  d.addTechnicalNames(["ReqProof", "reqproof", "SARIF"]);
  assert.equal(d.len(), before + 2, `Len = ${d.len()}, want ${before + 2} (case-insensitive dedupe)`);
  assert.ok(d.approved("reqproof"), "technical name must be approved");
  const [e] = d.lookup("ReqProof");
  assert.ok(e.technical_name, "entry must carry the technical-name flag");
  assert.ok(!d.approved("frobnicate"), "undeclared word must not become approved");
});

// Verifies: SW-REQ-022
// Hazard: hostile config values (negative limits) must not apply.
// SW-REQ-022:boundary:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("negative limits ignored", () => {
  const p = writeTemp("ste.yaml", "limits:\n  instruction_words: -5\n  noun_cluster_words: 0\n");
  const f = load(p);
  const opts = defaultOptions();
  f.apply(opts);
  assert.ok(opts.instructionWords === 20 && opts.nounClusterWords === 3,
    `negative limits applied: ${JSON.stringify(opts)}`);
});

// Verifies: SW-REQ-024, SYS-REQ-010
// MCDC SW-REQ-024: config_discovery_deterministic=F, config_flag_given=F, config_found_upward=F, config_loading_disabled=F, no_config_flag_given=F => TRUE [no-action: two identical flag-free discovery runs agree, so no flag override was in play]
// MCDC SYS-REQ-010: config_discovery_deterministic=T => TRUE
//mcdc:ignore:defensive SW-REQ-024: config_discovery_deterministic=F => FALSE -- this test fails if two identical discovery runs ever disagree [reviewed: REVIEW-61]
//mcdc:ignore:defensive SYS-REQ-010: config_discovery_deterministic=F => FALSE -- this test fails if two identical discovery runs ever disagree [reviewed: REVIEW-38]
// SW-REQ-024:determinism:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("discover deterministic", () => {
  const root = tempDir();
  const nested = path.join(root, "a", "b");
  fs.mkdirSync(nested, { recursive: true });
  const cfg = path.join(root, "ste.yaml");
  fs.writeFileSync(cfg, "limits:\n  instruction_words: 18\n");
  const first = discover(nested);
  const second = discover(nested);
  assert.ok(first === cfg && second === cfg, `discovery not deterministic or wrong: ${first} ${second}`);
  const opts1 = defaultOptions();
  const opts2 = defaultOptions();
  const f1 = load(first);
  const f2 = load(second);
  f1.apply(opts1);
  f2.apply(opts2);
  assert.deepEqual(opts1, opts2, "identical configs applied differently");
});

// Verifies: SYS-REQ-008
// MCDC SYS-REQ-008: config_applied_to_run=F, config_file_present=F => TRUE [no-action: the DeepEqual assertion proves no config was applied]
// SW-REQ-024:empty_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("empty file leaves defaults", () => {
  const opts = defaultOptions();
  new ConfigFile().apply(opts);
  assert.deepEqual(opts, defaultOptions(), "empty config changed defaults");
});

// Edge vectors for code-level MC/DC: missing file error and every positive
// limit branch in Apply.
// SW-REQ-022:error_handling:negative
// SW-REQ-022:nil_safety:negative
test("load missing file", () => {
  const p = path.join(tempDir(), "nope.yaml");
  assert.throws(() => load(p), undefined, "want error for a missing file");
});

test("apply all limits", () => {
  const p = writeTemp("ste.yaml", `
limits:
  instruction_words: 21
  descriptive_words: 26
  noun_cluster_words: 4
  paragraph_sentences: 7
`);
  const f = load(p);
  const opts = defaultOptions();
  f.apply(opts);
  assert.ok(
    opts.instructionWords === 21 && opts.descriptiveWords === 26 &&
    opts.nounClusterWords === 4 && opts.paragraphSentences === 7,
    `limits not applied: ${JSON.stringify(opts)}`,
  );
});

// SW-REQ-023:malformed_input:negative
test("load malformed technical names", () => {
  const p = writeTemp("ste.yaml", "technical_names:\n  name: Widgetron\n");
  assert.throws(() => load(p), undefined, "non-string technical name must be rejected");
});
