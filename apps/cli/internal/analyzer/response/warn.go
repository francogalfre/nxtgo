package response

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

const changedHint = "set every key inside the map literal and only read it afterwards, or return a struct"

func (current *scope) warnUnknown(frame *flow.Frame, expr ast.Expr, sink *ast.CallExpr, value analyzer.Value) {
	if value.Changed {
		current.warnAt(sink, "response map may be changed after it is built", changedHint)

		return
	}

	if value.Type == nil {
		current.warnAt(sink, "response type is unknown", unknownHint(frame, expr, sink))

		return
	}

	for _, field := range value.Fields {
		switch {
		case field.Value.Changed:
			current.warnAt(sink, "response field "+field.Name+" may be changed after it is built", changedHint)
		case field.Value.Type == nil:
			current.warnAt(sink, "response field "+field.Name+" is unknown",
				"give the value a concrete type in the map literal or return a struct")
		}
	}
}

func (current *scope) warnStatus(sink ast.Node) {
	current.warnAt(sink, "response status is unknown",
		"set the status with a constant such as http.StatusCreated on every path before writing")
}

func (current *scope) warnWrapped(sink ast.Node) {
	current.warnAt(sink, "the response writer is wrapped in a custom type",
		"write to the original http.ResponseWriter so nxtgo can see what is sent")
}

// warnUnfollowed reports a call that receives the request or the writer but cannot be read.
func (current *scope) warnUnfollowed(call *ast.CallExpr, function *types.Func) {
	name := types.ExprString(call.Fun)

	if function != nil {
		if isHarmless(function) {
			return
		}

		name = function.Name()
	}

	if tv := current.frame.Info.Types[call.Fun]; tv.IsBuiltin() || tv.IsType() || !current.passesRequestOrWriter(call) {
		return
	}

	if current.passesWriter(call) {
		current.poison(call)
	}

	current.warnAt(call, "call to "+name+" is not followed",
		"it receives the request or the response writer, so its reads and writes may be missing; "+
			"do them in the handler or in a helper inside the module at most two calls deep")
}

func (current *scope) warnAt(node ast.Node, message string, hint string) {
	position := current.fileSet.Position(node.Pos())
	key := position.String() + "|" + message

	if current.warned[key] {
		return
	}

	current.warned[key] = true
	current.warnings = append(current.warnings, analyzer.Warning{Position: position, Method: current.method, Message: message, Hint: hint})
}

func unknownHint(frame *flow.Frame, expr ast.Expr, sink *ast.CallExpr) string {
	if expr == nil {
		return "nxtgo cannot see the JSON inside these bytes; send a struct with json.NewEncoder(w).Encode instead"
	}

	typeName := "unknown"
	suggestion := "pass a struct or a map literal with concrete values instead"

	if t := frame.Type(expr); t != nil {
		typeName = types.TypeString(t, nil)
	}

	tracedFrame, traced := frame.Trace(expr)
	if origin, ok := traced.(*ast.CallExpr); ok && tracedFrame.Callee(origin) != nil {
		suggestion = "return a concrete type from " + tracedFrame.Callee(origin).Name() + " instead"
	}

	return "the value passed to " + frame.Callee(sink).Name() + " has static type " + typeName + "; " + suggestion
}

// isHarmless accepts calls that take the request or writer but write nothing, and the injected ParamValues helper.
func isHarmless(function *types.Func) bool {
	if function.Name() == "ParamValues" {
		return true
	}

	if function.Pkg() == nil {
		return false
	}

	switch path := function.Pkg().Path(); path {
	case "log", "log/slog":
		return true
	case "fmt":
		return strings.HasPrefix(function.Name(), "Sprint") || function.Name() == "Errorf"
	default:
		return harmless[path+"."+function.Name()]
	}
}
