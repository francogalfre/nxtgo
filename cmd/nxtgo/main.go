// Command nxtgo generates TypeScript types and Zod schemas from Next.js route.go handlers.
package main

import (
	"os"
	"runtime/debug"
	"strings"

	"github.com/francogalfre/nxtgo/internal/commands"
)

// version is overridden at release time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(commands.Run(os.Args[1:], os.Stdout, os.Stderr, releaseVersion()))
}

// releaseVersion is the ldflags version, or the module version for go install builds.
func releaseVersion() string {
	if version != "dev" {
		return version
	}

	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return version
	}

	return strings.TrimPrefix(info.Main.Version, "v")
}
