// Package commands wires the nxtgo command line to the rest of the program.
package commands

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/questions"
	"github.com/francogalfre/nxtgo/internal/terminal"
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

	environment := newEnvironment(parsed, standardOutput, version)

	if err := execute(context.Background(), parsed.overrides, environment); err != nil {
		if questions.Aborted(err) {
			fmt.Fprintln(standardError, "nxtgo: cancelled, nothing was written")

			return exitAborted
		}

		fmt.Fprintf(standardError, "nxtgo: %v\n", err)

		return exitFailure
	}

	return exitSuccess
}

func newEnvironment(parsed parsedFlags, standardOutput io.Writer, version string) environment {
	runMode := modeGenerate
	if parsed.check {
		runMode = modeCheck
	}

	if parsed.watch {
		runMode = modeWatch
	}

	theme := terminal.ForWriter(standardOutput)

	return environment{
		standardOutput: standardOutput,
		theme:          theme,
		interactive:    !parsed.yes && !parsed.check && terminal.IsTerminal(os.Stdin) && terminal.IsTerminal(standardOutput),
		mode:           runMode,
		version:        version,
		ask: func(suggested configuration.Config) (configuration.Config, error) {
			return questions.Run(standardOutput, theme, suggested)
		},
	}
}
