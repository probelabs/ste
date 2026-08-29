package ste

// Implements: SW-REQ-008

// wordFormRank ranks the word-form rules by specificity. approved-form names
// the base entry and its approved forms, ing-form names the -ing form,
// approved-words is the generic dictionary report. Rules outside the family
// have rank 0 and never fold.
var wordFormRank = map[string]int{
	"approved-form":  3,
	"ing-form":       2,
	"approved-words": 1,
}

// betterWordForm orders two family findings: higher severity first (an error
// outweighs a warning), then the more specific rule.
func betterWordForm(a, b Diagnostic) bool {
	if a.Severity != b.Severity {
		return a.Severity < b.Severity
	}
	return wordFormRank[a.Rule] > wordFormRank[b.Rule]
}

// dedupeWordForms keeps a single word-form finding per token (same line and
// column). Calibration on a requirements corpus showed one -ing token
// reported three times by the family. The first finding of a position wins
// ties, so the fold is deterministic.
func dedupeWordForms(diags []Diagnostic) []Diagnostic {
	type at struct{ line, col int }
	drop := make([]bool, len(diags))
	kept := make(map[at]int)
	for i, d := range diags {
		if wordFormRank[d.Rule] == 0 {
			continue
		}
		k := at{d.Line, d.Column}
		j, ok := kept[k]
		if !ok {
			kept[k] = i
			continue
		}
		if betterWordForm(d, diags[j]) {
			drop[j] = true
			kept[k] = i
		} else {
			drop[i] = true
		}
	}
	out := make([]Diagnostic, 0, len(diags))
	for i, d := range diags {
		if !drop[i] {
			out = append(out, d)
		}
	}
	return out
}
