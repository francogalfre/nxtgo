// Package clack renders the connected prompt layout: a gutter line, a marker per question, one dim line per answer.
package clack

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/ui"
)

const (
	gutter = "│"
	active = "◆"
	done   = "◇"
	start  = "┌"
	end    = "└"
)

// Intro opens the flow.
func Intro(theme ui.Theme, title string) string {
	return "\n" + theme.Accent(start) + "  " + title + "\n" + theme.Accent(gutter) + "\n"
}

// Outro closes the flow with a final line.
func Outro(theme ui.Theme, text string) string {
	return theme.Muted(end) + "  " + text + "\n\n"
}

// Heading is the marker line of the question being answered.
func Heading(theme ui.Theme, question string) string {
	return theme.Accent(active) + "  " + question + "\n"
}

// Line is one line of an active question body, aligned with the gutter.
func Line(theme ui.Theme, text string) string {
	return theme.Accent(gutter) + "  " + text + "\n"
}

// Close ends the active question block.
func Close(theme ui.Theme) string {
	return theme.Accent(end)
}

// Answered collapses a finished question to two dim lines and a spacer.
func Answered(theme ui.Theme, question, answer string, width int) string {
	var out strings.Builder

	out.WriteString(theme.Muted(done+"  "+question) + "\n")
	out.WriteString(theme.Muted(gutter+"  "+truncate(answer, width-3)) + "\n")
	out.WriteString(theme.Muted(gutter) + "\n")

	return out.String()
}

// Wrap breaks text into lines of at most width characters.
func Wrap(text string, width int) []string {
	var lines []string
	var current string

	for _, word := range strings.Fields(text) {
		if current != "" && len(current)+1+len(word) > width {
			lines = append(lines, current)
			current = ""
		}

		if current != "" {
			current += " "
		}

		current += word
	}

	return append(lines, current)
}

func truncate(text string, width int) string {
	runes := []rune(text)
	if width < 2 || len(runes) <= width {
		return text
	}

	return string(runes[:width-1]) + "…"
}
