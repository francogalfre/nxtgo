// Package warnings renders what nxtgo could not type with certainty.
package warnings

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/ui"
)

// Item is one warning; Method and Hint may be empty.
type Item struct {
	File    string
	Method  string
	Message string
	Hint    string
}

func Render(theme ui.Theme, items []Item) string {
	var out strings.Builder

	for _, item := range items {
		location := item.File
		if item.Method != "" {
			location += " " + item.Method
		}

		out.WriteString("  " + marker(theme) + "  " + location + ": " + item.Message + "\n")

		if item.Hint != "" {
			out.WriteString(hintIndent(theme) + theme.Muted(item.Hint) + "\n")
		}
	}

	return out.String()
}

func marker(theme ui.Theme) string {
	if theme.Color() {
		return theme.Warning("▲")
	}

	return "warn"
}

func hintIndent(theme ui.Theme) string {
	if theme.Color() {
		return "     "
	}

	return "        "
}
