package files

import (
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/francogalfre/nxtgo/internal/gen/ts"
	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

type renderedFile struct {
	path   string
	source []byte
	types  int
}

func (set *sharedSet) render() []renderedFile {
	var rendered []renderedFile

	for _, file := range set.byPackage {
		statements := declarationStatements(file.declarations, file.table)
		imported := set.importedBy(statementRefs(statements), file.declarations[0].Package)
		imports := set.imports(file.path, file.table, imported)
		source := ts.Render(ts.File{Imports: imports, Statements: statements}, file.table.resolve)
		rendered = append(rendered, renderedFile{path: file.path, source: source, types: len(statements)})
	}

	return rendered
}

func renderRoute(route routeTypes, shared *sharedSet) ([]byte, int) {
	reserved := make([]string, len(route.exports))
	for position, export := range route.exports {
		reserved[position] = export.Name
	}

	table := newNamer(reserved)

	var local []jsonsem.Declaration

	for _, declaration := range route.declarations {
		if declaration.Package == route.localPackage {
			local = append(local, declaration)
			table.claim(declaration)
		}
	}

	statements := append(append([]ts.Statement{}, route.exports...), declarationStatements(local, table)...)
	imported := shared.importedBy(statementRefs(statements), route.localPackage)
	imports := shared.imports(route.path, table, imported)

	return ts.Render(ts.File{Imports: imports, Statements: statements}, table.resolve), len(statements)
}

// declarationStatements keeps the names the table already holds, sorted by name.
func declarationStatements(declarations []jsonsem.Declaration, table *namer) []ts.Statement {
	statements := make([]ts.Statement, len(declarations))

	for position, declaration := range declarations {
		statements[position] = ts.Statement{
			Name: table.names[declaration.Key()], Params: declaration.Params,
			IsInterface: declaration.IsStruct, Fields: declaration.Fields, Alias: declaration.Alias,
		}
	}

	sort.Slice(statements, func(left, right int) bool { return statements[left].Name < statements[right].Name })

	return statements
}

// importedBy lists the declarations of other packages that the given references point at.
func (set *sharedSet) importedBy(references []jsonsem.Key, ownPackage string) []jsonsem.Declaration {
	seen := map[jsonsem.Key]bool{}

	var found []jsonsem.Declaration

	for _, key := range references {
		if key.Package != ownPackage && !seen[key] {
			seen[key] = true
			found = append(found, set.declarations[key])
		}
	}

	return found
}

func statementRefs(statements []ts.Statement) []jsonsem.Key {
	var references []jsonsem.Key

	for _, statement := range statements {
		references = append(references, jsonsem.Refs(jsonsem.Type{Kind: jsonsem.KindObject, Fields: statement.Fields})...)
		references = append(references, jsonsem.Refs(statement.Alias)...)
	}

	return references
}

func (set *sharedSet) imports(from string, table *namer, imported []jsonsem.Declaration) []ts.Import {
	return set.importsOf(from, table, imported, "", ".ts")
}

// importsOf lists the imports of declarations from their shared files. A name gets suffix, and a file the extension.
func (set *sharedSet) importsOf(from string, table *namer, imported []jsonsem.Declaration, suffix, extension string) []ts.Import {
	sort.Slice(imported, func(left, right int) bool { return keyLess(imported[left].Key(), imported[right].Key()) })

	byPath := map[string][]string{}

	for _, declaration := range imported {
		target := strings.TrimSuffix(set.byPackage[declaration.Package].path, ".ts") + extension
		local := table.claim(declaration) + suffix
		declared := set.declared[declaration.Key()] + suffix

		if local != declared {
			declared += " as " + local
		}

		importPath := relativeImport(from, target)
		byPath[importPath] = append(byPath[importPath], declared)
	}

	imports := make([]ts.Import, 0, len(byPath))

	for importPath, names := range byPath {
		sort.Strings(names)
		imports = append(imports, ts.Import{Path: importPath, Names: names})
	}

	sort.Slice(imports, func(left, right int) bool { return imports[left].Path < imports[right].Path })

	return imports
}

func relativeImport(from string, target string) string {
	relative, err := filepath.Rel(path.Dir(from), strings.TrimSuffix(target, ".ts"))
	if err != nil {
		return strings.TrimSuffix(target, ".ts")
	}

	relative = filepath.ToSlash(relative)
	if !strings.HasPrefix(relative, ".") {
		return "./" + relative
	}

	return relative
}
