package field

import (
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/wrap"
)

const (
	indent       = "  "
	optionIndent = "    "
)

// activeLine is the question being answered: an accent mark, the question, and the input after a dim arrow.
func activeLine(theme ui.Theme, question, inline string) string {
	line := indent + theme.Accent("?") + " " + question
	if inline != "" {
		line += " " + theme.Muted("›") + " " + inline
	}

	return line
}

// answeredLine is what stays on screen: an accent check, the dim question and the answer.
func answeredLine(theme ui.Theme, question, answer string, width int) string {
	room := max(width-len(indent)-2-len([]rune(question))-1, 4)

	return indent + theme.Accent("✓") + " " + theme.Muted(question) + " " + wrap.Truncate(answer, room) + "\n"
}
