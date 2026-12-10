// Package imports loads the packages a route imports with go/packages and collects their errors.
package imports

import (
	"context"
	"fmt"
	"go/token"

	"golang.org/x/tools/go/packages"
)

const loadMode = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
	packages.NeedImports | packages.NeedDeps | packages.NeedTypes | packages.NeedTypesSizes |
	packages.NeedTypesInfo | packages.NeedSyntax

// Load loads every import path in one call so all routes share one package graph.
func Load(
	ctx context.Context,
	fileSet *token.FileSet,
	directory string,
	importPaths []string,
) (map[string]*packages.Package, error) {
	config := &packages.Config{
		Context: ctx, Mode: loadMode, Dir: directory, Fset: fileSet,
		ParseFile: parseFileWithoutOutsideBodies(directory),
	}

	loaded, err := packages.Load(config, importPaths...)
	if err != nil {
		return nil, fmt.Errorf("load imported packages from %s (is the Go toolchain installed?): %w", directory, err)
	}

	byImportPath := make(map[string]*packages.Package, len(loaded))
	for _, loadedPackage := range loaded {
		byImportPath[loadedPackage.PkgPath] = loadedPackage
	}

	return byImportPath, nil
}
