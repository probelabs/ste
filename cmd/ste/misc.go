package main

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/probelabs/ste/internal/rules"
	"github.com/spf13/cobra"
)

// Implements: SYS-REQ-005

func newRulesCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "rules",
		Short: "List the rules in the catalog",
		RunE: func(cmd *cobra.Command, args []string) error {
			catalog := rules.Catalog()
			switch format {
			case "text":
				tw := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
				fmt.Fprintln(tw, "RULE\tSTE SECTION\tDESCRIPTION")
				for _, r := range catalog {
					fmt.Fprintf(tw, "%s\t%s\t%s\n", r.ID(), r.Section(), r.Description())
				}
				return tw.Flush()
			case "json":
				type ruleJSON struct {
					ID          string `json:"id"`
					Section     string `json:"section"`
					Description string `json:"description"`
				}
				out := struct {
					Rules []ruleJSON `json:"rules"`
				}{Rules: []ruleJSON{}}
				for _, r := range catalog {
					out.Rules = append(out.Rules, ruleJSON{ID: r.ID(), Section: r.Section(), Description: r.Description()})
				}
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(out)
			default:
				return &cliError{msg: fmt.Sprintf("unknown format %q", format), hint: "use one of: text, json"}
			}
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text|json")
	return cmd
}

func newVersionCmd() *cobra.Command {
	var format string
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the ste version",
		RunE: func(cmd *cobra.Command, args []string) error {
			switch format {
			case "text":
				fmt.Printf("ste version %s\n", version)
			case "json":
				enc := json.NewEncoder(os.Stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(map[string]string{"tool": "ste", "version": version})
			default:
				return &cliError{msg: fmt.Sprintf("unknown format %q", format), hint: "use one of: text, json"}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "text", "output format: text|json")
	return cmd
}
