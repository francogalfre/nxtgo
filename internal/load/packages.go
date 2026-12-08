package load

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"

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
	config := &packages.Config{
		Context: ctx, Mode: packagesMode, Dir: directory, Fset: fileSet,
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

// parseFileWithoutOutsideBodies keeps full syntax for files under moduleRoot, because the analyzer follows helpers
// there. Everything else (the standard library, the module cache) only needs declarations to resolve types, and
// type-checking its function bodies is what made loading net/http take half a second.
func parseFileWithoutOutsideBodies(moduleRoot string) func(*token.FileSet, string, []byte) (*ast.File, error) {
	return func(fileSet *token.FileSet, filename string, source []byte) (*ast.File, error) {
		if isInsideDirectory(moduleRoot, filename) {
			return parser.ParseFile(fileSet, filename, source, parser.AllErrors|parser.ParseComments)
		}
		file, err := parser.ParseFile(fileSet, filename, source, parser.SkipObjectResolution)
		if file != nil {
			stripFunctionBodies(file)
		}
		return file, err
	}
}

func stripFunctionBodies(file *ast.File) {
	for _, declaration := range file.Decls {
		if function, isFunction := declaration.(*ast.FuncDecl); isFunction {
			function.Body = nil
		}
	}
}

func isInsideDirectory(directory string, path string) bool {
	relative, err := filepath.Rel(directory, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(os.PathSeparator))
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
