// Command ste is the CLI front end for the ste validation library.
//
// Implements: SW-REQ-006, INT-REQ-003
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// version is set with -ldflags "-X main.version=...".
var version = "1.2.0"

// Exit codes are the machine contract. Do not change them lightly.
const (
	exitClean    = 0 // no findings
	exitFindings = 1 // check found diagnostics
	exitError    = 2 // execution error
)

// cliError is an execution error with a next-action hint for the operator or
// agent that reads stderr.
type cliError struct {
	msg  string
	hint string
}

func (e *cliError) Error() string { return e.msg }

func main() {
	os.Exit(runCLI())
}

// runCLI executes the root command and returns the process exit code.
// Keeping os.Exit in main makes the control flow testable in-process.
func runCLI() int {
	root := newRootCmd()
	root.SilenceUsage = true
	root.SilenceErrors = true
	if err := root.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		if ce, ok := err.(*cliError); ok && ce.hint != "" {
			fmt.Fprintf(os.Stderr, "hint: %s\n", ce.hint)
		}
		if ec, ok := err.(interface{ ExitCode() int }); ok {
			return ec.ExitCode()
		}
		return exitError
	}
	return exitClean
}

// findingsError carries the findings exit code up to main.
type findingsError struct{ n int }

func (e *findingsError) Error() string { return fmt.Sprintf("%d findings", e.n) }
func (e *findingsError) ExitCode() int { return exitFindings }

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "ste",
		Short: "Validate text against ASD-STE100 Simplified Technical English",
		Long: `ste checks text against ASD-STE100 writing rules and a dictionary of
approved words.

The CLI is built for scripts and AI agents:
  - every command accepts --format json for machine-readable output
  - exit codes are stable: 0 clean, 1 findings, 2 execution error
  - errors on stderr name the next action after "hint:"

An ASD-STE100 Issue 9 dictionary ships embedded and is the default
(see THIRD_PARTY_NOTICES.md for provenance and attribution). Override it
with --dictionary or STE_DICTIONARY, or pass --no-dictionary to disable
the dictionary-based rules.`,
	}
	root.AddCommand(
		newCheckCmd(),
		newRulesCmd(),
		newDictionaryCmd(),
		newVersionCmd(),
	)
	return root
}
