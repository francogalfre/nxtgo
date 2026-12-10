package step

import (
	"fmt"
	"io"
	"time"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

const interval = 80 * time.Millisecond

var frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// spin draws a spinner and the label until the returned function is called.
func spin(out io.Writer, theme terminal.Theme, label string) (stop func()) {
	quit := make(chan struct{})
	stopped := make(chan struct{})

	go func() {
		defer close(stopped)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for frame := 0; ; frame++ {
			fmt.Fprint(out, eraseLine+"  "+theme.Accent(frames[frame%len(frames)])+" "+theme.Muted(label))

			select {
			case <-quit:
				return
			case <-ticker.C:
			}
		}
	}()

	return func() {
		close(quit)
		<-stopped
	}
}
