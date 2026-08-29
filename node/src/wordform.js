// Word-form finding fold of the ste validator, Node.js port of wordform.go.
//
// Mirror: MIR-7 target (source wordform.go, Go).
"use strict";

// Implements: SW-REQ-008

// wordFormRank ranks the word-form rules by specificity. approved-form names
// the base entry and its approved forms, ing-form names the -ing form,
// approved-words is the generic dictionary report. Rules outside the family
// have rank 0 and never fold.
const wordFormRank = {
  "approved-form": 3,
  "ing-form": 2,
  "approved-words": 1,
};

// betterWordForm orders two family findings: higher severity first (an error
// outweighs a warning), then the more specific rule.
function betterWordForm(a, b) {
  if (a.severity !== b.severity) {
    return a.severity < b.severity;
  }
  return (wordFormRank[a.rule] || 0) > (wordFormRank[b.rule] || 0);
}

// dedupeWordForms keeps a single word-form finding per token (same line and
// column). Calibration on a requirements corpus showed one -ing token
// reported three times by the family. The first finding of a position wins
// ties, so the fold is deterministic.
function dedupeWordForms(diags) {
  const drop = new Array(diags.length).fill(false);
  const kept = new Map();
  for (let i = 0; i < diags.length; i++) {
    const d = diags[i];
    if (!wordFormRank[d.rule]) {
      continue;
    }
    const k = `${d.line}:${d.column}`;
    if (!kept.has(k)) {
      kept.set(k, i);
      continue;
    }
    const j = kept.get(k);
    if (betterWordForm(d, diags[j])) {
      drop[j] = true;
      kept.set(k, i);
    } else {
      drop[i] = true;
    }
  }
  return diags.filter((_, i) => !drop[i]);
}

module.exports = { wordFormRank, betterWordForm, dedupeWordForms };
