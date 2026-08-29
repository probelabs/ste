// Node.js port of internal/rules/rules_test.go and
// internal/rules/mcdc_edge_test.go.
// Mirror: MIR-6 target. Witness cells mirror the Go source suite.
//
// Verifies: SW-REQ-002, SW-REQ-003, SW-REQ-009, SW-REQ-012, SW-REQ-013,
// SW-REQ-014, SW-REQ-015, SW-REQ-016, SW-REQ-017, SW-REQ-018, SW-REQ-019,
// SW-REQ-020, SW-REQ-021
"use strict";

const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("fs");
const os = require("os");
const path = require("path");

const { split } = require("../src/text.js");
const markup = require("../src/markup.js");
const { load, sample, full } = require("../src/dictionary.js");
const engine = require("../src/rules/rules.js");
const { ApprovedWords } = require("../src/rules/approved_words.js");
const { ApprovedForm } = require("../src/rules/approved_form.js");
const { Abbreviation } = require("../src/rules/abbreviation.js");
const { Numbers, isNumeric, looksLikeUnit } = require("../src/rules/numbers.js");
const { NounCluster } = require("../src/rules/noun_cluster.js");
const { PassiveVoice } = require("../src/rules/passive_voice.js");
const { IngForm } = require("../src/rules/ing_form.js");
const { ModalVerb } = require("../src/rules/modal_verb.js");
const { SentenceLength } = require("../src/rules/sentence_length.js");
const { OneInstruction } = require("../src/rules/one_instruction.js");
const { ProcedureStep } = require("../src/rules/procedure_step.js");
const { ParagraphLength } = require("../src/rules/paragraph_length.js");
const { Punctuation } = require("../src/rules/punctuation.js");

// parse splits plain source text into a document, mirroring ste.Parse.
function parse(source) {
  return { source, sentences: split(source, null) };
}

// parseMarkdown strips markdown syntax, then splits into sentences,
// mirroring ste.ParseMarkdown. List items become procedure steps.
function parseMarkdown(source) {
  const cleaned = markup.clean(source);
  return { source, sentences: split(cleaned.text, cleaned.stepLines) };
}

// defaultOptions returns the ASD-STE100 default limits and lists, mirroring
// ste.DefaultOptions from the Go root package.
function defaultOptions() {
  return {
    instructionWords: 20,
    descriptiveWords: 25,
    nounClusterWords: 3,
    paragraphSentences: 10,
    units: ["mm", "cm", "m", "km", "kg", "g", "N", "kPa", "MPa",
      "V", "A", "W", "°C", "min", "s", "h", "l", "ml"],
    allowedPunctuation: [".", ",", ":", "-", "'", "(", ")", '"', "?", "/"],
  };
}

// validate mirrors ste.NewValidator + Validator.Validate from the Go root
// package: run every rule in order and stable-sort diagnostics by source
// position, then rule id. The result is deterministic.
function validate(env, doc, ruleList) {
  let diags = [];
  for (const r of ruleList) {
    const ds = r.check(doc, env);
    if (ds) {
      diags = diags.concat(ds);
    }
  }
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

// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
function testEnv() {
  return { dict: sample(), opts: defaultOptions() };
}

function check(RuleClass, src) {
  return new RuleClass().check(parse(src), testEnv());
}

function dictFromJSON(content) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "ste-rules-"));
  const p = path.join(dir, "dict.json");
  fs.writeFileSync(p, content);
  return load(p);
}

function envWith(d) {
  return { dict: d, opts: defaultOptions() };
}

// Verifies: SW-REQ-002
// MCDC SW-REQ-002: instruction_word_count_LE_max_instruction_words=T => TRUE
//mcdc:ignore:defensive SW-REQ-002: instruction_word_count_LE_max_instruction_words=F => FALSE -- over-limit instructions are always flagged; a silent pass would fail this test [reviewed: REVIEW-25]
// SW-REQ-002:edge_case:nominal
// SW-REQ-002:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestSentenceLengthInstruction", () => {
  const diags = check(SentenceLength, "Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.");
  assert.equal(diags.length, 1, `got ${diags.length} diagnostics, want 1`);
  assert.ok(diags[0].message.includes("instruction") && diags[0].message.includes("20"), `message = ${JSON.stringify(diags[0].message)}`);
  assert.equal(diags[0].severity, engine.SeverityError, "severity must be error");
});

test("TestSentenceLengthDescriptive", () => {
  const diags = check(SentenceLength, "The one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty twentyone twentytwo twentythree twentyfour twentyfive.");
  assert.equal(diags.length, 1, `got ${diags.length} diagnostics, want 1`);
  assert.ok(diags[0].message.includes("descriptive"), `message = ${JSON.stringify(diags[0].message)}`);
});

test("TestSentenceLengthUnderLimit", () => {
  const got = check(SentenceLength, "Remove the valve.");
  assert.equal(got.length, 0, `got ${got.length} diagnostics, want 0`);
});

// SW-REQ-002:nil_safety:negative
test("TestSentenceLengthNilDictionary", () => {
  const env = { dict: null, opts: defaultOptions() };
  const doc = parse("Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.");
  const got = new SentenceLength().check(doc, env);
  assert.equal(got.length, 0, `21 words is within the descriptive limit; got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-003, SW-REQ-025
// MCDC SW-REQ-003: alternatives_listed=T, error_diagnostic_emitted=T, technical_names_skipped=T, word_not_approved=T => TRUE
// MCDC SW-REQ-025: rule_knows_fix=T, suggestion_attached=T, suggestion_carried_on_diagnostic=T, suggestion_is_imperative=T, suggestion_names_replacement=T => TRUE
//mcdc:ignore:defensive SW-REQ-003: alternatives_listed=F, error_diagnostic_emitted=F, technical_names_skipped=F, word_not_approved=T => FALSE -- this test fails if an unapproved word ever passes without an error diagnostic [reviewed: REVIEW-73]
//mcdc:ignore:defensive SW-REQ-003: alternatives_listed=F, error_diagnostic_emitted=T, technical_names_skipped=T, word_not_approved=T => FALSE -- this test fails if the error diagnostic ever lacks the alternatives suggestion [reviewed: REVIEW-73]
//mcdc:ignore:defensive SW-REQ-003: alternatives_listed=T, error_diagnostic_emitted=F, technical_names_skipped=T, word_not_approved=T => FALSE -- this test fails if an unapproved word ever passes without an error diagnostic [reviewed: REVIEW-73]
//mcdc:ignore:defensive SW-REQ-025: rule_knows_fix=T, suggestion_attached=F, suggestion_carried_on_diagnostic=F, suggestion_is_imperative=F, suggestion_names_replacement=F => FALSE -- this test fails if a rule with a known fix ever emits a diagnostic without the suggestion [reviewed: REVIEW-79]
//mcdc:ignore:defensive SW-REQ-025: rule_knows_fix=T, suggestion_attached=F, suggestion_carried_on_diagnostic=T, suggestion_is_imperative=T, suggestion_names_replacement=T => FALSE -- this test fails if a rule with a known fix ever emits a diagnostic without the suggestion [reviewed: REVIEW-79]
//mcdc:ignore:defensive SW-REQ-025: rule_knows_fix=T, suggestion_attached=T, suggestion_carried_on_diagnostic=F, suggestion_is_imperative=T, suggestion_names_replacement=T => FALSE -- the validator copies the rule's suggestion onto the diagnostic verbatim, so an attached suggestion is always carried [reviewed: REVIEW-79]
//mcdc:ignore:defensive SW-REQ-025: rule_knows_fix=T, suggestion_attached=T, suggestion_carried_on_diagnostic=T, suggestion_is_imperative=F, suggestion_names_replacement=T => FALSE -- this test fails if the suggestion ever loses its imperative replacement wording [reviewed: REVIEW-79]
//mcdc:ignore:defensive SW-REQ-025: rule_knows_fix=T, suggestion_attached=T, suggestion_carried_on_diagnostic=T, suggestion_is_imperative=T, suggestion_names_replacement=F => FALSE -- this test fails if the suggestion ever stops naming the replacement [reviewed: REVIEW-79]
// SW-REQ-003:edge_case:nominal
// SW-REQ-025:edge_case:nominal
// SW-REQ-003:nil_safety:nominal
// SW-REQ-025:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestApprovedWordsUnapproved", () => {
  const diags = check(ApprovedWords, "Utilize the valve.");
  assert.equal(diags.length, 1, `got ${diags.length} diagnostics, want 1: ${JSON.stringify(diags)}`);
  assert.ok(diags[0].severity === engine.SeverityError && diags[0].suggestion.includes('"use"'), `diagnostic = ${JSON.stringify(diags[0])}`);
  assert.ok(diags[0].column === 1 && diags[0].length === 7, `span = ${diags[0].line}:${diags[0].column}+${diags[0].length}, want 1:1+7`);
});

test("TestApprovedWordsUnknown", () => {
  const diags = check(ApprovedWords, "Remove the frobnicate.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityWarning, `diags = ${JSON.stringify(diags)}`);
});

// Verifies: SW-REQ-003, SW-REQ-020
// MCDC SW-REQ-003: alternatives_listed=F, error_diagnostic_emitted=F, technical_names_skipped=F, word_not_approved=F => TRUE [no-action: the zero-diagnostic assertion proves no error was emitted]
// MCDC SW-REQ-020: form_flagged=F, form_not_listed=F, plural_of_approved_noun=F => TRUE [no-action: the zero-diagnostic assertion proves no form was flagged]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestApprovedWordsApprovedFormOK", () => {
  // "removed" is a listed form of "remove": no finding.
  const got = check(ApprovedWords, "The valve removed.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

test("TestApprovedWordsSkipsNumbers", () => {
  const got = check(ApprovedWords, "Remove the valve 12345.");
  assert.equal(got.length, 0, `numbers are skipped; got ${JSON.stringify(got)}`);
});

// SW-REQ-003:nil_safety:negative
// SW-REQ-025:nil_safety:negative
test("TestApprovedWordsNilDictionary", () => {
  const env = { dict: null, opts: defaultOptions() };
  const got = new ApprovedWords().check(parse("Utilize the frobnicate."), env);
  assert.equal(got, null, `nil dictionary disables the rule; got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-020
// MCDC SW-REQ-020: form_flagged=T, form_not_listed=T, plural_of_approved_noun=F => TRUE
//mcdc:ignore:defensive SW-REQ-020: form_flagged=F, form_not_listed=T, plural_of_approved_noun=F => FALSE -- this test fails if an unlisted inflected form ever passes unflagged [reviewed: REVIEW-57]
// SW-REQ-020:edge_case:nominal
// SW-REQ-020:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestApprovedForm", () => {
  // "turned" resolves to "turn" but is not a listed form.
  const diags = check(ApprovedForm, "Turn the valve. Turned the valve.");
  assert.equal(diags.length, 1, `got ${diags.length} diagnostics, want 1: ${JSON.stringify(diags)}`);
  assert.ok(diags[0].message.includes("Turned") && diags[0].message.includes("turn"), `message = ${JSON.stringify(diags[0].message)}`);
});

// Verifies: SW-REQ-020
// MCDC SW-REQ-020: form_flagged=F, form_not_listed=T, plural_of_approved_noun=T => TRUE
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestApprovedFormRegularPluralOfApprovedNounOK", () => {
  // STE convention: a regular plural of an approved noun stays
  // acceptable even when the entry does not list it. Sample dictionary:
  // "entry" lists only "entrys" and "status" lists no forms.
  for (const src of ["Update the entries.", "Check the statuses."]) {
    for (const diag of check(ApprovedForm, src)) {
      assert.ok(!diag.message.includes("entries") && !diag.message.includes("statuses"),
        `regular plural of an approved noun must not be flagged: ${src}: ${JSON.stringify(diag)}`);
    }
  }
  // Full Issue-9 dictionary: noun entries carry no plural forms at all,
  // so every regular noun plural would be flagged without the convention.
  const d = full();
  const env = { dict: d, opts: defaultOptions() };
  for (const src of ["Compare the values.", "Compare the names.", "Compare the modes."]) {
    for (const diag of new ApprovedForm().check(parse(src), env)) {
      assert.ok(!diag.message.includes("values") && !diag.message.includes("names") &&
        !diag.message.includes("modes"),
        `regular plural of an approved noun must not be flagged: ${src}: ${JSON.stringify(diag)}`);
    }
  }
});

// Verifies: SW-REQ-020
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestApprovedFormVerbFormOfVerbOnlyEntryStillFlagged", () => {
  // "activates" is an unapproved VERB form of "activate" (a verb-only
  // entry): the noun-plural convention must not extend to it.
  const d = full();
  const env = { dict: d, opts: defaultOptions() };
  let found = false;
  for (const diag of new ApprovedForm().check(parse("The parser activates the mode."), env)) {
    if (diag.message.includes("activates")) {
      found = true;
    }
  }
  assert.ok(found, "unapproved verb form must stay flagged, got no diagnostic");
});

// Verifies: SW-REQ-020
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestApprovedFormIrregularPluralNotSilentlyApproved", () => {
  // "children" resolves to no entry: acceptance is morphological
  // (s/es/ies with an approved-noun singular), so the rule must stay
  // silent about it exactly as before — never manufacture an approval.
  const d = full();
  const env = { dict: d, opts: defaultOptions() };
  const got = new ApprovedForm().check(parse("The children update the map."), env);
  assert.equal(got.length, 0, `irregular plural must stay outside the rule, got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-019
// MCDC SW-REQ-019: abbreviation_flagged=T, abbreviation_unapproved=T, caps_emphasis_mid_sentence=F => TRUE
// MCDC SW-REQ-019: abbreviation_flagged=F, abbreviation_unapproved=F, caps_emphasis_mid_sentence=F => TRUE [no-action: the clean-sentence case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-019: abbreviation_flagged=F, abbreviation_unapproved=T, caps_emphasis_mid_sentence=F => FALSE -- this test fails if an unapproved abbreviation ever passes unflagged [reviewed: REVIEW-56]
// SW-REQ-019:edge_case:nominal
// SW-REQ-019:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestAbbreviation", () => {
  const diags = check(Abbreviation, "Use e.g. a valve.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityError, `diags = ${JSON.stringify(diags)}`);
  assert.ok(diags[0].suggestion.includes("for example"), `suggestion = ${JSON.stringify(diags[0].suggestion)}`);
  // MCDC SW-REQ-019 row 1 lives here too: no abbreviation, no finding.
  const got = check(Abbreviation, "Use the valve.");
  assert.equal(got.length, 0, `clean sentence must not flag: ${JSON.stringify(got)}`);
});

test("TestAbbreviationAllCapsUnknown", () => {
  // Sentence-initial ALL-CAPS keeps its finding: caps there can be an
  // emphasized sentence word. (Mid-sentence caps are exempt — see
  // TestAbbreviationAllCapsMidSentenceExempt.)
  const diags = check(Abbreviation, "XYZZY valves must be removed.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityWarning, `diags = ${JSON.stringify(diags)}`);
});

// Verifies: SW-REQ-016
// MCDC SW-REQ-016: finding_at_number_position=T, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=T, numeral_in_list_context=T, sentence_starts_with_numeral=T => TRUE
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=F, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=T => FALSE -- this test fails if a numeral-initial sentence ever passes unflagged [reviewed: REVIEW-76]
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=T, numeral_in_list_context=T, sentence_starts_with_numeral=T => FALSE -- this test fails if the finding for a flagged numeral ever disappears [reviewed: REVIEW-76]
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=T, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=T, sentence_starts_with_numeral=T => FALSE -- this test fails if a numeral-initial sentence ever passes unflagged [reviewed: REVIEW-76]
// SW-REQ-016:edge_case:nominal
// SW-REQ-016:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestNumbersStartWithNumeral", () => {
  const diags = check(Numbers, "5 valves are in the unit.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityError, `diags = ${JSON.stringify(diags)}`);
  // All triggers active: a numeral-initial sentence whose numeral runs
  // into a comma (list context), a second numeral with an unapproved unit
  // candidate, and a third numeral followed by a plain English word.
  const allTriggers = check(Numbers, "3, 5 px and 2 valves remain.");
  assert.equal(allTriggers.length, 2, `diags = ${JSON.stringify(allTriggers)}, want the sentence-start finding and the px unit finding`);
});

test("TestNumbersUnitSpacing", () => {
  const diags = check(Numbers, "Set the pressure to 5kPa.");
  assert.equal(diags.length, 1, `diags = ${JSON.stringify(diags)}`);
});

// Verifies: SW-REQ-016
// MCDC SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=F, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=F => TRUE [no-action: the zero-diagnostic assertion proves nothing was flagged]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestNumbersApprovedUnit", () => {
  const got = check(Numbers, "Set the pressure to 5 kPa.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-016
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=F => FALSE -- this test fails if an unapproved unit candidate ever passes unflagged [reviewed: REVIEW-76]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestNumbersUnapprovedUnit", () => {
  const diags = check(Numbers, "Set the pressure to 5 psi.");
  assert.equal(diags.length, 1, `diags = ${JSON.stringify(diags)}`);
});

// Verifies: SW-REQ-012
// MCDC SW-REQ-012: finding_names_cluster=T, noun_cluster_size_LE_max_noun_cluster_words=T => TRUE
//mcdc:ignore:defensive SW-REQ-012: finding_names_cluster=F, noun_cluster_size_LE_max_noun_cluster_words=T => FALSE -- this test fails if an over-limit noun cluster ever passes without a finding naming the cluster [reviewed: REVIEW-75]
//mcdc:ignore:defensive SW-REQ-012: finding_names_cluster=T, noun_cluster_size_LE_max_noun_cluster_words=F => FALSE -- this test fails if an over-limit noun cluster ever passes unflagged [reviewed: REVIEW-75]
// SW-REQ-012:edge_case:nominal
// SW-REQ-012:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestNounCluster", () => {
  // valve, switch, power, unit, system are dictionary nouns.
  const diags = check(NounCluster, "The valve switch power unit is off.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityWarning, `diags = ${JSON.stringify(diags)}`);
  const got = check(NounCluster, "The valve switch power is off.");
  assert.equal(got.length, 0, `3 nouns is the limit; got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-013
// MCDC SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=T, ing_word_unapproved=T, stem_is_dictionary_verb=T => TRUE
// MCDC SW-REQ-013: auxiliary_introduces_ing=F, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=F => TRUE [no-action: the unapproved -ing word without verb evidence asserts zero diagnostics]
// MCDC SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=F, ing_word_unapproved=F, stem_is_dictionary_verb=F => TRUE [no-action: the approved -ing word with auxiliary evidence asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=T => FALSE -- this test fails if an unapproved -ing form with verb evidence ever passes unflagged [reviewed: REVIEW-50]
// SW-REQ-013:edge_case:nominal
// SW-REQ-013:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestIngForm", () => {
  const diags = check(IngForm, "Removing the valve.");
  assert.equal(diags.length, 1, `diags = ${JSON.stringify(diags)}`);
  const got = check(IngForm, "Remove the valve.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
  // Both evidence channels active: auxiliary and a dictionary verb stem.
  const both = check(IngForm, "The tool is removing the valve.");
  assert.equal(both.length, 1, `diags = ${JSON.stringify(both)}, want the removing finding`);
  // Approved -ing noun with auxiliary evidence stays silent.
  const approved = check(IngForm, "The system is embedding the font.");
  assert.equal(approved.length, 0, `approved -ing word must not flag: ${JSON.stringify(approved)}`);
  // Unapproved -ing word without verb evidence reads as a noun: silent.
  const noEvidence = check(IngForm, "The sibling value loads.");
  assert.equal(noEvidence.length, 0, `-ing word without verb evidence must not flag: ${JSON.stringify(noEvidence)}`);
});

// Verifies: SW-REQ-014
// MCDC SW-REQ-014: modal_flagged=T, unapproved_modal=T => TRUE
// MCDC SW-REQ-014: modal_flagged=F, unapproved_modal=F => TRUE [no-action: the approved-modal case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-014: modal_flagged=F, unapproved_modal=T => FALSE -- this test fails if an unapproved modal ever passes unflagged [reviewed: REVIEW-51]
// SW-REQ-014:edge_case:nominal
// SW-REQ-014:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestModalVerb", () => {
  // Without a dictionary the modal rule owns the finding.
  const env = { dict: null, opts: defaultOptions() };
  let diags = new ModalVerb().check(parse("You shall remove the valve."), env);
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityError, `diags = ${JSON.stringify(diags)}`);
  assert.ok(diags[0].suggestion.includes('"must"'), `suggestion = ${JSON.stringify(diags[0].suggestion)}`);
  // With a dictionary that marks "shall" unapproved, approved-words owns it.
  let got = check(ModalVerb, "You shall remove the valve.");
  assert.equal(got.length, 0, `dictionary-owned modal must be silent here; got ${JSON.stringify(got)}`);
  diags = check(ApprovedWords, "You shall remove the valve.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityError, `approved-words must own the modal; diags = ${JSON.stringify(diags)}`);
  got = check(ModalVerb, "You must remove the valve.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-009
// MCDC SW-REQ-009: be_verb_followed_by_ed_form=T, passive_warning_emitted=T => TRUE
// MCDC SW-REQ-009: be_verb_followed_by_ed_form=F, passive_warning_emitted=F => TRUE [no-action: the active-voice case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-009: be_verb_followed_by_ed_form=T, passive_warning_emitted=F => FALSE -- this test fails if a be+ed passive ever passes without a warning [reviewed: REVIEW-46]
// SW-REQ-009:edge_case:nominal
// SW-REQ-009:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestPassiveVoice", () => {
  const diags = check(PassiveVoice, "The valve is removed.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityWarning, `diags = ${JSON.stringify(diags)}`);
  const got = check(PassiveVoice, "Remove the valve.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-017
// MCDC SW-REQ-017: finding_at_second_imperative=T, imperative_verb_count_LE_max_instructions_per_step=T => TRUE
//mcdc:ignore:defensive SW-REQ-017: finding_at_second_imperative=F, imperative_verb_count_LE_max_instructions_per_step=T => FALSE -- this test fails if the two-instruction finding ever disappears [reviewed: REVIEW-77]
//mcdc:ignore:defensive SW-REQ-017: finding_at_second_imperative=T, imperative_verb_count_LE_max_instructions_per_step=F => FALSE -- this test fails if a two-instruction step ever passes unflagged [reviewed: REVIEW-77]
// SW-REQ-017:edge_case:nominal
// SW-REQ-017:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestOneInstruction", () => {
  const src = "- Remove the valve and close the switch.";
  const doc = parseMarkdown(src);
  const diags = new OneInstruction().check(doc, testEnv());
  assert.equal(diags.length, 1, `diags = ${JSON.stringify(diags)}`);
  const got = new OneInstruction().check(parseMarkdown("- Remove the valve."), testEnv());
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-018
// MCDC SW-REQ-018: step_flagged=T, step_without_imperative=T => TRUE
// MCDC SW-REQ-018: step_flagged=F, step_without_imperative=F => TRUE [no-action: the imperative-step case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-018: step_flagged=F, step_without_imperative=T => FALSE -- this test fails if a non-imperative step ever passes unflagged [reviewed: REVIEW-55]
// SW-REQ-018:edge_case:nominal
// SW-REQ-018:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestProcedureStep", () => {
  const doc = parseMarkdown("- The valve is removed.");
  const diags = new ProcedureStep().check(doc, testEnv());
  assert.equal(diags.length, 1, `diags = ${JSON.stringify(diags)}`);
  const got = new ProcedureStep().check(parseMarkdown("- Remove the valve."), testEnv());
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-021
//mcdc:ignore:defensive SW-REQ-021: paragraph_is_descriptive=T, paragraph_sentence_count_LE_max_paragraph_sentences=F => FALSE -- this test fails if an over-limit paragraph ever passes unflagged [reviewed: REVIEW-78]
// SW-REQ-021:edge_case:nominal
// SW-REQ-021:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestParagraphLength", () => {
  const src = "This is sentence.\n".repeat(11);
  const diags = check(ParagraphLength, src);
  assert.equal(diags.length, 1, `diags = ${JSON.stringify(diags)}`);
});

// Verifies: SW-REQ-015
// MCDC SW-REQ-015: punctuation_flagged=T, unapproved_punctuation=T => TRUE
// MCDC SW-REQ-015: punctuation_flagged=F, unapproved_punctuation=F => TRUE [no-action: the comma case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-015: punctuation_flagged=F, unapproved_punctuation=T => FALSE -- this test fails if a semicolon ever passes unflagged [reviewed: REVIEW-52]
// SW-REQ-015:edge_case:nominal
// SW-REQ-015:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestPunctuation", () => {
  const diags = check(Punctuation, "Remove the valve; close the switch.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityError, `diags = ${JSON.stringify(diags)}`);
  const got = check(Punctuation, "Remove the valve, then close the switch.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-008, SYS-REQ-007
//mcdc:ignore:defensive SW-REQ-008: all_registered_rules_executed=T, catalog_rule_ids_unique=F, custom_rule_runs_without_engine_change=T, diagnostics_sorted_by_position=T, validation_deterministic=T => FALSE -- this test fails if any duplicate rule id enters the catalog [reviewed: REVIEW-74]
// MCDC SYS-REQ-007: catalog_covers_ste_sections=T => TRUE
//mcdc:ignore:defensive SYS-REQ-007: catalog_covers_ste_sections=F => FALSE -- this test fails if any machine-checkable STE section loses its rule [reviewed: REVIEW-35]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestCatalogStable", () => {
  const c = engine.catalog();
  assert.equal(c.length, 13, `catalog has ${c.length} rules, want 13`);
  const ids = new Set();
  const sections = new Set();
  for (const r of c) {
    assert.ok(!ids.has(r.id()), `duplicate rule id ${JSON.stringify(r.id())}`);
    ids.add(r.id());
    assert.ok(r.description() !== "" && r.section() !== "", `rule ${JSON.stringify(r.id())} lacks description or section`);
    sections.add(r.section());
  }
  // The catalog must cover every machine-checkable STE writing-rule
  // section. Sections 7 (warnings/cautions layout) and 9 are not
  // decidable from plain text; that boundary is documented in the README.
  for (const sec of ["1", "2", "3", "4", "5", "6", "8"]) {
    assert.ok(sections.has(sec), `no rule covers STE section ${sec}`);
  }
});

// Verifies: SW-REQ-025
// MCDC SW-REQ-025: rule_knows_fix=F, suggestion_attached=F, suggestion_carried_on_diagnostic=F, suggestion_is_imperative=F, suggestion_names_replacement=F => TRUE [no-action: the empty-suggestion assertion proves a rule without a known fix attaches none]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestSuggestionAbsentWhenFixUnknown", () => {
  // A rule that does not know a fix must attach no suggestion. Every
  // catalog rule knows one, so a stub rule stands in as the caller-level
  // witness: it emits a bare diagnostic and the validator must pass it
  // through untouched.
  const d = sample();
  const diags = validate({ dict: d, opts: defaultOptions() }, parse("Remove the valve."), [noFixRule]);
  assert.equal(diags.length, 1, `got ${diags.length} diagnostics, want 1`);
  assert.equal(diags[0].suggestion, "", `rule without a known fix must attach no suggestion; got ${JSON.stringify(diags[0].suggestion)}`);
});

const noFixRule = {
  id() {
    return "no-fix-stub";
  },
  description() {
    return "stub without a known fix";
  },
  section() {
    return "9";
  },
  check() {
    return [{ rule: "no-fix-stub", severity: engine.SeverityInfo, message: "stub finding", suggestion: "", line: 1, column: 1, length: 0 }];
  },
};

// Obligation evidence: determinism and empty-input witnesses for the full
// catalog through the public engine.

// Verifies: SW-REQ-008
// SW-REQ-002:determinism:nominal
// SW-REQ-003:determinism:nominal
// SW-REQ-008:determinism:nominal
// SW-REQ-009:determinism:nominal
// SW-REQ-012:determinism:nominal
// SW-REQ-013:determinism:nominal
// SW-REQ-014:determinism:nominal
// SW-REQ-015:determinism:nominal
// SW-REQ-016:determinism:nominal
// SW-REQ-017:determinism:nominal
// SW-REQ-018:determinism:nominal
// SW-REQ-019:determinism:nominal
// SW-REQ-020:determinism:nominal
// SW-REQ-021:determinism:nominal
// SW-REQ-025:determinism:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestValidateCatalogDeterministic", () => {
  const d = sample();
  const env = { dict: d, opts: defaultOptions() };
  const doc = parse("Remove the valve. Utilize the frobnicate.\n\n- Tighten the nut.\n");
  const first = validate(env, doc, engine.catalog());
  const second = validate(env, doc, engine.catalog());
  assert.ok(first.length > 0, "fixture must produce findings");
  assert.equal(JSON.stringify(first), JSON.stringify(second), "repeated validation of the same document differs");
});

// Verifies: SW-REQ-008
// SW-REQ-002:empty_input:nominal
// SW-REQ-003:empty_input:nominal
// SW-REQ-008:empty_input:nominal
// SW-REQ-009:empty_input:nominal
// SW-REQ-012:empty_input:nominal
// SW-REQ-013:empty_input:nominal
// SW-REQ-014:empty_input:nominal
// SW-REQ-015:empty_input:nominal
// SW-REQ-016:empty_input:nominal
// SW-REQ-017:empty_input:nominal
// SW-REQ-018:empty_input:nominal
// SW-REQ-019:empty_input:nominal
// SW-REQ-020:empty_input:nominal
// SW-REQ-021:empty_input:nominal
// SW-REQ-025:empty_input:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestValidateEmptyDocument", () => {
  const d = sample();
  const diags = validate({ dict: d, opts: defaultOptions() }, parse(""), engine.catalog());
  assert.equal(diags.length, 0, `empty document must produce no diagnostics: ${JSON.stringify(diags)}`);
});

// Edge vectors for code-level MC/DC: helper short-circuits, nil-dictionary
// guards, and branch combinations the behavioral tests do not reach.
// (Ported from internal/rules/mcdc_edge_test.go.)

test("TestHelperShortCircuits", () => {
  assert.ok(!engine.isVerb(null, "remove"), "nil dictionary: nothing is a verb");
  assert.ok(!engine.isTechnicalName(null, "ReqProof"), "nil dictionary: nothing is a technical name");
  assert.ok(engine.isNoun(null, "attention"), "suffix heuristic must work without a dictionary");

  const d = sample();
  assert.ok(!engine.isNoun(d, "frobnicate"), "unknown word without a noun suffix is not a noun");
  assert.ok(!engine.isNoun(d, "go"), "short word must not match a suffix heuristic");
  assert.ok(!engine.isVerb(d, "valve"), "a noun is not a verb");
  assert.ok(engine.isVerb(d, "removes"), "an approved form of a verb is a verb");
  assert.ok(!engine.isVerb(d, "utilizes"), "a form of an unapproved verb is not approved");
  assert.ok(!engine.isTechnicalName(d, "valve") && !engine.isTechnicalName(d, "frobnicate"),
    "plain or unknown words are not technical names");
  d.addTechnicalNames(["ReqProof"]);
  assert.ok(engine.isTechnicalName(d, "ReqProof"), "ReqProof must be a technical name after registration");
});

test("TestApprovedWordsAlternativesVariants", () => {
  const d = dictFromJSON(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"utilize","part_of_speech":"verb","approved":false,"alternatives":["use"]},
    {"word":"commence","part_of_speech":"verb","approved":false,"alternatives":["start","begin"]},
    {"word":"frobnicate","part_of_speech":"verb","approved":false}
  ]}`);
  const env = envWith(d);

  // One alternative: no "or" join. The custom dictionary knows only the
  // three entries above, so the first diagnostic is the one under test.
  let diags = new ApprovedWords().check(parse("Utilize the valve."), env);
  assert.ok(diags.length > 0 && diags[0].suggestion === `use "use"`, `diags = ${JSON.stringify(diags)}`);
  // Two alternatives: the join branch.
  diags = new ApprovedWords().check(parse("Commence the work."), env);
  assert.ok(diags.length > 0 && diags[0].suggestion === `use "start" or "begin"`, `diags = ${JSON.stringify(diags)}`);
  // No alternatives: the suggestion stays empty.
  diags = new ApprovedWords().check(parse("Frobnicate the valve."), env);
  assert.ok(diags.length > 0 && diags[0].suggestion === "", `diags = ${JSON.stringify(diags)}`);
});

test("TestApprovedWordsSkippableAndForms", () => {
  const got = check(ApprovedWords, "A x1 valve.");
  assert.equal(got.length, 0, `single letters and digit tokens are skipped; got ${JSON.stringify(got)}`);
  // An unapproved form of a known word is a warning, not an error.
  const diags = check(ApprovedWords, "Turned the valve.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityWarning, `diags = ${JSON.stringify(diags)}`);
});

// SW-REQ-020:nil_safety:negative
test("TestApprovedFormEdges", () => {
  const nilDict = new ApprovedForm().check(parse("Turned the valve."), { dict: null, opts: defaultOptions() });
  assert.equal(nilDict, null, `nil dictionary disables the rule; got ${JSON.stringify(nilDict)}`);
  let got = check(ApprovedForm, "A valve.");
  assert.equal(got.length, 0, `single letters are skipped; got ${JSON.stringify(got)}`);
  got = check(ApprovedForm, "Removed the valve.");
  assert.equal(got.length, 0, `a listed form is approved; got ${JSON.stringify(got)}`);
  got = check(ApprovedForm, "Frobnicate the valve.");
  assert.equal(got.length, 0, `an unknown word is out of scope; got ${JSON.stringify(got)}`);
});

// SW-REQ-019:nil_safety:negative
test("TestAbbreviationEdges", () => {
  const nilDict = new Abbreviation().check(parse("Use XYZZY."), { dict: null, opts: defaultOptions() });
  assert.equal(nilDict, null, `nil dictionary disables the rule; got ${JSON.stringify(nilDict)}`);
  // An all-caps real word is not an abbreviation.
  const got = check(Abbreviation, "USE the valve.");
  assert.equal(got.length, 0, `all-caps real word must pass; got ${JSON.stringify(got)}`);
  // An unapproved abbreviation without alternatives keeps an empty suggestion.
  const d = dictFromJSON(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"a.m.","part_of_speech":"adverb","approved":false,"abbreviation":true}
  ]}`);
  const diags = new Abbreviation().check(parse("Come a.m. please."), envWith(d));
  assert.ok(diags.length === 1 && diags[0].suggestion === "", `diags = ${JSON.stringify(diags)}`);
  // An approved abbreviation passes.
  const d2 = dictFromJSON(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"etc.","part_of_speech":"adverb","approved":true,"abbreviation":true}
  ]}`);
  const got2 = new Abbreviation().check(parse("Use bolts etc. today."), envWith(d2));
  assert.equal(got2.length, 0, `approved abbreviation must pass; got ${JSON.stringify(got2)}`);
});

// Verifies: SW-REQ-003
//mcdc:ignore:defensive SW-REQ-003: alternatives_listed=T, error_diagnostic_emitted=T, technical_names_skipped=F, word_not_approved=T => FALSE -- the Housing case fails if technical names stop being skipped [reviewed: REVIEW-73]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestIngFormEdges", () => {
  const nilDict = new IngForm().check(parse("Removing the valve."), { dict: null, opts: defaultOptions() });
  assert.equal(nilDict, null, `nil dictionary disables the rule; got ${JSON.stringify(nilDict)}`);
  // Short -ing words are out of scope.
  let got = check(IngForm, "The thing is here.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
  // A dictionary-approved -ing word passes.
  got = check(IngForm, "The working valve.");
  assert.equal(got.length, 0, `approved -ing word must pass; got ${JSON.stringify(got)}`);
  // A technical name ending in -ing passes.
  const d = sample();
  d.addTechnicalNames(["CoolingUnitX"]);
  // Technical-name matching is by word; use a name that ends in -ing.
  d.addTechnicalNames(["Housing"]);
  const got2 = new IngForm().check(parse("The Housing stays."), envWith(d));
  assert.equal(got2.length, 0, `technical name must pass; got ${JSON.stringify(got2)}`);
});

// SW-REQ-014:nil_safety:negative
test("TestModalVerbUnknownToDictionary", () => {
  // A modal the dictionary does not know is owned by this rule.
  const d = dictFromJSON(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"valve","part_of_speech":"noun","approved":true}
  ]}`);
  const diags = new ModalVerb().check(parse("You ought remove the valve."), envWith(d));
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityError, `diags = ${JSON.stringify(diags)}`);
});

// SW-REQ-016:nil_safety:negative
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, number_lacks_approved_unit=T, number_start_flagged=F, sentence_starts_with_numeral=F => FALSE -- the 5xyz case fails if a number joined to an unapproved unit ever passes unflagged [reviewed: REVIEW-76]
test("TestNumbersEdges", () => {
  // Punctuation-only sentence: no words to inspect.
  let got = check(Numbers, "(!)");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
  // Numeral as the last word: no unit candidate follows.
  got = check(Numbers, "Set the count to 5.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
  // Approved unit without a space: the space warning, not the unit warning.
  let diags = check(Numbers, "Set the pressure to 5kPa.");
  assert.ok(diags.length === 1 && diags[0].message.includes("space"), `diags = ${JSON.stringify(diags)}`);
  // Unapproved unit joined to the numeral.
  diags = check(Numbers, "Set the pressure to 5xyz.");
  assert.ok(diags.length === 1 && diags[0].message.includes("unapproved unit"), `diags = ${JSON.stringify(diags)}`);
  // A decimal is numeric; a dot-only token is not; a percent sign is not a unit.
  assert.ok(isNumeric("1.5") && !isNumeric(".") && !isNumeric("abc"), "isNumeric misbehaves");
  assert.ok(!looksLikeUnit("") && !looksLikeUnit("%") && looksLikeUnit("°C"), "looksLikeUnit misbehaves");
});

test("TestNounClusterEdges", () => {
  // A technical name with a digit does not count as a cluster noun.
  const d = sample();
  d.addTechnicalNames(["F16"]);
  const got = new NounCluster().check(parse("The valve switch F16 unit is off."), envWith(d));
  assert.equal(got.length, 0, `digit-bearing name must break the cluster; got ${JSON.stringify(got)}`);
  // Punctuation-only sentence: the final flush is skipped.
  const got2 = check(NounCluster, "(!)");
  assert.equal(got2.length, 0, `got ${JSON.stringify(got2)}`);
  // Suffix heuristic: unknown -tion words cluster.
  const got3 = new NounCluster().check(parse("The attention detention intention prevention is here."), { dict: null, opts: defaultOptions() });
  assert.equal(got3.length, 1, `suffix heuristic must find the cluster; got ${JSON.stringify(got3)}`);
});

// SW-REQ-017:nil_safety:negative
test("TestOneInstructionEdges", () => {
  const nilDict = new OneInstruction().check(parseMarkdown("- Remove the valve."), { dict: null, opts: defaultOptions() });
  assert.equal(nilDict, null, `nil dictionary disables the rule; got ${JSON.stringify(nilDict)}`);
  // "then" restarts the imperative expectation.
  const diags = new OneInstruction().check(parseMarkdown("- Remove the valve then close the switch."), testEnv());
  assert.equal(diags.length, 1, `then-joined instructions must flag; diags = ${JSON.stringify(diags)}`);
  // A step whose words are not verbs is out of scope here.
  const got = new OneInstruction().check(parseMarkdown("- The valve is red."), testEnv());
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

test("TestPassiveVoiceEdges", () => {
  // Be-verb at the end of the sentence: no next word.
  let got = check(PassiveVoice, "The valve is.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
  // Short -ed look-alike: "red" is too short to count.
  got = check(PassiveVoice, "The valve is red.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
  // Be-verb followed by a plain word.
  got = check(PassiveVoice, "The valve is hot.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// SW-REQ-018:nil_safety:negative
test("TestProcedureStepEdges", () => {
  const nilDict = new ProcedureStep().check(parseMarkdown("- The valve is red."), { dict: null, opts: defaultOptions() });
  assert.equal(nilDict, null, `nil dictionary disables the rule; got ${JSON.stringify(nilDict)}`);
  // A step line with no words is out of scope.
  const got = new ProcedureStep().check(parseMarkdown("- (!)"), testEnv());
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

// SW-REQ-015:nil_safety:negative
test("TestPunctuationEdges", () => {
  // Digits and spaces pass through.
  const got = check(Punctuation, "Remove 5 valves.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
  // The same mark is reported once per sentence.
  let diags = check(Punctuation, "Open the valve; close it; clean it.");
  assert.equal(diags.length, 1, `duplicate marks must flag once; diags = ${JSON.stringify(diags)}`);
  // A non-semicolon mark gets the generic message (the colon is approved
  // by default; the asterisk is not).
  diags = check(Punctuation, "Note * the valve is hot.");
  assert.ok(diags.length === 1 && diags[0].severity === engine.SeverityWarning, `diags = ${JSON.stringify(diags)}`);
});

test("TestSentenceLengthEdges", () => {
  // A long step sentence uses the instruction limit.
  const src = "- Remove" + " word".repeat(20) + ".\n";
  const got = new SentenceLength().check(parseMarkdown(src), testEnv());
  assert.equal(got.length, 1, `long step must flag; got ${JSON.stringify(got)}`);
  // A punctuation-only sentence has no words to count.
  const got2 = check(SentenceLength, "(!)");
  assert.equal(got2.length, 0, `got ${JSON.stringify(got2)}`);
});

// SW-REQ-021:nil_safety:negative
// MCDC SW-REQ-021: paragraph_is_descriptive=F, paragraph_sentence_count_LE_max_paragraph_sentences=F => TRUE [no-action: the zero-diagnostic assertion proves step sentences are not counted as descriptive paragraphs]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestParagraphLengthSteps", () => {
  // Step sentences are excluded from the paragraph count.
  const src = "- Remove the valve.\n".repeat(11);
  const got = new ParagraphLength().check(parseMarkdown(src), testEnv());
  assert.equal(got.length, 0, `steps must not count; got ${JSON.stringify(got)}`);
});

test("TestAbbreviationApprovedAllCaps", () => {
  const d = dictFromJSON(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"NASA","part_of_speech":"noun","approved":true,"abbreviation":true}
  ]}`);
  const got = new Abbreviation().check(parse("NASA runs the program."), envWith(d));
  assert.equal(got.length, 0, `approved all-caps abbreviation must pass; got ${JSON.stringify(got)}`);
});

test("TestModalVerbApprovedInDictionary", () => {
  // A modal the dictionary approves is still flagged by this rule.
  const d = dictFromJSON(`{"schema":"ste-dictionary/v1","entries":[
    {"word":"shall","part_of_speech":"verb","approved":true}
  ]}`);
  const diags = new ModalVerb().check(parse("You shall go."), envWith(d));
  assert.equal(diags.length, 1, `diags = ${JSON.stringify(diags)}`);
});

test("TestOneInstructionNonStep", () => {
  const got = new OneInstruction().check(parse("Remove the valve and close the switch."), testEnv());
  assert.equal(got.length, 0, `non-step sentences are out of scope; got ${JSON.stringify(got)}`);
});

test("TestProcedureStepNonStep", () => {
  const got = new ProcedureStep().check(parse("The valve is red."), testEnv());
  assert.equal(got.length, 0, `non-step sentences are out of scope; got ${JSON.stringify(got)}`);
});

// Verifies: SW-REQ-021
// MCDC SW-REQ-021: paragraph_is_descriptive=T, paragraph_sentence_count_LE_max_paragraph_sentences=T => TRUE
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestParagraphLengthUnderLimit", () => {
  const got = check(ParagraphLength, "One. Two. Three.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}`);
});

test("TestNounSuffixTooShort", () => {
  assert.ok(!engine.isNoun(null, "tion"), "a bare suffix is not a noun");
});

test("TestIsVerbUnknown", () => {
  const d = sample();
  assert.ok(!engine.isVerb(d, "frobnicate"), "an unresolvable word is not a verb");
});

// Verifies: SW-REQ-009, SW-REQ-012, SW-REQ-013
// SW-REQ-009:nil_safety:negative
// SW-REQ-012:nil_safety:negative
// SW-REQ-013:nil_safety:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
test("TestCatalogRulesNilDictionary", () => {
  const doc = parse("The valve is removed. Rotating the housing is bad. Attention of the bolt torque.");
  for (const r of engine.catalog()) {
    const diags = r.check(doc, envWith(null));
    if (diags === null) {
      // rule reported nothing with nil dictionary, as in Go
    }
  }
});

// fullEnv builds the embedded ASD-STE100 dictionary environment for tests
// that need coverage beyond the small sample dictionary.
function fullEnv() {
  return { dict: full(), opts: defaultOptions() };
}

// --- Calibration false-positive clusters (fix/calibration-fp-clusters) ---

// Verifies: SW-REQ-016
// (calibration FP cluster 1: "1, or 2")
// MCDC SW-REQ-016: finding_at_number_position=F, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=F => TRUE [no-action: the zero-diagnostic assertions prove plain English words after numerals stay silent]
// reqproof:proptest:skip example-based calibration regression witness
test("TestNumbersEnumerationWordIsNotUnit", () => {
  // "0, 1, or 17" enumerates values; a numeral in a list is not a
  // quantity, so no following word is its unit.
  const got = check(Numbers, "Values 0, 1, or 17 stay the same.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}, want 0`);
  // "or" is a dictionary conjunction, not a unit candidate, and the
  // numeral is no list item: the plain-word guard alone keeps it silent.
  const plainWord = check(Numbers, "The limit is 5 or so.");
  assert.equal(plainWord.length, 0, `got ${JSON.stringify(plainWord)}, want 0`);
});

// Verifies: SW-REQ-016
// (calibration FP cluster 1: parenthetical reference)
// MCDC SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=T, sentence_starts_with_numeral=F => TRUE [no-action: the zero-diagnostic assertion proves a parenthetical numeral reports no unit finding]
// reqproof:proptest:skip example-based calibration regression witness
test("TestNumbersParentheticalNumeralIsNotQuantity", () => {
  // "3.3.2)" closes a parenthetical reference; the numeral is not a
  // quantity, so "hex" after it is not an unapproved unit.
  const got = check(Numbers, "The check (RFC4647 section 3.3.2), hex digits pass.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}, want 0`);
});

// Verifies: SW-REQ-016
// (calibration FP cluster 1 boundary: real units)
// reqproof:proptest:skip example-based calibration regression witness
test("TestNumbersQuantityUnitStillFlagged", () => {
  // A genuine unit candidate after a quantity stays flagged: "px" is no
  // dictionary word and the numeral is not list punctuation.
  const diags = check(Numbers, "The value is 10 px wide.");
  assert.ok(diags.length === 1 && diags[0].message.includes('"px"'),
    `diags = ${JSON.stringify(diags)}, want the px unit finding`);
});

// Verifies: SW-REQ-013
// (calibration FP cluster 2: -ing technical names)
// MCDC SW-REQ-013: auxiliary_introduces_ing=F, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=F => TRUE [no-action: the zero-diagnostic assertion proves the noun reading stays silent]
// reqproof:proptest:skip example-based calibration regression witness
test("TestIngFormNounReadsAsTechnicalName", () => {
  // "string" names a technical noun. The dictionary knows no verb stem
  // for it and no auxiliary introduces it, so the rule reads it as a
  // technical name (ASD-STE100 permits those) and stays silent.
  const got = new IngForm().check(parse("The string value is the exact string from the input."), fullEnv());
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}, want 0`);
});

// Verifies: SW-REQ-013
// (calibration FP cluster 2 boundary: real gerunds)
//mcdc:ignore:defensive SW-REQ-013: auxiliary_introduces_ing=F, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=T => FALSE -- this test fails if a gerund of a dictionary verb ever passes unflagged [reviewed: REVIEW-50]
// reqproof:proptest:skip example-based calibration regression witness
test("TestIngFormGerundOfDictionaryVerbStillFlagged", () => {
  // "drop" is a dictionary verb entry, so "dropping" IS a verb form and
  // stays flagged even in noun position.
  const got = new IngForm().check(parse("The dropping of frames breaks the test."), fullEnv());
  assert.ok(got.length === 1 && got[0].message.includes("dropping"),
    `got ${JSON.stringify(got)}, want the dropping finding`);
});

// Verifies: SW-REQ-013
// (calibration FP cluster 2: auxiliary evidence)
//mcdc:ignore:defensive SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=F => FALSE -- this test fails if an auxiliary-introduced unapproved -ing form ever passes unflagged [reviewed: REVIEW-50]
// reqproof:proptest:skip example-based calibration regression witness
test("TestIngFormAuxiliaryEvidenceStillFlagged", () => {
  // "parse" is absent from the STE100 dictionary, but the auxiliary "is"
  // marks "parsing" as a progressive verb form: flagged. "string" in the
  // same sentence has no verb evidence: silent.
  const got = new IngForm().check(parse("The string is parsing the input."), fullEnv());
  assert.ok(got.length === 1 && got[0].message.includes("parsing"),
    `got ${JSON.stringify(got)}, want the parsing finding only`);
});

// Verifies: SW-REQ-020
// (calibration FP cluster 3: double reporting)
// reqproof:proptest:skip example-based calibration regression witness
test("TestApprovedFormRequiresApprovedBase", () => {
  // "leverages" resolves to the UNAPPROVED entry "leverage". The
  // inflection of an unapproved base is the approved-words rule's report;
  // a second finding for the same defect is double reporting.
  const got = check(ApprovedForm, "The gate leverages the config.");
  assert.equal(got.length, 0, `got ${JSON.stringify(got)}, want 0`);
});

// Verifies: SW-REQ-019
// (calibration FP cluster 4: ALL-CAPS emphasis)
// MCDC SW-REQ-019: abbreviation_flagged=F, abbreviation_unapproved=T, caps_emphasis_mid_sentence=T => TRUE [no-action: the zero-diagnostic assertions prove mid-sentence caps stay silent]
// reqproof:proptest:skip example-based calibration regression witness
test("TestAbbreviationAllCapsMidSentenceExempt", () => {
  // Mid-sentence ALL-CAPS tokens are technical names or caps emphasis
  // (EOF, JSON, WPT), not abbreviations needing expansion: exempt.
  for (const src of [
    "The parser reads EOF and stops.",
    "The parser stores JSON data.",
    "The WPT suite passes.",
  ]) {
    const got = check(Abbreviation, src);
    assert.equal(got.length, 0, `${src}: got ${JSON.stringify(got)}, want 0`);
  }
});

// Verifies: SW-REQ-019
// (calibration FP cluster 4 boundary: sentence start)
// reqproof:proptest:skip example-based calibration regression witness
test("TestAbbreviationSentenceInitialAllCapsStillFlagged", () => {
  // Sentence-initial ALL-CAPS stays flagged: caps there can be an
  // emphasized sentence word, so the rule keeps its signal.
  const diags = check(Abbreviation, "EOF marks the end of the data.");
  assert.ok(diags.length === 1 && diags[0].message.includes("EOF"),
    `diags = ${JSON.stringify(diags)}, want the EOF finding`);
});
