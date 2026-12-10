// Package body finds the request body a handler decodes.
package body

import (
	"go/ast"
	"go/token"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
	"github.com/francogalfre/nxtgo/internal/analyzer/literal"
)

// Find returns the first decode target that reads r.Body, plus a warning when its type is unknown.
func Find(fileSet *token.FileSet, method string, handler *flow.Frame) (*analyzer.Value, []analyzer.Warning) {
	var found *analyzer.Value
	var warnings []analyzer.Warning
	var firstRead *ast.CallExpr

	handler.Calls(func(frame *flow.Frame, call *ast.CallExpr) {
		if firstRead == nil && readsBody(frame, call) {
			firstRead = call
		}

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

	if found == nil && firstRead != nil {
		warnings = append(warnings, analyzer.Warning{
			Position: fileSet.Position(firstRead.Pos()), Method: method,
			Message: "request body is read but its type is unknown",
			Hint:    "decode it with json.NewDecoder(r.Body).Decode(&value) or json.Unmarshal into a concrete type",
		})
	}

	return found, warnings
}

// readsBody is true for a call that receives r.Body as an argument.
func readsBody(frame *flow.Frame, call *ast.CallExpr) bool {
	for _, argument := range call.Args {
		if mentionsBody(frame, argument) {
			return true
		}
	}

	return false
}

func unknownWarning(
	fileSet *token.FileSet, method string, frame *flow.Frame, call *ast.CallExpr, target ast.Expr,
) analyzer.Warning {
	return analyzer.Warning{
		Position: fileSet.Position(call.Pos()),
		Method:   method,
		Message:  "request body type is unknown",
		Hint:     "the value passed to " + frame.Callee(call).Name() + " has static type " + typeName(frame, target) + "; decode into a concrete type",
	}
}
