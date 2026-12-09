// Package spinner shows a one-line spinner while a task runs.
package spinner

import (
	"fmt"
	"io"
	"time"

	"github.com/francogalfre/nxtgo/internal/ui"
)

const (
	clearLine = "\r\x1b[2K"
	interval  = 80 * time.Millisecond
)

var frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// Run runs task and, when show is true, animates a spinner with label until it returns.
func Run(out io.Writer, theme ui.Theme, show bool, label string, task func() error) error {
	if !show {
		return task()
	}

	stop := make(chan struct{})
	stopped := make(chan struct{})

	go spin(out, theme, label, stop, stopped)

	err := task()

	close(stop)
	<-stopped

	return err
}

func spin(out io.Writer, theme ui.Theme, label string, stop <-chan struct{}, stopped chan<- struct{}) {
	defer close(stopped)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for frame := 0; ; frame++ {
		fmt.Fprint(out, clearLine+theme.Accent(frames[frame%len(frames)])+" "+label)

		select {
		case <-stop:
			fmt.Fprint(out, clearLine)

			return
		case <-ticker.C:
		}
	}
}
