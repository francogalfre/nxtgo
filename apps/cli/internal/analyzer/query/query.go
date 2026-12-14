// Package query finds the query parameters and form fields a handler reads.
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
	// hasForm says the method carries a form body, so form reads are not query parameters.
	hasForm   bool
	keys      map[string]bool
	lists     map[string]bool
	fields    map[string]bool
	repeated  map[string]bool
	multipart bool
	warned    map[token.Pos]bool
	result    []analyzer.Warning
}

// Find returns the sorted, unique query keys, the keys read as lists and the form body, plus a warning for reads it cannot follow.
func Find(fileSet *token.FileSet, method string, handler *flow.Frame) ([]string, []string, *analyzer.Form, []analyzer.Warning) {
	found := &finder{
		fileSet: fileSet, method: method, hasForm: method == "POST" || method == "PUT" || method == "PATCH",
		keys: make(map[string]bool), lists: make(map[string]bool), fields: make(map[string]bool),
		repeated: make(map[string]bool), warned: make(map[token.Pos]bool),
	}

	handler.Calls(found.requestCall)
	handler.Frames(found.scan)

	return sortedNames(found.keys), sortedNames(found.lists), found.form(), found.result
}

func (found *finder) form() *analyzer.Form {
	if len(found.fields) == 0 && !found.multipart {
		return nil
	}

	form := &analyzer.Form{Multipart: found.multipart}
	for _, name := range sortedNames(found.fields) {
		form.Fields = append(form.Fields, analyzer.FormField{Name: name, File: found.fields[name], Repeated: found.repeated[name]})
	}

	return form
}

func sortedNames(set map[string]bool) []string {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

func (found *finder) record(frame *flow.Frame, key ast.Expr, at ast.Node, kind sourceKind) {
	name, ok := frame.ConstString(key)

	switch {
	case !ok:
		found.warn(at, kind)
	case kind == querySource:
		found.keys[name] = true
		if isIndex(at) {
			found.lists[name] = true
		}
	default:
		found.fields[name] = found.fields[name] || kind == fileSource
		found.multipart = found.multipart || kind == fileSource
		found.repeated[name] = found.repeated[name] || isIndex(at)
	}
}

func (found *finder) warn(node ast.Node, kind sourceKind) {
	if found.warned[node.Pos()] {
		return
	}

	found.warned[node.Pos()] = true

	warning := analyzer.Warning{
		Position: found.fileSet.Position(node.Pos()),
		Method:   found.method,
		Message:  "query parameters are read in a way nxtgo cannot follow",
		Hint:     `read each one with r.URL.Query().Get("name") using a constant name`,
	}

	if kind != querySource {
		warning.Message = "form fields are read in a way nxtgo cannot follow"
		warning.Hint = `read each one with r.FormValue("name") or r.FormFile("name") using a constant name`
	}

	found.result = append(found.result, warning)
}

// isIndex reports whether the read is values["key"], which returns every value of the key.
func isIndex(at ast.Node) bool {
	_, ok := at.(*ast.IndexExpr)

	return ok
}
