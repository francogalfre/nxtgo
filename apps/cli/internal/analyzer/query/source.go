package query

import (
	"go/ast"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

type sourceKind int

const (
	notSource sourceKind = iota
	querySource
	fieldSource
	fileSource
)

// sourceOf says what expr yields the values of, and whether Get, Has or an index can read them (recognizable).
func sourceOf(frame *flow.Frame, expr ast.Expr, hasForm bool) (kind sourceKind, recognizable bool) {
	if identifier, ok := expr.(*ast.Ident); ok && frame.Info.Uses[identifier] == nil {
		return notSource, false
	}

	tracedFrame, traced := frame.Trace(expr)

	switch typed := traced.(type) {
	case *ast.CallExpr:
		function := tracedFrame.Callee(typed)
		if function != nil && function.Name() == "Query" && function.Pkg() != nil && function.Pkg().Path() == "net/url" {
			return querySource, true
		}
	case *ast.SelectorExpr:
		return fieldOf(tracedFrame, typed, hasForm)
	}

	return notSource, false
}

// fieldOf recognizes r.Form, r.PostForm, the maps of r.MultipartForm and r.URL.RawQuery.
func fieldOf(frame *flow.Frame, selector *ast.SelectorExpr, hasForm bool) (sourceKind, bool) {
	owner := frame.Info.TypeOf(selector.X)
	name := selector.Sel.Name
	isRequest := analyzer.IsNamed(owner, "net/http", "Request")
	isMultipart := analyzer.IsNamed(owner, "mime/multipart", "Form")

	switch {
	case name == "RawQuery" && analyzer.IsNamed(owner, "net/url", "URL"):
		return querySource, false
	case name == "Form" && isRequest && !hasForm:
		return querySource, true
	case !hasForm:
		return notSource, false
	case isRequest && (name == "Form" || name == "PostForm"), isMultipart && name == "Value":
		return fieldSource, true
	case isMultipart && name == "File":
		return fileSource, true
	}

	return notSource, false
}
