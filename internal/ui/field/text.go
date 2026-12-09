package field

import (
	"io"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/francogalfre/nxtgo/internal/ui"
)

type text struct {
	input   textinput.Model
	problem string
}

// Text asks for a required line of text, starting at value.
func Text(out io.Writer, theme ui.Theme, question, value string) (string, error) {
	box := textinput.New()
	box.Prompt = ""
	box.Width = 56
	box.SetValue(value)
	box.Focus()

	return run(out, theme, question, &text{input: box})
}

func (t *text) update(message tea.Msg) bool {
	if key, ok := message.(tea.KeyMsg); ok && key.Type == tea.KeyEnter {
		if t.input.Value() == "" {
			t.problem = "this cannot be empty"

			return false
		}

		return true
	}

	t.problem = ""
	t.input, _ = t.input.Update(message)

	return false
}

func (t *text) view(theme ui.Theme) []string {
	lines := []string{t.input.View()}
	if t.problem != "" {
		lines = append(lines, theme.Warning(t.problem))
	}

	return lines
}

func (t *text) answer() string { return t.input.Value() }
