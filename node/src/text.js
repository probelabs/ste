// Sentence and word splitting for the ste validator, Node.js port of
// internal/text. The splitter is STE-aware: it knows common abbreviations
// and does not split on a period that follows them. Every word carries its
// 1-based line and column.
//
// Mirror: MIR-1 target (source internal/text/, Go).
"use strict";

// Abbreviations that end with a period but do not end a sentence.
const ABBREVIATIONS = new Set(["e.g", "i.e", "etc", "fig", "no", "ca", "approx"]);

const WORD_TRIM = /^[.,;:!?()\[\]{}"“”]+|[.,;:!?()\[\]{}"“”]+$/g;

function isSpace(ch) {
  return /\s/u.test(ch);
}

function isLetter(ch) {
  return /^\p{L}$/u.test(ch);
}

// toRunes splits a string into code points, matching Go's []rune iteration.
function toRunes(s) {
  return Array.from(s);
}

// split breaks content into sentences. A sentence ends at ., !, or ?
// followed by whitespace, or at a blank line. A period that closes a known
// abbreviation does not end a sentence. stepLines marks lines that start a
// procedure step; a sentence that starts on such a line is a step.
// stepLines may be null.
//
// Implements: SW-REQ-001, SW-REQ-010
function split(content, stepLines) {
  const sentences = [];
  let line = 1;
  let col = 1;
  let startLine = 1;
  let startCol = 1;
  let paragraph = 1;
  let sentenceParagraph = 1;
  let cur = [];
  let curPos = [];
  let started = false;

  const flush = () => {
    if (cur.length > 0) {
      const s = buildSentence(cur, curPos, startLine, startCol, sentenceParagraph, stepLines);
      if (s !== null) {
        sentences.push(s);
      }
    }
    cur = [];
    curPos = [];
    started = false;
  };

  const runes = toRunes(content);
  let blankPending = false;
  for (let i = 0; i < runes.length; i++) {
    const r = runes[i];
    if (!started && !isSpace(r)) {
      startLine = line;
      startCol = col;
      sentenceParagraph = paragraph;
      started = true;
    }
    if (r === "\n") {
      if (blankPending) {
        flush();
        paragraph++;
      } else {
        cur.push(r);
        curPos.push({ line, col });
      }
      blankPending = true;
      line++;
      col = 1;
      continue;
    }
    if (!isSpace(r)) {
      blankPending = false;
    }
    cur.push(r);
    curPos.push({ line, col });
    col++;
    if (r !== "." && r !== "!" && r !== "?") {
      continue;
    }
    // A terminator ends the sentence only if whitespace or EOF follows
    // and the period does not close a known abbreviation.
    if (i + 1 < runes.length && !isSpace(runes[i + 1])) {
      continue;
    }
    if (r === "." && endsWithAbbreviation(cur.join(""))) {
      continue;
    }
    flush();
  }
  flush();
  return sentences;
}

// buildSentence assembles a sentence from raw code points and their
// positions. It returns null for whitespace-only buffers.
//
// Implements: SW-REQ-010
function buildSentence(cur, curPos, startLine, startCol, paragraph, stepLines) {
  // Trim leading and trailing whitespace, keeping positions in sync.
  let lo = 0;
  let hi = cur.length;
  while (lo < hi && isSpace(cur[lo])) {
    lo++;
  }
  while (hi > lo && isSpace(cur[hi - 1])) {
    hi--;
  }
  if (lo === hi) {
    return null;
  }
  cur = cur.slice(lo, hi);
  curPos = curPos.slice(lo, hi);
  const text = cur.join("");

  const words = [];
  let i = 0;
  while (i < cur.length) {
    while (i < cur.length && isSpace(cur[i])) {
      i++;
    }
    if (i >= cur.length) {
      break;
    }
    const start = i;
    while (i < cur.length && !isSpace(cur[i])) {
      i++;
    }
    const w = cur.slice(start, i).join("").replace(WORD_TRIM, "");
    if (w !== "") {
      words.push({ text: w, line: curPos[start].line, column: curPos[start].col });
    }
  }
  return {
    text,
    line: startLine,
    column: startCol,
    words,
    step: stepLines ? stepLines.has(startLine) : false,
    paragraph,
  };
}

// endsWithAbbreviation reports whether the buffer text ends with a known
// abbreviation such as "e.g.".
//
// Implements: SW-REQ-001
function endsWithAbbreviation(s) {
  s = s.replace(/\.+$/, "");
  const end = s.length;
  let start = end;
  while (start > 0 && (isLetter(s[start - 1]) || s[start - 1] === ".")) {
    start--;
  }
  return ABBREVIATIONS.has(s.slice(start, end).toLowerCase());
}

module.exports = { split };
