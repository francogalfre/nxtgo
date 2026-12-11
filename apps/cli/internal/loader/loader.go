// Package loader holds the types every loading step shares.
package loader

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/packages"

	"github.com/francogalfre/nxtgo/internal/discovery"
)

type Handler struct {
	Method      string
	Declaration *ast.FuncDecl
	Function    *types.Func
}

type Warning struct {
	Position token.Position
	Method   string
	Message  string
	Hint     string
}

type Route struct {
	Route    discovery.Route
	Files    []*ast.File
	Types    *types.Package
	Info     *types.Info
	Handlers []Handler
	Warnings []Warning
	Errors   []error
}

type Program struct {
	FileSet    *token.FileSet
	ModuleRoot string
	ModulePath string
	Routes     []Route
	Packages   map[string]*packages.Package
}
