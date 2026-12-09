package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/francogalfre/nxtgo/internal/analyze/routes"
	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/discover"
	discoverroutes "github.com/francogalfre/nxtgo/internal/discover/routes"
	"github.com/francogalfre/nxtgo/internal/gen"
	"github.com/francogalfre/nxtgo/internal/gen/files"
	"github.com/francogalfre/nxtgo/internal/load"
	"github.com/francogalfre/nxtgo/internal/load/program"
	"github.com/francogalfre/nxtgo/internal/ui/spinner"
	"github.com/francogalfre/nxtgo/internal/writer"
)

func generate(ctx context.Context, settings config.Config, env environment) error {
	started := time.Now()

	var result gen.Result
	var discoverWarnings []discover.Warning

	err := spinner.Run(env.standardOutput, env.theme, env.interactive, "Generating types", func() (runErr error) {
		result, discoverWarnings, runErr = build(ctx, settings)

		return runErr
	})
	if err != nil {
		return err
	}

	_, err = fmt.Fprint(env.standardOutput, report(env.theme, result, discoverWarnings, time.Since(started)))

	return err
}

func build(ctx context.Context, settings config.Config) (gen.Result, []discover.Warning, error) {
	appDirectory := settings.In

	if err := requireDirectory(appDirectory); err != nil {
		return gen.Result{}, nil, err
	}

	found, discoverWarnings, err := discoverroutes.Find(appDirectory)
	if err != nil {
		return gen.Result{}, nil, err
	}

	loaded, err := program.Load(ctx, appDirectory, found)
	if err != nil {
		return gen.Result{}, nil, err
	}

	if err := loadProblems(loaded); err != nil {
		return gen.Result{}, nil, err
	}

	root := loaded.ModuleRoot
	if root == "" {
		root = projectRoot
	}

	result := files.Generate(loaded.FileSet, root, routes.Analyze(loaded))
	if _, err := writer.Write(settings.Out, result.Files); err != nil {
		return gen.Result{}, nil, err
	}

	return result, discoverWarnings, nil
}

// loadProblems joins the errors of every route, so one run shows them all.
func loadProblems(loaded *load.Program) error {
	var problems []error

	for _, route := range loaded.Routes {
		for _, routeErr := range route.Errors {
			problems = append(problems, fmt.Errorf("route %s: %w", route.Route.OutputPath, routeErr))
		}
	}

	if len(problems) == 0 {
		return nil
	}

	return fmt.Errorf("cannot load the Go code, fix these errors and run nxtgo again:\n%w", errors.Join(problems...))
}

func requireDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("no routes folder at %q: run nxtgo from the project root or set the folder with --in, for example --in app or --in src/app", path)
	}

	return nil
}
