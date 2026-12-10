package tree

import (
	"go/types"
	"sort"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/loader"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

// ModulePackages lists the packages of the user's module that the routes import, each once.
func ModulePackages(loaded *loader.Program) []*types.Package {
	seen := map[string]bool{}

	var found []*types.Package

	for _, route := range loaded.Routes {
		if route.Types == nil {
			continue
		}

		for _, imported := range route.Types.Imports() {
			path := imported.Path()
			if seen[path] || !strings.HasPrefix(path, loaded.ModulePath+"/") {
				continue
			}

			seen[path] = true

			found = append(found, imported)
		}
	}

	sort.Slice(found, func(left, right int) bool { return found[left].Path() < found[right].Path() })

	return found
}

func (generator *generator) moduleDeclarations(packages []*types.Package) []semantics.Declaration {
	var keys []semantics.Key

	for _, pkg := range packages {
		keys = append(keys, generator.converter.Exported(pkg)...)

		for _, warning := range generator.converter.Warnings() {
			generator.warnings = append(generator.warnings, generators.Warning{File: pkg.Path(), Message: warning.Message, Hint: warning.Hint})
		}
	}

	return reachableFrom(generator.converter, keys)
}
