// Package box lays out aligned label and value rows, in a rounded border on a terminal.
package box

import (
	"strings"
	"unicode/utf8"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

const (
	indent  = "  "
	padding = 2
)

// Row is one dim label with its value.
type Row struct {
	Label string
	Value string
}

// Render draws the rows; without color it prints plain aligned lines and no border.
func Render(theme terminal.Theme, rows []Row, width int) string {
	labelWidth, valueWidth := measure(rows)
	lines := make([]string, len(rows))
	widths := make([]int, len(rows))

	for position, row := range rows {
		widths[position] = labelWidth + 2 + utf8.RuneCountInString(row.Value)
		gap := strings.Repeat(" ", labelWidth-utf8.RuneCountInString(row.Label)+2)
		lines[position] = theme.Muted(row.Label) + gap + row.Value
	}

	if !theme.Color() {
		return indent + strings.Join(lines, "\n"+indent) + "\n"
	}

	inner := min(padding*2+labelWidth+2+valueWidth, max(width-len(indent)-2, 0))

	return border(theme, lines, widths, inner)
}

func border(theme terminal.Theme, lines []string, widths []int, inner int) string {
	var out strings.Builder

	bar := strings.Repeat("─", inner)
	out.WriteString(indent + theme.Muted("╭"+bar+"╮") + "\n")

	for position, line := range lines {
		out.WriteString(indent + theme.Muted("│") + strings.Repeat(" ", padding) + line)
		out.WriteString(strings.Repeat(" ", inner-padding-widths[position]) + theme.Muted("│") + "\n")
	}

	out.WriteString(indent + theme.Muted("╰"+bar+"╯") + "\n")

	return out.String()
}

func measure(rows []Row) (labelWidth, valueWidth int) {
	for _, row := range rows {
		labelWidth = max(labelWidth, utf8.RuneCountInString(row.Label))
		valueWidth = max(valueWidth, utf8.RuneCountInString(row.Value))
	}

	return labelWidth, valueWidth
}
