package check

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func parseSource(t *testing.T, fileSet *token.FileSet, source string) *ast.File {
	t.Helper()

	file, err := parser.ParseFile(fileSet, "route.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}

	return file
}

func TestParamValuesDeclarationFindsEveryKind(t *testing.T) {
	declarations := map[string]string{
		"func":  "func ParamValues() {}\n",
		"var":   "var ParamValues = 1\n",
		"const": "const ParamValues = 1\n",
		"type":  "type ParamValues struct{}\n",
	}

	for kind, declaration := range declarations {
		t.Run(kind, func(t *testing.T) {
			file := parseSource(t, token.NewFileSet(), "package route\n\n"+declaration)

			if _, found := paramValuesDeclaration([]*ast.File{file}); !found {
				t.Error("declaration not found")
			}
		})
	}
}

func TestParamValuesDeclarationIgnoresMethodsAndOtherNames(t *testing.T) {
	file := parseSource(t, token.NewFileSet(), "package route\n\ntype T struct{}\n\nfunc (T) ParamValues() {}\n\nvar Other = 1\n")

	if _, found := paramValuesDeclaration([]*ast.File{file}); found {
		t.Error("a method or another name must not count as a ParamValues declaration")
	}
}

func TestRouteWithoutFilesHasNoPackage(t *testing.T) {
	pkg, info, problems := Route(token.NewFileSet(), "", "api/x", nil, nil)

	if pkg != nil || info == nil || len(problems) != 0 {
		t.Errorf("got %v, %v, %v", pkg, info, problems)
	}
}

func TestRouteReportsAUserDeclaredParamValues(t *testing.T) {
	fileSet := token.NewFileSet()
	file := parseSource(t, fileSet, "package route\n\nvar ParamValues = 1\n")

	_, _, problems := Route(fileSet, "", "api/x", []*ast.File{file}, nil)

	if len(problems) == 0 || !strings.Contains(problems[0].Error(), "Next injects its own ParamValues") {
		t.Errorf("problems = %v", problems)
	}
}
