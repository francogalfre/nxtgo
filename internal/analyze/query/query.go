// Package query finds the query parameters a handler reads.
package query

import (
	"go/ast"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/analyze/flow"
)

// Find returns the sorted, unique keys read with r.URL.Query().Get or r.FormValue.
func Find(handler *flow.Frame) []string {
	unique := make(map[string]bool)

	handler.Calls(func(frame *flow.Frame, call *ast.CallExpr) {
		if key, ok := keyOf(frame, call); ok {
			unique[key] = true
		}
	})

	keys := make([]string, 0, len(unique))
	for key := range unique {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

func keyOf(frame *flow.Frame, call *ast.CallExpr) (string, bool) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) != 1 {
		return "", false
	}

	switch {
	case selector.Sel.Name == "FormValue" && analyze.IsNamed(frame.Type(selector.X), "net/http", "Request"):
		return frame.ConstString(call.Args[0])
	case selector.Sel.Name == "Get" && isQueryCall(frame, selector.X):
		return frame.ConstString(call.Args[0])
	}

	return "", false
}

// isQueryCall accepts r.URL.Query() and a variable that holds it.
func isQueryCall(frame *flow.Frame, expr ast.Expr) bool {
	tracedFrame, traced := frame.Trace(expr)

	query, ok := traced.(*ast.CallExpr)
	if !ok {
		return false
	}

	function := tracedFrame.Callee(query)

	return function != nil && function.Name() == "Query" && function.Pkg() != nil && function.Pkg().Path() == "net/url"
}
