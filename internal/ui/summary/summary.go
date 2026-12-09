// Package summary renders the line printed at the end of a run.
package summary

import (
	"fmt"
	"time"

	"github.com/francogalfre/nxtgo/internal/ui"
)

// Counts is what a run produced.
type Counts struct {
	Routes  int
	Types   int
	Elapsed time.Duration
}

func Render(theme ui.Theme, counts Counts) string {
	line := fmt.Sprintf("%d routes, %d types generated in %.1fs", counts.Routes, counts.Types, counts.Elapsed.Seconds())

	if theme.Color() {
		return theme.Success("✔") + " " + line + "\n"
	}

	return "nxtgo  " + line + "\n"
}
