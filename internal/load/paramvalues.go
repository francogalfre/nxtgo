package load

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

const paramValuesFileName = "zz_nxtgo_param_values.go"

// paramValuesDeclaration finds a top-level func, var, const or type named ParamValues in the route.
func paramValuesDeclaration(files []*ast.File) (token.Pos, bool) {
	for _, file := range files {
		for _, declaration := range file.Decls {
			if position, found := declaredParamValues(declaration); found {
				return position, true
			}
		}
	}
	return token.NoPos, false
}

func declaredParamValues(declaration ast.Decl) (token.Pos, bool) {
	switch typed := declaration.(type) {
	case *ast.FuncDecl:
		return typed.Name.Pos(), typed.Recv == nil && typed.Name.Name == "ParamValues"
	case *ast.GenDecl:
		for _, spec := range typed.Specs {
			for _, name := range specNames(spec) {
				if name.Name == "ParamValues" {
					return name.Pos(), true
				}
			}
		}
	}
	return token.NoPos, false
}

func specNames(spec ast.Spec) []*ast.Ident {
	switch typed := spec.(type) {
	case *ast.ValueSpec:
		return typed.Names
	case *ast.TypeSpec:
		return []*ast.Ident{typed.Name}
	}
	return nil
}

func paramValuesError(position token.Position) error {
	return fmt.Errorf(
		"%s: ParamValues is declared here, but Next injects its own ParamValues at build time and the two collide: "+
			"rename or remove this declaration", position)
}

// paramValuesFile builds the helper Next injects at build time, which is absent from the source.
func paramValuesFile(fileSet *token.FileSet, packageName string) (*ast.File, error) {
	source := "package " + packageName + "\n\n" +
		"import \"net/http\"\n\n" +
		"func ParamValues(r *http.Request, name string) []string { return nil }\n"
	return parser.ParseFile(fileSet, paramValuesFileName, source, 0)
}
