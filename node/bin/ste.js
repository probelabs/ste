#!/usr/bin/env node
// Command ste is the CLI front end for the ste validation library, Node.js
// port of cmd/ste (main.go, check.go, dictionary.go, misc.go).
//
// Mirror: MIR-8 target (source cmd/ste/, Go).
//
// Implements: SW-REQ-006, INT-REQ-003
"use strict";

const fs = require("fs");
const path = require("path");
const ste = require("../src/index.js");
const config = require("../src/config.js");
const report = require("../src/report.js");
const pretty = require("../src/pretty.js");
const rules = require("../src/rules/rules.js");

// version mirrors the Go main.version ldflags default.
const version = "1.2.0";

// Exit codes are the machine contract. Do not change them lightly.
const exitClean = 0; // no findings
const exitFindings = 1; // check found diagnostics
const exitError = 2; // execution error

// CliError is an execution error with a next-action hint for the operator or
// agent that reads stderr.
class CliError extends Error {
  constructor(msg, hint) {
    super(msg);
    this.hint = hint || "";
  }
}

// FindingsError carries the findings exit code up to main.
class FindingsError extends Error {
  constructor(n) {
    super(`${n} findings`);
    this.n = n;
  }

  exitCode() {
    return exitFindings;
  }
}

// runCLI executes the root command and returns the process exit code.
// Keeping process.exit in the entry guard makes the control flow testable
// in-process.
function runCLI(args) {
  try {
    dispatch(args === undefined ? process.argv.slice(2) : args);
  } catch (err) {
    process.stderr.write(`error: ${err.message}\n`);
    if (err instanceof CliError && err.hint !== "") {
      process.stderr.write(`hint: ${err.hint}\n`);
    }
    if (typeof err.exitCode === "function") {
      return err.exitCode();
    }
    return exitError;
  }
  return exitClean;
}

const rootLong = `ste checks text against ASD-STE100 writing rules and a dictionary of
approved words.

The CLI is built for scripts and AI agents:
  - every command accepts --format json for machine-readable output
  - exit codes are stable: 0 clean, 1 findings, 2 execution error
  - errors on stderr name the next action after "hint:"

An ASD-STE100 Issue 9 dictionary ships embedded and is the default
(see THIRD_PARTY_NOTICES.md for provenance and attribution). Override it
with --dictionary or STE_DICTIONARY, or pass --no-dictionary to disable
the dictionary-based rules.`;

const rootHelp = `${rootLong}

Usage:
  ste [command]

Available Commands:
  check       Check files against ASD-STE100 rules
  dictionary  Inspect and validate dictionary files
  rules       List the rules in the catalog
  version     Print the ste version

Flags:
  -h, --help   help for ste

Use "ste [command] --help" for more information about a command.
`;

const checkHelp = `Check reads each file, validates its text, and prints diagnostics.

Use "-" to read from standard input. Markdown files (.md) are parsed as
markdown: code fences and markup are ignored and list items count as
procedure steps. Output formats: pretty (default, Rust-style source
snippets), text (flat lines), json (ste-diagnostics/v1), sarif (2.1.0).

The CLI reads ste.yaml from the working directory upward. Use --config to
give an explicit path or --no-config to disable discovery.

Exit codes: 0 no findings, 1 findings, 2 execution error.

Usage:
  ste check <file>... [flags]

Examples:
  ste check manual.md
  ste check --format json docs/*.md
  cat procedure.txt | ste check - --dictionary ste.json

Flags:
      --config string        path to ste.yaml (default: discover upward)
      --dictionary string    path to a ste-dictionary/v1 JSON file (default: embedded Issue 9 dictionary)
      --format string        output format: pretty|text|json|sarif (default "pretty")
  -h, --help                 help for check
      --markdown             parse input as markdown
      --no-config            do not read any ste.yaml
      --no-dictionary        disable dictionary-based rules
      --plain                parse input as plain text
      --sample-dictionary    use the embedded sample dictionary (demos and tests only)
`;

const dictionaryHelp = `Inspect and validate dictionary files

Usage:
  ste dictionary [command]

Available Commands:
  inspect     Validate a ste-dictionary/v1 file and print its stats

Flags:
  -h, --help   help for dictionary

Use "ste dictionary [command] --help" for more information about a command.
`;

const rulesHelp = `List the rules in the catalog

Usage:
  ste rules [flags]

Flags:
      --format string   output format: text|json (default "text")
  -h, --help            help for rules
`;

const versionHelp = `Print the ste version

Usage:
  ste version [flags]

Flags:
      --format string   output format: text|json (default "text")
  -h, --help            help for version
`;

// dispatch routes argv to a subcommand like the cobra root command does.
function dispatch(args) {
  if (args.length === 0 || args[0] === "--help" || args[0] === "-h" || args[0] === "help") {
    process.stdout.write(rootHelp);
    return;
  }
  const rest = args.slice(1);
  switch (args[0]) {
    case "check":
      runCheck(rest);
      return;
    case "rules":
      runRules(rest);
      return;
    case "dictionary":
      runDictionary(rest);
      return;
    case "version":
      runVersion(rest);
      return;
    default:
      throw new Error(`unknown command ${JSON.stringify(args[0])} for "ste"`);
  }
}

// parseFlags splits args into flag values and positional args, matching
// cobra/pflag behavior: --name value and --name=value forms, boolean flags
// without values, and "--" terminating flag parsing.
function parseFlags(args, stringFlags, boolFlags, helpText) {
  const values = {};
  const positionals = [];
  for (let i = 0; i < args.length; i++) {
    const a = args[i];
    if (a === "--") {
      positionals.push(...args.slice(i + 1));
      break;
    }
    if (a === "--help" || a === "-h") {
      process.stdout.write(helpText);
      return null;
    }
    if (a.startsWith("--")) {
      let name = a.slice(2);
      let value;
      const eq = name.indexOf("=");
      if (eq >= 0) {
        value = name.slice(eq + 1);
        name = name.slice(0, eq);
      }
      if (boolFlags.has(name)) {
        if (value !== undefined && value !== "true" && value !== "false") {
          throw new Error(`invalid argument ${JSON.stringify(value)} for ${JSON.stringify("--" + name)} flag: strconv.ParseBool`);
        }
        values[name] = value !== "false";
        continue;
      }
      if (stringFlags.has(name)) {
        if (value === undefined) {
          i++;
          if (i >= args.length) {
            throw new Error(`flag needs an argument: --${name}`);
          }
          value = args[i];
        }
        values[name] = value;
        continue;
      }
      throw new Error(`unknown flag: --${name}`);
    }
    positionals.push(a);
  }
  return { values, positionals };
}

// Implements: SYS-REQ-001, SYS-REQ-002, SW-REQ-006, SW-REQ-024, SW-REQ-027, INT-REQ-003

// runCheck is the check command: it reads each file, validates its text,
// and prints diagnostics.
function runCheck(args) {
  const parsed = parseFlags(args,
    new Set(["format", "dictionary", "config"]),
    new Set(["sample-dictionary", "no-dictionary", "no-config", "markdown", "plain"]),
    checkHelp);
  if (parsed === null) {
    return;
  }
  const { values, positionals } = parsed;
  if (positionals.length < 1) {
    throw new Error("requires at least 1 arg(s), only received 0");
  }
  const format = values.format === undefined ? "pretty" : values.format;
  const dictPath = values.dictionary === undefined
    ? (process.env.STE_DICTIONARY || "")
    : values.dictionary;
  const useSample = values["sample-dictionary"] === true;
  const noDict = values["no-dictionary"] === true;
  const configPath = values.config === undefined ? "" : values.config;
  const noConfig = values["no-config"] === true;
  const forceMarkdown = values.markdown === true;
  const forcePlain = values.plain === true;

  const opts = ste.defaultOptions();
  const cfg = loadConfig(configPath, noConfig);
  let disabled = null;
  let severityOverrides = null;
  if (cfg !== null) {
    [disabled, severityOverrides] = cfg.apply(opts);
  }

  const dict = loadDictionary(dictPath, useSample, noDict);
  if (dict === null && format === "text") {
    process.stderr.write("note: dictionary disabled; dictionary-based rules are off\n");
  }
  if (dict !== null && cfg !== null) {
    dict.addTechnicalNames(cfg.technicalNames);
  }

  const catalog = filterRules(rules.catalog(), disabled);
  const v = ste.newValidator({ dict, opts }, ...catalog);

  const files = [];
  for (const p of positionals) {
    const content = readInput(p);
    const doc = parseInput(p, content, forceMarkdown, forcePlain);
    let diags = v.validate(doc).map(normalizeDiagnostic);
    diags = applySeverityOverrides(diags, severityOverrides);
    const name = p === "-" ? "stdin" : p;
    files.push({ path: name, diagnostics: diags, source: content });
  }

  const doc = report.build(version, files);
  switch (format) {
    case "pretty":
      pretty.pretty(process.stdout, doc);
      break;
    case "text":
      report.text(process.stdout, doc);
      break;
    case "json":
      report.json(process.stdout, doc);
      break;
    case "sarif":
      report.sarif(process.stdout, doc);
      break;
    default:
      throw new CliError(`unknown format ${JSON.stringify(format)}`, "use one of: pretty, text, json, sarif");
  }
  const n = doc.summary.errors + doc.summary.warnings;
  if (n > 0) {
    throw new FindingsError(n);
  }
}

// loadConfig resolves ste.yaml from the flag or upward discovery.
function loadConfig(p, disabled) {
  if (disabled) {
    return null;
  }
  if (p === "") {
    let cwd;
    try {
      cwd = process.cwd();
    } catch {
      //mcdc:ignore:defensive err != null=T => T -- process.cwd only fails when the working directory was deleted out from under the process; unreachable in any runnable environment [reviewed: REVIEW-71]
      return null;
    }
    p = config.discover(cwd);
    if (p === "") {
      return null;
    }
  }
  try {
    return config.load(p);
  } catch (err) {
    throw new CliError(err.message, "fix ste.yaml or run with --no-config");
  }
}

// ruleDisabled reports whether a disabled-rule set (plain object, Map, or
// Set) contains the rule id.
function ruleDisabled(disabled, id) {
  if (disabled === null || disabled === undefined) {
    return false;
  }
  if (disabled instanceof Set || disabled instanceof Map) {
    return disabled.has(id);
  }
  return disabled[id] === true;
}

// filterRules drops disabled rules from the catalog.
function filterRules(catalog, disabled) {
  const out = [];
  for (const r of catalog) {
    if (!ruleDisabled(disabled, r.id())) {
      out.push(r);
    }
  }
  return out;
}

// severityOverride looks up a rule id in a severity-override map (plain
// object or Map).
function severityOverride(overrides, rule) {
  if (overrides === null || overrides === undefined) {
    return undefined;
  }
  if (overrides instanceof Map) {
    return overrides.get(rule);
  }
  return overrides[rule];
}

// applySeverityOverrides rewrites severities from the config map.
function applySeverityOverrides(diags, overrides) {
  for (let i = 0; i < diags.length; i++) {
    const sev = severityOverride(overrides, diags[i].rule);
    if (sev !== undefined) {
      const [parsed, ok] = ste.severityFromString(sev);
      if (ok) {
        diags[i].severity = parsed;
      }
    }
  }
  return diags;
}

// normalizeDiagnostic maps a rule diagnostic's severity onto the numeric
// ste.Severity scale that report.js renders and counts. The rules catalog
// may emit the lowercase severity names instead; both forms are accepted,
// with an unknown string rendered as info, matching severityString.
function normalizeDiagnostic(d) {
  if (typeof d.severity === "number") {
    return d;
  }
  const [parsed, ok] = ste.severityFromString(d.severity);
  return { ...d, severity: ok ? parsed : ste.SeverityInfo };
}

// parseInput parses content as markdown or plain text.
function parseInput(p, content, forceMarkdown, forcePlain) {
  let markdown = forceMarkdown;
  if (!markdown && !forcePlain) {
    const ext = path.extname(p).toLowerCase();
    markdown = ext === ".md" || ext === ".markdown";
  }
  if (markdown) {
    return ste.parseMarkdown(content);
  }
  return ste.parse(content);
}

// loadDictionary resolves the dictionary: --no-dictionary disables it,
// --sample-dictionary picks the sample, --dictionary/STE_DICTIONARY picks a
// file, and the embedded Issue 9 dictionary is the default.
// Implements: SW-REQ-028, SW-REQ-030, SW-REQ-031, SW-REQ-032
function loadDictionary(p, useSample, noDict) {
  if (noDict) {
    return null;
  }
  if (useSample) {
    let d;
    try {
      d = ste.sampleDictionary();
    } catch (err) {
      //mcdc:ignore:defensive err != null=T => T -- the sample JSON is embedded at build time; a corrupt embed cannot occur at runtime and dictionary tests pin the bytes [reviewed: REVIEW-72]
      throw new CliError(err.message, "the embedded sample is corrupt; file a bug");
    }
    return d;
  }
  if (p === "") {
    let d;
    try {
      d = ste.fullDictionary();
    } catch (err) {
      //mcdc:ignore:defensive err != null=T => T -- the Issue 9 JSON is embedded at build time; a corrupt embed cannot occur at runtime and dictionary tests pin the bytes [reviewed: REVIEW-72]
      throw new CliError(err.message, "the embedded dictionary is corrupt; file a bug");
    }
    return d;
  }
  try {
    return ste.loadDictionary(p);
  } catch (err) {
    throw new CliError(err.message,
      "supply a ste-dictionary/v1 JSON file; run `ste dictionary inspect <file>` to verify it");
  }
}

// readInput reads a file, or standard input when p is "-", and strips a
// leading byte-order mark.
function readInput(p) {
  let data;
  if (p === "-") {
    try {
      data = fs.readFileSync(0, "utf8");
    } catch (err) {
      throw new CliError(`reading stdin: ${err.message}`);
    }
  } else {
    try {
      data = fs.readFileSync(p, "utf8");
    } catch (err) {
      if (err.code === "ENOENT") {
        throw new CliError(`file not found: ${p}`,
          "check the path, or pipe text on stdin with `ste check -`");
      }
      throw new CliError(`reading ${p}: ${err.message}`);
    }
  }
  return data.startsWith("\uFEFF") ? data.slice(1) : data;
}

// Implements: SW-REQ-004

// runDictionary is the dictionary command; it currently has one subcommand,
// inspect.
function runDictionary(args) {
  if (args.length === 0 || args[0] === "--help" || args[0] === "-h") {
    process.stdout.write(dictionaryHelp);
    return;
  }
  if (args[0] !== "inspect") {
    throw new Error(`unknown command ${JSON.stringify(args[0])} for "ste dictionary"`);
  }
  const parsed = parseFlags(args.slice(1), new Set(["format"]), new Set(), dictionaryHelp);
  if (parsed === null) {
    return;
  }
  const { values, positionals } = parsed;
  if (positionals.length !== 1) {
    throw new Error(`accepts 1 arg(s), received ${positionals.length}`);
  }
  const format = values.format === undefined ? "text" : values.format;
  const file = positionals[0];
  let d;
  try {
    d = ste.loadDictionary(file);
  } catch (err) {
    throw new CliError(err.message,
      "fix the file; each entry needs word, part_of_speech, and approved");
  }
  switch (format) {
    case "text":
      process.stdout.write(`${file}: valid ste-dictionary/v1, ${d.len()} entries\n`);
      break;
    case "json":
      process.stdout.write(encodeJSON({
        entries: d.len(),
        path: file,
        schema: "ste-dictionary/v1",
        valid: true,
      }));
      break;
    default:
      throw new CliError(`unknown format ${JSON.stringify(format)}`, "use one of: text, json");
  }
}

// Implements: SYS-REQ-005

// runRules is the rules command: it lists the rules in the catalog.
function runRules(args) {
  const parsed = parseFlags(args, new Set(["format"]), new Set(), rulesHelp);
  if (parsed === null) {
    return;
  }
  const format = parsed.values.format === undefined ? "text" : parsed.values.format;
  const catalog = rules.catalog();
  switch (format) {
    case "text": {
      const rows = [["RULE", "STE SECTION", "DESCRIPTION"]];
      for (const r of catalog) {
        rows.push([r.id(), r.section(), r.description()]);
      }
      process.stdout.write(tabwrite(rows));
      break;
    }
    case "json": {
      const out = { rules: [] };
      for (const r of catalog) {
        out.rules.push({ id: r.id(), section: r.section(), description: r.description() });
      }
      process.stdout.write(encodeJSON(out));
      break;
    }
    default:
      throw new CliError(`unknown format ${JSON.stringify(format)}`, "use one of: text, json");
  }
}

// runVersion is the version command: it prints the ste version.
function runVersion(args) {
  const parsed = parseFlags(args, new Set(["format"]), new Set(), versionHelp);
  if (parsed === null) {
    return;
  }
  const format = parsed.values.format === undefined ? "text" : parsed.values.format;
  switch (format) {
    case "text":
      process.stdout.write(`ste version ${version}\n`);
      break;
    case "json":
      process.stdout.write(encodeJSON({ tool: "ste", version }));
      break;
    default:
      throw new CliError(`unknown format ${JSON.stringify(format)}`, "use one of: text, json");
  }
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

// tabwrite aligns rows like Go's text/tabwriter with padding 2: every
// column but the last is padded to its widest cell plus two spaces. Widths
// count code points, matching tabwriter's rune counting.
function tabwrite(rows) {
  const cols = Math.max(...rows.map((r) => r.length));
  const widths = [];
  for (let c = 0; c < cols - 1; c++) {
    widths.push(Math.max(...rows.map((r) => Array.from(r[c] || "").length)) + 2);
  }
  const lines = rows.map((r) => r
    .map((cell, c) => (c < cols - 1 ? cell + " ".repeat(widths[c] - Array.from(cell).length) : cell))
    .join(""));
  return lines.join("\n") + "\n";
}

if (require.main === module) {
  process.exitCode = runCLI();
}

module.exports = {
  version,
  exitClean,
  exitFindings,
  exitError,
  CliError,
  FindingsError,
  runCLI,
  runCheck,
  runDictionary,
  runRules,
  runVersion,
  loadConfig,
  filterRules,
  applySeverityOverrides,
  parseInput,
  loadDictionary,
  readInput,
};
