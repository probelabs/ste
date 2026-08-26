package report

import (
	"fmt"
	"io"
	"strings"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-026

// Pretty writes diagnostics in a Rust-style format: a header with severity,
// rule id, and message; an arrow line with file, line, and column; the source
// line; a caret line under the span; and a help line with the suggestion.
//
//	error[modal-verb]: modal verb "shall" is not approved
//	 --> manual.md:1:5
//	  |
//	1 | You shall remove the valve.
//	  |     ^^^^^
//	  = help: use "must"
func Pretty(w io.Writer, d Document) error {
	for _, f := range d.Files {
		var srcLines []string
		if f.Source != "" {
			srcLines = strings.Split(f.Source, "\n")
		}
		for _, diag := range f.Diagnostics {
			if err := prettyOne(w, f.Path, srcLines, diag); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "%d files checked: %d errors, %d warnings\n",
		d.Summary.Files, d.Summary.Errors, d.Summary.Warnings)
	return err
}

func prettyOne(w io.Writer, path string, srcLines []string, diag ste.Diagnostic) error {
	sev := diag.Severity.String()
	if _, err := fmt.Fprintf(w, "%s[%s]: %s\n", sev, diag.Rule, diag.Message); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, " --> %s:%d:%d\n", path, diag.Line, diag.Column); err != nil {
		return err
	}
	if diag.Line < 1 || diag.Line > len(srcLines) {
		return prettyHelp(w, " ", diag)
	}
	src := srcLines[diag.Line-1]
	gutter := fmt.Sprintf("%d", diag.Line)
	pad := strings.Repeat(" ", len(gutter))
	if _, err := fmt.Fprintf(w, "%s |\n", pad); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "%s | %s\n", gutter, src); err != nil {
		return err
	}
	// Carets under the span. Columns are 1-based rune columns.
	length := diag.Length
	if length < 1 {
		length = 1
	}
	srcRunes := []rune(src)
	col := diag.Column
	if col < 1 {
		col = 1
	}
	if col > len(srcRunes)+1 {
		col = len(srcRunes) + 1
	}
	if col-1+length > len(srcRunes) {
		length = len(srcRunes) - col + 1
		if length < 1 {
			length = 1
		}
	}
	carets := strings.Repeat(" ", col-1) + strings.Repeat("^", length)
	if _, err := fmt.Fprintf(w, "%s | %s\n", pad, carets); err != nil {
		return err
	}
	return prettyHelp(w, pad, diag)
}

func prettyHelp(w io.Writer, pad string, diag ste.Diagnostic) error {
	if diag.Suggestion == "" {
		return nil
	}
	_, err := fmt.Fprintf(w, "%s = help: %s\n", pad, diag.Suggestion)
	return err
}
