// Package handlers finds the HTTP method functions of route.go and warns about the ones Next ignores.
package handlers

import (
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"sort"

	"github.com/francogalfre/nxtgo/internal/loader"
)

const routeFileName = "route.go"

// Find inspects route.go only, as Next does.
func Find(fileSet *token.FileSet, files []*ast.File, info *types.Info) ([]loader.Handler, []loader.Warning, []error) {
	var handlers []loader.Handler
	var warnings []loader.Warning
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

func inspectDeclaration(fileSet *token.FileSet, declaration ast.Decl, info *types.Info) (*loader.Handler, []loader.Warning) {
	switch typed := declaration.(type) {
	case *ast.FuncDecl:
		if typed.Recv != nil || methodRank(typed.Name.Name) < 0 {
			return nil, nil
		}

		function, _ := info.Defs[typed.Name].(*types.Func)
		if function == nil || !isHandlerSignature(function) {
			return nil, []loader.Warning{wrongSignatureWarning(fileSet, typed)}
		}

		return &loader.Handler{Method: typed.Name.Name, Declaration: typed, Function: function}, nil
	case *ast.GenDecl:
		return nil, variableHandlerWarnings(fileSet, typed)
	}

	return nil, nil
}
