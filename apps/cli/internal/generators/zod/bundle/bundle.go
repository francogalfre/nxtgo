// Package bundle builds api.zod.ts: one schema per type a request carries.
package bundle

import (
	"slices"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/names"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/generators/zod/render"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

const (
	schemaSuffix = "Schema"
	typesImport  = "./api"
)

// bundle holds the declarations some request reaches, which are all that get a schema.
type bundle struct {
	set    names.Set
	needed []semantics.Declaration
	cycles cycleInfo
}

// File returns the source of api.zod.ts, or nil when no request carries anything.
func File(endpoints []generators.Endpoint, set names.Set, version zod.Version) ([]byte, []zod.Warning) {
	current := &bundle{set: set, needed: reachedByInputs(endpoints, set.Declarations)}

	byKey := map[semantics.Key]semantics.Declaration{}
	for _, declaration := range current.needed {
		byKey[declaration.Key()] = declaration
	}

	current.cycles = findCycles(byKey)

	statements, annotated := current.declarationStatements()
	statements = append(statements, current.inputStatements(endpoints)...)

	if len(statements) == 0 {
		return nil, nil
	}

	file := zod.File{Statements: statements}

	if len(annotated) > 0 {
		slices.Sort(annotated)
		file.Imports = []zod.Import{{Path: typesImport, Names: annotated, TypeOnly: true}}
	}

	return render.File(file, version, current.resolve)
}

// declarationStatements writes the named types in definition order, and lists the types that annotate recursive ones.
func (current *bundle) declarationStatements() (statements []zod.Statement, annotated []string) {
	var wanted []semantics.Declaration

	for _, declaration := range current.needed {
		if !current.cycles.opaque[declaration.Key()] {
			wanted = append(wanted, declaration)
		}
	}

	for _, declaration := range definitionOrder(wanted, current.cycles) {
		name := current.set.Name(declaration.Key())
		statement := zod.Statement{
			Name: name + schemaSuffix, Subject: name, Params: declaration.Params,
			IsObject: declaration.IsStruct, Fields: declaration.Fields, Alias: declaration.Alias,
			Cycle: current.cycles.groups[declaration.Key()],
		}

		if statement.Cycle != 0 {
			statement.Annotation = name
			annotated = append(annotated, name)
		}

		statements = append(statements, statement)
	}

	return statements, annotated
}

// inputStatements writes the schemas of what has no named type, such as GetSearchQuerySchema.
func (current *bundle) inputStatements(endpoints []generators.Endpoint) []zod.Statement {
	taken := names.Taken{}
	for _, declaration := range current.needed {
		taken[current.set.Name(declaration.Key())+schemaSuffix] = true
	}

	var statements []zod.Statement

	for position := range endpoints {
		endpoint := &endpoints[position]

		for _, input := range endpoint.Inputs() {
			// A named type already has its own schema.
			if input.Type.Kind == semantics.KindRef && len(input.Type.Items) == 0 {
				continue
			}

			subject := names.Pascal(strings.ToLower(endpoint.Method)) + names.Pascal(endpoint.Path) + input.Part
			statements = append(statements, zod.Statement{
				Name: taken.Claim(subject + schemaSuffix), Subject: subject,
				IsObject: input.Type.Kind == semantics.KindObject, Fields: input.Type.Fields, Alias: *input.Type,
			})
		}
	}

	return statements
}

func (current *bundle) resolve(reference semantics.Type) zod.Reference {
	key := semantics.Key{Package: reference.Package, Name: reference.Name}
	if current.cycles.opaque[key] {
		return zod.Reference{Name: current.set.Name(key), Opaque: true}
	}

	return zod.Reference{Name: current.set.Name(key) + schemaSuffix, Cycle: current.cycles.groups[key]}
}
