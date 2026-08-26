// Package report renders Diagnostics as text, JSON, or SARIF.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"

	"github.com/probelabs/ste"
)

// Implements: SW-REQ-005, SW-REQ-007

// DiagnosticsSchema is the JSON output format identifier.
const DiagnosticsSchema = "ste-diagnostics/v1"

// FileResult holds the diagnostics of one input file.
type FileResult struct {
	Path        string           `json:"path"`
	Diagnostics []ste.Diagnostic `json:"diagnostics"`
	// Source is the file content for snippet rendering. Not serialized.
	Source string `json:"-"`
}

// Summary aggregates a run.
type Summary struct {
	Files    int `json:"files"`
	Errors   int `json:"errors"`
	Warnings int `json:"warnings"`
}

// Document is the ste-diagnostics/v1 machine output.
type Document struct {
	Schema  string       `json:"schema"`
	Tool    string       `json:"tool"`
	Version string       `json:"version"`
	Files   []FileResult `json:"files"`
	Summary Summary      `json:"summary"`
}

// Build assembles the output document from per-file results.
func Build(toolVersion string, files []FileResult) Document {
	doc := Document{Schema: DiagnosticsSchema, Tool: "ste", Version: toolVersion, Files: files}
	if doc.Files == nil {
		doc.Files = []FileResult{}
	}
	doc.Summary.Files = len(files)
	for _, f := range files {
		for _, d := range f.Diagnostics {
			switch d.Severity {
			case ste.SeverityError:
				doc.Summary.Errors++
			case ste.SeverityWarning:
				doc.Summary.Warnings++
			}
		}
	}
	return doc
}

type diagnosticJSON struct {
	Rule       string `json:"rule"`
	Severity   string `json:"severity"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion,omitempty"`
	Line       int    `json:"line"`
	Column     int    `json:"column"`
	Length     int    `json:"length,omitempty"`
}

// marshal files with the severity rendered as a string.
func (d Document) MarshalJSON() ([]byte, error) {
	type fileJSON struct {
		Path        string           `json:"path"`
		Diagnostics []diagnosticJSON `json:"diagnostics"`
	}
	files := make([]fileJSON, 0, len(d.Files))
	for _, f := range d.Files {
		ds := make([]diagnosticJSON, 0, len(f.Diagnostics))
		for _, diag := range f.Diagnostics {
			ds = append(ds, diagnosticJSON{
				Rule:       diag.Rule,
				Severity:   diag.Severity.String(),
				Message:    diag.Message,
				Suggestion: diag.Suggestion,
				Line:       diag.Line,
				Column:     diag.Column,
				Length:     diag.Length,
			})
		}
		files = append(files, fileJSON{Path: f.Path, Diagnostics: ds})
	}
	return json.Marshal(struct {
		Schema  string     `json:"schema"`
		Tool    string     `json:"tool"`
		Version string     `json:"version"`
		Files   []fileJSON `json:"files"`
		Summary Summary    `json:"summary"`
	}{d.Schema, d.Tool, d.Version, files, d.Summary})
}

// JSON writes the ste-diagnostics/v1 document.
func JSON(w io.Writer, d Document) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(d)
}

// Text writes human-readable diagnostics, one per line, in a stable order.
func Text(w io.Writer, d Document) error {
	for _, f := range d.Files {
		for _, diag := range f.Diagnostics {
			if _, err := fmt.Fprintf(w, "%s:%d:%d: %s [%s] %s\n",
				f.Path, diag.Line, diag.Column, diag.Severity, diag.Rule, diag.Message); err != nil {
				return err
			}
		}
	}
	_, err := fmt.Fprintf(w, "%d files checked: %d errors, %d warnings\n",
		d.Summary.Files, d.Summary.Errors, d.Summary.Warnings)
	return err
}

// SARIF writes findings as a SARIF version 2.1.0 log. Each diagnostic becomes
// one result with ruleId, level, message, and region.
func SARIF(w io.Writer, d Document) error {
	type region struct {
		StartLine   int `json:"startLine"`
		StartColumn int `json:"startColumn"`
	}
	type location struct {
		PhysicalLocation struct {
			ArtifactLocation struct {
				URI string `json:"uri"`
			} `json:"artifactLocation"`
			Region region `json:"region"`
		} `json:"physicalLocation"`
	}
	type result struct {
		RuleID  string `json:"ruleId"`
		Level   string `json:"level"`
		Message struct {
			Text string `json:"text"`
		} `json:"message"`
		Locations []location `json:"locations"`
	}
	type sarifRun struct {
		Tool struct {
			Driver struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"driver"`
		} `json:"tool"`
		Results []result `json:"results"`
	}
	type sarifLog struct {
		Schema  string     `json:"$schema"`
		Version string     `json:"version"`
		Runs    []sarifRun `json:"runs"`
	}

	log := sarifLog{
		Schema:  "https://json.schemastore.org/sarif-2.1.0.json",
		Version: "2.1.0",
		Runs:    []sarifRun{{}},
	}
	log.Runs[0].Tool.Driver.Name = "ste"
	log.Runs[0].Tool.Driver.Version = d.Version
	for _, f := range d.Files {
		// stable order inside one file
		diags := append([]ste.Diagnostic(nil), f.Diagnostics...)
		sort.SliceStable(diags, func(i, j int) bool {
			if diags[i].Line != diags[j].Line {
				return diags[i].Line < diags[j].Line
			}
			return diags[i].Rule < diags[j].Rule
		})
		for _, diag := range diags {
			r := result{RuleID: diag.Rule}
			switch diag.Severity {
			case ste.SeverityError:
				r.Level = "error"
			case ste.SeverityWarning:
				r.Level = "warning"
			default:
				r.Level = "note"
			}
			r.Message.Text = diag.Message
			loc := location{}
			loc.PhysicalLocation.ArtifactLocation.URI = f.Path
			loc.PhysicalLocation.Region = region{StartLine: diag.Line, StartColumn: diag.Column}
			r.Locations = []location{loc}
			log.Runs[0].Results = append(log.Runs[0].Results, r)
		}
	}
	if log.Runs[0].Results == nil {
		log.Runs[0].Results = []result{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(log)
}
