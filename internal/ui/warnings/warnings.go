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

		out.WriteString("  " + theme.Warning("warn") + "  " + location + ": " + item.Message + "\n")

		if item.Hint != "" {
			out.WriteString("        " + theme.Muted(item.Hint) + "\n")
		}
	}

	return out.String()
}
