package query

import (
	"go/ast"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// sourceOf says whether expr yields the query values (isSource) and whether Get, Has or an index can read them (recognizable).
func sourceOf(frame *flow.Frame, expr ast.Expr) (recognizable bool, isSource bool) {
	if identifier, ok := expr.(*ast.Ident); ok && frame.Info.Uses[identifier] == nil {
		return false, false
	}

	tracedFrame, traced := frame.Trace(expr)

	switch typed := traced.(type) {
	case *ast.CallExpr:
		function := tracedFrame.Callee(typed)
		isQuery := function != nil && function.Name() == "Query" && function.Pkg() != nil && function.Pkg().Path() == "net/url"

		return isQuery, isQuery
	case *ast.SelectorExpr:
		switch {
		case typed.Sel.Name == "Form" && analyzer.IsNamed(tracedFrame.Info.TypeOf(typed.X), "net/http", "Request"):
			return true, true
		case typed.Sel.Name == "RawQuery" && analyzer.IsNamed(tracedFrame.Info.TypeOf(typed.X), "net/url", "URL"):
			return false, true
		}
	}

	return false, false
}
