package response

import (
	"go/ast"

	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

const unknownContentType = "?"

// scope is the state of one code path: a block gets a copy and merges back only what is certain.
type scope struct {
	*result
	frame         *flow.Frame
	status        int
	statusUnknown bool
	contentType   string
}

func (current *scope) Visit(node ast.Node) ast.Visitor {
	switch typed := node.(type) {
	case *ast.BlockStmt:
		return current.branch(typed.List)
	case *ast.CaseClause:
		for _, expression := range typed.List {
			ast.Walk(current, expression)
		}

		return current.branch(typed.Body)
	case *ast.CommClause:
		return current.branch(typed.Body)
	case *ast.DeferStmt:
		current.deferred(typed.Call)

		return nil
	case *ast.GoStmt:
		current.deferred(typed.Call)

		return nil
	case *ast.CallExpr:
		current.call(typed)
	}

	return current
}

func (current *scope) branch(statements []ast.Stmt) ast.Visitor {
	inner := *current

	for _, statement := range statements {
		ast.Walk(&inner, statement)
	}

	current.absorb(&inner, endsPath(statements))

	return nil
}

// absorb keeps the status and Content-Type of a block that falls through only when they did not change.
func (current *scope) absorb(inner *scope, endsPath bool) {
	if endsPath {
		return
	}

	if inner.status != current.status || inner.statusUnknown {
		current.statusUnknown = true
	}

	if inner.contentType != current.contentType {
		current.contentType = unknownContentType
	}
}

func endsPath(statements []ast.Stmt) bool {
	if len(statements) == 0 {
		return false
	}

	switch last := statements[len(statements)-1].(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.ExprStmt:
		call, ok := last.X.(*ast.CallExpr)
		if !ok {
			return false
		}

		identifier, named := call.Fun.(*ast.Ident)

		return named && identifier.Name == "panic"
	}

	return false
}

// deferred warns when a deferred or concurrent call may write, since it does not run in source order.
func (current *scope) deferred(call *ast.CallExpr) {
	touches := false

	ast.Inspect(call, func(node ast.Node) bool {
		if expression, ok := node.(ast.Expr); ok && carriesWriter(current.frame.Type(expression)) {
			touches = true
		}

		return !touches
	})

	if touches {
		current.warnAt(call, "a deferred or concurrent call may write the response",
			"write the response in the handler body so nxtgo can see it")
	}
}
