package cli

import (
	"time"

	"github.com/francogalfre/nxtgo/internal/discover"
	"github.com/francogalfre/nxtgo/internal/gen"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/summary"
	"github.com/francogalfre/nxtgo/internal/ui/warnings"
)

func report(theme ui.Theme, result gen.Result, discovered []discover.Warning, elapsed time.Duration) string {
	var items []warnings.Item

	for _, warning := range discovered {
		items = append(items, warnings.Item{File: warning.Directory, Message: warning.Message})
	}

	for _, warning := range result.Warnings {
		items = append(items, warnings.Item{File: warning.File, Method: warning.Method, Message: warning.Message, Hint: warning.Hint})
	}

	counts := summary.Counts{Routes: result.Routes, Types: result.Types, Elapsed: elapsed}

	return summary.Render(theme, counts) + warnings.Render(theme, items)
}
