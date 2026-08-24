package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/probelabs/ste"
	"github.com/spf13/cobra"
)

// Implements: SW-REQ-004

func newDictionaryCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "dictionary",
		Short: "Inspect and validate dictionary files",
	}
	inspect := &cobra.Command{
		Use:   "inspect <file>",
		Short: "Validate a ste-dictionary/v1 file and print its stats",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := ste.LoadDictionary(args[0])
			if err != nil {
				return &cliError{
					msg:  err.Error(),
					hint: "fix the file; each entry needs word, part_of_speech, and approved",
				}
			}
			switch format {
			case "text":
				fmt.Printf("%s: valid ste-dictionary/v1, %d entries\n", args[0], d.Len())
			case "json":
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(map[string]any{
					"path":    args[0],
					"valid":   true,
					"schema":  "ste-dictionary/v1",
					"entries": d.Len(),
				})
			default:
				return &cliError{msg: fmt.Sprintf("unknown format %q", format), hint: "use one of: text, json"}
			}
			return nil
		},
	}
	inspect.Flags().StringVar(&format, "format", "text", "output format: text|json")
	cmd.AddCommand(inspect)
	return cmd
}
