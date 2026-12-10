// Package step runs the stages of a generation, each shown as a line that ends in a check or a cross.
package step

import (
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

const (
	done      = "✓"
	failed    = "✗"
	eraseLine = "\r\x1b[2K"
)

// Task is one stage: Working is shown while it runs, and Do returns the text shown once it finished.
type Task struct {
	Working string
	Do      func() (finished string, err error)
}

// Run executes the tasks in order and stops at the first error. With animate it shows a spinner while a task runs.
func Run(out io.Writer, theme terminal.Theme, animate bool, tasks []Task) error {
	erase := ""
	if animate {
		erase = eraseLine
	}

	for _, task := range tasks {
		finished, err := runOne(out, theme, animate, task)
		if err != nil {
			fmt.Fprint(out, erase+"  "+theme.Error(failed)+" "+task.Working+"\n")

			return err
		}

		fmt.Fprint(out, erase+"  "+theme.Accent(done)+" "+finished+"\n")
	}

	return nil
}

func runOne(out io.Writer, theme terminal.Theme, animate bool, task Task) (string, error) {
	if !animate {
		return task.Do()
	}

	stop := spin(out, theme, task.Working)
	defer stop()

	return task.Do()
}
