package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/francogalfre/nxtgo/internal/analyze/routes"
	"github.com/francogalfre/nxtgo/internal/config"
	discoverroutes "github.com/francogalfre/nxtgo/internal/discover/routes"
	"github.com/francogalfre/nxtgo/internal/gen/files"
	"github.com/francogalfre/nxtgo/internal/load"
	"github.com/francogalfre/nxtgo/internal/load/program"
	"github.com/francogalfre/nxtgo/internal/writer"
)

func generate(ctx context.Context, settings config.Config, env environment) error {
	started := time.Now()
	appDirectory := settings.In

	if err := requireDirectory(appDirectory); err != nil {
		return err
	}

	found, discoverWarnings, err := discoverroutes.Find(appDirectory)
	if err != nil {
		return err
	}

	loaded, err := program.Load(ctx, appDirectory, found)
	if err != nil {
		return err
	}

	if err := loadProblems(loaded); err != nil {
		return err
	}

	root := loaded.ModuleRoot
	if root == "" {
		root = projectRoot
	}

	result := files.Generate(loaded.FileSet, root, routes.Analyze(loaded))
	if _, err := writer.Write(settings.Out, result.Files); err != nil {
		return err
	}

	_, err = fmt.Fprint(env.standardOutput, report(env.theme, result, discoverWarnings, time.Since(started)))

	return err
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
