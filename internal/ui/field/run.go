// Package field runs one prompt at a time and shows it in the clack layout.
package field

import (
	"errors"
	"fmt"
	"io"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/clack"
)

// ErrAborted means the user left the prompt with ctrl+c.
var ErrAborted = errors.New("prompt aborted")

type input interface {
	update(message tea.Msg) (submitted bool)
	view(theme ui.Theme) []string
	answer() string
}

type model struct {
	theme    ui.Theme
	question string
	input    input
	done     bool
	aborted  bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := message.(tea.KeyMsg); ok && key.Type == tea.KeyCtrlC {
		m.aborted = true

		return m, tea.Quit
	}

	if m.input.update(message) {
		m.done = true

		return m, tea.Quit
	}

	return m, nil
}

func (m model) View() string {
	if m.done || m.aborted {
		return ""
	}

	view := clack.Heading(m.theme, m.question)
	for _, line := range m.input.view(m.theme) {
		view += clack.Line(m.theme, line)
	}

	return view + clack.Close(m.theme)
}

// run shows one prompt, then replaces it with the collapsed answer.
func run(out io.Writer, theme ui.Theme, question string, field input) (string, error) {
	final, err := tea.NewProgram(model{theme: theme, question: question, input: field}, tea.WithOutput(out)).Run()
	if err != nil {
		return "", fmt.Errorf("show the question %q: %w", question, err)
	}

	finished := final.(model)
	if finished.aborted {
		return "", ErrAborted
	}

	answer := finished.input.answer()
	fmt.Fprint(out, clack.Answered(theme, question, answer, min(ui.Width(out), 60)))

	return answer, nil
}
