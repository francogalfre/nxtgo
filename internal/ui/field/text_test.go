package field

import (
	"testing"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func TestTextRejectsAnEmptyAnswer(t *testing.T) {
	box := textinput.New()
	field := &text{input: box}

	if field.update(tea.KeyMsg{Type: tea.KeyEnter}) || field.problem == "" {
		t.Error("an empty answer must be rejected with a message")
	}

	box.SetValue("app")
	field.input = box

	if !field.update(tea.KeyMsg{Type: tea.KeyEnter}) || field.answer() != "app" {
		t.Error("a filled answer must be accepted")
	}
}
