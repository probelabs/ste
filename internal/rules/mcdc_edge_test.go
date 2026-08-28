package rules

// Edge vectors for code-level MC/DC: helper short-circuits, nil-dictionary
// guards, and branch combinations the behavioral tests do not reach.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/probelabs/ste"
)

func dictFromJSON(t *testing.T, content string) *ste.Dictionary {
	t.Helper()
	p := filepath.Join(t.TempDir(), "dict.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := ste.LoadDictionary(p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func envWith(d *ste.Dictionary) *ste.Env {
	return &ste.Env{Dict: d, Opts: ste.DefaultOptions()}
}

func TestHelperShortCircuits(t *testing.T) {
	if isVerb(nil, "remove") {
		t.Error("nil dictionary: nothing is a verb")
	}
	if isTechnicalName(nil, "ReqProof") {
		t.Error("nil dictionary: nothing is a technical name")
	}
	if !isNoun(nil, "attention") {
		t.Error("suffix heuristic must work without a dictionary")
	}

	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	if isNoun(d, "frobnicate") {
		t.Error("unknown word without a noun suffix is not a noun")
	}
	if isNoun(d, "go") {
		t.Error("short word must not match a suffix heuristic")
	}
	if isVerb(d, "valve") {
		t.Error("a noun is not a verb")
	}
	if !isVerb(d, "removes") {
		t.Error("an approved form of a verb is a verb")
	}
	if isVerb(d, "utilizes") {
		t.Error("a form of an unapproved verb is not approved")
	}
	if isTechnicalName(d, "valve") || isTechnicalName(d, "frobnicate") {
		t.Error("plain or unknown words are not technical names")
	}
	d.AddTechnicalNames([]string{"ReqProof"})
	if !isTechnicalName(d, "ReqProof") {
		t.Error("ReqProof must be a technical name after registration")
	}
}

func TestApprovedWordsAlternativesVariants(t *testing.T) {
	d := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"utilize","part_of_speech":"verb","approved":false,"alternatives":["use"]},
		{"word":"commence","part_of_speech":"verb","approved":false,"alternatives":["start","begin"]},
		{"word":"frobnicate","part_of_speech":"verb","approved":false}
	]}`)
	env := envWith(d)

	// One alternative: no "or" join. The custom dictionary knows only the
	// three entries above, so the first diagnostic is the one under test.
	diags := (ApprovedWords{}).Check(ste.Parse("Utilize the valve."), env)
	if len(diags) == 0 || diags[0].Suggestion != `use "use"` {
		t.Fatalf("diags = %v", diags)
	}
	// Two alternatives: the join branch.
	diags = (ApprovedWords{}).Check(ste.Parse("Commence the work."), env)
	if len(diags) == 0 || diags[0].Suggestion != `use "start" or "begin"` {
		t.Fatalf("diags = %v", diags)
	}
	// No alternatives: the suggestion stays empty.
	diags = (ApprovedWords{}).Check(ste.Parse("Frobnicate the valve."), env)
	if len(diags) == 0 || diags[0].Suggestion != "" {
		t.Fatalf("diags = %v", diags)
	}
}

func TestApprovedWordsSkippableAndForms(t *testing.T) {
	if got := check(t, ApprovedWords{}, "A x1 valve."); len(got) != 0 {
		t.Fatalf("single letters and digit tokens are skipped; got %v", got)
	}
	// An unapproved form of a known word is a warning, not an error.
	diags := check(t, ApprovedWords{}, "Turned the valve.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
}

// SW-REQ-020:nil_safety:negative
func TestApprovedFormEdges(t *testing.T) {
	if got := (ApprovedForm{}).Check(ste.Parse("Turned the valve."), &ste.Env{Opts: ste.DefaultOptions()}); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
	if got := check(t, ApprovedForm{}, "A valve."); len(got) != 0 {
		t.Fatalf("single letters are skipped; got %v", got)
	}
	if got := check(t, ApprovedForm{}, "Removed the valve."); len(got) != 0 {
		t.Fatalf("a listed form is approved; got %v", got)
	}
	if got := check(t, ApprovedForm{}, "Frobnicate the valve."); len(got) != 0 {
		t.Fatalf("an unknown word is out of scope; got %v", got)
	}
}

// SW-REQ-019:nil_safety:negative
func TestAbbreviationEdges(t *testing.T) {
	if got := (Abbreviation{}).Check(ste.Parse("Use XYZZY."), &ste.Env{Opts: ste.DefaultOptions()}); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
	// An all-caps real word is not an abbreviation.
	if got := check(t, Abbreviation{}, "USE the valve."); len(got) != 0 {
		t.Fatalf("all-caps real word must pass; got %v", got)
	}
	// An unapproved abbreviation without alternatives keeps an empty suggestion.
	d := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"a.m.","part_of_speech":"adverb","approved":false,"abbreviation":true}
	]}`)
	diags := (Abbreviation{}).Check(ste.Parse("Come a.m. please."), envWith(d))
	if len(diags) != 1 || diags[0].Suggestion != "" {
		t.Fatalf("diags = %v", diags)
	}
	// An approved abbreviation passes.
	d2 := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"etc.","part_of_speech":"adverb","approved":true,"abbreviation":true}
	]}`)
	if got := (Abbreviation{}).Check(ste.Parse("Use bolts etc. today."), envWith(d2)); len(got) != 0 {
		t.Fatalf("approved abbreviation must pass; got %v", got)
	}
}

// Verifies: SW-REQ-003
//mcdc:ignore:defensive SW-REQ-003: alternatives_listed=T, error_diagnostic_emitted=T, technical_names_skipped=F, word_not_approved=T => FALSE -- the Housing case fails if technical names stop being skipped [reviewed: REVIEW-73]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestIngFormEdges(t *testing.T) {
	if got := (IngForm{}).Check(ste.Parse("Removing the valve."), &ste.Env{Opts: ste.DefaultOptions()}); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
	// Short -ing words are out of scope.
	if got := check(t, IngForm{}, "The thing is here."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// A dictionary-approved -ing word passes.
	if got := check(t, IngForm{}, "The working valve."); len(got) != 0 {
		t.Fatalf("approved -ing word must pass; got %v", got)
	}
	// A technical name ending in -ing passes.
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	d.AddTechnicalNames([]string{"CoolingUnitX"})
	// Technical-name matching is by word; use a name that ends in -ing.
	d.AddTechnicalNames([]string{"Housing"})
	if got := (IngForm{}).Check(ste.Parse("The Housing stays."), envWith(d)); len(got) != 0 {
		t.Fatalf("technical name must pass; got %v", got)
	}
}

// SW-REQ-014:nil_safety:negative
func TestModalVerbUnknownToDictionary(t *testing.T) {
	// A modal the dictionary does not know is owned by this rule.
	d := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"valve","part_of_speech":"noun","approved":true}
	]}`)
	diags := (ModalVerb{}).Check(ste.Parse("You ought remove the valve."), envWith(d))
	if len(diags) != 1 || diags[0].Severity != ste.SeverityError {
		t.Fatalf("diags = %v", diags)
	}
}

// SW-REQ-016:nil_safety:negative
//mcdc:ignore:defensive SW-REQ-016: finding_at_number_position=F, number_lacks_approved_unit=T, number_start_flagged=F, sentence_starts_with_numeral=F => FALSE -- the 5xyz case fails if a number joined to an unapproved unit ever passes unflagged [reviewed: REVIEW-76]
func TestNumbersEdges(t *testing.T) {
	// Punctuation-only sentence: no words to inspect.
	if got := check(t, Numbers{}, "(!)"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// Numeral as the last word: no unit candidate follows.
	if got := check(t, Numbers{}, "Set the count to 5."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// Approved unit without a space: the space warning, not the unit warning.
	diags := check(t, Numbers{}, "Set the pressure to 5kPa.")
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "space") {
		t.Fatalf("diags = %v", diags)
	}
	// Unapproved unit joined to the numeral.
	diags = check(t, Numbers{}, "Set the pressure to 5xyz.")
	if len(diags) != 1 || !strings.Contains(diags[0].Message, "unapproved unit") {
		t.Fatalf("diags = %v", diags)
	}
	// A decimal is numeric; a dot-only token is not; a percent sign is not a unit.
	if !isNumeric("1.5") || isNumeric(".") || isNumeric("abc") {
		t.Error("isNumeric misbehaves")
	}
	if looksLikeUnit("") || looksLikeUnit("%") || !looksLikeUnit("°C") {
		t.Error("looksLikeUnit misbehaves")
	}
}

func TestNounClusterEdges(t *testing.T) {
	// A technical name with a digit does not count as a cluster noun.
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	d.AddTechnicalNames([]string{"F16"})
	if got := (NounCluster{}).Check(ste.Parse("The valve switch F16 unit is off."), envWith(d)); len(got) != 0 {
		t.Fatalf("digit-bearing name must break the cluster; got %v", got)
	}
	// Punctuation-only sentence: the final flush is skipped.
	if got := check(t, NounCluster{}, "(!)"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// Suffix heuristic: unknown -tion words cluster.
	if got := (NounCluster{}).Check(ste.Parse("The attention detention intention prevention is here."), &ste.Env{Opts: ste.DefaultOptions()}); len(got) != 1 {
		t.Fatalf("suffix heuristic must find the cluster; got %v", got)
	}
}

// SW-REQ-017:nil_safety:negative
func TestOneInstructionEdges(t *testing.T) {
	if got := (OneInstruction{}).Check(ste.ParseMarkdown("- Remove the valve."), &ste.Env{Opts: ste.DefaultOptions()}); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
	// "then" restarts the imperative expectation.
	diags := (OneInstruction{}).Check(ste.ParseMarkdown("- Remove the valve then close the switch."), testEnv(t))
	if len(diags) != 1 {
		t.Fatalf("then-joined instructions must flag; diags = %v", diags)
	}
	// A step whose words are not verbs is out of scope here.
	if got := (OneInstruction{}).Check(ste.ParseMarkdown("- The valve is red."), testEnv(t)); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestPassiveVoiceEdges(t *testing.T) {
	// Be-verb at the end of the sentence: no next word.
	if got := check(t, PassiveVoice{}, "The valve is."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// Short -ed look-alike: "red" is too short to count.
	if got := check(t, PassiveVoice{}, "The valve is red."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// Be-verb followed by a plain word.
	if got := check(t, PassiveVoice{}, "The valve is hot."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// SW-REQ-018:nil_safety:negative
func TestProcedureStepEdges(t *testing.T) {
	if got := (ProcedureStep{}).Check(ste.ParseMarkdown("- The valve is red."), &ste.Env{Opts: ste.DefaultOptions()}); got != nil {
		t.Fatalf("nil dictionary disables the rule; got %v", got)
	}
	// A step line with no words is out of scope.
	if got := (ProcedureStep{}).Check(ste.ParseMarkdown("- (!)"), testEnv(t)); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// SW-REQ-015:nil_safety:negative
func TestPunctuationEdges(t *testing.T) {
	// Digits and spaces pass through.
	if got := check(t, Punctuation{}, "Remove 5 valves."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	// The same mark is reported once per sentence.
	diags := check(t, Punctuation{}, "Open the valve; close it; clean it.")
	if len(diags) != 1 {
		t.Fatalf("duplicate marks must flag once; diags = %v", diags)
	}
	// A non-semicolon mark gets the generic message (the colon is approved
	// by default; the asterisk is not).
	diags = check(t, Punctuation{}, "Note * the valve is hot.")
	if len(diags) != 1 || diags[0].Severity != ste.SeverityWarning {
		t.Fatalf("diags = %v", diags)
	}
}

func TestSentenceLengthEdges(t *testing.T) {
	// A long step sentence uses the instruction limit.
	var b strings.Builder
	b.WriteString("- Remove")
	for i := 0; i < 20; i++ {
		b.WriteString(" word")
	}
	b.WriteString(".\n")
	if got := (SentenceLength{}).Check(ste.ParseMarkdown(b.String()), testEnv(t)); len(got) != 1 {
		t.Fatalf("long step must flag; got %v", got)
	}
	// A punctuation-only sentence has no words to count.
	if got := check(t, SentenceLength{}, "(!)"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

// SW-REQ-021:nil_safety:negative
// MCDC SW-REQ-021: paragraph_is_descriptive=F, paragraph_sentence_count_LE_max_paragraph_sentences=F => TRUE [no-action: the zero-diagnostic assertion proves step sentences are not counted as descriptive paragraphs]
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestParagraphLengthSteps(t *testing.T) {
	// Step sentences are excluded from the paragraph count.
	var b strings.Builder
	for i := 0; i < 11; i++ {
		b.WriteString("- Remove the valve.\n")
	}
	if got := (ParagraphLength{}).Check(ste.ParseMarkdown(b.String()), testEnv(t)); len(got) != 0 {
		t.Fatalf("steps must not count; got %v", got)
	}
}

func TestAbbreviationApprovedAllCaps(t *testing.T) {
	d := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"NASA","part_of_speech":"noun","approved":true,"abbreviation":true}
	]}`)
	if got := (Abbreviation{}).Check(ste.Parse("NASA runs the program."), envWith(d)); len(got) != 0 {
		t.Fatalf("approved all-caps abbreviation must pass; got %v", got)
	}
}

func TestModalVerbApprovedInDictionary(t *testing.T) {
	// A modal the dictionary approves is still flagged by this rule.
	d := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"shall","part_of_speech":"verb","approved":true}
	]}`)
	diags := (ModalVerb{}).Check(ste.Parse("You shall go."), envWith(d))
	if len(diags) != 1 {
		t.Fatalf("diags = %v", diags)
	}
}

func TestOneInstructionNonStep(t *testing.T) {
	if got := (OneInstruction{}).Check(ste.Parse("Remove the valve and close the switch."), testEnv(t)); len(got) != 0 {
		t.Fatalf("non-step sentences are out of scope; got %v", got)
	}
}

func TestProcedureStepNonStep(t *testing.T) {
	if got := (ProcedureStep{}).Check(ste.Parse("The valve is red."), testEnv(t)); len(got) != 0 {
		t.Fatalf("non-step sentences are out of scope; got %v", got)
	}
}

// Verifies: SW-REQ-021
// MCDC SW-REQ-021: paragraph_is_descriptive=T, paragraph_sentence_count_LE_max_paragraph_sentences=T => TRUE
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestParagraphLengthUnderLimit(t *testing.T) {
	if got := check(t, ParagraphLength{}, "One. Two. Three."); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestNounSuffixTooShort(t *testing.T) {
	if isNoun(nil, "tion") {
		t.Error("a bare suffix is not a noun")
	}
}

func TestIsVerbUnknown(t *testing.T) {
	d, err := ste.SampleDictionary()
	if err != nil {
		t.Fatal(err)
	}
	if isVerb(d, "frobnicate") {
		t.Error("an unresolvable word is not a verb")
	}
}

// Verifies: SW-REQ-009, SW-REQ-012, SW-REQ-013
// SW-REQ-009:nil_safety:negative
// SW-REQ-012:nil_safety:negative
// SW-REQ-013:nil_safety:negative
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestCatalogRulesNilDictionary(t *testing.T) {
	doc := ste.Parse("The valve is removed. Rotating the housing is bad. Attention of the bolt torque.")
	for _, r := range Catalog() {
		if diags := r.Check(doc, envWith(nil)); diags == nil {
			t.Logf("rule %s: no findings with nil dictionary", r.ID())
		}
	}
}

// Edge vectors for the regular-plural strip: each guard condition proven
// independently (suffix match, ss guard, length floors), plus the
// approved-noun confirmation in pluralOfApprovedNoun.

// Verifies: SW-REQ-020
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestRegularNounSingularsEdges(t *testing.T) {
	// ies strip: entries -> entry.
	if got := regularNounSingulars("entries"); len(got) != 1 || got[0] != "entry" {
		t.Errorf("regularNounSingulars(entries) = %v", got)
	}
	// ies length floor: "ies" itself fails the ies guard, then falls into
	// the es strip (i, ie).
	if got := regularNounSingulars("ies"); len(got) != 2 || got[0] != "i" || got[1] != "ie" {
		t.Errorf("regularNounSingulars(ies) = %v", got)
	}
	// es strip: two candidates, stem then stem+e.
	if got := regularNounSingulars("statuses"); len(got) != 2 || got[0] != "status" || got[1] != "statuse" {
		t.Errorf("regularNounSingulars(statuses) = %v", got)
	}
	// es length floor: "es" alone has no stem.
	if got := regularNounSingulars("es"); len(got) != 0 {
		t.Errorf("regularNounSingulars(es) = %v, want no candidates", got)
	}
	// Plain s strip: bolts -> bolt. A word ending in "es" takes the es
	// branch first: values -> valu, value.
	if got := regularNounSingulars("bolts"); len(got) != 1 || got[0] != "bolt" {
		t.Errorf("regularNounSingulars(bolts) = %v", got)
	}
	if got := regularNounSingulars("values"); len(got) != 2 || got[0] != "valu" || got[1] != "value" {
		t.Errorf("regularNounSingulars(values) = %v", got)
	}
	// ss guard: "class" is not a plural.
	if got := regularNounSingulars("class"); len(got) != 0 {
		t.Errorf("regularNounSingulars(class) = %v, want no candidates", got)
	}
	// Plain s length floor: "as" keeps its stem too short to strip.
	if got := regularNounSingulars("as"); len(got) != 0 {
		t.Errorf("regularNounSingulars(as) = %v, want no candidates", got)
	}
	// No s suffix at all: "valve" produces no candidates.
	if got := regularNounSingulars("valve"); len(got) != 0 {
		t.Errorf("regularNounSingulars(valve) = %v, want no candidates", got)
	}
}

// Verifies: SW-REQ-020
// reqproof:proptest:skip example-based requirement witness carrying MC/DC row or obligation evidence; property coverage lives in TestProperty harnesses
func TestPluralOfApprovedNounEdges(t *testing.T) {
	// Singular missing from the dictionary: lookup fails.
	d := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"widget","part_of_speech":"noun","approved":true}
	]}`)
	if pluralOfApprovedNoun(d, "frobnicates") {
		t.Error("unknown singular must not pass")
	}
	// Singular known but not approved.
	d2 := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"gizmo","part_of_speech":"noun","approved":false}
	]}`)
	if pluralOfApprovedNoun(d2, "gizmos") {
		t.Error("unapproved singular must not pass")
	}
	// Singular approved but not a noun.
	d3 := dictFromJSON(t, `{"schema":"ste-dictionary/v1","entries":[
		{"word":"activate","part_of_speech":"verb","approved":true}
	]}`)
	if pluralOfApprovedNoun(d3, "activates") {
		t.Error("approved verb singular must not pass for a plural")
	}
	// Singular approved noun: passes.
	if !pluralOfApprovedNoun(d, "widgets") {
		t.Error("approved noun plural must pass")
	}
}
