package field

import (
	"github.com/francogalfre/nxtgo/internal/terminal"
)

const (
	indent       = "  "
	optionIndent = "    "
)

// activeLine is the question being answered: an accent mark, the question, and the input after a dim arrow.
func activeLine(theme terminal.Theme, question, inline string) string {
	line := indent + theme.Accent("?") + " " + question
	if inline != "" {
		line += " " + theme.Muted("›") + " " + inline
	}

	return line
}

// answeredLine is what stays on screen: an accent check, the dim question and the answer.
func answeredLine(theme terminal.Theme, question, answer string, width int) string {
	room := max(width-len(indent)-2-len([]rune(question))-1, 4)

	return indent + theme.Accent("✓") + " " + theme.Muted(question) + " " + terminal.Truncate(answer, room) + "\n"
}
