package handlers

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/francogalfre/nxtgo/internal/loader"
)

func variableHandlerWarnings(fileSet *token.FileSet, declaration *ast.GenDecl) []loader.Warning {
	if declaration.Tok != token.VAR && declaration.Tok != token.CONST {
		return nil
	}

	var warnings []loader.Warning

	for _, spec := range declaration.Specs {
		valueSpec, isValue := spec.(*ast.ValueSpec)
		if !isValue {
			continue
		}

		for _, name := range valueSpec.Names {
			if methodRank(name.Name) >= 0 {
				warnings = append(warnings, loader.Warning{
					Position: fileSet.Position(name.Pos()),
					Message: "Next ignores handlers declared as variables; declare func " + name.Name +
						"(w http.ResponseWriter, r *http.Request)",
				})
			}
		}
	}

	return warnings
}

func wrongSignatureWarning(fileSet *token.FileSet, function *ast.FuncDecl) loader.Warning {
	return loader.Warning{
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
