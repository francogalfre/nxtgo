package tree

import (
	"sort"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/typescript"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/generators/zod/render"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

const (
	schemaSuffix    = "Schema"
	schemaExtension = ".zod.ts"
)

// schemas writes the Zod files of the routes and of the shared packages their request types reach.
type schemas struct {
	version zod.Version
	shared  *sharedSet
	// needed is every declaration a request type reaches, which is all that gets a schema.
	needed map[semantics.Key]semantics.Declaration
	cycles cycleInfo
}

func (generator *generator) schemaFiles(collected []routeTypes, shared *sharedSet, version zod.Version) map[string][]byte {
	set := &schemas{version: version, shared: shared, needed: map[semantics.Key]semantics.Declaration{}}

	for _, route := range collected {
		for _, declaration := range route.inputDeclarations {
			set.needed[declaration.Key()] = declaration
		}
	}

	set.cycles = findCycles(set.needed)

	files := map[string][]byte{}

	for _, file := range set.sharedList() {
		set.add(generator, files, set.sharedFile(file))
	}

	for _, route := range collected {
		if len(route.inputs) > 0 {
			set.add(generator, files, set.routeFile(route))
		}
	}

	return files
}

// schemaFile is one rendered file with the warnings it raised.
type schemaFile struct {
	path     string
	source   []byte
	warnings []zod.Warning
}

func (set *schemas) add(generator *generator, files map[string][]byte, file schemaFile) {
	if file.source == nil {
		return
	}

	files[file.path] = file.source

	for _, warning := range file.warnings {
		generator.warnings = append(generator.warnings, generators.Warning{File: generator.warningFile(file.path, warning), Message: warning.Message, Hint: warning.Hint})
	}
}

func (set *schemas) sharedList() []*sharedFile {
	files := make([]*sharedFile, 0, len(set.shared.byPackage))
	for _, file := range set.shared.byPackage {
		files = append(files, file)
	}

	sort.Slice(files, func(left, right int) bool { return files[left].path < files[right].path })

	return files
}

func (set *schemas) sharedFile(file *sharedFile) schemaFile {
	var wanted []semantics.Declaration

	for _, declaration := range file.declarations {
		if _, needed := set.needed[declaration.Key()]; needed && !set.cycles.opaque[declaration.Key()] {
			wanted = append(wanted, declaration)
		}
	}

	if len(wanted) == 0 {
		return schemaFile{}
	}

	path := schemaPath(file.path)
	table := newNamer(nil)

	for _, declaration := range file.declarations {
		table.claim(declaration)
	}

	return set.render(path, file.path, table, wanted, nil, wanted[0].Package)
}

func (set *schemas) routeFile(route routeTypes) schemaFile {
	reserved := make([]string, len(route.exports))
	for position, export := range route.exports {
		reserved[position] = export.Name
	}

	table := newNamer(reserved)

	var local []semantics.Declaration

	for _, declaration := range route.declarations {
		if declaration.Package == route.localPackage {
			table.claim(declaration)
		}
	}

	for _, declaration := range route.inputDeclarations {
		if declaration.Package == route.localPackage && !set.cycles.opaque[declaration.Key()] {
			local = append(local, declaration)
		}
	}

	return set.render(schemaPath(route.path), route.path, table, local, route.inputs, route.localPackage)
}

// render builds the statements of a file: the declarations in definition order, then the request exports.
func (set *schemas) render(path, typesPath string, table *namer, declarations []semantics.Declaration, inputs []typescript.Statement, ownPackage string) schemaFile {
	var statements []zod.Statement

	var annotated []string

	for _, declaration := range definitionOrder(declarations, set.cycles) {
		statement := declarationStatement(declaration, table.names[declaration.Key()], set.cycles)

		if statement.Annotation != "" {
			annotated = append(annotated, statement.Annotation)
		}

		statements = append(statements, statement)
	}

	for _, input := range inputs {
		statements = append(statements, zod.Statement{
			Name: input.Name + schemaSuffix, Subject: input.Name, IsObject: input.IsInterface, Fields: input.Fields, Alias: input.Alias,
		})
	}

	imports := set.imports(path, typesPath, table, statements, annotated, ownPackage)
	resolve := set.resolver(table)
	source, warnings := render.File(zod.File{Imports: imports, Statements: statements}, set.version, resolve)

	return schemaFile{path: path, source: source, warnings: warnings}
}

func declarationStatement(declaration semantics.Declaration, name string, cycles cycleInfo) zod.Statement {
	statement := zod.Statement{
		Name: name + schemaSuffix, Subject: name, Params: declaration.Params,
		IsObject: declaration.IsStruct, Fields: declaration.Fields, Alias: declaration.Alias,
		Cycle: cycles.groups[declaration.Key()],
	}

	if statement.Cycle != 0 {
		statement.Annotation = name
	}

	return statement
}

func (set *schemas) resolver(table *namer) zod.Resolver {
	return func(reference semantics.Type) zod.Reference {
		key := semantics.Key{Package: reference.Package, Name: reference.Name}
		if set.cycles.opaque[key] {
			return zod.Reference{Name: reference.Name, Opaque: true}
		}

		return zod.Reference{Name: table.names[key] + schemaSuffix, Cycle: set.cycles.groups[key]}
	}
}

// imports lists the schemas of other packages the statements use, and the types that annotate recursive schemas.
func (set *schemas) imports(path, typesPath string, table *namer, statements []zod.Statement, annotated []string, ownPackage string) []zod.Import {
	var references []semantics.Key

	for _, statement := range statements {
		references = append(references, semantics.Refs(semantics.Type{Kind: semantics.KindObject, Fields: statement.Fields})...)
		references = append(references, semantics.Refs(statement.Alias)...)
	}

	kept := references[:0]

	for _, key := range references {
		if !set.cycles.opaque[key] {
			kept = append(kept, key)
		}
	}

	var imports []zod.Import

	for _, entry := range set.shared.importsOf(path, table, set.shared.importedBy(kept, ownPackage), schemaSuffix, schemaExtension) {
		imports = append(imports, zod.Import{Path: entry.Path, Names: entry.Names})
	}

	if len(annotated) > 0 {
		sort.Strings(annotated)
		imports = append(imports, zod.Import{Path: relativeImport(path, typesPath), Names: annotated, TypeOnly: true})
	}

	return imports
}

func schemaPath(typesPath string) string {
	return strings.TrimSuffix(typesPath, ".ts") + schemaExtension
}
