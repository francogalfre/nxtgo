package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/francogalfre/nxtgo/internal/analyze/routes"
	discoverroutes "github.com/francogalfre/nxtgo/internal/discover/routes"
	"github.com/francogalfre/nxtgo/internal/gen/files"
	"github.com/francogalfre/nxtgo/internal/load"
	"github.com/francogalfre/nxtgo/internal/load/program"
	"github.com/francogalfre/nxtgo/internal/writer"
)

func generate(ctx context.Context, inputDirectory, outputDirectory string, standardOutput io.Writer) error {
	started := time.Now()

	appDirectory, err := discoverroutes.AppDirectory(inputDirectory)
	if err != nil {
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
		root = inputDirectory
	}

	result := files.Generate(loaded.FileSet, root, routes.Analyze(loaded))
	if _, err := writer.Write(outputDirectory, result.Files); err != nil {
		return err
	}

	_, err = fmt.Fprint(standardOutput, report(result, discoverWarnings, time.Since(started)))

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
