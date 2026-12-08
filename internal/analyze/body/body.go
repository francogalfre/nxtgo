// Package body finds the request body a handler decodes.
package body

import (
	"go/ast"
	"go/token"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/analyze/flow"
	"github.com/francogalfre/nxtgo/internal/analyze/literal"
)

// Find returns the first decode target that reads r.Body, plus a warning when its type is unknown.
func Find(fileSet *token.FileSet, method string, handler *flow.Frame) (*analyze.Value, []analyze.Warning) {
	var found *analyze.Value

	var warnings []analyze.Warning

	handler.Calls(func(frame *flow.Frame, call *ast.CallExpr) {
		if found != nil {
			return
		}

		target, ok := decodeTarget(frame, call)
		if !ok {
			return
		}

		value := literal.Of(frame, target)
		found = &value

		if value.Type == nil {
			warnings = append(warnings, unknownWarning(fileSet, method, frame, call, target))
		}
	})

	return found, warnings
}

func unknownWarning(
	fileSet *token.FileSet, method string, frame *flow.Frame, call *ast.CallExpr, target ast.Expr,
) analyze.Warning {
	return analyze.Warning{
		Position: fileSet.Position(call.Pos()),
		Method:   method,
		Message:  "request body type is unknown",
		Hint:     "the value passed to " + frame.Callee(call).Name() + " has static type " + typeName(frame, target) + "; decode into a concrete type",
	}
}
