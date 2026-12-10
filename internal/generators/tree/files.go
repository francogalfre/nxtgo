// Package tree turns analyzed routes into the TypeScript file tree.
package tree

import (
	"go/token"
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/typescript"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/convert"
)

type generator struct {
	converter *convert.Converter
	fileSet   *token.FileSet
	root      string
	warnings  []generators.Warning
}

// routeTypes is one route before its names and imports are known.
type routeTypes struct {
	path         string
	exports      []typescript.Statement
	localPackage string
	declarations []semantics.Declaration
	// inputs are the params, query and body exports, the ones Zod validates.
	inputs            []typescript.Statement
	inputDeclarations []semantics.Declaration
}

// Generate builds every file; root is the folder warning paths are relative to.
// extra lists packages whose every exported type is generated too, which is what scope all asks for.
// A non-zero version also writes the route.zod.ts files for that Zod version.
func Generate(fileSet *token.FileSet, root string, routes []analyzer.Route, extra []*types.Package, version zod.Version) generators.Result {
	generator := &generator{converter: convert.New(), fileSet: fileSet, root: root}
	result := generators.Result{Files: make(map[string][]byte)}

	var collected []routeTypes

	for _, route := range routes {
		if route.Route.Types == nil {
			continue
		}

		if exported := generator.routeTypes(route); len(exported.exports) > 0 {
			collected = append(collected, exported)
		}
	}

	shared := sharedFiles(collected, generator.moduleDeclarations(extra))

	for _, file := range shared.render() {
		result.Files[file.path] = file.source
		result.Types += file.types
	}

	for _, types := range collected {
		source, count := renderRoute(types, shared)
		result.Files[types.path] = source
		result.Types += count
		result.Routes++
	}

	if version != 0 {
		for path, source := range generator.schemaFiles(collected, shared, version) {
			result.Files[path] = source
		}
	}

	result.Warnings = generator.warnings

	return result
}
