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
	var seen reads

	handler.Calls(func(frame *flow.Frame, call *ast.CallExpr) {
		seen.note(frame, call)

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

	if firstRead := seen.unexplained(); found == nil && firstRead != nil {
		if seen.raw(method) {
			found = &analyzer.Value{}
		}

		warnings = append(warnings, analyzer.Warning{
			Position: fileSet.Position(firstRead.Pos()), Method: method,
			Message: "request body is read but its type is unknown",
			Hint:    "decode it with json.NewDecoder(r.Body).Decode(&value) or json.Unmarshal into a concrete type",
		})
	}

	return found, warnings
}

// reads remembers the first calls that receive the request body.
type reads struct {
	first *ast.CallExpr
	// unwrapped is the first one that is not a size limit around the body.
	unwrapped  *ast.CallExpr
	parsesForm bool
	readAll    bool
}

func (seen *reads) note(frame *flow.Frame, call *ast.CallExpr) {
	function := frame.Callee(call)
	seen.parsesForm = seen.parsesForm || analyzer.IsFormParser(function)

	if !readsBody(frame, call) {
		return
	}

	seen.readAll = seen.readAll || analyzer.IsFunction(function, "io", "ReadAll")

	if seen.first == nil {
		seen.first = call
	}

	limits := analyzer.IsFunction(function, "net/http", "MaxBytesReader") || analyzer.IsFunction(function, "io", "LimitReader")
	if seen.unwrapped == nil && !limits {
		seen.unwrapped = call
	}
}

// unexplained returns the call to warn about: limiting a body that is then parsed as a form is expected.
func (seen reads) unexplained() *ast.CallExpr {
	if seen.parsesForm {
		return seen.unwrapped
	}

	return seen.first
}

// raw says the handler takes a body of its own, which the client must be able to send.
func (seen reads) raw(method string) bool {
	return seen.readAll && !seen.parsesForm && method != "GET" && method != "HEAD"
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
