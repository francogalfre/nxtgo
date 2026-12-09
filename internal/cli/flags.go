package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/config"
)

type parsedFlags struct {
	overrides   config.Overrides
	yes         bool
	showVersion bool
}

// parseFlags returns done true when the process should exit now with exitCode.
func parseFlags(arguments []string, standardError io.Writer) (parsed parsedFlags, exitCode int, done bool) {
	flags := flag.NewFlagSet("nxtgo", flag.ContinueOnError)
	flags.SetOutput(standardError)

	flags.StringVar(&parsed.overrides.In, "in", "", "folder that holds the routes, such as app or src/app")
	flags.StringVar(&parsed.overrides.Out, "out", "", "folder the TypeScript files are written to")
	flags.BoolVar(&parsed.overrides.All, "all", false, "include every exported struct of the module")
	flags.BoolVar(&parsed.yes, "yes", false, "do not ask questions; use saved answers or defaults")
	flags.BoolVar(&parsed.showVersion, "version", false, "print the version and exit")

	zod := flags.Bool("zod", false, "generate Zod schemas")
	noZod := flags.Bool("no-zod", false, "do not generate Zod schemas")

	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return parsed, exitSuccess, true
		}

		return parsed, exitUsage, true
	}

	if flags.NArg() > 0 {
		fmt.Fprintf(standardError, "nxtgo: unexpected argument %q\n", flags.Arg(0))

		return parsed, exitUsage, true
	}

	if *zod && *noZod {
		fmt.Fprintln(standardError, "nxtgo: use either --zod or --no-zod, not both")

		return parsed, exitUsage, true
	}

	if *zod || *noZod {
		enabled := *zod
		parsed.overrides.Zod = &enabled
	}

	return parsed, exitSuccess, false
}
