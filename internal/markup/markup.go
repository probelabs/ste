// Package markup removes markdown syntax from source text before validation.
// It blanks out code fences, inline code, HTML comments, and markup tokens
// with spaces so that line and column positions do not move. It reports which
// lines start a list item so the splitter can mark procedure steps.
package markup

import (
	"regexp"
	"strings"
)

// Implements: SW-REQ-011, SYS-REQ-006

// Result is cleaned text plus the set of lines that start a list item.
type Result struct {
	Text      string
	StepLines map[int]bool
}

var (
	fenceRe      = regexp.MustCompile("^\\s*```")
	htmlRe       = regexp.MustCompile("<!--.*?-->")
	linkRe       = regexp.MustCompile("!?\\[([^]]*)\\]\\([^)]*\\)")
	listRe       = regexp.MustCompile("^(\\s*)([-*+]|\\d+[.)])\\s+")
	inlineCodeRe = regexp.MustCompile("`[^`]*`")
	headingRe    = regexp.MustCompile("^(\\s*)#{1,6}\\s+")
	blockquotRe  = regexp.MustCompile("^(\\s*)>\\s?")
	tableRe      = regexp.MustCompile("^\\s*\\|")
	hrRe         = regexp.MustCompile(`^\s*([-*_]\s*){3,}$`)
)

// Clean strips markdown syntax from src. Code fences and their content are
// blanked out. Inline code, HTML comments, heading markers, list markers,
// blockquote markers, and link syntax are replaced with spaces, except link
// text, which stays. Emphasis markers are removed.
func Clean(src string) Result {
	lines := strings.Split(src, "\n")
	stepLines := map[int]bool{}
	inFence := false
	for i, ln := range lines {
		lineNo := i + 1
		if fenceRe.MatchString(ln) {
			inFence = !inFence
			lines[i] = blank(ln)
			continue
		}
		if inFence {
			lines[i] = blank(ln)
			continue
		}
		// Tables and horizontal rules are not prose: blank the whole line.
		if tableRe.MatchString(ln) || hrRe.MatchString(ln) {
			lines[i] = blank(ln)
			continue
		}
		ln = blankRunes(htmlRe, ln)
		ln = blankRunes(inlineCodeRe, ln)
		ln = cleanLinks(ln)
		// Remove emphasis before line-marker detection so a heading or
		// list marker wrapped in emphasis is still seen (DEFECT-1).
		ln = strings.NewReplacer("**", "  ", "__", "  ", "`", " ").Replace(ln)
		if headingRe.MatchString(ln) {
			ln = blankMarker(headingRe, ln)
		}
		if listRe.MatchString(ln) {
			stepLines[lineNo] = true
			ln = blankMarker(listRe, ln)
		}
		if blockquotRe.MatchString(ln) {
			ln = blankMarker(blockquotRe, ln)
		}
		lines[i] = ln
	}
	return Result{Text: strings.Join(lines, "\n"), StepLines: stepLines}
}

// blank replaces every non-newline rune with a space.
func blank(s string) string {
	return strings.Repeat(" ", len([]rune(s)))
}

// blankRunes replaces every match of re with spaces.
func blankRunes(re *regexp.Regexp, s string) string {
	return re.ReplaceAllStringFunc(s, blank)
}

// cleanLinks keeps link text and blanks the rest of the link syntax. Image
// syntax is blanked entirely.
func cleanLinks(s string) string {
	return linkRe.ReplaceAllStringFunc(s, func(m string) string {
		groups := linkRe.FindStringSubmatch(m)
		if strings.HasPrefix(m, "!") {
			return blank(m)
		}
		var b strings.Builder
		b.WriteString(groups[1])
		b.WriteString(strings.Repeat(" ", len(m)-len([]rune(groups[1]))))
		return b.String()
	})
}

// blankMarker blanks the line-leading marker matched by re, keeping the
// position of the text that follows it.
func blankMarker(re *regexp.Regexp, s string) string {
	m := re.FindString(s)
	return strings.Repeat(" ", len([]rune(m))) + s[len(m):]
}
