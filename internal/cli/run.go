// Package cli wires the nxtgo command line to the rest of the program.
package cli

import (
	"flag"
	"fmt"
	"io"
)

const (
	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2
)

// Run executes the CLI and returns the process exit code.
func Run(arguments []string, standardOutput, standardError io.Writer, version string) int {
	flags := flag.NewFlagSet("nxtgo", flag.ContinueOnError)
	flags.SetOutput(standardError)

	showVersion := flags.Bool("version", false, "print the version and exit")

	if err := flags.Parse(arguments); err != nil {
		return exitUsage
	}

	if *showVersion {
		if _, err := fmt.Fprintf(standardOutput, "nxtgo %s\n", version); err != nil {
			return exitFailure
		}
		return exitSuccess
	}

	flags.Usage()
	return exitUsage
}
