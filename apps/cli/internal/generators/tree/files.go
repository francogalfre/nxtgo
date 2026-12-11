// Package tree turns analyzed routes into the generated files: api.ts and api.zod.ts.
package tree

import (
	"go/token"
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/client"
	"github.com/francogalfre/nxtgo/internal/generators/collect"
	"github.com/francogalfre/nxtgo/internal/generators/names"
	"github.com/francogalfre/nxtgo/internal/generators/typescript"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/generators/zod/bundle"
	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/convert"
)

const (
	typesFile   = "api.ts"
	schemasFile = "api.zod.ts"
)

// Generate builds the files; root is the folder warning paths are relative to.
// extra lists packages whose every exported type is generated too, which is what scope all asks for.
// A non-zero version also writes api.zod.ts for that Zod version.
func Generate(fileSet *token.FileSet, root string, routes []analyzer.Route, extra []*types.Package, version zod.Version) generators.Result {
	collector := &collect.Collector{Converter: convert.New(), FileSet: fileSet, Root: root}
	collected := collector.Routes(routes)
	set := names.Build(collector.Declarations(collected.Endpoints, extra), collected.RouteNames)
	canonicalize(collected.Endpoints, set)

	resolve := func(reference semantics.Type) string {
		return set.Name(semantics.Key{Package: reference.Package, Name: reference.Name})
	}
	source := typescript.File(set.Declarations, collected.Endpoints, resolve)

	result := generators.Result{
		Files:  map[string][]byte{typesFile: append(source, client.Source(collected.Endpoints)...)},
		Routes: collected.Routes,
		Types:  len(set.Declarations),
	}

	if version != 0 {
		addSchemas(&result, collector, collected.Endpoints, set, version)
	}

	result.Warnings = append(collector.Warnings, result.Warnings...)

	return result
}

// canonicalize points every endpoint type at the declaration that survived merging.
func canonicalize(endpoints []generators.Endpoint, set names.Set) {
	for position := range endpoints {
		for _, current := range endpoints[position].Types() {
			*current = set.Canonical(*current)
		}
	}
}

func addSchemas(result *generators.Result, collector *collect.Collector, endpoints []generators.Endpoint, set names.Set, version zod.Version) {
	source, warnings := bundle.File(endpoints, set, version)
	if source == nil {
		return
	}

	result.Files[schemasFile] = source

	for _, warning := range warnings {
		result.Warnings = append(result.Warnings, generators.Warning{
			File: collector.Location(warning.Pos, schemasFile), Message: warning.Message, Hint: warning.Hint,
		})
	}
}
