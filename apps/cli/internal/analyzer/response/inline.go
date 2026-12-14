package response

import (
	"go/ast"

	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// inline walks the body of a function at the place it is called.
func (current *scope) inline(frame *flow.Frame, statements []ast.Stmt, call *ast.CallExpr) {
	var returned []write

	inner := *current
	inner.frame, inner.returned = frame, &returned

	written := inner.branch(statements)
	current.absorb(&inner, false)
	current.written = written

	// A caller that reads no result cannot stop after the function returned early.
	if current.discarded[call] {
		current.written = union(written, returned)
	}
}

// visitCall walks a literal invoked in place as a call, not as a closure that may never run.
func (current *scope) visitCall(call *ast.CallExpr) ast.Visitor {
	literal, invoked := ast.Unparen(call.Fun).(*ast.FuncLit)
	if !invoked {
		current.call(call)

		return current
	}

	for _, argument := range call.Args {
		current.walk(argument)
	}

	current.inline(current.frame, literal.Body.List, call)

	return nil
}

// localClosure finds the literal behind a call such as fail(), unless it is handed the request or the writer.
func (current *scope) localClosure(call *ast.CallExpr) (*flow.Frame, *ast.FuncLit, bool) {
	if current.passesRequestOrWriter(call) {
		return nil, nil, false
	}

	frame, traced := current.frame.Trace(call.Fun)
	literal, ok := traced.(*ast.FuncLit)

	return frame, literal, ok
}

func (current *scope) discard(expr ast.Expr) {
	if call, ok := ast.Unparen(expr).(*ast.CallExpr); ok {
		current.discarded[call] = true
	}
}

func (current *scope) noteReturn(statements []ast.Stmt) {
	if current.returned == nil || len(statements) == 0 {
		return
	}

	if _, returns := statements[len(statements)-1].(*ast.ReturnStmt); returns {
		*current.returned = union(*current.returned, current.written)
	}
}

func allBlank(targets []ast.Expr) bool {
	for _, target := range targets {
		if identifier, ok := target.(*ast.Ident); !ok || identifier.Name != "_" {
			return false
		}
	}

	return true
}
