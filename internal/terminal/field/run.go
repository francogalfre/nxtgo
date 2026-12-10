// Package field runs one prompt at a time on the raw terminal: a question line that becomes a check line once answered.
package field

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/x/term"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

const (
	maxWidth   = 60
	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
	eraseBelow = "\x1b[J"
)

// ErrAborted means the user left the prompt with ctrl+c.
var ErrAborted = errors.New("prompt aborted")

type input interface {
	update(pressed key) (submitted bool)
	// view returns what follows the question on its line, and any extra lines below it.
	view(theme terminal.Theme) (inline string, below []string)
	answer() string
}

type prompt struct {
	out      io.Writer
	theme    terminal.Theme
	question string
	field    input
	drawn    int
}

// run shows one prompt, then replaces it with the answered line.
func run(out io.Writer, theme terminal.Theme, question string, field input) (string, error) {
	shown := &prompt{out: out, theme: theme, question: question, field: field}

	if err := shown.interact(); err != nil {
		return "", err
	}

	answer := field.answer()
	fmt.Fprint(out, answeredLine(theme, question, answer, min(terminal.Width(out), maxWidth)))

	return answer, nil
}

func (p *prompt) interact() error {
	descriptor := os.Stdin.Fd()

	state, err := term.MakeRaw(descriptor)
	if err != nil {
		return fmt.Errorf("prepare the terminal for the question %q: %w", p.question, err)
	}

	defer func() { _ = term.Restore(descriptor, state) }() // nothing useful to do if the terminal cannot be restored

	fmt.Fprint(p.out, hideCursor)

	defer fmt.Fprint(p.out, showCursor)

	reader := bufio.NewReader(os.Stdin)

	for {
		p.draw()

		pressed := readKey(reader)
		if pressed.kind == keyAbort {
			p.erase()

			return ErrAborted
		}

		if p.field.update(pressed) {
			p.erase()

			return nil
		}
	}
}

func (p *prompt) draw() {
	p.erase()

	inline, below := p.field.view(p.theme)
	lines := append([]string{activeLine(p.theme, p.question, inline)}, below...)

	fmt.Fprint(p.out, strings.Join(lines, "\r\n"))

	p.drawn = len(lines)
}

// erase clears what draw printed and leaves the cursor where it started.
func (p *prompt) erase() {
	if p.drawn == 0 {
		return
	}

	if p.drawn > 1 {
		fmt.Fprintf(p.out, "\x1b[%dA", p.drawn-1)
	}

	fmt.Fprint(p.out, "\r"+eraseBelow)

	p.drawn = 0
}
