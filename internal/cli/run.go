// Package cli wires the nxtgo command line to the rest of the program.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
)

const (
	exitSuccess = 0
	exitFailure = 1
	exitUsage   = 2
)

func Run(arguments []string, standardOutput, standardError io.Writer, version string) int {
	if len(arguments) > 0 && arguments[0] == "run" {
		arguments = arguments[1:]
	}

	flags := flag.NewFlagSet("nxtgo", flag.ContinueOnError)
	flags.SetOutput(standardError)

	showVersion := flags.Bool("version", false, "print the version and exit")
	inputDirectory := flags.String("in", ".", "project root that holds the app folder")
	outputDirectory := flags.String("out", "types/go", "folder the TypeScript files are written to")

	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitSuccess
		}

		return exitUsage
	}

	if flags.NArg() > 0 {
		fmt.Fprintf(standardError, "nxtgo: unexpected argument %q\n", flags.Arg(0))

		return exitUsage
	}

	if *showVersion {
		if _, err := fmt.Fprintf(standardOutput, "nxtgo %s\n", version); err != nil {
			return exitFailure
		}

		return exitSuccess
	}

	if err := generate(context.Background(), *inputDirectory, *outputDirectory, standardOutput); err != nil {
		fmt.Fprintf(standardError, "nxtgo: %v\n", err)

		return exitFailure
	}

	return exitSuccess
}
