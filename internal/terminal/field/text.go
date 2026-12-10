package field

import (
	"io"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

type text struct {
	value   []rune
	cursor  int
	problem string
}

// Text asks for a required line of text, starting at value.
func Text(out io.Writer, theme terminal.Theme, question, value string) (string, error) {
	return run(out, theme, question, &text{value: []rune(value), cursor: len([]rune(value))})
}

func (t *text) update(pressed key) bool {
	if pressed.kind == keyEnter {
		if len(t.value) == 0 {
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
	typed := string(t.value[:t.cursor]) + theme.Cursor(t.under()) + string(t.value[min(t.cursor+1, len(t.value)):])

	if t.problem == "" {
		return typed, nil
	}

	return typed, []string{optionIndent + theme.Warning("! "+t.problem)}
}

// under is the character the cursor sits on, or a space at the end of the line.
func (t *text) under() string {
	if t.cursor < len(t.value) {
		return string(t.value[t.cursor])
	}

	return " "
}

func (t *text) answer() string { return string(t.value) }
