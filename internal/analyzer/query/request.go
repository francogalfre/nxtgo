package query

import (
	"go/ast"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// requestCall reads the methods of http.Request that take a key or require a multipart body.
func (found *finder) requestCall(frame *flow.Frame, call *ast.CallExpr) {
	function := frame.Callee(call)
	if !analyzer.IsFormParser(function) || len(call.Args) != 1 {
		return
	}

	switch name := function.Name(); {
	case name == "FormValue" && !found.hasForm:
		found.record(frame, call.Args[0], call, querySource)
	case !found.hasForm:
		return
	case name == "FormValue" || name == "PostFormValue":
		found.record(frame, call.Args[0], call, fieldSource)
	case name == "FormFile":
		found.multipart = true
		found.record(frame, call.Args[0], call, fileSource)
	case name == "ParseMultipartForm":
		found.multipart = true
	}
}
