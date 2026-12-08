package response

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/analyze/flow"
)

// scope is the state of one code path: a block gets a copy, so a status set in a branch never leaks out.
type scope struct {
	*result
	frame       *flow.Frame
	status      int
	contentType string
}

func (current *scope) Visit(node ast.Node) ast.Visitor {
	switch typed := node.(type) {
	case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
		inner := *current

		return &inner
	case *ast.CallExpr:
		current.call(typed)
	}

	return current
}

func (current *scope) call(call *ast.CallExpr) {
	function := current.frame.Callee(call)
	if function == nil {
		return
	}

	if current.known(call, function) {
		return
	}

	if child, entered := current.frame.Enter(call); entered {
		inner := *current
		inner.frame = child

		ast.Walk(&inner, child.Body)
	}
}

// known handles the standard library calls that write a response and reports whether it did.
func (current *scope) known(call *ast.CallExpr, function *types.Func) bool {
	name := function.Name()
	selector, isSelector := call.Fun.(*ast.SelectorExpr)

	var receiver types.Type
	if isSelector {
		receiver = current.frame.Type(selector.X)
	}

	switch {
	case analyze.IsFunction(function, "net/http", "Error") && len(call.Args) == 3:
		current.addWithStatus(analyze.KindText, call.Args[2])
	case analyze.IsFunction(function, "net/http", "Redirect") && len(call.Args) == 4:
		current.addWithStatus(analyze.KindNone, call.Args[3])
	case function.Pkg() != nil && function.Pkg().Path() == "fmt" && strings.HasPrefix(name, "Fprint") && current.writesToResponse(call):
		current.addWithStatus(analyze.KindText, nil)
	case isSelector && name == "WriteHeader" && isResponseWriter(receiver) && len(call.Args) == 1:
		current.status, _ = current.frame.ConstInt(call.Args[0])
	case isSelector && (name == "Set" || name == "Add") && len(call.Args) == 2:
		current.rememberContentType(selector, call)
	case isSelector && name == "Encode" && isEncoder(receiver) && len(call.Args) == 1:
		current.addJSON(current.frame, call.Args[0], call)
	case isSelector && name == "Write" && isResponseWriter(receiver) && len(call.Args) == 1:
		current.write(call)
	default:
		return false
	}

	return true
}

func (current *scope) addWithStatus(kind analyze.Kind, statusExpr ast.Expr) {
	status := current.status

	if statusExpr != nil {
		status, _ = current.frame.ConstInt(statusExpr)
	}

	current.add(analyze.Response{Status: status, Kind: kind})
}

func (current *scope) writesToResponse(call *ast.CallExpr) bool {
	return len(call.Args) > 0 && isResponseWriter(current.frame.Type(call.Args[0]))
}
