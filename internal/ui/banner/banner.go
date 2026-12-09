// Package banner renders the logo shown on the first run.
package banner

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/ui"
)

var logoLines = []string{
	"┌┐┌─┐ ┬┌┬┐┌─┐┌─┐",
	"│││┌┴┬┘ │ │ ┬│ │",
	"┘└┘┴ └─ ┴ └─┘└─┘",
}

// Render returns the logo with a line below it that holds the version.
func Render(theme ui.Theme, version string) string {
	var out strings.Builder

	for _, line := range logoLines {
		out.WriteString("  " + theme.Accent(line) + "\n")
	}

	out.WriteString("  " + theme.Muted("Go route types for Next.js  "+version) + "\n")

	return out.String()
}
