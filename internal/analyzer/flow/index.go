// Package flow follows values through helper calls that live inside the user's module.
package flow

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"

	"github.com/francogalfre/nxtgo/internal/loader"
)

type entry struct {
	declaration *ast.FuncDecl
	info        *types.Info
}

// Index finds the declaration of any function whose source is inside the module.
type Index struct {
	entries map[token.Pos]entry
}

func NewIndex(program *loader.Program) *Index {
	index := &Index{entries: make(map[token.Pos]entry)}

	for position := range program.Routes {
		route := &program.Routes[position]
		index.add(route.Files, route.Info)
	}

	seen := make(map[*packages.Package]bool)
	for _, loaded := range program.Packages {
		index.addPackage(loaded, program.ModulePath, seen)
	}

	return index
}

func (index *Index) addPackage(loaded *packages.Package, modulePath string, seen map[*packages.Package]bool) {
	if seen[loaded] {
		return
	}

	seen[loaded] = true

	if modulePath != "" && (loaded.PkgPath == modulePath || strings.HasPrefix(loaded.PkgPath, modulePath+"/")) {
		index.add(loaded.Syntax, loaded.TypesInfo)
	}

	for _, imported := range loaded.Imports {
		index.addPackage(imported, modulePath, seen)
	}
}

func (index *Index) add(files []*ast.File, info *types.Info) {
	if info == nil {
		return
	}

	for _, file := range files {
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && function.Body != nil {
				index.entries[function.Name.Pos()] = entry{declaration: function, info: info}
			}
		}
	}
}

// Root starts a frame at a handler body.
func (index *Index) Root(info *types.Info, body *ast.BlockStmt) *Frame {
	return &Frame{Info: info, Body: body, index: index}
}
