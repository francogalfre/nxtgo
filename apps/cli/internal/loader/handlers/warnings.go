package handlers

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/francogalfre/nxtgo/internal/loader"
)

const handlerSignature = "(w http.ResponseWriter, r *http.Request)"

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
					Method:   name.Name,
					Message:  "Next ignores handlers declared as variables",
					Hint:     "declare it as func " + name.Name + handlerSignature,
				})
			}
		}
	}

	return warnings
}

func wrongSignatureWarning(fileSet *token.FileSet, function *ast.FuncDecl) loader.Warning {
	return loader.Warning{
		Position: fileSet.Position(function.Name.Pos()),
		Method:   function.Name.Name,
		Message:  function.Name.Name + " is not a handler because its signature is not exactly " + handlerSignature + " with no results",
		Hint:     "change it to func " + function.Name.Name + handlerSignature,
	}
}

func mainPackageError(fileSet *token.FileSet, file *ast.File) error {
	return fmt.Errorf(
		"%s: route.go cannot be package main because Next generates the entrypoint; use another package name such as \"package route\"",
		fileSet.Position(file.Name.Pos()),
	)
}
