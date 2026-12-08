// Package parse reads the Go files of a route and lists what they import.
package parse

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func Files(fileSet *token.FileSet, paths []string) ([]*ast.File, []error) {
	var files []*ast.File

	var parseErrors []error

	for _, path := range paths {
		file, err := parser.ParseFile(fileSet, path, nil, parser.ParseComments)
		if err != nil {
			parseErrors = append(parseErrors, fmt.Errorf("parse %s: %w", path, err))

			continue
		}

		files = append(files, file)
	}

	return files, parseErrors
}
