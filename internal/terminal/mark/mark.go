// Package mark renders the ASCII mark with the name, tagline and version beside it.
package mark

import (
	"strings"
	"unicode/utf8"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

const (
	indent  = "  "
	gap     = "    "
	tagline = "Go route types for Next.js"
)

// lines is a chevron, the arrow from a route to its types; plain ASCII so every font draws it the same.
var lines = []string{
	"-####=",
	"  =####*.",
	"    .*####+.",
	"      :+####%=.",
	"        .=#####%+",
	"      :+####%=.",
	"    .*####+.",
	"  =####*.",
	"-####=",
}

// textRow is the first mark row that carries text; name, tagline and version take three rows.
const textRow = 3

var markWidth = widest(lines)

// Render returns the mark with the text beside it, or only the text when the terminal is too narrow.
func Render(theme terminal.Theme, version string, width int) string {
	var out strings.Builder

	for _, line := range Rows(theme, version, width) {
		out.WriteString(line + "\n")
	}

	return out.String()
}

// Rows returns the header one line at a time, so a caller can reveal them slowly.
func Rows(theme terminal.Theme, version string, width int) []string {
	text := []string{theme.Bold("nxtgo"), tagline, theme.Muted(version)}

	if width < len(indent)+markWidth+len(gap)+len(tagline) {
		return []string{indent + text[0], indent + text[1], indent + text[2]}
	}

	rows := make([]string, len(lines))

	for position, line := range lines {
		rows[position] = indent + shade(theme, line, position)

		if position >= textRow && position < textRow+len(text) {
			rows[position] += strings.Repeat(" ", markWidth-utf8.RuneCountInString(line)) + gap + text[position-textRow]
		}
	}

	return rows
}

// shade keeps the mark dim and lifts only the center rows.
func shade(theme terminal.Theme, line string, position int) string {
	center := len(lines) / 2
	if position >= center-1 && position <= center+1 {
		return theme.Soft(line)
	}

	return theme.Muted(line)
}

func widest(rows []string) int {
	longest := 0

	for _, row := range rows {
		longest = max(longest, utf8.RuneCountInString(row))
	}

	return longest
}
