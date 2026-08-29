package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/probelabs/ste"
	"github.com/probelabs/ste/internal/config"
	"github.com/probelabs/ste/internal/report"
	"github.com/probelabs/ste/internal/rules"
	"github.com/spf13/cobra"
)

// Implements: SYS-REQ-001, SYS-REQ-002, SW-REQ-006, SW-REQ-024, SW-REQ-027, INT-REQ-003

func newCheckCmd() *cobra.Command {
	var format, dictPath, configPath string
	var useSample, noDict, noConfig, forceMarkdown, forcePlain bool
	cmd := &cobra.Command{
		Use:   "check <file>...",
		Short: "Check files against ASD-STE100 rules",
		Long: `Check reads each file, validates its text, and prints diagnostics.

Use "-" to read from standard input. Markdown files (.md) are parsed as
markdown: code fences and markup are ignored and list items count as
procedure steps. Output formats: pretty (default, Rust-style source
snippets), text (flat lines), json (ste-diagnostics/v1), sarif (2.1.0).

The CLI reads ste.yaml from the working directory upward. Use --config to
give an explicit path or --no-config to disable discovery.

Exit codes: 0 no findings, 1 findings, 2 execution error.`,
		Example: `  ste check manual.md
  ste check --format json docs/*.md
  cat procedure.txt | ste check - --dictionary ste.json`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := ste.DefaultOptions()
			cfg, err := loadConfig(configPath, noConfig)
			if err != nil {
				return err
			}
			var disabled map[string]bool
			var severityOverrides map[string]string
			if cfg != nil {
				disabled, severityOverrides = cfg.Apply(&opts)
			}

			dict, err := loadDictionary(dictPath, useSample, noDict)
			if err != nil {
				return err
			}
			if dict == nil && format == "text" {
				fmt.Fprintln(os.Stderr, "note: dictionary disabled; dictionary-based rules are off")
			}
			if dict != nil && cfg != nil {
				dict.AddTechnicalNames(cfg.TechnicalNames)
			}

			catalog := filterRules(rules.Catalog(), disabled)
			v := ste.NewValidator(&ste.Env{Dict: dict, Opts: opts}, catalog...)

			var files []report.FileResult
			for _, path := range args {
				content, err := readInput(path)
				if err != nil {
					return err
				}
				doc := parseInput(path, content, forceMarkdown, forcePlain)
				diags := v.Validate(doc)
				diags = applySeverityOverrides(diags, severityOverrides)
				//mcdc:ignore:defensive diags == nil=T => T -- Validator.Validate always returns a non-nil slice (dedupeWordForms allocates the output) and applySeverityOverrides preserves it [reviewed: REVIEW-110]
			if diags == nil {
					diags = []ste.Diagnostic{}
				}
				name := path
				if path == "-" {
					name = "stdin"
				}
				files = append(files, report.FileResult{Path: name, Diagnostics: diags, Source: content})
			}

			doc := report.Build(version, files)
			switch format {
			case "pretty":
				if err := report.Pretty(os.Stdout, doc); err != nil {
					return err
				}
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
					hint: "use one of: pretty, text, json, sarif",
				}
			}
			if n := doc.Summary.Errors + doc.Summary.Warnings; n > 0 {
				return &findingsError{n: n}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "pretty", "output format: pretty|text|json|sarif")
	cmd.Flags().StringVar(&dictPath, "dictionary", os.Getenv("STE_DICTIONARY"),
		"path to a ste-dictionary/v1 JSON file (default: embedded Issue 9 dictionary)")
	cmd.Flags().BoolVar(&useSample, "sample-dictionary", false,
		"use the embedded sample dictionary (demos and tests only)")
	cmd.Flags().BoolVar(&noDict, "no-dictionary", false,
		"disable dictionary-based rules")
	cmd.Flags().StringVar(&configPath, "config", "", "path to ste.yaml (default: discover upward)")
	cmd.Flags().BoolVar(&noConfig, "no-config", false, "do not read any ste.yaml")
	cmd.Flags().BoolVar(&forceMarkdown, "markdown", false, "parse input as markdown")
	cmd.Flags().BoolVar(&forcePlain, "plain", false, "parse input as plain text")
	return cmd
}

// loadConfig resolves ste.yaml from the flag or upward discovery.
func loadConfig(path string, disabled bool) (*config.File, error) {
	if disabled {
		return nil, nil
	}
	if path == "" {
		cwd, err := os.Getwd()
		//mcdc:ignore:defensive err != nil=T => T -- os.Getwd only fails when the working directory was deleted out from under the process; unreachable in any runnable environment [reviewed: REVIEW-71]
		if err != nil {
			return nil, nil
		}
		path = config.Discover(cwd)
		if path == "" {
			return nil, nil
		}
	}
	f, err := config.Load(path)
	if err != nil {
		return nil, &cliError{
			msg:  err.Error(),
			hint: "fix ste.yaml or run with --no-config",
		}
	}
	return f, nil
}

// filterRules drops disabled rules from the catalog.
func filterRules(catalog []ste.Rule, disabled map[string]bool) []ste.Rule {
	out := catalog[:0]
	for _, r := range catalog {
		if !disabled[r.ID()] {
			out = append(out, r)
		}
	}
	return out
}

// applySeverityOverrides rewrites severities from the config map.
func applySeverityOverrides(diags []ste.Diagnostic, overrides map[string]string) []ste.Diagnostic {
	for i, d := range diags {
		if sev, ok := overrides[d.Rule]; ok {
			if parsed, ok := ste.SeverityFromString(sev); ok {
				diags[i].Severity = parsed
			}
		}
	}
	return diags
}

// parseInput parses content as markdown or plain text.
func parseInput(path, content string, forceMarkdown, forcePlain bool) *ste.Document {
	markdown := forceMarkdown
	if !markdown && !forcePlain {
		ext := strings.ToLower(filepath.Ext(path))
		markdown = ext == ".md" || ext == ".markdown"
	}
	if markdown {
		return ste.ParseMarkdown(content)
	}
	return ste.Parse(content)
}

// loadDictionary resolves the dictionary: --no-dictionary disables it,
// --sample-dictionary picks the sample, --dictionary/STE_DICTIONARY picks a
// file, and the embedded Issue 9 dictionary is the default.
// Implements: SW-REQ-028, SW-REQ-030, SW-REQ-031, SW-REQ-032
func loadDictionary(path string, useSample, noDict bool) (*ste.Dictionary, error) {
	if noDict {
		return nil, nil
	}
	if useSample {
		d, err := ste.SampleDictionary()
		//mcdc:ignore:defensive err != nil=T => T -- the sample JSON is embedded at build time; a corrupt embed cannot occur at runtime and dictionary tests pin the bytes [reviewed: REVIEW-72]
		if err != nil {
			return nil, &cliError{msg: err.Error(), hint: "the embedded sample is corrupt; file a bug"}
		}
		return d, nil
	}
	if path == "" {
		d, err := ste.FullDictionary()
		//mcdc:ignore:defensive err != nil=T => T -- the Issue 9 JSON is embedded at build time; a corrupt embed cannot occur at runtime and dictionary tests pin the bytes [reviewed: REVIEW-72]
		if err != nil {
			return nil, &cliError{msg: err.Error(), hint: "the embedded dictionary is corrupt; file a bug"}
		}
		return d, nil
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
