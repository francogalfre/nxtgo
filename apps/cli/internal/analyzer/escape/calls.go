package escape

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// call follows the value into builtins, known readers and module helpers; any other call leaks it.
func (tracker *tracker) call(frame *flow.Frame, call *ast.CallExpr, node ast.Expr) bool {
	typed := frame.Info.Types[call.Fun]

	switch {
	case typed.IsType():
		return tracker.leaks(frame, call)
	case typed.IsBuiltin():
		return tracker.builtin(frame, call, node)
	case onlyReads(frame.Callee(call)):
		return false
	}

	position := slices.Index(call.Args, node)
	if position < 0 {
		return true
	}

	child, parameter, followed := frame.Parameter(call, position)
	if !followed {
		return true
	}

	return parameter != nil && tracker.variable(child, parameter)
}

func (tracker *tracker) builtin(frame *flow.Frame, call *ast.CallExpr, node ast.Expr) bool {
	switch types.ExprString(call.Fun) {
	case "len", "cap", "print", "println", "panic":
		return false
	case "append":
		return tracker.leaks(frame, call)
	case "delete", "clear":
		return slices.Index(call.Args, node) == 0
	}

	return true
}

// onlyReads lists the standard library calls that receive a value and never change it.
func onlyReads(function *types.Func) bool {
	if function == nil || function.Pkg() == nil {
		return false
	}

	name := function.Name()

	switch function.Pkg().Path() {
	case "log", "log/slog":
		return true
	case "fmt":
		return strings.Contains(name, "Print") || name == "Errorf"
	case "encoding/json":
		return name == "Encode" || analyzer.IsFunction(function, "encoding/json", "Marshal") ||
			analyzer.IsFunction(function, "encoding/json", "MarshalIndent")
	}

	return false
}
