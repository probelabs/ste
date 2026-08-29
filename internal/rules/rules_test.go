package rules

import (
	"fmt"
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

// Verifies: SW-REQ-002, SW-REQ-003, SW-REQ-009, SW-REQ-012, SW-REQ-013,
// SW-REQ-014, SW-REQ-015, SW-REQ-016, SW-REQ-017, SW-REQ-018, SW-REQ-019,
// SW-REQ-020, SW-REQ-021

// reqproof:proptest:skip test helper that builds binaries or writes fixtures on disk; support code, not a property-test subject
func testEnv(t *testing.T) *ste.Env {
	t.Helper()
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	return &ste.Env{Dict: d, Opts: ste.DefaultOptions()}
}

func check(t *testing.T, r ste.Rule, src string) []ste.Diagnostic {
	t.Helper()
	return r.Check(ste.Parse(src), testEnv(t))
}

// Verifies: SW-REQ-002
// MCDC SW-REQ-002: instruction_word_count_LE_max_instruction_words=T => TRUE
//mcdc:ignore:defensive SW-REQ-002: instruction_word_count_LE_max_instruction_words=F => FALSE -- over-limit instructions are always flagged; a silent pass would fail this test [reviewed: REVIEW-25]
// SW-REQ-002:edge_case:nominal
// SW-REQ-002:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestSentenceLengthInstruction(t *testing.T) {
	diags := check(t, SentenceLength{}, "Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if !strings.Contains(diags[0].Message, "instruction") || !strings.Contains(diags[0].Message, "20") {
		t.Errorf("message = %q", diags[0].Message)
	}
	if diags[0].Severity != ste.SeverityError {
		t.Errorf("severity = %v, want error", diags[0].Severity)
	}
}

func TestSentenceLengthDescriptive(t *testing.T) {
	diags := check(t, SentenceLength{}, "The one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty twentyone twentytwo twentythree twentyfour twentyfive.")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if !strings.Contains(diags[0].Message, "descriptive") {
		t.Errorf("message = %q", diags[0].Message)
	}
}

func TestSentenceLengthUnderLimit(t *testing.T) {
	if got := check(t, SentenceLength{}, "Remove the valve."); len(got) != 0 {
		t.Fatalf("got %d diagnostics, want 0", len(got))
	}
}

// SW-REQ-002:nil_safety:negative
func TestSentenceLengthNilDictionary(t *testing.T) {
	env := &ste.Env{Dict: nil, Opts: ste.DefaultOptions()}
	doc := ste.Parse("Remove one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen eighteen nineteen twenty.")
	if got := (SentenceLength{}).Check(doc, env); len(got) != 0 {
		t.Fatalf("21 words is within the descriptive limit; got %v", got)
	}
}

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
func TestApprovedWordsUnapproved(t *testing.T) {
	diags := check(t, ApprovedWords{}, "Utilize the valve.")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %v", len(diags), diags)
	}
	if diags[0].Severity != ste.SeverityError || !strings.Contains(diags[0].Suggestion, `"use"`) {
		t.Errorf("diagnostic = %+v", diags[0])
	}
	if diags[0].Column != 1 || diags[0].Length != 7 {
		t.Errorf("span = %d:%d+%d, want 1:1+7", diags[0].Line, diags[0].Column, diags[0].Length)
	}
}

func TestApprovedWordsUnknown(t *testing.T) {
	diags := check(t, ApprovedWords{}, "Remove the frobnicate.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
}

// Verifies: SW-REQ-003, SW-REQ-020
// MCDC SW-REQ-003: alternatives_listed=F, error_diagnostic_emitted=F, technical_names_skipped=F, word_not_approved=F => TRUE [no-action: the zero-diagnostic assertion proves no error was emitted]
// MCDC SW-REQ-020: form_flagged=F, form_not_listed=F, plural_of_approved_noun=F => TRUE [no-action: the zero-diagnostic assertion proves no form was flagged]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestApprovedWordsApprovedFormOK(t *testing.T) {
	// "removed" is a listed form of "remove": no finding.
	if got := check(t, ApprovedWords{}, "The valve removed."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestApprovedWordsSkipsNumbers(t *testing.T) {
	if got := check(t, ApprovedWords{}, "Remove the valve 12345."); len(got) != 0 {
		t.Fatalf("numbers are skipped; got %v", got)
	}
}

// SW-REQ-003:nil_safety:negative
// SW-REQ-025:nil_safety:negative
func TestApprovedWordsNilDictionary(t *testing.T) {
	env := &ste.Env{Dict: nil, Opts: ste.DefaultOptions()}
	if got := (ApprovedWords{}).Check(ste.Parse("Utilize the frobnicate."), env); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
}

// Verifies: SW-REQ-020
// MCDC SW-REQ-020: form_flagged=T, form_not_listed=T, plural_of_approved_noun=F => TRUE
//mcdc:ignore:defensive SW-REQ-020: form_flagged=F, form_not_listed=T, plural_of_approved_noun=F => FALSE -- this test fails if an unlisted inflected form ever passes unflagged [reviewed: REVIEW-57]
// SW-REQ-020:edge_case:nominal
// SW-REQ-020:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestApprovedForm(t *testing.T) {
	// "turned" resolves to "turn" but is not a listed form.
	diags := check(t, ApprovedForm{}, "Turn the valve. Turned the valve.")
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %v", len(diags), diags)
	}
	if !strings.Contains(diags[0].Message, "Turned") || !strings.Contains(diags[0].Message, "turn") {
		t.Errorf("message = %q", diags[0].Message)
	}
}

// Verifies: SW-REQ-020
// MCDC SW-REQ-020: form_flagged=F, form_not_listed=T, plural_of_approved_noun=T => TRUE
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestApprovedFormRegularPluralOfApprovedNounOK(t *testing.T) {
	// STE convention: a regular plural of an approved noun stays
	// acceptable even when the entry does not list it. Sample dictionary:
	// "entry" lists only "entrys" and "status" lists no forms.
	for _, src := range []string{"Update the entries.", "Check the statuses."} {
		for _, diag := range check(t, ApprovedForm{}, src) {
			if strings.Contains(diag.Message, "entries") || strings.Contains(diag.Message, "statuses") {
				t.Fatalf("regular plural of an approved noun must not be flagged: %s: %v", src, diag)
			}
		}
	}
	// Full Issue-9 dictionary: noun entries carry no plural forms at all,
	// so every regular noun plural would be flagged without the convention.
	d, err := ste.FullDictionary()
	if err != nil {
		t.Fatal(err)
	}
	env := &ste.Env{Dict: d, Opts: ste.DefaultOptions()}
	for _, src := range []string{"Compare the values.", "Compare the names.", "Compare the modes."} {
		for _, diag := range (ApprovedForm{}).Check(ste.Parse(src), env) {
			if strings.Contains(diag.Message, "values") || strings.Contains(diag.Message, "names") ||
				strings.Contains(diag.Message, "modes") {
				t.Fatalf("regular plural of an approved noun must not be flagged: %s: %v", src, diag)
			}
		}
	}
}

// Verifies: SW-REQ-020
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestApprovedFormVerbFormOfVerbOnlyEntryStillFlagged(t *testing.T) {
	// "activates" is an unapproved VERB form of "activate" (a verb-only
	// entry): the noun-plural convention must not extend to it.
	d, err := ste.FullDictionary()
	if err != nil {
		t.Fatal(err)
	}
	env := &ste.Env{Dict: d, Opts: ste.DefaultOptions()}
	found := false
	for _, diag := range (ApprovedForm{}).Check(ste.Parse("The parser activates the mode."), env) {
		if strings.Contains(diag.Message, "activates") {
			found = true
		}
	}
	if !found {
		t.Fatalf("unapproved verb form must stay flagged, got no diagnostic")
	}
}

// Verifies: SW-REQ-020
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestApprovedFormIrregularPluralNotSilentlyApproved(t *testing.T) {
	// "children" resolves to no entry: acceptance is morphological
	// (s/es/ies with an approved-noun singular), so the rule must stay
	// silent about it exactly as before — never manufacture an approval.
	d, err := ste.FullDictionary()
	if err != nil {
		t.Fatal(err)
	}
	env := &ste.Env{Dict: d, Opts: ste.DefaultOptions()}
	if got := (ApprovedForm{}).Check(ste.Parse("The children update the map."), env); len(got) != 0 {
		t.Fatalf("irregular plural must stay outside the rule, got %v", got)
	}
}

// Verifies: SW-REQ-019
// MCDC SW-REQ-019: abbreviation_flagged=T, abbreviation_unapproved=T, caps_emphasis_mid_sentence=F => TRUE
// MCDC SW-REQ-019: abbreviation_flagged=F, abbreviation_unapproved=F, caps_emphasis_mid_sentence=F => TRUE [no-action: the clean-sentence case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-019: abbreviation_flagged=F, abbreviation_unapproved=T, caps_emphasis_mid_sentence=F => FALSE -- this test fails if an unapproved abbreviation ever passes unflagged [reviewed: REVIEW-56]
// SW-REQ-019:edge_case:nominal
// SW-REQ-019:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestAbbreviation(t *testing.T) {
	diags := check(t, Abbreviation{}, "Use e.g. a valve.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
	if !strings.Contains(diags[0].Suggestion, "for example") {
		t.Errorf("suggestion = %q", diags[0].Suggestion)
	}
	// MCDC SW-REQ-019 row 1 lives here too: no abbreviation, no finding.
	if got := check(t, Abbreviation{}, "Use the valve."); len(got) != 0 {
		t.Fatalf("clean sentence must not flag: %v", got)
	}
}

func TestAbbreviationAllCapsUnknown(t *testing.T) {
	// Sentence-initial ALL-CAPS keeps its finding: caps there can be an
	// emphasized sentence word. (Mid-sentence caps are exempt — see
	// TestAbbreviationAllCapsMidSentenceExempt.)
	diags := check(t, Abbreviation{}, "XYZZY valves must be removed.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
}

// Verifies: SW-REQ-016
// MCDC SW-REQ-016: finding_at_number_position=T, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=T, numeral_in_list_context=T, sentence_starts_with_numeral=T => TRUE
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=F, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=T => FALSE -- this test fails if a numeral-initial sentence ever passes unflagged [reviewed: REVIEW-76]
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=T, numeral_in_list_context=T, sentence_starts_with_numeral=T => FALSE -- this test fails if the finding for a flagged numeral ever disappears [reviewed: REVIEW-76]
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=T, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=T, sentence_starts_with_numeral=T => FALSE -- this test fails if a numeral-initial sentence ever passes unflagged [reviewed: REVIEW-76]
// SW-REQ-016:edge_case:nominal
// SW-REQ-016:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestNumbersStartWithNumeral(t *testing.T) {
	diags := check(t, Numbers{}, "5 valves are in the unit.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
	// All triggers active: a numeral-initial sentence whose numeral runs
	// into a comma (list context), a second numeral with an unapproved unit
	// candidate, and a third numeral followed by a plain English word.
	diags = check(t, Numbers{}, "3, 5 px and 2 valves remain.")
	if len(diags) != 2 {
		t.Fatalf("diags = %v, want the sentence-start finding and the px unit finding", diags)
	}
}

func TestNumbersUnitSpacing(t *testing.T) {
	diags := check(t, Numbers{}, "Set the pressure to 5kPa.")
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
}

// Verifies: SW-REQ-016
// MCDC SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=F, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=F => TRUE [no-action: the zero-diagnostic assertion proves nothing was flagged]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestNumbersApprovedUnit(t *testing.T) {
	if got := check(t, Numbers{}, "Set the pressure to 5 kPa."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// Verifies: SW-REQ-016
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=F => FALSE -- this test fails if an unapproved unit candidate ever passes unflagged [reviewed: REVIEW-76]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestNumbersUnapprovedUnit(t *testing.T) {
	diags := check(t, Numbers{}, "Set the pressure to 5 psi.")
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
}

// Verifies: SW-REQ-012
// MCDC SW-REQ-012: finding_names_cluster=T, noun_cluster_size_LE_max_noun_cluster_words=T => TRUE
//mcdc:ignore:defensive SW-REQ-012: finding_names_cluster=F, noun_cluster_size_LE_max_noun_cluster_words=T => FALSE -- this test fails if an over-limit noun cluster ever passes without a finding naming the cluster [reviewed: REVIEW-75]
//mcdc:ignore:defensive SW-REQ-012: finding_names_cluster=T, noun_cluster_size_LE_max_noun_cluster_words=F => FALSE -- this test fails if an over-limit noun cluster ever passes unflagged [reviewed: REVIEW-75]
// SW-REQ-012:edge_case:nominal
// SW-REQ-012:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestNounCluster(t *testing.T) {
	// valve, switch, power, unit, system are dictionary nouns.
	diags := check(t, NounCluster{}, "The valve switch power unit is off.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, NounCluster{}, "The valve switch power is off."); len(got) != 0 {
		t.Fatalf("3 nouns is the limit; got %v", got)
	}
}

// Verifies: SW-REQ-013
// MCDC SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=T, ing_word_unapproved=T, stem_is_dictionary_verb=T => TRUE
// MCDC SW-REQ-013: auxiliary_introduces_ing=F, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=F => TRUE [no-action: the unapproved -ing word without verb evidence asserts zero diagnostics]
// MCDC SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=F, ing_word_unapproved=F, stem_is_dictionary_verb=F => TRUE [no-action: the approved -ing word with auxiliary evidence asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=T => FALSE -- this test fails if an unapproved -ing form with verb evidence ever passes unflagged [reviewed: REVIEW-50]
// SW-REQ-013:edge_case:nominal
// SW-REQ-013:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestIngForm(t *testing.T) {
	diags := check(t, IngForm{}, "Removing the valve.")
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, IngForm{}, "Remove the valve."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// Both evidence channels active: auxiliary and a dictionary verb stem.
	diags = check(t, IngForm{}, "The tool is removing the valve.")
	if len(diags) != 1 {
		t.Fatalf("diags = %v, want the removing finding", diags)
	}
	// Approved -ing noun with auxiliary evidence stays silent.
	if got := check(t, IngForm{}, "The system is embedding the font."); len(got) != 0 {
		t.Fatalf("approved -ing word must not flag: %v", got)
	}
	// Unapproved -ing word without verb evidence reads as a noun: silent.
	if got := check(t, IngForm{}, "The sibling value loads."); len(got) != 0 {
		t.Fatalf("-ing word without verb evidence must not flag: %v", got)
	}
}

// Verifies: SW-REQ-014
// MCDC SW-REQ-014: modal_flagged=T, unapproved_modal=T => TRUE
// MCDC SW-REQ-014: modal_flagged=F, unapproved_modal=F => TRUE [no-action: the approved-modal case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-014: modal_flagged=F, unapproved_modal=T => FALSE -- this test fails if an unapproved modal ever passes unflagged [reviewed: REVIEW-51]
// SW-REQ-014:edge_case:nominal
// SW-REQ-014:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestModalVerb(t *testing.T) {
	// Without a dictionary the modal rule owns the finding.
	env := &ste.Env{Dict: nil, Opts: ste.DefaultOptions()}
	diags := (ModalVerb{}).Check(ste.Parse("You shall remove the valve."), env)
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
	if !strings.Contains(diags[0].Suggestion, `"must"`) {
		t.Errorf("suggestion = %q", diags[0].Suggestion)
	}
	// With a dictionary that marks "shall" unapproved, approved-words owns it.
	if got := check(t, ModalVerb{}, "You shall remove the valve."); len(got) != 0 {
		t.Fatalf("dictionary-owned modal must be silent here; got %v", got)
	}
	diags = check(t, ApprovedWords{}, "You shall remove the valve.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("approved-words must own the modal; diags = %v", diags)
	}
	if got := check(t, ModalVerb{}, "You must remove the valve."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// Verifies: SW-REQ-009
// MCDC SW-REQ-009: be_verb_followed_by_ed_form=T, passive_warning_emitted=T => TRUE
// MCDC SW-REQ-009: be_verb_followed_by_ed_form=F, passive_warning_emitted=F => TRUE [no-action: the active-voice case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-009: be_verb_followed_by_ed_form=T, passive_warning_emitted=F => FALSE -- this test fails if a be+ed passive ever passes without a warning [reviewed: REVIEW-46]
// SW-REQ-009:edge_case:nominal
// SW-REQ-009:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestPassiveVoice(t *testing.T) {
	diags := check(t, PassiveVoice{}, "The valve is removed.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, PassiveVoice{}, "Remove the valve."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// Verifies: SW-REQ-017
// MCDC SW-REQ-017: finding_at_second_imperative=T, imperative_verb_count_LE_max_instructions_per_step=T => TRUE
//mcdc:ignore:defensive SW-REQ-017: finding_at_second_imperative=F, imperative_verb_count_LE_max_instructions_per_step=T => FALSE -- this test fails if the two-instruction finding ever disappears [reviewed: REVIEW-77]
//mcdc:ignore:defensive SW-REQ-017: finding_at_second_imperative=T, imperative_verb_count_LE_max_instructions_per_step=F => FALSE -- this test fails if a two-instruction step ever passes unflagged [reviewed: REVIEW-77]
// SW-REQ-017:edge_case:nominal
// SW-REQ-017:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestOneInstruction(t *testing.T) {
	src := "- Remove the valve and close the switch."
	doc := ste.ParseMarkdown(src)
	diags := (OneInstruction{}).Check(doc, testEnv(t))
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
	if got := (OneInstruction{}).Check(ste.ParseMarkdown("- Remove the valve."), testEnv(t)); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// Verifies: SW-REQ-018
// MCDC SW-REQ-018: step_flagged=T, step_without_imperative=T => TRUE
// MCDC SW-REQ-018: step_flagged=F, step_without_imperative=F => TRUE [no-action: the imperative-step case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-018: step_flagged=F, step_without_imperative=T => FALSE -- this test fails if a non-imperative step ever passes unflagged [reviewed: REVIEW-55]
// SW-REQ-018:edge_case:nominal
// SW-REQ-018:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestProcedureStep(t *testing.T) {
	doc := ste.ParseMarkdown("- The valve is removed.")
	diags := (ProcedureStep{}).Check(doc, testEnv(t))
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
	if got := (ProcedureStep{}).Check(ste.ParseMarkdown("- Remove the valve."), testEnv(t)); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// Verifies: SW-REQ-021
//mcdc:ignore:defensive SW-REQ-021: paragraph_is_descriptive=T, paragraph_sentence_count_LE_max_paragraph_sentences=F => FALSE -- this test fails if an over-limit paragraph ever passes unflagged [reviewed: REVIEW-78]
// SW-REQ-021:edge_case:nominal
// SW-REQ-021:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestParagraphLength(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 11; i++ {
		b.WriteString("This is sentence.\n")
	}
	diags := check(t, ParagraphLength{}, b.String())
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
}

// Verifies: SW-REQ-015
// MCDC SW-REQ-015: punctuation_flagged=T, unapproved_punctuation=T => TRUE
// MCDC SW-REQ-015: punctuation_flagged=F, unapproved_punctuation=F => TRUE [no-action: the comma case asserts zero diagnostics]
//mcdc:ignore:defensive SW-REQ-015: punctuation_flagged=F, unapproved_punctuation=T => FALSE -- this test fails if a semicolon ever passes unflagged [reviewed: REVIEW-52]
// SW-REQ-015:edge_case:nominal
// SW-REQ-015:nil_safety:nominal
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestPunctuation(t *testing.T) {
	diags := check(t, Punctuation{}, "Remove the valve; close the switch.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
	if got := check(t, Punctuation{}, "Remove the valve, then close the switch."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// Verifies: SW-REQ-008, SYS-REQ-007
//mcdc:ignore:defensive SW-REQ-008: all_registered_rules_executed=T, catalog_rule_ids_unique=F, custom_rule_runs_without_engine_change=T, diagnostics_sorted_by_position=T, validation_deterministic=T => FALSE -- this test fails if any duplicate rule id enters the catalog [reviewed: REVIEW-74]
// MCDC SYS-REQ-007: catalog_covers_ste_sections=T => TRUE
//mcdc:ignore:defensive SYS-REQ-007: catalog_covers_ste_sections=F => FALSE -- this test fails if any machine-checkable STE section loses its rule [reviewed: REVIEW-35]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestCatalogStable(t *testing.T) {
	c := Catalog()
	if len(c) != 13 {
		t.Fatalf("catalog has %d rules, want 13", len(c))
	}
	ids := map[string]bool{}
	sections := map[string]bool{}
	for _, r := range c {
		if ids[r.ID()] {
			t.Errorf("duplicate rule id %q", r.ID())
		}
		ids[r.ID()] = true
		if r.Description() == "" || r.Section() == "" {
			t.Errorf("rule %q lacks description or section", r.ID())
		}
		sections[r.Section()] = true
	}
	// The catalog must cover every machine-checkable STE writing-rule
	// section. Sections 7 (warnings/cautions layout) and 9 are not
	// decidable from plain text; that boundary is documented in the README.
	for _, sec := range []string{"1", "2", "3", "4", "5", "6", "8"} {
		if !sections[sec] {
			t.Errorf("no rule covers STE section %s", sec)
		}
	}
}

// Verifies: SW-REQ-025
// MCDC SW-REQ-025: rule_knows_fix=F, suggestion_attached=F, suggestion_carried_on_diagnostic=F, suggestion_is_imperative=F, suggestion_names_replacement=F => TRUE [no-action: the empty-suggestion assertion proves a rule without a known fix attaches none]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestSuggestionAbsentWhenFixUnknown(t *testing.T) {
	// A rule that does not know a fix must attach no suggestion. Every
	// catalog rule knows one, so a stub rule stands in as the caller-level
	// witness: it emits a bare diagnostic and the validator must pass it
	// through untouched.
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	v := ste.NewValidator(&ste.Env{Dict: d, Opts: ste.DefaultOptions()}, noFixRule{})
	diags := v.Validate(ste.Parse("Remove the valve."))
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1", len(diags))
	}
	if diags[0].Suggestion != "" {
		t.Errorf("rule without a known fix must attach no suggestion; got %q", diags[0].Suggestion)
	}
}

type noFixRule struct{}

func (noFixRule) ID() string          { return "no-fix-stub" }
func (noFixRule) Description() string { return "stub without a known fix" }
func (noFixRule) Section() string     { return "9" }
func (noFixRule) Check(d *ste.Document, env *ste.Env) []ste.Diagnostic {
	return []ste.Diagnostic{{Rule: "no-fix-stub", Severity: ste.SeverityInfo, Message: "stub finding", Line: 1, Column: 1}}
}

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
func TestValidateCatalogDeterministic(t *testing.T) {
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	v := ste.NewValidator(&ste.Env{Dict: d, Opts: ste.DefaultOptions()}, Catalog()...)
	doc := ste.Parse("Remove the valve. Utilize the frobnicate.\n\n- Tighten the nut.\n")
	first := v.Validate(doc)
	second := v.Validate(doc)
	if len(first) == 0 {
		t.Fatal("fixture must produce findings")
	}
	if fmt.Sprintf("%v", first) != fmt.Sprintf("%v", second) {
		t.Error("repeated validation of the same document differs")
	}
}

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
func TestValidateEmptyDocument(t *testing.T) {
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	v := ste.NewValidator(&ste.Env{Dict: d, Opts: ste.DefaultOptions()}, Catalog()...)
	if diags := v.Validate(ste.Parse("")); len(diags) != 0 {
		t.Errorf("empty document must produce no diagnostics: %v", diags)
	}
}

// fullEnv builds the embedded ASD-STE100 dictionary environment for tests
// that need coverage beyond the small sample dictionary.
func fullEnv(t *testing.T) *ste.Env {
	t.Helper()
	d, err := ste.FullDictionary()
	if err != nil {
		t.Fatal(err)
	}
	return &ste.Env{Dict: d, Opts: ste.DefaultOptions()}
}

// --- Calibration false-positive clusters (fix/calibration-fp-clusters) ---

// Verifies: SW-REQ-016
// (calibration FP cluster 1: "1, or 2")
// MCDC SW-REQ-016: finding_at_number_position=F, next_word_plain_english=T, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=F, sentence_starts_with_numeral=F => TRUE [no-action: the zero-diagnostic assertions prove plain English words after numerals stay silent]
// reqproof:proptest:skip example-based calibration regression witness
func TestNumbersEnumerationWordIsNotUnit(t *testing.T) {
	// "0, 1, or 17" enumerates values; a numeral in a list is not a
	// quantity, so no following word is its unit.
	if got := check(t, Numbers{}, "Values 0, 1, or 17 stay the same."); len(got) != 0 {
		t.Fatalf("got %v, want 0", got)
	}
	// "or" is a dictionary conjunction, not a unit candidate, and the
	// numeral is no list item: the plain-word guard alone keeps it silent.
	if got := check(t, Numbers{}, "The limit is 5 or so."); len(got) != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

// Verifies: SW-REQ-016
// (calibration FP cluster 1: parenthetical reference)
// MCDC SW-REQ-016: finding_at_number_position=F, next_word_plain_english=F, number_lacks_approved_unit=T, number_start_flagged=F, numeral_in_list_context=T, sentence_starts_with_numeral=F => TRUE [no-action: the zero-diagnostic assertion proves a parenthetical numeral reports no unit finding]
// reqproof:proptest:skip example-based calibration regression witness
func TestNumbersParentheticalNumeralIsNotQuantity(t *testing.T) {
	// "3.3.2)" closes a parenthetical reference; the numeral is not a
	// quantity, so "hex" after it is not an unapproved unit.
	if got := check(t, Numbers{}, "The check (RFC4647 section 3.3.2), hex digits pass."); len(got) != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

// Verifies: SW-REQ-016
// (calibration FP cluster 1 boundary: real units)
// reqproof:proptest:skip example-based calibration regression witness
func TestNumbersQuantityUnitStillFlagged(t *testing.T) {
	// A genuine unit candidate after a quantity stays flagged: "px" is no
	// dictionary word and the numeral is not list punctuation.
	diags := check(t, Numbers{}, "The value is 10 px wide.")
	if len(diags) != 1 || !strings.Contains(diags[0].Message, `"px"`) {
		t.Fatalf("diags = %v, want the px unit finding", diags)
	}
}

// Verifies: SW-REQ-013
// (calibration FP cluster 2: -ing technical names)
// MCDC SW-REQ-013: auxiliary_introduces_ing=F, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=F => TRUE [no-action: the zero-diagnostic assertion proves the noun reading stays silent]
// reqproof:proptest:skip example-based calibration regression witness
func TestIngFormNounReadsAsTechnicalName(t *testing.T) {
	// "string" names a technical noun. The dictionary knows no verb stem
	// for it and no auxiliary introduces it, so the rule reads it as a
	// technical name (ASD-STE100 permits those) and stays silent.
	got := IngForm{}.Check(ste.Parse("The string value is the exact string from the input."), fullEnv(t))
	if len(got) != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

// Verifies: SW-REQ-013
// (calibration FP cluster 2 boundary: real gerunds)
//mcdc:ignore:defensive SW-REQ-013: auxiliary_introduces_ing=F, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=T => FALSE -- this test fails if a gerund of a dictionary verb ever passes unflagged [reviewed: REVIEW-50]
// reqproof:proptest:skip example-based calibration regression witness
func TestIngFormGerundOfDictionaryVerbStillFlagged(t *testing.T) {
	// "drop" is a dictionary verb entry, so "dropping" IS a verb form and
	// stays flagged even in noun position.
	got := IngForm{}.Check(ste.Parse("The dropping of frames breaks the test."), fullEnv(t))
	if len(got) != 1 || !strings.Contains(got[0].Message, "dropping") {
		t.Fatalf("got %v, want the dropping finding", got)
	}
}

// Verifies: SW-REQ-013
// (calibration FP cluster 2: auxiliary evidence)
//mcdc:ignore:defensive SW-REQ-013: auxiliary_introduces_ing=T, ing_form_flagged=F, ing_word_unapproved=T, stem_is_dictionary_verb=F => FALSE -- this test fails if an auxiliary-introduced unapproved -ing form ever passes unflagged [reviewed: REVIEW-50]
// reqproof:proptest:skip example-based calibration regression witness
func TestIngFormAuxiliaryEvidenceStillFlagged(t *testing.T) {
	// "parse" is absent from the STE100 dictionary, but the auxiliary "is"
	// marks "parsing" as a progressive verb form: flagged. "string" in the
	// same sentence has no verb evidence: silent.
	got := IngForm{}.Check(ste.Parse("The string is parsing the input."), fullEnv(t))
	if len(got) != 1 || !strings.Contains(got[0].Message, "parsing") {
		t.Fatalf("got %v, want the parsing finding only", got)
	}
}

// Verifies: SW-REQ-020
// (calibration FP cluster 3: double reporting)
// reqproof:proptest:skip example-based calibration regression witness
func TestApprovedFormRequiresApprovedBase(t *testing.T) {
	// "leverages" resolves to the UNAPPROVED entry "leverage". The
	// inflection of an unapproved base is the approved-words rule's report;
	// a second finding for the same defect is double reporting.
	if got := check(t, ApprovedForm{}, "The gate leverages the config."); len(got) != 0 {
		t.Fatalf("got %v, want 0", got)
	}
}

// Verifies: SW-REQ-019
// (calibration FP cluster 4: ALL-CAPS emphasis)
// MCDC SW-REQ-019: abbreviation_flagged=F, abbreviation_unapproved=T, caps_emphasis_mid_sentence=T => TRUE [no-action: the zero-diagnostic assertions prove mid-sentence caps stay silent]
// reqproof:proptest:skip example-based calibration regression witness
func TestAbbreviationAllCapsMidSentenceExempt(t *testing.T) {
	// Mid-sentence ALL-CAPS tokens are technical names or caps emphasis
	// (EOF, JSON, WPT), not abbreviations needing expansion: exempt.
	for _, src := range []string{
		"The parser reads EOF and stops.",
		"The parser stores JSON data.",
		"The WPT suite passes.",
	} {
		if got := check(t, Abbreviation{}, src); len(got) != 0 {
			t.Fatalf("%s: got %v, want 0", src, got)
		}
	}
}

// Verifies: SW-REQ-019
// (calibration FP cluster 4 boundary: sentence start)
// reqproof:proptest:skip example-based calibration regression witness
func TestAbbreviationSentenceInitialAllCapsStillFlagged(t *testing.T) {
	// Sentence-initial ALL-CAPS stays flagged: caps there can be an
	// emphasized sentence word, so the rule keeps its signal.
	diags := check(t, Abbreviation{}, "EOF marks the end of the data.")
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "EOF") {
		t.Fatalf("diags = %v, want the EOF finding", diags)
	}
}
