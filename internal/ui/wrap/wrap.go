// Package wrap breaks and shortens text to a width.
package wrap

import "strings"

// Lines breaks text into lines of at most width characters.
func Lines(text string, width int) []string {
	var lines []string
	var current string

	for _, word := range strings.Fields(text) {
		if current != "" && len([]rune(current))+1+len([]rune(word)) > width {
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

// Truncate cuts text to width characters, ending with an ellipsis when it was longer.
func Truncate(text string, width int) string {
	runes := []rune(text)
	if width < 2 || len(runes) <= width {
		return text
	}

	return string(runes[:width-1]) + "…"
}
