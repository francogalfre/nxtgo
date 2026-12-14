package commands

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/terminal"
)

type parsedFlags struct {
	overrides   configuration.Overrides
	yes         bool
	watch       bool
	check       bool
	showVersion bool
}

// parseFlags returns done true when the process should exit now with exitCode.
func parseFlags(arguments []string, standardError io.Writer) (parsed parsedFlags, exitCode int, done bool) {
	flags := flag.NewFlagSet("nxtgo", flag.ContinueOnError)
	flags.SetOutput(standardError)
	flags.Usage = func() {
		fmt.Fprint(standardError, helpText(terminal.ForWriter(standardError)))
	}

	flags.StringVar(&parsed.overrides.In, "in", "", "folder that holds the routes, such as app or src/app")
	flags.StringVar(&parsed.overrides.Out, "out", "", "folder the TypeScript files are written to")
	flags.BoolVar(&parsed.overrides.All, "all", false, "include every exported non-interface type of the packages your routes import")
	flags.BoolVar(&parsed.yes, "yes", false, "do not ask questions; use saved answers or defaults")
	flags.BoolVar(&parsed.watch, "watch", false, "regenerate when Go files change")
	flags.BoolVar(&parsed.check, "check", false, "write nothing and exit 1 when the generated types are out of date")
	flags.BoolVar(&parsed.showVersion, "version", false, "print the version and exit")

	zod := flags.Bool("zod", false, "generate Zod schemas")
	noZod := flags.Bool("no-zod", false, "do not generate Zod schemas")

	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return parsed, exitSuccess, true
		}

		return parsed, exitUsage, true
	}

	if message := usageProblem(flags, parsed, *zod, *noZod); message != "" {
		fmt.Fprintln(standardError, message)

		return parsed, exitUsage, true
	}

	if *zod || *noZod {
		enabled := *zod
		parsed.overrides.Zod = &enabled
	}

	return parsed, exitSuccess, false
}

// usageProblem is the message for a bad combination of arguments, or empty when they are fine.
func usageProblem(flags *flag.FlagSet, parsed parsedFlags, zod, noZod bool) string {
	switch {
	case flags.NArg() > 0:
		return fmt.Sprintf("nxtgo: unexpected argument %q", flags.Arg(0))
	case zod && noZod:
		return "nxtgo: use either --zod or --no-zod, not both"
	case parsed.watch && parsed.check:
		return "nxtgo: use either --watch or --check, not both"
	}

	return ""
}
