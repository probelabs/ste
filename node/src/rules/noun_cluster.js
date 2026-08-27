// Noun-cluster rule, Node.js port of internal/rules/noun_cluster.go.
//
// Mirror: MIR-6 target (source internal/rules/, Go).
"use strict";

const engine = require("./rules.js");

// Implements: SW-REQ-012

// NounCluster flags a cluster of more consecutive nouns than
// Env.Opts.NounClusterWords (ASD-STE100: 3). The rule uses dictionary parts
// of speech and suffix heuristics, so findings are warnings.
class NounCluster {
  // id returns the rule identifier.
  id() {
    return "noun-cluster";
  }

  // section returns the ASD-STE100 section the rule maps to.
  section() {
    return "2";
  }

  // description states what the rule checks.
  description() {
    return "Do not use a cluster of more than 3 nouns.";
  }

  // check examines every sentence for consecutive nouns.
  check(d, env) {
    const diags = [];
    for (const s of d.sentences) {
      let run = 0;
      let runStart = null;
      const flush = () => {
        if (run > env.opts.nounClusterWords) {
          diags.push({
            rule: this.id(),
            severity: engine.SeverityWarning,
            message: `noun cluster of ${run} nouns starting at ${engine.quote(runStart.text)}; the limit is ${env.opts.nounClusterWords}`,
            suggestion: "split the cluster: use a preposition or a hyphenated technical name",
            line: runStart.line,
            column: runStart.column,
            length: 0,
          });
        }
        run = 0;
      };
      for (const w of s.words) {
        if (engine.isNoun(env.dict, w.text) && !engine.hasDigit(w.text)) {
          if (run === 0) {
            runStart = w;
          }
          run++;
        } else {
          flush();
        }
      }
      if (s.words.length > 0) {
        flush();
      }
    }
    return diags;
  }
}

module.exports = { NounCluster };
