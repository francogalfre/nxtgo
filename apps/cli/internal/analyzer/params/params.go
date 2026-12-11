// Package params finds the path parameters a handler reads and warns about names the route folder lacks.
package params

import (
	"go/ast"
	"go/token"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
	"github.com/francogalfre/nxtgo/internal/loader"
)

// Warnings reports each parameter name read that is not a param of the route folder.
func Warnings(fileSet *token.FileSet, method string, route *loader.Route, handler *flow.Frame) []analyzer.Warning {
	known := make(map[string]bool, len(route.Route.Params))
	for _, param := range route.Route.Params {
		known[param.Name] = true
	}

	reported := make(map[string]bool)

	var warnings []analyzer.Warning

	handler.Calls(func(frame *flow.Frame, call *ast.CallExpr) {
		name, ok := nameOf(frame, call)
		if !ok || known[name] || reported[name] {
			return
		}

		reported[name] = true
		warnings = append(warnings, analyzer.Warning{
			Position: fileSet.Position(call.Pos()),
			Method:   method,
			Message:  "path parameter " + name + " is not in the route folder",
			Hint:     "rename it to match a [param] folder or add a folder named [" + name + "]",
		})
	})

	return warnings
}

func nameOf(frame *flow.Frame, call *ast.CallExpr) (string, bool) {
	function := frame.Callee(call)
	if function == nil {
		return "", false
	}

	switch selector, isSelector := call.Fun.(*ast.SelectorExpr); {
	case isSelector && function.Name() == "PathValue" && len(call.Args) == 1 &&
		analyzer.IsNamed(frame.Type(selector.X), "net/http", "Request"):
		return frame.ConstString(call.Args[0])
	case function.Name() == "ParamValues" && len(call.Args) == 2:
		return frame.ConstString(call.Args[1])
	}

	return "", false
}
