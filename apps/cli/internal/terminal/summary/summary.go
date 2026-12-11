// Package summary renders the box printed at the end of a run.
package summary

import (
	"fmt"
	"time"

	"github.com/francogalfre/nxtgo/internal/terminal"
	"github.com/francogalfre/nxtgo/internal/terminal/box"
)

// Counts is what a run produced.
type Counts struct {
	Routes  int
	Types   int
	Output  string
	Zod     bool
	Removed int
	Elapsed time.Duration
}

func Render(theme terminal.Theme, counts Counts, width int) string {
	rows := []box.Row{
		{Label: "Routes", Value: fmt.Sprint(counts.Routes)},
		{Label: "Types", Value: fmt.Sprint(counts.Types)},
		{Label: "Output", Value: counts.Output},
		{Label: "Zod", Value: yesOrNo(counts.Zod)},
	}

	if counts.Removed > 0 {
		rows = append(rows, box.Row{Label: "Removed", Value: fmt.Sprint(counts.Removed)})
	}

	rows = append(rows, box.Row{Label: "Time", Value: fmt.Sprintf("%.1fs", counts.Elapsed.Seconds())})

	return box.Render(theme, rows, width)
}

func yesOrNo(value bool) string {
	if value {
		return "yes"
	}

	return "no"
}
