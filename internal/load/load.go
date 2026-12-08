// Package load parses and type-checks route folders and the packages they import.
package load

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"

	"golang.org/x/tools/go/packages"

	"github.com/francogalfre/nxtgo/internal/discover"
)

// Handler is one top-level HTTP method function of route.go.
type Handler struct {
	Method      string
	Declaration *ast.FuncDecl
	Function    *types.Func
}

// Warning is a problem that does not stop the analysis of a route.
type Warning struct {
	Position token.Position
	Message  string
}

// Route is a type-checked route folder.
type Route struct {
	Route    discover.Route
	Files    []*ast.File
	Types    *types.Package
	Info     *types.Info
	Handlers []Handler
	Warnings []Warning
	Errors   []error
}

// Program is every route plus the packages they import.
type Program struct {
	FileSet    *token.FileSet
	ModuleRoot string
	ModulePath string
	Routes     []Route
	Packages   map[string]*packages.Package
}

// Load type-checks every route. It returns an error only when the environment fails;
// per-route problems go in Route.Errors and Route.Warnings.
func Load(ctx context.Context, appDirectory string, routes []discover.Route) (*Program, error) {
	absoluteApp, err := filepath.Abs(appDirectory)
	if err != nil {
		return nil, fmt.Errorf("resolve app folder %s: %w", appDirectory, err)
	}
	moduleRoot, modulePath, err := findModule(absoluteApp)
	if err != nil {
		return nil, fmt.Errorf("find go.mod above %s: %w", absoluteApp, err)
	}
	program := &Program{FileSet: token.NewFileSet(), ModuleRoot: moduleRoot, ModulePath: modulePath}
	parsed := make([]Route, len(routes))
	for index, route := range routes {
		files, parseErrors := parseRouteFiles(program.FileSet, route)
		parsed[index] = Route{Route: route, Files: files, Errors: parseErrors}
	}
	directory := moduleRoot
	if directory == "" {
		directory = absoluteApp
	}
	program.Packages, err = loadPackages(ctx, program.FileSet, directory, allImportPaths(parsed))
	if err != nil {
		return nil, err
	}
	for index := range parsed {
		checkRoute(program, &parsed[index])
	}
	program.Routes = parsed
	return program, nil
}

// allImportPaths always includes net/http, which the synthetic ParamValues file needs.
func allImportPaths(routes []Route) []string {
	unique := map[string]bool{"net/http": true}
	for _, route := range routes {
		for _, importPath := range importPathsOf(route.Files) {
			unique[importPath] = true
		}
	}
	paths := make([]string, 0, len(unique))
	for importPath := range unique {
		paths = append(paths, importPath)
	}
	sort.Strings(paths)
	return paths
}

func checkRoute(program *Program, route *Route) {
	if len(route.Errors) > 0 {
		return
	}
	route.Errors = packageErrors(importPathsOf(route.Files), program.Packages, program.ModuleRoot)
	pkg, info, typeErrors := typeCheckRoute(
		program.FileSet, program.ModulePath, route.Route.OutputPath, route.Files, mapImporter(program.Packages),
	)
	route.Types, route.Info = pkg, info
	route.Errors = append(route.Errors, typeErrors...)
	handlers, warnings, problems := findHandlers(program.FileSet, route.Files, info)
	route.Handlers, route.Warnings = handlers, warnings
	route.Errors = append(route.Errors, problems...)
}
