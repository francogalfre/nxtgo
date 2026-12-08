package load

import (
	"context"
	"fmt"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"
)

const packagesMode = packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
	packages.NeedImports | packages.NeedDeps | packages.NeedTypes | packages.NeedTypesSizes |
	packages.NeedTypesInfo | packages.NeedSyntax

// loadPackages loads every import path in one call so all routes share one package graph and type identity.
func loadPackages(
	ctx context.Context,
	fileSet *token.FileSet,
	directory string,
	importPaths []string,
) (map[string]*packages.Package, error) {
	config := &packages.Config{Context: ctx, Mode: packagesMode, Dir: directory, Fset: fileSet}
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

// mapImporter resolves imports from an already loaded package graph.
type mapImporter map[string]*packages.Package

// Import implements types.Importer.
func (importer mapImporter) Import(importPath string) (*types.Package, error) {
	if importPath == "unsafe" {
		return types.Unsafe, nil
	}
	loadedPackage, found := importer[importPath]
	if !found || loadedPackage.Types == nil {
		return nil, fmt.Errorf("package %q was not loaded: check that it is in go.mod and the module cache", importPath)
	}
	return loadedPackage.Types, nil
}

// packageErrors turns load errors of the packages a route imports into route errors.
func packageErrors(importPaths []string, loaded map[string]*packages.Package) []error {
	var problems []error
	for _, importPath := range importPaths {
		loadedPackage, found := loaded[importPath]
		if !found {
			continue
		}
		for _, packageError := range loadedPackage.Errors {
			problems = append(problems, fmt.Errorf("package %s: %s", importPath, packageError.Msg))
		}
	}
	return problems
}
