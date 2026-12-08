package load

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"

	"github.com/francogalfre/nxtgo/internal/discover"
)

// parseRouteFiles parses every Go file of a route into the shared file set.
func parseRouteFiles(fileSet *token.FileSet, route discover.Route) ([]*ast.File, []error) {
	var files []*ast.File
	var parseErrors []error
	for _, path := range route.GoFiles {
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			parseErrors = append(parseErrors, fmt.Errorf("parse %s: %w", path, err))
			continue
		}
		files = append(files, file)
	}
	return files, parseErrors
}

// importPathsOf returns the sorted, unique import paths of files, without the pseudo packages C and unsafe.
func importPathsOf(files []*ast.File) []string {
	unique := make(map[string]bool)
	for _, file := range files {
		for _, spec := range file.Imports {
			importPath, err := strconv.Unquote(spec.Path.Value)
			if err != nil || importPath == "C" || importPath == "unsafe" {
				continue
			}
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
