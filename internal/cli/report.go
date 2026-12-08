package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/francogalfre/nxtgo/internal/discover"
	"github.com/francogalfre/nxtgo/internal/gen"
)

func report(result gen.Result, discovered []discover.Warning, elapsed time.Duration) string {
	var out strings.Builder

	fmt.Fprintf(&out, "nxtgo  %d routes, %d types generated in %.1fs\n", result.Routes, result.Types, elapsed.Seconds())

	for _, warning := range discovered {
		fmt.Fprintf(&out, "  warn  %s: %s\n", warning.Directory, warning.Message)
	}

	for _, warning := range result.Warnings {
		fmt.Fprintf(&out, "  warn  %s %s: %s\n        %s\n", warning.File, warning.Method, warning.Message, warning.Hint)
	}

	return out.String()
}
