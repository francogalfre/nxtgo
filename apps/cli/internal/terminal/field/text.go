package field

import (
	"io"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

type text struct {
	fallback string
	value    []rune
	cursor   int
	problem  string
}

// Text asks for a required line of text; enter on an empty input answers fallback.
func Text(out io.Writer, theme terminal.Theme, question, fallback string) (string, error) {
	return run(out, theme, question, &text{fallback: fallback})
}

func (t *text) update(pressed key) bool {
	if pressed.kind == keyEnter {
		if t.answer() == "" {
			t.problem = "this cannot be empty"

			return false
		}

		return true
	}

	t.problem = ""
	t.edit(pressed)

	return false
}

func (t *text) edit(pressed key) {
	switch pressed.kind {
	case keyRune:
		t.value = append(t.value[:t.cursor], append([]rune{pressed.char}, t.value[t.cursor:]...)...)
		t.cursor++
	case keyBackspace:
		if t.cursor > 0 {
			t.value = append(t.value[:t.cursor-1], t.value[t.cursor:]...)
			t.cursor--
		}
	case keyDelete:
		if t.cursor < len(t.value) {
			t.value = append(t.value[:t.cursor], t.value[t.cursor+1:]...)
		}
	case keyLeft:
		t.cursor = max(t.cursor-1, 0)
	case keyRight:
		t.cursor = min(t.cursor+1, len(t.value))
	case keyHome:
		t.cursor = 0
	case keyEnd:
		t.cursor = len(t.value)
	}
}

func (t *text) view(theme terminal.Theme) (string, []string) {
	typed := t.typed(theme)

	if t.problem == "" {
		return typed, nil
	}

	return typed, []string{optionIndent + theme.Warning("! "+t.problem)}
}

// typed is the input with its cursor, or the dimmed fallback while nothing is typed.
func (t *text) typed(theme terminal.Theme) string {
	if placeholder := []rune(t.fallback); len(t.value) == 0 && len(placeholder) > 0 {
		return theme.Cursor(string(placeholder[0])) + theme.Muted(string(placeholder[1:]))
	}

	under, after := " ", ""
	if t.cursor < len(t.value) {
		under, after = string(t.value[t.cursor]), string(t.value[t.cursor+1:])
	}

	return string(t.value[:t.cursor]) + theme.Cursor(under) + after
}

func (t *text) answer() string {
	if len(t.value) == 0 {
		return t.fallback
	}

	return string(t.value)
}
