package load

import (
	"go/ast"
	"go/parser"
	"go/token"
)

const paramValuesFileName = "zz_nxtgo_param_values.go"

// declaresParamValues reports whether the route already has its own top-level ParamValues function.
func declaresParamValues(files []*ast.File) bool {
	for _, file := range files {
		for _, declaration := range file.Decls {
			function, isFunction := declaration.(*ast.FuncDecl)
			if isFunction && function.Recv == nil && function.Name.Name == "ParamValues" {
				return true
			}
		}
	}
	return false
}

// paramValuesFile builds the helper Next injects at build time, which is absent from the source.
func paramValuesFile(fileSet *token.FileSet, packageName string) (*ast.File, error) {
	source := "package " + packageName + "\n\n" +
		"import \"net/http\"\n\n" +
		"func ParamValues(r *http.Request, name string) []string { return nil }\n"
	return parser.ParseFile(fileSet, paramValuesFileName, source, 0)
}
