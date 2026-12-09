// Package summary renders the box printed at the end of a run.
package summary

import (
	"fmt"
	"time"

	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/box"
)

// Counts is what a run produced.
type Counts struct {
	Routes  int
	Types   int
	Output  string
	Zod     bool
	Elapsed time.Duration
}

func Render(theme ui.Theme, counts Counts, width int) string {
	rows := []box.Row{
		{Label: "Routes", Value: fmt.Sprint(counts.Routes)},
		{Label: "Types", Value: fmt.Sprint(counts.Types)},
		{Label: "Output", Value: counts.Output},
		{Label: "Zod", Value: yesOrNo(counts.Zod)},
		{Label: "Time", Value: fmt.Sprintf("%.1fs", counts.Elapsed.Seconds())},
	}

	return box.Render(theme, rows, width)
}

func yesOrNo(value bool) string {
	if value {
		return "yes"
	}

	return "no"
}
