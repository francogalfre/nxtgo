// Package check type-checks a route folder together with the injected ParamValues stub.
package check

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path"
)

// syntheticPathPrefix keeps route packages off real import paths, because [id] folders have none.
const syntheticPathPrefix = "/.nxtgo/route/"

func Route(
	fileSet *token.FileSet,
	modulePath string,
	outputPath string,
	files []*ast.File,
	importer types.Importer,
) (*types.Package, *types.Info, []error) {
	if len(files) == 0 {
		return nil, newInfo(), nil
	}

	var problems []error

	checked := files

	if declaration, found := paramValuesDeclaration(files); found {
		problems = append(problems, paramValuesError(fileSet.Position(declaration)))
	} else {
		helper, err := paramValuesFile(fileSet, files[0].Name.Name)
		if err != nil {
			return nil, newInfo(), []error{fmt.Errorf("build ParamValues helper: %w", err)}
		}

		checked = append(append([]*ast.File{}, files...), helper)
	}

	config := &types.Config{
		Importer: importer,
		Error:    func(err error) { problems = append(problems, err) },
	}
	info := newInfo()
	syntheticPath := path.Join(modulePathOrDefault(modulePath), syntheticPathPrefix, outputPath)

	// Check keeps going after errors and returns the first, which Error already collected.
	pkg, _ := config.Check(syntheticPath, fileSet, checked, info)

	return pkg, info, problems
}

func newInfo() *types.Info {
	return &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Instances:  make(map[*ast.Ident]types.Instance),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
}

func modulePathOrDefault(modulePath string) string {
	if modulePath == "" {
		return "nxtgo.invalid"
	}

	return modulePath
}
