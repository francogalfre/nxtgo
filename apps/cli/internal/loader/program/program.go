// Package program loads every route of a project: it parses, loads imports, type-checks and finds handlers.
package program

import (
	"context"
	"fmt"
	"go/token"
	"path/filepath"

	"github.com/francogalfre/nxtgo/internal/discovery"
	"github.com/francogalfre/nxtgo/internal/loader"
	"github.com/francogalfre/nxtgo/internal/loader/imports"
	"github.com/francogalfre/nxtgo/internal/loader/module"
	"github.com/francogalfre/nxtgo/internal/loader/parse"
)

// Load returns an error only when the environment fails; per-route problems go in the route.
func Load(ctx context.Context, appDirectory string, routes []discovery.Route) (*loader.Program, error) {
	absoluteApp, err := filepath.Abs(appDirectory)
	if err != nil {
		return nil, fmt.Errorf("resolve app folder %s: %w", appDirectory, err)
	}

	moduleRoot, modulePath, err := module.Find(absoluteApp)
	if err != nil {
		return nil, fmt.Errorf("find go.mod above %s: %w", absoluteApp, err)
	}

	// Route files are already resolved; the module root must match them when the project is opened through a symlink.
	if resolved, resolveErr := filepath.EvalSymlinks(moduleRoot); resolveErr == nil {
		moduleRoot = resolved
	}

	program := &loader.Program{FileSet: token.NewFileSet(), ModuleRoot: moduleRoot, ModulePath: modulePath}
	parsed := make([]loader.Route, len(routes))

	for index, route := range routes {
		files, parseErrors := parse.Files(program.FileSet, route.GoFiles)
		parsed[index] = loader.Route{Route: route, Files: files, Errors: parseErrors}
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
