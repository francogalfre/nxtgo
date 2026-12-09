// Package warnings renders what nxtgo could not type with certainty.
package warnings

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/wrap"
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
func Render(theme ui.Theme, items []Item, width int) string {
	var out strings.Builder

	lineWidth := min(width, maxWidth) - len(textIndent)

	for _, item := range items {
		for position, line := range wrap.Lines(location(item)+item.Message, lineWidth) {
			out.WriteString(prefix(theme, position) + theme.Muted(line) + "\n")
		}

		for _, line := range wrap.Lines(item.Hint, lineWidth) {
			if line != "" {
				out.WriteString(textIndent + theme.Muted(line) + "\n")
			}
		}
	}

	return out.String()
}

func prefix(theme ui.Theme, position int) string {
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
