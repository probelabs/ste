// Pretty diagnostic rendering for the ste validator, Node.js port of
// internal/report/pretty.go.
//
// Mirror: MIR-5 target (source internal/report/, Go).
"use strict";

const { severityString } = require("./report.js");

// Implements: SW-REQ-026

// pretty writes diagnostics in a Rust-style format: a header with severity,
// rule id, and message; an arrow line with file, line, and column; the source
// line; a caret line under the span; and a help line with the suggestion.
//
//	error[modal-verb]: modal verb "shall" is not approved
//	 --> manual.md:1:5
//	  |
//	1 | You shall remove the valve.
//	  |     ^^^^^
//	  = help: use "must"
function pretty(w, d) {
  for (const f of d.files) {
    let srcLines = [];
    if (f.source) {
      srcLines = f.source.split("\n");
    }
    for (const diag of f.diagnostics) {
      prettyOne(w, f.path, srcLines, diag);
    }
  }
  w.write(`${d.summary.files} files checked: ${d.summary.errors} errors, ${d.summary.warnings} warnings\n`);
}

function prettyOne(w, path, srcLines, diag) {
  const sev = severityString(diag.severity);
  w.write(`${sev}[${diag.rule}]: ${diag.message}\n`);
  const line = diag.line || 0;
  w.write(` --> ${path}:${line}:${diag.column}\n`);
  if (line < 1 || line > srcLines.length) {
    prettyHelp(w, " ", diag);
    return;
  }
  const src = srcLines[line - 1];
  const gutter = String(line);
  const pad = " ".repeat(gutter.length);
  w.write(`${pad} |\n`);
  w.write(`${gutter} | ${src}\n`);
  // Carets under the span. Columns are 1-based rune columns.
  let length = diag.length || 0;
  if (length < 1) {
    length = 1;
  }
  const srcRunes = Array.from(src);
  let col = diag.column || 0;
  if (col < 1) {
    col = 1;
  }
  if (col > srcRunes.length + 1) {
    col = srcRunes.length + 1;
  }
  if (col - 1 + length > srcRunes.length) {
    length = srcRunes.length - col + 1;
    if (length < 1) {
      length = 1;
    }
  }
  const carets = " ".repeat(col - 1) + "^".repeat(length);
  w.write(`${pad} | ${carets}\n`);
  prettyHelp(w, pad, diag);
}

function prettyHelp(w, pad, diag) {
  if (!diag.suggestion) {
    return;
  }
  w.write(`${pad} = help: ${diag.suggestion}\n`);
}

module.exports = { pretty };
