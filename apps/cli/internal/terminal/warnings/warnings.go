// Package warnings renders what nxtgo could not type with certainty.
package warnings

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

// Item is one warning; File, Method and Hint may be empty.
type Item struct {
	File    string
	Method  string
	Message string
	Hint    string
}

const textIndent = "    "

// Render prints each warning on one line, a yellow mark and dim text, with the hint dim on the next line.
// Lines are never wrapped, so a sentence is never split by nxtgo.
func Render(theme terminal.Theme, items []Item) string {
	var out strings.Builder

	for _, item := range items {
		out.WriteString("  " + theme.Warning("!") + " " + theme.Muted(location(item)+item.Message) + "\n")

		if item.Hint != "" {
			out.WriteString(textIndent + theme.Muted(item.Hint) + "\n")
		}
	}

	return out.String()
}

func location(item Item) string {
	if item.File == "" {
		return ""
	}

	if item.Method == "" {
		return item.File + ": "
	}

	return item.File + " " + item.Method + ": "
}
