// Markdown cleanup for the ste validator, Node.js port of internal/markup.
// It blanks out code fences, inline code, HTML comments, and markup tokens
// with spaces so that line and column positions do not move. It reports
// which lines start a list item so the splitter can mark procedure steps.
//
// Mirror: MIR-2 target (source internal/markup/, Go).
//
// Implements: SW-REQ-011, SYS-REQ-006
"use strict";

const fenceRe = /^\s*```/;
const htmlRe = /<!--.*?-->/g;
const linkRe = /!?\[([^\]]*)\]\([^)]*\)/g;
const listRe = /^(\s*)([-*+]|\d+[.)])\s+/;
const inlineCodeRe = /`[^`]*`/g;
const headingRe = /^(\s*)#{1,6}\s+/;
const blockquotRe = /^(\s*)>\s?/;
const tableRe = /^\s*\|/;
const hrRe = /^\s*([-*_]\s*){3,}$/;

// runeLen counts code points, matching Go's len([]rune(s)).
function runeLen(s) {
  return Array.from(s).length;
}

// blank replaces every character with a space.
function blank(s) {
  return " ".repeat(runeLen(s));
}

// blankRunes replaces every match of re with spaces.
function blankRunes(re, s) {
  return s.replace(re, (m) => blank(m));
}

// cleanLinks keeps link text and blanks the rest of the link syntax. Image
// syntax is blanked entirely.
function cleanLinks(s) {
  return s.replace(linkRe, (m, text) => {
    if (m.startsWith("!")) {
      return blank(m);
    }
    return text + " ".repeat(runeLen(m) - runeLen(text));
  });
}

// blankMarker blanks the line-leading marker matched by re, keeping the
// position of the text that follows it.
function blankMarker(re, s) {
  const m = s.match(re)[0];
  return " ".repeat(runeLen(m)) + s.slice(m.length);
}

// clean strips markdown syntax from src. Code fences and their content are
// blanked out. Inline code, HTML comments, heading markers, list markers,
// blockquote markers, and link syntax are replaced with spaces, except link
// text, which stays. Emphasis markers are removed.
function clean(src) {
  const lines = src.split("\n");
  const stepLines = new Set();
  let inFence = false;
  for (let i = 0; i < lines.length; i++) {
    let ln = lines[i];
    const lineNo = i + 1;
    if (fenceRe.test(ln)) {
      inFence = !inFence;
      lines[i] = blank(ln);
      continue;
    }
    if (inFence) {
      lines[i] = blank(ln);
      continue;
    }
    // Tables and horizontal rules are not prose: blank the whole line.
    if (tableRe.test(ln) || hrRe.test(ln)) {
      lines[i] = blank(ln);
      continue;
    }
    ln = blankRunes(htmlRe, ln);
    ln = blankRunes(inlineCodeRe, ln);
    ln = cleanLinks(ln);
    // Remove emphasis before line-marker detection so a heading or
    // list marker wrapped in emphasis is still seen (DEFECT-1).
    ln = ln.split("**").join("  ").split("__").join("  ").split("`").join(" ");
    if (headingRe.test(ln)) {
      ln = blankMarker(headingRe, ln);
    }
    if (listRe.test(ln)) {
      stepLines.add(lineNo);
      ln = blankMarker(listRe, ln);
    }
    if (blockquotRe.test(ln)) {
      ln = blankMarker(blockquotRe, ln);
    }
    lines[i] = ln;
  }
  return { text: lines.join("\n"), stepLines };
}

module.exports = { clean };
