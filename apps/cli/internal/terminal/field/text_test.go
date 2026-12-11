package field

import (
	"bufio"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

func press(t *text, keys ...key) {
	for _, pressed := range keys {
		t.update(pressed)
	}
}

func TestTextRejectsAnEmptyAnswer(t *testing.T) {
	field := &text{}

	if field.update(key{kind: keyEnter}) || field.problem == "" {
		t.Error("an empty answer must be rejected with a message")
	}

	press(field, key{kind: keyRune, char: 'a'})

	if !field.update(key{kind: keyEnter}) || field.answer() != "a" {
		t.Error("a filled answer must be accepted")
	}
}

func TestTextEditsAtTheCursor(t *testing.T) {
	field := &text{value: []rune("app"), cursor: 3}

	press(field, key{kind: keyLeft}, key{kind: keyBackspace}, key{kind: keyRune, char: 'X'}, key{kind: keyHome}, key{kind: keyDelete}, key{kind: keyEnd}, key{kind: keyRune, char: '!'})

	if got, want := field.answer(), "Xp!"; got != want {
		t.Errorf("answer = %q, want %q", got, want)
	}
}

func TestTextViewShowsTheValueAndAProblem(t *testing.T) {
	field := &text{value: []rune("app"), cursor: 3}

	if inline, below := field.view(terminal.Plain); inline != "app " || below != nil {
		t.Errorf("view = %q %q", inline, below)
	}

	field.problem = "this cannot be empty"

	if _, below := field.view(terminal.Plain); len(below) != 1 || below[0] != "    ! this cannot be empty" {
		t.Errorf("below = %q", below)
	}
}

func TestReadKeyDecodesArrowsAndText(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("\x1b[A\x1b[3~é\r\x03"))
	want := []key{{kind: keyUp}, {kind: keyDelete}, {kind: keyRune, char: 'é'}, {kind: keyEnter}, {kind: keyAbort}}

	for _, expected := range want {
		if got := readKey(reader); got != expected {
			t.Errorf("got %+v, want %+v", got, expected)
		}
	}
}
