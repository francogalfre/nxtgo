package load

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"
)

var methodOrder = []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}

const routeFileName = "route.go"

func methodRank(name string) int {
	for rank, method := range methodOrder {
		if method == name {
			return rank
		}
	}
	return -1
}

// findHandlers inspects the top-level declarations of route.go only, as Next does.
func findHandlers(
	fileSet *token.FileSet,
	files []*ast.File,
	info *types.Info,
) ([]Handler, []Warning, []error) {
	var handlers []Handler
	var warnings []Warning
	var problems []error
	for _, file := range files {
		if filepath.Base(fileSet.Position(file.Pos()).Filename) != routeFileName {
			continue
		}
		if file.Name.Name == "main" {
			problems = append(problems, mainPackageError(fileSet, file))
		}
		for _, declaration := range file.Decls {
			handler, warning := inspectDeclaration(fileSet, declaration, info)
			if handler != nil {
				handlers = append(handlers, *handler)
			}
			warnings = append(warnings, warning...)
		}
	}
	sort.SliceStable(handlers, func(left, right int) bool {
		return methodRank(handlers[left].Method) < methodRank(handlers[right].Method)
	})
	return handlers, warnings, problems
}

func inspectDeclaration(fileSet *token.FileSet, declaration ast.Decl, info *types.Info) (*Handler, []Warning) {
	switch typed := declaration.(type) {
	case *ast.FuncDecl:
		if typed.Recv != nil || methodRank(typed.Name.Name) < 0 {
			return nil, nil
		}
		function, _ := info.Defs[typed.Name].(*types.Func)
		if function == nil || !isHandlerSignature(function) {
			return nil, []Warning{wrongSignatureWarning(fileSet, typed)}
		}
		return &Handler{Method: typed.Name.Name, Declaration: typed, Function: function}, nil
	case *ast.GenDecl:
		return nil, variableHandlerWarnings(fileSet, typed)
	}
	return nil, nil
}

func variableHandlerWarnings(fileSet *token.FileSet, declaration *ast.GenDecl) []Warning {
	if declaration.Tok != token.VAR && declaration.Tok != token.CONST {
		return nil
	}
	var warnings []Warning
	for _, spec := range declaration.Specs {
		valueSpec, isValue := spec.(*ast.ValueSpec)
		if !isValue {
			continue
		}
		for _, name := range valueSpec.Names {
			if methodRank(name.Name) >= 0 {
				warnings = append(warnings, Warning{
					Position: fileSet.Position(name.Pos()),
					Message: "Next ignores handlers declared as variables; declare func " + name.Name +
						"(w http.ResponseWriter, r *http.Request)",
				})
			}
		}
	}
	return warnings
}

func wrongSignatureWarning(fileSet *token.FileSet, function *ast.FuncDecl) Warning {
	return Warning{
		Position: fileSet.Position(function.Name.Pos()),
		Message: function.Name.Name + " is not a handler because its signature is not exactly " +
			"(w http.ResponseWriter, r *http.Request) with no results; change it to func " +
			function.Name.Name + "(w http.ResponseWriter, r *http.Request)",
	}
}

func mainPackageError(fileSet *token.FileSet, file *ast.File) error {
	return fmt.Errorf(
		"%s: route.go cannot be package main because Next generates the entrypoint; use another package name such as \"package route\"",
		fileSet.Position(file.Name.Pos()),
	)
}
