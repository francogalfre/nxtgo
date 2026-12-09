// Package cli wires the nxtgo command line to the rest of the program.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/wizard/ask"
)

const (
	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2
	exitAborted = 130
)

func Run(arguments []string, standardOutput, standardError io.Writer, version string) int {
	if len(arguments) > 0 && arguments[0] == "run" {
		arguments = arguments[1:]
	}

	parsed, exitCode, done := parseFlags(arguments, standardError)
	if done {
		return exitCode
	}

	if parsed.showVersion {
		fmt.Fprintf(standardOutput, "nxtgo %s\n", version)

		return exitSuccess
	}

	theme := ui.ForWriter(standardOutput)
	environment := environment{
		standardOutput: standardOutput,
		theme:          theme,
		interactive:    !parsed.yes && ui.IsTerminal(os.Stdin) && ui.IsTerminal(standardOutput),
		version:        version,
		ask: func(suggested config.Config) (config.Config, error) {
			return ask.Run(standardOutput, theme, suggested)
		},
	}

	if err := execute(context.Background(), parsed.overrides, environment); err != nil {
		if ask.Aborted(err) {
			fmt.Fprintln(standardError, "nxtgo: cancelled, nothing was written")

			return exitAborted
		}

		fmt.Fprintf(standardError, "nxtgo: %v\n", err)

		return exitFailure
	}

	return exitSuccess
}
