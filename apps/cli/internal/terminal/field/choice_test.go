package field

import (
	"reflect"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

func TestInlineConfirmPlain(t *testing.T) {
	field := &choice{options: []Option{{Value: "yes", Label: "Yes"}, {Value: "no", Label: "No"}}, inline: true}

	if got, _ := field.view(terminal.Plain); got != "Yes / No" {
		t.Errorf("got %q", got)
	}

	if got := activeLine(terminal.Plain, "Regenerate on dev and build?", "Yes / No"); got != "  ? Regenerate on dev and build? › Yes / No" {
		t.Errorf("got %q", got)
	}

	field.update(key{kind: keyRight})

	if field.answer() != "No" {
		t.Errorf("answer = %q", field.answer())
	}

	field.update(key{kind: keyRune, char: 'y'})

	if field.answer() != "Yes" {
		t.Errorf("answer after y = %q", field.answer())
	}
}

func TestListFocusesOneOptionAndShowsItsNote(t *testing.T) {
	field := &choice{options: []Option{{Value: "a", Label: "A"}, {Value: "b", Label: "B", Note: "careful here"}}}
	want := []string{"    › A", "      B"}

	if inline, got := field.view(terminal.Plain); inline != "" || !reflect.DeepEqual(got, want) {
		t.Errorf("got %q %q, want %q", inline, got, want)
	}

	field.update(key{kind: keyDown})

	want = []string{"      A", "    › B", "      careful here"}
	if _, got := field.view(terminal.Plain); !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnsweredLinePlain(t *testing.T) {
	if got, want := answeredLine(terminal.Plain, "Where are your routes?", "app", 60), "  ✓ Where are your routes? app\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if got := answeredLine(terminal.Plain, "q", "abcdefghijklmnop", 12); got != "  ✓ q abcde…\n" {
		t.Errorf("got %q", got)
	}
}

func TestEnterSubmitsAndArrowsWrap(t *testing.T) {
	field := &choice{options: []Option{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}}

	field.update(key{kind: keyUp})

	if field.current != 1 || field.answer() != "B" {
		t.Errorf("current = %d", field.current)
	}

	if !field.update(key{kind: keyEnter}) {
		t.Error("enter did not submit")
	}
}
