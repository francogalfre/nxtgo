// Package query finds the query parameters a handler reads.
package query

import (
	"go/ast"
	"go/token"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

type finder struct {
	fileSet *token.FileSet
	method  string
	keys    map[string]bool
	warned  map[token.Pos]bool
	result  []analyzer.Warning
}

// Find returns the sorted, unique keys read with r.URL.Query(), r.Form and r.FormValue, plus a warning for reads it cannot follow.
func Find(fileSet *token.FileSet, method string, handler *flow.Frame) ([]string, []analyzer.Warning) {
	found := &finder{fileSet: fileSet, method: method, keys: make(map[string]bool), warned: make(map[token.Pos]bool)}

	handler.Calls(found.formValue)
	handler.Frames(found.scan)

	keys := make([]string, 0, len(found.keys))
	for key := range found.keys {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys, found.result
}

func (found *finder) warn(node ast.Node) {
	if found.warned[node.Pos()] {
		return
	}

	found.warned[node.Pos()] = true
	found.result = append(found.result, analyzer.Warning{
		Position: found.fileSet.Position(node.Pos()),
		Method:   found.method,
		Message:  "query parameters are read in a way nxtgo cannot follow",
		Hint:     `read each one with r.URL.Query().Get("name") using a constant name`,
	})
}
