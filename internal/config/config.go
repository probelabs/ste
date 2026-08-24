// Package config loads the ste.yaml project config: technical names, rule
// toggles, limits, units, and the approved punctuation set.
package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/probelabs/ste"
	"gopkg.in/yaml.v3"
)

// Implements: SW-REQ-022, SW-REQ-023, SW-REQ-024, SYS-REQ-008

// File is the ste.yaml schema.
type File struct {
	Limits struct {
		InstructionWords   int `yaml:"instruction_words"`
		DescriptiveWords   int `yaml:"descriptive_words"`
		NounClusterWords   int `yaml:"noun_cluster_words"`
		ParagraphSentences int `yaml:"paragraph_sentences"`
	} `yaml:"limits"`
	TechnicalNames []string `yaml:"technical_names"`
	Units          []string `yaml:"units"`
	// PunctuationAllowed lists approved punctuation marks as characters.
	PunctuationAllowed []string `yaml:"punctuation_allowed"`
	Rules              struct {
		Disable  []string          `yaml:"disable"`
		Severity map[string]string `yaml:"severity"`
	} `yaml:"rules"`
}

// Load reads and validates a ste.yaml file. A malformed file returns an error
// that names the file and the invalid key where possible.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config %s: %w", path, err)
	}
	var f File
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("config %s: invalid YAML: %w", path, err)
	}
	known := map[string]bool{
		"error": true, "warning": true, "info": true,
	}
	for rule, sev := range f.Rules.Severity {
		if !known[sev] {
			return nil, fmt.Errorf("config %s: rules.severity.%s: unknown severity %q", path, rule, sev)
		}
	}
	return &f, nil
}

// Discover finds ste.yaml from dir upward. It returns "" when none exists.
func Discover(dir string) string {
	for {
		p := filepath.Join(dir, "ste.yaml")
		if _, err := os.Stat(p); err == nil {
			return p
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Apply merges the config into opts and returns the disabled rule ids and
// severity overrides.
func (f *File) Apply(opts *ste.Options) (disabled map[string]bool, severity map[string]string) {
	if f.Limits.InstructionWords > 0 {
		opts.InstructionWords = f.Limits.InstructionWords
	}
	if f.Limits.DescriptiveWords > 0 {
		opts.DescriptiveWords = f.Limits.DescriptiveWords
	}
	if f.Limits.NounClusterWords > 0 {
		opts.NounClusterWords = f.Limits.NounClusterWords
	}
	if f.Limits.ParagraphSentences > 0 {
		opts.ParagraphSentences = f.Limits.ParagraphSentences
	}
	if len(f.Units) > 0 {
		opts.Units = f.Units
	}
	if len(f.PunctuationAllowed) > 0 {
		opts.AllowedPunctuation = nil
		for _, p := range f.PunctuationAllowed {
			for _, r := range p {
				opts.AllowedPunctuation = append(opts.AllowedPunctuation, r)
			}
		}
	}
	disabled = map[string]bool{}
	for _, id := range f.Rules.Disable {
		disabled[id] = true
	}
	return disabled, f.Rules.Severity
}
