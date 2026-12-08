package parse

import (
	"go/ast"
	"sort"
	"strconv"
)

func ImportPaths(files []*ast.File) []string {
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
