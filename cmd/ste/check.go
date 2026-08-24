package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/probelabs/ste"
	"github.com/probelabs/ste/internal/report"
	"github.com/probelabs/ste/internal/rules"
	"github.com/spf13/cobra"
)

// Implements: SYS-REQ-001, SYS-REQ-002, SW-REQ-006, INT-REQ-003

func newCheckCmd() *cobra.Command {
	var format, dictPath string
	var useSample bool
	cmd := &cobra.Command{
		Use:   "check <file>...",
		Short: "Check files against ASD-STE100 rules",
		Long: `Check reads each file, validates its text, and prints diagnostics.

Use "-" to read from standard input. Output formats: text (default), json
(ste-diagnostics/v1), sarif (2.1.0).

Exit codes: 0 no findings, 1 findings, 2 execution error.`,
		Example: `  ste check manual.md
  ste check --format json docs/*.md
  cat procedure.txt | ste check - --dictionary ste.json`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			dict, err := loadDictionary(dictPath, useSample)
			if err != nil {
				return err
			}
			if dict == nil && format == "text" {
				fmt.Fprintln(os.Stderr, "note: no dictionary given; the approved-words rule is disabled")
			}
			v := ste.NewValidator(dict, rules.Catalog()...)

			var files []report.FileResult
			for _, path := range args {
				content, err := readInput(path)
				if err != nil {
					return err
				}
				diags := v.Validate(ste.Parse(content))
				if diags == nil {
					diags = []ste.Diagnostic{}
				}
				name := path
				if path == "-" {
					name = "stdin"
				}
				files = append(files, report.FileResult{Path: name, Diagnostics: diags})
			}

			doc := report.Build(version, files)
			switch format {
			case "text":
				if err := report.Text(os.Stdout, doc); err != nil {
					return err
				}
			case "json":
				if err := report.JSON(os.Stdout, doc); err != nil {
					return err
				}
			case "sarif":
				if err := report.SARIF(os.Stdout, doc); err != nil {
					return err
				}
			default:
				return &cliError{
					msg:  fmt.Sprintf("unknown format %q", format),
					hint: "use one of: text, json, sarif",
				}
			}
			if n := doc.Summary.Errors + doc.Summary.Warnings; n > 0 {
				return &findingsError{n: n}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text|json|sarif")
	cmd.Flags().StringVar(&dictPath, "dictionary", os.Getenv("STE_DICTIONARY"),
		"path to a ste-dictionary/v1 JSON file (default: STE_DICTIONARY)")
	cmd.Flags().BoolVar(&useSample, "sample-dictionary", false,
		"use the embedded sample dictionary (demos and tests only)")
	return cmd
}

// loadDictionary resolves the dictionary from the flag, then the environment.
func loadDictionary(path string, useSample bool) (*ste.Dictionary, error) {
	if useSample {
		d, err := ste.SampleDictionary()
		if err != nil {
			return nil, &cliError{msg: err.Error(), hint: "the embedded sample is corrupt; file a bug"}
		}
		return d, nil
	}
	if path == "" {
		return nil, nil
	}
	d, err := ste.LoadDictionary(path)
	if err != nil {
		return nil, &cliError{
			msg:  err.Error(),
			hint: "supply a ste-dictionary/v1 JSON file; run `ste dictionary inspect <file>` to verify it",
		}
	}
	return d, nil
}

func readInput(path string) (string, error) {
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(os.Stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		if path == "-" {
			return "", &cliError{msg: "reading stdin: " + err.Error()}
		}
		if os.IsNotExist(err) {
			return "", &cliError{
				msg:  fmt.Sprintf("file not found: %s", path),
				hint: "check the path, or pipe text on stdin with `ste check -`",
			}
		}
		return "", &cliError{msg: fmt.Sprintf("reading %s: %s", path, err)}
	}
	return strings.TrimPrefix(string(data), "\ufeff"), nil
}
