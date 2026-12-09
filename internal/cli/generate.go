package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/step"
	"github.com/francogalfre/nxtgo/internal/ui/summary"
)

func generate(ctx context.Context, settings config.Config, env environment) error {
	started := time.Now()
	run := &pipeline{settings: settings}

	tasks := []step.Task{
		{Working: "Finding routes", Do: run.find},
		{Working: "Type-checking route packages", Do: func() (string, error) { return run.typeCheck(ctx) }},
		{Working: "Analyzing handlers", Do: run.analyze},
		{Working: "Writing files", Do: run.write},
	}

	if err := step.Run(env.standardOutput, env.theme, env.interactive, tasks); err != nil {
		return err
	}

	counts := summary.Counts{Routes: run.result.Routes, Types: run.result.Types, Output: settings.Out, Zod: settings.Zod, Removed: run.removed, Elapsed: time.Since(started)}
	width := ui.Width(env.standardOutput)
	report := "\n" + summary.Render(env.theme, counts, width) + warningBlock(env, generationWarnings(run.discovered, run.result))

	_, err := fmt.Fprint(env.standardOutput, report)

	return err
}
