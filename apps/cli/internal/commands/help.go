package commands

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

// helpText is the help shown by --help and after an unknown flag.
func helpText(theme terminal.Theme) string {
	var builder strings.Builder

	builder.WriteString(theme.Bold("nxtgo") + " generates TypeScript types and Zod schemas from your Next.js route.go files\n")
	builder.WriteString("\n")
	builder.WriteString(theme.Bold("Usage:") + "\n")
	builder.WriteString("  npx nxtgo [flags]\n")
	builder.WriteString("\n")
	builder.WriteString(theme.Bold("Flags:") + "\n")
	builder.WriteString(helpFlags)
	builder.WriteString("\n")
	builder.WriteString(theme.Bold("Examples:") + "\n")
	builder.WriteString(helpExamples)

	return builder.String()
}

const helpFlags = `  --in <dir>     folder that holds the routes, such as app or src/app
  --out <dir>    folder the TypeScript files are written to
  --zod          generate Zod schemas
  --no-zod       do not generate Zod schemas
  --all          include every exported non-interface type of the packages your routes import
  --yes          do not ask questions; use saved answers or defaults
  --watch        regenerate when Go files change
  --check        write nothing; exit 1 when the generated types are out of date
  --version      print the version and exit
  --help         show this help
`

const helpExamples = `  npx nxtgo                ask a few questions the first time, then generate
  npx nxtgo --watch        regenerate on every change, next to next dev
  npx nxtgo --check        fail in CI when the generated types are out of date
`
