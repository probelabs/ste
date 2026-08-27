// Report rendering for the ste validator, Node.js port of internal/report.
// Renders Diagnostics as text, JSON (ste-diagnostics/v1), or SARIF 2.1.0.
//
// Mirror: MIR-5 target (source internal/report/, Go).
"use strict";

// Implements: SW-REQ-005, SW-REQ-007

// DiagnosticsSchema is the JSON output format identifier.
const DiagnosticsSchema = "ste-diagnostics/v1";

// Severity ranks a Diagnostic. Values mirror the Go ste.Severity iota order.
const SeverityError = 0;
const SeverityWarning = 1;
const SeverityInfo = 2;

// severityString returns the lowercase severity name used in machine output.
function severityString(s) {
  switch (s == null ? SeverityError : s) {
    case SeverityError:
      return "error";
    case SeverityWarning:
      return "warning";
    default:
      return "info";
  }
}

// A Document is the ste-diagnostics/v1 machine output:
// { schema, tool, version, files: [{ path, diagnostics, source }], summary }.
// A Diagnostic is one rule finding with a 1-based source location:
// { rule, severity, message, suggestion, line, column, length }.

// build assembles the output document from per-file results.
function build(toolVersion, files) {
  const doc = {
    schema: DiagnosticsSchema,
    tool: "ste",
    version: toolVersion,
    files: files == null ? [] : files,
    summary: { files: 0, errors: 0, warnings: 0 },
  };
  doc.summary.files = doc.files.length;
  for (const f of doc.files) {
    for (const d of f.diagnostics) {
      switch (d.severity) {
        case SeverityError:
          doc.summary.errors++;
          break;
        case SeverityWarning:
          doc.summary.warnings++;
          break;
      }
    }
  }
  return doc;
}

// encodeJSON renders a value the way Go's json.Encoder with
// SetIndent("", "  ") does: two-space indent, HTML-sensitive characters
// escaped inside strings, and a trailing newline.
function encodeJSON(value) {
  return JSON.stringify(value, null, 2).replace(/[<>&\u2028\u2029]/g, (c) => {
    switch (c) {
      case "<":
        return "\\u003c";
      case ">":
        return "\\u003e";
      case "&":
        return "\\u0026";
      case "\u2028":
        return "\\u2028";
      default:
        return "\\u2029";
    }
  }) + "\n";
}

// documentJSON renders the document with the severity as a string, matching
// the Go MarshalJSON field set, order, and omitempty behavior.
function documentJSON(d) {
  const files = d.files.map((f) => ({
    path: f.path,
    diagnostics: f.diagnostics.map((diag) => {
      const o = {
        rule: diag.rule,
        severity: severityString(diag.severity),
        message: diag.message,
      };
      if (diag.suggestion) {
        o.suggestion = diag.suggestion;
      }
      o.line = diag.line;
      o.column = diag.column;
      if (diag.length) {
        o.length = diag.length;
      }
      return o;
    }),
  }));
  return {
    schema: d.schema,
    tool: d.tool,
    version: d.version,
    files,
    summary: { files: d.summary.files, errors: d.summary.errors, warnings: d.summary.warnings },
  };
}

// json writes the ste-diagnostics/v1 document.
function json(w, d) {
  w.write(encodeJSON(documentJSON(d)));
}

// text writes human-readable diagnostics, one per line, in a stable order.
function text(w, d) {
  for (const f of d.files) {
    for (const diag of f.diagnostics) {
      w.write(`${f.path}:${diag.line}:${diag.column}: ${severityString(diag.severity)} [${diag.rule}] ${diag.message}\n`);
    }
  }
  w.write(`${d.summary.files} files checked: ${d.summary.errors} errors, ${d.summary.warnings} warnings\n`);
}

// sarif writes findings as a SARIF version 2.1.0 log. Each diagnostic becomes
// one result with ruleId, level, message, and region.
function sarif(w, d) {
  const log = {
    $schema: "https://json.schemastore.org/sarif-2.1.0.json",
    version: "2.1.0",
    runs: [{ tool: { driver: { name: "ste", version: d.version } }, results: [] }],
  };
  for (const f of d.files) {
    // stable order inside one file
    const diags = f.diagnostics.slice().sort((a, b) => {
      if (a.line !== b.line) {
        return a.line - b.line;
      }
      return a.rule < b.rule ? -1 : a.rule > b.rule ? 1 : 0;
    });
    for (const diag of diags) {
      let level;
      switch (diag.severity) {
        case SeverityError:
          level = "error";
          break;
        case SeverityWarning:
          level = "warning";
          break;
        default:
          level = "note";
      }
      log.runs[0].results.push({
        ruleId: diag.rule,
        level,
        message: { text: diag.message },
        locations: [{
          physicalLocation: {
            artifactLocation: { uri: f.path },
            region: { startLine: diag.line, startColumn: diag.column },
          },
        }],
      });
    }
  }
  w.write(encodeJSON(log));
}

module.exports = {
  DiagnosticsSchema,
  SeverityError,
  SeverityWarning,
  SeverityInfo,
  severityString,
  build,
  json,
  text,
  sarif,
};
