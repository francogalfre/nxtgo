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

const (
	textIndent = "    "
	maxWidth   = 72
)

// Render prints each warning as a yellow mark and dim text, with the hint dim underneath.
func Render(theme terminal.Theme, items []Item, width int) string {
	var out strings.Builder

	lineWidth := min(width, maxWidth) - len(textIndent)

	for _, item := range items {
		for position, line := range terminal.WrapLines(location(item)+item.Message, lineWidth) {
			out.WriteString(prefix(theme, position) + theme.Muted(line) + "\n")
		}

		for _, line := range terminal.WrapLines(item.Hint, lineWidth) {
			if line != "" {
				out.WriteString(textIndent + theme.Muted(line) + "\n")
			}
		}
	}

	return out.String()
}

func prefix(theme terminal.Theme, position int) string {
	if position == 0 {
		return "  " + theme.Warning("!") + " "
	}

	return textIndent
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
