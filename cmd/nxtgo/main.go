// Command nxtgo generates TypeScript types and Zod schemas from Next.js route.go handlers.
package main

import (
	"os"

	"github.com/francogalfre/nxtgo/internal/commands"
)

// version is overridden at release time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(commands.Run(os.Args[1:], os.Stdout, os.Stderr, version))
}
