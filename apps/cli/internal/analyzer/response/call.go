package response

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/francogalfre/nxtgo/internal/analyzer"
)

// harmless lists calls that take the request or the writer without producing a response of their own.
var harmless = map[string]bool{
	"encoding/json.NewEncoder": true, "encoding/json.NewDecoder": true,
	"net/http.MaxBytesReader": true, "net/http.SetCookie": true,
	"io.ReadAll": true, "io.LimitReader": true,
}

func (current *scope) call(call *ast.CallExpr) {
	function := current.frame.Callee(call)
	if function != nil && current.known(call, function) {
		return
	}

	if current.hasWrappedReceiver(call) {
		current.warnWrapped(call)

		return
	}

	if child, entered := current.frame.Enter(call); entered {
		inner := *current
		inner.frame = child

		written := inner.branch(child.Body.List)
		current.absorb(&inner, false)
		current.written = written

		return
	}

	current.warnUnfollowed(call, function)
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
	case analyzer.IsFunction(function, "net/http", "Error") && len(call.Args) == 3:
		status, _ := current.frame.ConstInt(call.Args[2])
		current.noteWrite(write{status: effective(status)}, call)
		current.addWithStatus(analyzer.KindText, call.Args[2], call)
	case analyzer.IsFunction(function, "net/http", "Redirect") && len(call.Args) == 4:
		current.addWithStatus(analyzer.KindNone, call.Args[3], call)
	case function.Pkg() != nil && function.Pkg().Path() == "fmt" && strings.HasPrefix(name, "Fprint") && current.writesToResponse(call):
		current.writeBytes(call, true)
	case isSelector && name == "WriteHeader" && isResponseWriter(receiver) && len(call.Args) == 1:
		current.setStatus(call.Args[0])
	case isSelector && (name == "Set" || name == "Add") && len(call.Args) == 2 && current.isResponseHeader(selector.X):
		current.rememberContentType(name, call)
	case isSelector && name == "Encode" && isEncoder(receiver) && len(call.Args) == 1:
		current.encode(selector.X, call)
	case isSelector && name == "Write" && isResponseWriter(receiver) && len(call.Args) == 1:
		current.write(call)
	default:
		return false
	}

	return true
}

func (current *scope) setStatus(expr ast.Expr) {
	status, constant := current.frame.ConstInt(expr)
	current.status, current.statusUnknown = status, !constant
}

func (current *scope) encode(encoder ast.Expr, call *ast.CallExpr) {
	switch current.encoderWriter(encoder) {
	case writerExact:
		current.addJSON(current.frame, call.Args[0], call)
	case writerOther:
		return
	case writerWrapped:
		current.warnWrapped(call)
	default:
		current.warnAt(call, "cannot tell where this json encoder writes",
			"create it with json.NewEncoder(w) in the handler so nxtgo can see the response")
	}
}

func (current *scope) writesToResponse(call *ast.CallExpr) bool {
	return len(call.Args) > 0 && isResponseWriter(current.frame.Type(call.Args[0]))
}

func (current *scope) hasWrappedReceiver(call *ast.CallExpr) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)

	return ok && writerOf(current.frame.Type(selector.X)) == writerWrapped
}

// isResponseHeader accepts w.Header() and a variable that holds it.
func (current *scope) isResponseHeader(expr ast.Expr) bool {
	tracedFrame, traced := current.frame.Trace(expr)

	header, ok := traced.(*ast.CallExpr)
	if !ok {
		return false
	}

	selector, isSelector := header.Fun.(*ast.SelectorExpr)

	return isSelector && selector.Sel.Name == "Header" && isResponseWriter(tracedFrame.Type(selector.X))
}

func (current *scope) passesRequestOrWriter(call *ast.CallExpr) bool {
	for _, argument := range call.Args {
		argumentType := current.frame.Type(argument)
		if carriesWriter(argumentType) || analyzer.IsNamed(argumentType, "net/http", "Request") {
			return true
		}
	}

	return false
}
