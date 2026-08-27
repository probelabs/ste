// Project config loader for the ste validator, Node.js port of
// internal/config. Loads the ste.yaml project config: technical names, rule
// toggles, limits, units, and the approved punctuation set.
//
// Mirror: MIR-4 target (source internal/config/, Go).
"use strict";

const fs = require("fs");
const path = require("path");

// Implements: SW-REQ-022, SW-REQ-023, SW-REQ-024, SYS-REQ-008

// File is the ste.yaml schema.
class ConfigFile {
  constructor() {
    this.limits = {
      instructionWords: 0,
      descriptiveWords: 0,
      nounClusterWords: 0,
      paragraphSentences: 0,
    };
    this.technicalNames = [];
    this.units = [];
    // punctuationAllowed lists approved punctuation marks as characters.
    this.punctuationAllowed = [];
    this.rules = { disable: [], severity: null };
  }

  // Apply merges the config into opts and returns the disabled rule ids and
  // severity overrides.
  apply(opts) {
    if (this.limits.instructionWords > 0) {
      opts.instructionWords = this.limits.instructionWords;
    }
    if (this.limits.descriptiveWords > 0) {
      opts.descriptiveWords = this.limits.descriptiveWords;
    }
    if (this.limits.nounClusterWords > 0) {
      opts.nounClusterWords = this.limits.nounClusterWords;
    }
    if (this.limits.paragraphSentences > 0) {
      opts.paragraphSentences = this.limits.paragraphSentences;
    }
    if (this.units.length > 0) {
      opts.units = this.units;
    }
    if (this.punctuationAllowed.length > 0) {
      opts.allowedPunctuation = [];
      for (const p of this.punctuationAllowed) {
        for (const r of Array.from(p)) {
          opts.allowedPunctuation.push(r);
        }
      }
    }
    const disabled = {};
    for (const id of this.rules.disable) {
      disabled[id] = true;
    }
    return [disabled, this.rules.severity];
  }
}

// defaultOptions returns the ASD-STE100 default limits and lists. It mirrors
// ste.DefaultOptions from the Go root package (ste.go, outside MIR-4 source
// scope) so that apply has an options value to merge into.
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

// --- Minimal YAML subset parser -------------------------------------------
//
// The Go source unmarshals with gopkg.in/yaml.v3. Node.js stdlib has no YAML
// support, so this parser covers the ste.yaml subset: block mappings and
// sequences by indentation, flow sequences, quoted and plain scalars, and
// integers. Anything outside the subset is an error, matching the Go
// behavior of rejecting malformed config.

function splitFlow(inner) {
  const parts = [];
  let cur = "";
  let quote = null;
  for (const ch of inner) {
    if (quote) {
      cur += ch;
      if (ch === quote) {
        quote = null;
      }
    } else if (ch === '"' || ch === "'") {
      quote = ch;
      cur += ch;
    } else if (ch === ",") {
      parts.push(cur);
      cur = "";
    } else {
      cur += ch;
    }
  }
  if (quote) {
    throw new Error("unterminated quoted scalar in flow sequence");
  }
  parts.push(cur);
  return parts.map((p) => p.trim()).filter((p) => p !== "");
}

function parseQuoted(s) {
  const q = s[0];
  if (s.length < 2 || s[s.length - 1] !== q) {
    throw new Error("unterminated quoted scalar");
  }
  const body = s.slice(1, -1);
  if (q === "'") {
    return body.replace(/''/g, "'");
  }
  return body.replace(/\\(["\\/nrt])/g, (m, c) => {
    switch (c) {
      case "n": return "\n";
      case "r": return "\r";
      case "t": return "\t";
      default: return c;
    }
  });
}

function parseScalar(s) {
  const v = s.trim();
  if (v.startsWith("[")) {
    if (!v.endsWith("]")) {
      throw new Error("unterminated flow sequence");
    }
    const inner = v.slice(1, -1).trim();
    if (inner === "") {
      return [];
    }
    return splitFlow(inner).map(parseScalar);
  }
  if (v.startsWith("{")) {
    if (!v.endsWith("}")) {
      throw new Error("unterminated flow mapping");
    }
    const inner = v.slice(1, -1).trim();
    if (inner === "") {
      return {};
    }
    const obj = {};
    for (const pair of splitFlow(inner)) {
      const m = pair.match(/^("(?:[^"\\]|\\.)*"|'(?:[^']|'')*'|[^:]+):(.*)$/s);
      if (!m) {
        throw new Error(`flow mapping entry lacks a key: ${pair.trim()}`);
      }
      obj[parseScalar(m[1])] = parseScalar(m[2]);
    }
    return obj;
  }
  if (v.startsWith('"') || v.startsWith("'")) {
    return parseQuoted(v);
  }
  if (/^[+-]?\d+$/.test(v)) {
    return parseInt(v, 10);
  }
  if (v === "" || v === "null" || v === "~") {
    return null;
  }
  if (v === "true") {
    return true;
  }
  if (v === "false") {
    return false;
  }
  return v;
}

function isSeqLine(content) {
  return content === "-" || content.startsWith("- ");
}

function parseNode(lines, i, indent) {
  if (i >= lines.length || lines[i].indent < indent) {
    return [null, i];
  }
  if (isSeqLine(lines[i].content)) {
    const arr = [];
    while (i < lines.length && lines[i].indent === indent && isSeqLine(lines[i].content)) {
      const rest = lines[i].content === "-" ? "" : lines[i].content.slice(2);
      if (rest === "") {
        i++;
        if (i < lines.length && lines[i].indent > indent) {
          const [v, ni] = parseNode(lines, i, lines[i].indent);
          arr.push(v);
          i = ni;
        } else {
          arr.push(null);
        }
      } else {
        arr.push(parseScalar(rest));
        i++;
      }
    }
    return [arr, i];
  }
  const obj = {};
  while (i < lines.length && lines[i].indent === indent) {
    const m = lines[i].content.match(/^([^:]+):(?:[ \t]+(.*))?$/);
    if (!m) {
      throw new Error(`cannot parse line: ${lines[i].content}`);
    }
    const key = m[1].trim();
    const val = m[2];
    i++;
    if (val === undefined || val === "") {
      if (i < lines.length && lines[i].indent > indent) {
        const [v, ni] = parseNode(lines, i, lines[i].indent);
        obj[key] = v;
        i = ni;
      } else {
        obj[key] = null;
      }
    } else {
      obj[key] = parseScalar(val);
    }
  }
  return [obj, i];
}

function parseYaml(text) {
  const lines = [];
  for (const raw of text.split("\n")) {
    const line = raw.replace(/\r$/, "");
    if (/^\s*$/.test(line) || /^\s*#/.test(line)) {
      continue;
    }
    const indent = line.match(/^ */)[0].length;
    lines.push({ indent, content: line.slice(indent) });
  }
  if (lines.length === 0) {
    return null;
  }
  const [value, next] = parseNode(lines, 0, lines[0].indent);
  if (next < lines.length) {
    throw new Error(`unexpected content at line ${next + 1}`);
  }
  return value;
}

// --- ste.yaml schema validation --------------------------------------------

// toFile converts the parsed document into a ConfigFile, enforcing the same
// type rules the Go yaml.Unmarshal applies to the File struct. A type error
// carries the "invalid YAML" prefix exactly like a Go unmarshal error.
function toFile(doc, filePath) {
  const bad = (msg) => {
    throw new Error(`config ${filePath}: invalid YAML: ${msg}`);
  };
  const f = new ConfigFile();
  if (doc === null || doc === undefined) {
    return f;
  }
  if (typeof doc !== "object" || Array.isArray(doc)) {
    bad("top-level document must be a mapping");
  }
  const stringList = (v, key) => {
    if (v === undefined || v === null) {
      return [];
    }
    if (!Array.isArray(v)) {
      bad(`${key} must be a list of strings`);
    }
    for (const item of v) {
      if (typeof item !== "string") {
        bad(`${key} must be a list of strings`);
      }
    }
    return v.slice();
  };
  const limits = doc.limits;
  if (limits !== undefined && limits !== null) {
    if (typeof limits !== "object" || Array.isArray(limits)) {
      bad("limits must be a mapping");
    }
    for (const [yamlKey, field] of [
      ["instruction_words", "instructionWords"],
      ["descriptive_words", "descriptiveWords"],
      ["noun_cluster_words", "nounClusterWords"],
      ["paragraph_sentences", "paragraphSentences"],
    ]) {
      const v = limits[yamlKey];
      if (v === undefined || v === null) {
        continue;
      }
      if (typeof v !== "number") {
        bad(`limits.${yamlKey} must be an integer`);
      }
      f.limits[field] = v;
    }
  }
  f.technicalNames = stringList(doc.technical_names, "technical_names");
  f.units = stringList(doc.units, "units");
  f.punctuationAllowed = stringList(doc.punctuation_allowed, "punctuation_allowed");
  const rules = doc.rules;
  if (rules !== undefined && rules !== null) {
    if (typeof rules !== "object" || Array.isArray(rules)) {
      bad("rules must be a mapping");
    }
    f.rules.disable = stringList(rules.disable, "rules.disable");
    const sev = rules.severity;
    if (sev !== undefined && sev !== null) {
      if (typeof sev !== "object" || Array.isArray(sev)) {
        bad("rules.severity must be a mapping of rule id to severity");
      }
      f.rules.severity = {};
      for (const [rule, s] of Object.entries(sev)) {
        if (typeof s !== "string") {
          bad(`rules.severity.${rule} must be a string`);
        }
        f.rules.severity[rule] = s;
      }
    }
  }
  return f;
}

// Load reads and validates a ste.yaml file. A malformed file returns an error
// that names the file and the invalid key where possible.
function load(filePath) {
  let data;
  try {
    data = fs.readFileSync(filePath, "utf8");
  } catch (err) {
    throw new Error(`config ${filePath}: ${err.message}`);
  }
  let doc;
  try {
    doc = parseYaml(data);
  } catch (err) {
    throw new Error(`config ${filePath}: invalid YAML: ${err.message}`);
  }
  const f = toFile(doc, filePath);
  const known = { error: true, warning: true, info: true };
  for (const [rule, sev] of Object.entries(f.rules.severity || {})) {
    if (!known[sev]) {
      throw new Error(`config ${filePath}: rules.severity.${rule}: unknown severity ${JSON.stringify(sev)}`);
    }
  }
  return f;
}

// Discover finds ste.yaml from dir upward. It returns "" when none exists.
function discover(dir) {
  for (;;) {
    const p = path.join(dir, "ste.yaml");
    try {
      fs.statSync(p);
      return p;
    } catch {
      // not here: keep walking up
    }
    const parent = path.dirname(dir);
    if (parent === dir) {
      return "";
    }
    dir = parent;
  }
}

module.exports = { ConfigFile, load, discover, defaultOptions };
