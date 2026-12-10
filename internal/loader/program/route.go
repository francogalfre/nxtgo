package program

import (
	"sort"

	"github.com/francogalfre/nxtgo/internal/loader"
	"github.com/francogalfre/nxtgo/internal/loader/check"
	"github.com/francogalfre/nxtgo/internal/loader/handlers"
	"github.com/francogalfre/nxtgo/internal/loader/imports"
	"github.com/francogalfre/nxtgo/internal/loader/parse"
)

// allImportPaths always adds net/http, which the ParamValues stub needs.
func allImportPaths(routes []loader.Route) []string {
	unique := map[string]bool{"net/http": true}

	for _, route := range routes {
		for _, importPath := range parse.ImportPaths(route.Files) {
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

func checkRoute(program *loader.Program, route *loader.Route) {
	if len(route.Errors) > 0 {
		return
	}

	route.Errors = imports.Problems(parse.ImportPaths(route.Files), program.Packages, program.ModuleRoot)

	pkg, info, typeErrors := check.Route(
		program.FileSet, program.ModulePath, route.Route.OutputPath, route.Files, imports.Importer(program.Packages),
	)
	route.Types, route.Info = pkg, info
	route.Errors = append(route.Errors, typeErrors...)

	found, warnings, problems := handlers.Find(program.FileSet, route.Files, info)
	route.Handlers, route.Warnings = found, warnings
	route.Errors = append(route.Errors, problems...)
}
