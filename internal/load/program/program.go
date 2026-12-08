// Package program loads every route of a project: it parses, loads imports, type-checks and finds handlers.
package program

import (
	"context"
	"fmt"
	"go/token"
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/discover"
	"github.com/francogalfre/nxtgo/internal/load"
	"github.com/francogalfre/nxtgo/internal/load/imports"
	"github.com/francogalfre/nxtgo/internal/load/module"
	"github.com/francogalfre/nxtgo/internal/load/parse"
)

// Load returns an error only when the environment fails; per-route problems go in the route.
func Load(ctx context.Context, appDirectory string, routes []discover.Route) (*load.Program, error) {
	absoluteApp, err := filepath.Abs(appDirectory)
	if err != nil {
		return nil, fmt.Errorf("resolve app folder %s: %w", appDirectory, err)
	}

	moduleRoot, modulePath, err := module.Find(absoluteApp)
	if err != nil {
		return nil, fmt.Errorf("find go.mod above %s: %w", absoluteApp, err)
	}

	program := &load.Program{FileSet: token.NewFileSet(), ModuleRoot: moduleRoot, ModulePath: modulePath}
	parsed := make([]load.Route, len(routes))

	for index, route := range routes {
		files, parseErrors := parse.Files(program.FileSet, route.GoFiles)
		parsed[index] = load.Route{Route: route, Files: files, Errors: parseErrors}
	}

	directory := moduleRoot
	if directory == "" {
		directory = absoluteApp
	}

	program.Packages, err = imports.Load(ctx, program.FileSet, directory, allImportPaths(parsed))
	if err != nil {
		return nil, err
	}

	for index := range parsed {
		checkRoute(program, &parsed[index])
	}

	program.Routes = parsed

	return program, nil
}
