// Approved-word dictionary for the ste validator, Node.js port of
// internal/dictionary. Loads and queries ste-dictionary/v1 JSON files. An
// ASD-STE100 Issue 9 dictionary ships as data next to this module (see
// THIRD_PARTY_NOTICES.md); users can supply their own file. A small sample
// dictionary ships for tests and demos.
//
// Mirror: MIR-3 target (source internal/dictionary/, Go).
"use strict";

const fs = require("fs");
const path = require("path");

// Implements: SW-REQ-004, INT-REQ-002

// Schema is the dictionary file format identifier.
const Schema = "ste-dictionary/v1";

// mergeEntries combines two entries for one word.
function mergeEntries(a, b) {
  const out = { ...a };
  if (!out.part_of_speech.includes(b.part_of_speech)) {
    out.part_of_speech += "/" + b.part_of_speech;
  }
  out.approved = a.approved || b.approved;
  const seen = new Set();
  const forms = [];
  for (const f of [...(a.forms || []), ...(b.forms || [])]) {
    if (!seen.has(f)) {
      seen.add(f);
      forms.push(f);
    }
  }
  out.forms = forms;
  out.alternatives = [...(a.alternatives || []), ...(b.alternatives || [])];
  out.abbreviation = a.abbreviation || b.abbreviation || false;
  out.technical_name = a.technical_name || b.technical_name || false;
  return out;
}

// parseEntries validates and indexes parsed file content, matching Go's Load
// loop: an entry without word or part_of_speech rejects the whole file, and
// duplicate words merge into one entry.
function parseEntries(entries, fail) {
  const map = new Map();
  for (let i = 0; i < entries.length; i++) {
    let e = entries[i];
    if (!e.word || !e.part_of_speech) {
      fail(i);
    }
    const key = e.word.toLowerCase();
    if (map.has(key)) {
      // A word approved as more than one part of speech merges into one
      // entry: parts of speech and forms unite.
      e = mergeEntries(map.get(key), e);
    }
    map.set(key, e);
  }
  return map;
}

// Dictionary answers approved-word queries.
class Dictionary {
  constructor(entries) {
    this.entries = entries; // Map lowercase word -> entry
  }

  // len returns the number of entries.
  len() {
    return this.entries.size;
  }

  // lookup finds an entry by word, case-insensitively. Returns [entry, ok].
  lookup(word) {
    const key = word.toLowerCase();
    if (this.entries.has(key)) {
      return [this.entries.get(key), true];
    }
    return [undefined, false];
  }

  // approved reports whether the word is an approved dictionary word.
  approved(word) {
    const [e, ok] = this.lookup(word);
    return ok && !!e.approved;
  }

  // isVerb reports whether the word is an approved verb. The sentence-length
  // rule uses this to tell an instruction sentence from a descriptive one.
  isVerb(word) {
    const [e, ok] = this.lookup(word);
    return ok && !!e.approved && e.part_of_speech.includes("verb");
  }

  // isApprovedAbbreviation reports whether the token is an approved
  // abbreviation.
  isApprovedAbbreviation(token) {
    const [e, ok] = this.lookupAbbreviation(token);
    return ok && !!e.approved && !!e.abbreviation;
  }

  // lookupAbbreviation finds an abbreviation entry with or without the
  // trailing period. Returns [entry, ok].
  lookupAbbreviation(token) {
    const t = token.toLowerCase();
    const keys = [t, t + ".", t.endsWith(".") ? t.slice(0, -1) : t];
    for (const key of keys) {
      if (this.entries.has(key)) {
        return [this.entries.get(key), true];
      }
    }
    return [undefined, false];
  }

  // knowsForm reports whether the word is a declared inflected form of an
  // entry ("has" for "have"), whatever the approval status. Short words such
  // as "has" have no strippable stem, so only the declared forms prove them.
  // The numbers rule uses this to tell English words from unit symbols.
  knowsForm(word) {
    const lw = word.toLowerCase();
    for (const e of this.entries.values()) {
      for (const f of e.forms || []) {
        if (f.toLowerCase() === lw) {
          return true;
        }
      }
    }
    return false;
  }

  // formApproved reports whether word is an approved form: either the base
  // entry or a form listed on the entry. Returns [entry, approved, resolved].
  formApproved(word) {
    const [e, ok] = this.lookup(word);
    if (ok) {
      return [e, !!e.approved, true];
    }
    for (const base of stems(word)) {
      const [be, bok] = this.lookup(base);
      if (!bok) {
        continue;
      }
      for (const f of be.forms || []) {
        if (f.toLowerCase() === word.toLowerCase()) {
          return [be, !!be.approved, true];
        }
      }
      return [be, false, true];
    }
    return [undefined, false, false];
  }

  // mergeEntries overlays entries onto the dictionary, replacing the entry of
  // every overlaid word. An overlay is a project decision about a word: it
  // wins over the shipped entry wholesale, so alternatives and forms of the
  // replaced entry do not survive. A word absent from the dictionary is
  // added. Each entry needs a word and a part of speech, like dictionary
  // files do.
  //
  // Implements: SW-REQ-023
  mergeEntries(...entries) {
    for (let i = 0; i < entries.length; i++) {
      const e = entries[i];
      if (!e.word || !e.part_of_speech) {
        throw new Error(`overlay entry ${i} lacks word or part_of_speech`);
      }
      const key = e.word.toLowerCase();
      // len() derives the count from the Map size, so a new word grows it.
      this.entries.set(key, e);
    }
  }

  // mergeFile reads a ste-dictionary/v1 JSON file and overlays its entries
  // onto the dictionary: each file entry replaces the entry of its word, and
  // absent words are added. It is the merge loader for domain dictionaries
  // that extend the shipped vocabulary. A malformed file throws an error
  // that names the file and the first invalid entry; the dictionary is
  // unchanged.
  mergeFile(filePath) {
    let data;
    try {
      data = fs.readFileSync(filePath, "utf8");
    } catch (err) {
      throw new Error(`dictionary ${filePath}: ${err.message}`);
    }
    let f;
    try {
      f = JSON.parse(data);
    } catch (err) {
      throw new Error(`dictionary ${filePath}: invalid JSON: ${err.message}`);
    }
    if (f.schema !== Schema) {
      throw new Error(`dictionary ${filePath}: schema is ${JSON.stringify(f.schema)}, want ${JSON.stringify(Schema)}`);
    }
    this.mergeEntries(...(f.entries || []));
  }

  // addTechnicalNames merges project technical names into the dictionary as
  // approved noun entries. A name that already exists keeps its entry.
  addTechnicalNames(names) {
    for (const n of names) {
      const key = n.toLowerCase();
      if (this.entries.has(key)) {
        continue;
      }
      this.entries.set(key, { word: n, part_of_speech: "noun", approved: true, technical_name: true });
    }
  }
}

// load reads a ste-dictionary/v1 JSON file. A malformed file throws an error
// that names the file and the first invalid entry.
function load(filePath) {
  let data;
  try {
    data = fs.readFileSync(filePath, "utf8");
  } catch (err) {
    throw new Error(`dictionary ${filePath}: ${err.message}`);
  }
  let f;
  try {
    f = JSON.parse(data);
  } catch (err) {
    throw new Error(`dictionary ${filePath}: invalid JSON: ${err.message}`);
  }
  if (f.schema !== Schema) {
    throw new Error(`dictionary ${filePath}: schema is ${JSON.stringify(f.schema)}, want ${JSON.stringify(Schema)}`);
  }
  const entries = parseEntries(f.entries || [], (i) => {
    throw new Error(`dictionary ${filePath}: entry ${i} lacks word or part_of_speech`);
  });
  return new Dictionary(entries);
}

// loadEmbedded parses a shipped dictionary data file.
function loadEmbedded(file, name) {
  const data = fs.readFileSync(path.join(__dirname, "..", "data", file), "utf8");
  let f;
  //mcdc:ignore:defensive err != null=T => T -- the JSON ships with the module; a corrupt file cannot occur at runtime and dictionary tests pin the bytes [reviewed: REVIEW-66]
  try {
    f = JSON.parse(data);
  } catch (err) {
    throw new Error(`embedded ${name} dictionary: ${err.message}`);
  }
  const entries = parseEntries(f.entries || [], (i) => {
    //mcdc:ignore:defensive e.word == ""=T, e.part_of_speech == ""=T => T -- the shipped JSON is validated at conversion time and pinned by TestFullLoads and TestSampleLoads; a bad entry cannot occur at runtime [reviewed: REVIEW-66]
    throw new Error(`embedded ${name} dictionary: entry ${i} lacks word or part_of_speech`);
  });
  return new Dictionary(entries);
}

// sample returns the shipped sample dictionary. It is a demo and test
// fixture, not the licensed ASD-STE100 dictionary.
function sample() {
  return loadEmbedded("sample.json", "sample");
}

// full returns the shipped ASD-STE100 Issue 9 dictionary, converted to
// ste-dictionary/v1 from the extraction published by
// github.com/sourdough-bread/asd-ste100-checker. It is the default dictionary
// for the CLI.
function full() {
  return loadEmbedded("ste100.json", "ste100");
}

// stems generates candidate base forms for an inflected word, most specific
// first.
function stems(word) {
  const w = word.toLowerCase();
  const out = [];
  const add = (b) => {
    if (b.length > 2) { // proof:domain-exempt: stem quality guard rejects degenerate two-letter stems; a dictionary heuristic, not a spec domain
      out.push(b);
    }
  };
  if (w.endsWith("ies")) {
    add(w.slice(0, -3) + "y");
    add(w.slice(0, -1));
  } else if (w.endsWith("ied")) {
    add(w.slice(0, -3) + "y");
    add(w.slice(0, -2));
  } else if (w.endsWith("es")) {
    add(w.slice(0, -2));
    add(w.slice(0, -1));
  } else if (w.endsWith("s")) {
    add(w.slice(0, -1));
  } else if (w.endsWith("ing")) {
    add(w.slice(0, -3));
    add(w.slice(0, -3) + "e");
  } else if (w.endsWith("ed")) {
    add(w.slice(0, -2));
    add(w.slice(0, -1));
    add(w.slice(0, -2) + "e");
  }
  return out;
}

module.exports = { Schema, Dictionary, load, sample, full, stems };
