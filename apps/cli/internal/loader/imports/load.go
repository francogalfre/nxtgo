// Package imports loads the packages a route imports with go/packages and collects their errors.
package imports

import (
	"context"
	"fmt"
	"go/token"
	"os"
	"os/exec"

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
	if _, err := exec.LookPath("go"); err != nil {
		return nil, errGoNotFound
	}

	config := &packages.Config{
		Context: ctx, Mode: loadMode, Dir: directory, Fset: fileSet,
		// Workspaces are unsupported: load the target module in isolation so an
		// enclosing go.work (ours or the user's) never leaks into analysis.
		Env:       append(os.Environ(), "GOWORK=off"),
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
