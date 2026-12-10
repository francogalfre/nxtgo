package mark

import (
	"fmt"
	"io"
	"time"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

const rowDelay = 30 * time.Millisecond

// Animate reveals the header one line at a time, about 300 ms in all.
func Animate(out io.Writer, theme terminal.Theme, version string, width int) {
	fmt.Fprint(out, "\x1b[?25l")

	for _, row := range Rows(theme, version, width) {
		fmt.Fprintln(out, row)
		time.Sleep(rowDelay)
	}

	fmt.Fprint(out, "\x1b[?25h")
}
