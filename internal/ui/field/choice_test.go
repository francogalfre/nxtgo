package field

import (
	"reflect"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestInlineConfirmPlain(t *testing.T) {
	field := &choice{options: []Option{{Value: "yes", Label: "Yes"}, {Value: "no", Label: "No"}}, inline: true}

	if got, want := field.view(ui.Plain), []string{"● Yes / ○ No"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}

	field.update(tea.KeyMsg{Type: tea.KeyRight})

	if got, want := field.view(ui.Plain), []string{"○ Yes / ● No"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestListShowsTheNoteUnderItsOption(t *testing.T) {
	field := &choice{options: []Option{{Value: "a", Label: "A"}, {Value: "b", Label: "B", Note: "careful here"}}}
	want := []string{"● A", "○ B", "  careful here"}

	if got := field.view(ui.Plain); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestEnterSubmitsAndArrowsWrap(t *testing.T) {
	field := &choice{options: []Option{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}}

	field.update(tea.KeyMsg{Type: tea.KeyUp})

	if field.current != 1 || field.answer() != "B" {
		t.Errorf("current = %d", field.current)
	}

	if !field.update(tea.KeyMsg{Type: tea.KeyEnter}) {
		t.Error("enter did not submit")
	}
}
