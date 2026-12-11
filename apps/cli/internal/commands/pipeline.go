package commands

import (
	"context"
	"errors"
	"fmt"
	"go/types"
	"os"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	analyzeroutes "github.com/francogalfre/nxtgo/internal/analyzer/routes"
	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
	"github.com/francogalfre/nxtgo/internal/discovery"
	discoverroutes "github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/filesystem/writer"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/tree"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/loader"
	"github.com/francogalfre/nxtgo/internal/loader/program"
)

// pipeline carries what each stage hands to the next.
type pipeline struct {
	settings   configuration.Config
	found      []discovery.Route
	discovered []discovery.Warning
	loaded     *loader.Program
	analyzed   []analyzer.Route
	result     generators.Result
	removed    int
}

func (run *pipeline) find() (string, error) {
	if err := requireDirectory(run.settings.In); err != nil {
		return "", err
	}

	var err error

	run.found, run.discovered, err = discoverroutes.Find(run.settings.In)

	return fmt.Sprintf("Found %s in %s", count(len(run.found), "route"), run.settings.In), err
}

func (run *pipeline) typeCheck(ctx context.Context) (string, error) {
	loaded, err := program.Load(ctx, run.settings.In, run.found)
	if err != nil {
		return "", err
	}

	if err := loadProblems(loaded); err != nil {
		return "", err
	}

	run.loaded = loaded

	return fmt.Sprintf("Type-checked %s", count(len(loaded.Routes), "route package")), nil
}

func (run *pipeline) analyze() (string, error) {
	run.analyzed = analyzeroutes.Analyze(run.loaded)
	handlers := 0

	for _, route := range run.loaded.Routes {
		handlers += len(route.Handlers)
	}

	return fmt.Sprintf("Analyzed %s", count(handlers, "handler")), nil
}

// build renders the whole tree in memory.
func (run *pipeline) build() {
	root := run.loaded.ModuleRoot
	if root == "" {
		root = projectRoot
	}

	var extra []*types.Package
	if run.settings.Scope == configuration.ScopeAll {
		extra = tree.ModulePackages(run.loaded)
	}

	run.result = tree.Generate(run.loaded.FileSet, root, run.analyzed, extra, schemaVersion(run.settings))
}

func (run *pipeline) write() (string, error) {
	run.build()

	return run.persist()
}

// persist writes the built tree and removes what it no longer produces.
func (run *pipeline) persist() (string, error) {
	if _, err := writer.Write(run.settings.Out, run.result.Files); err != nil {
		return "", err
	}

	removed, err := writer.Prune(run.settings.Out, run.result.Files)
	if err != nil {
		return "", err
	}

	run.removed = removed

	return fmt.Sprintf("Wrote %s to %s", count(len(run.result.Files), "file"), run.settings.Out), nil
}

// schemaVersion is the Zod version to write schemas for, or 0 when Zod is off.
func schemaVersion(settings configuration.Config) zod.Version {
	if !settings.Zod {
		return 0
	}

	return zod.VersionOf(packagejson.DependencyVersion(projectRoot, "zod"))
}

// loadProblems joins the errors of every route, so one run shows them all.
func loadProblems(loaded *loader.Program) error {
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
