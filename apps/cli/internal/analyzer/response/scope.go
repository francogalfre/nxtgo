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
	// written lists the bodies that may already be sent on this path.
	written []write
	// returned collects the writes of the blocks that return from an inlined function.
	returned *[]write
}

func (current *scope) Visit(node ast.Node) ast.Visitor {
	switch typed := node.(type) {
	case *ast.BlockStmt:
		current.branch(typed.List)

		return nil
	case *ast.CaseClause:
		for _, expression := range typed.List {
			ast.Walk(current, expression)
		}

		current.branch(typed.Body)

		return nil
	case *ast.CommClause:
		current.branch(typed.Body)

		return nil
	case *ast.DeferStmt:
		current.deferred(typed.Call)

		return nil
	case *ast.GoStmt:
		current.deferred(typed.Call)

		return nil
	case *ast.CallExpr:
		return current.visitCall(typed)
	default:
		return current.statement(node)
	}
}

// statement handles the nodes that change which writes can follow each other.
func (current *scope) statement(node ast.Node) ast.Visitor {
	switch typed := node.(type) {
	case *ast.IfStmt:
		current.ifStatement(typed)
	case *ast.SwitchStmt:
		current.walk(typed.Init, typed.Tag)
		current.clauses(typed.Body)
	case *ast.TypeSwitchStmt:
		current.walk(typed.Init, typed.Assign)
		current.clauses(typed.Body)
	case *ast.SelectStmt:
		current.clauses(typed.Body)
	case *ast.ForStmt, *ast.RangeStmt:
		current.iteration(typed)
	case *ast.FuncLit:
		current.closure(typed.Body)
	case *ast.AssignStmt:
		current.assignment(typed)
	case *ast.ExprStmt:
		current.discard(typed.X)

		return current
	default:
		return current
	}

	return nil
}

// branch walks a block and returns the bodies sent by the end of it, even when it leaves the path.
func (current *scope) branch(statements []ast.Stmt) []write {
	inner := *current

	for _, statement := range statements {
		ast.Walk(&inner, statement)
	}

	current.absorb(&inner, endsPath(statements))
	inner.noteReturn(statements)

	return inner.written
}

// absorb keeps the status and Content-Type of a block that falls through only when they did not change.
func (current *scope) absorb(inner *scope, endsPath bool) {
	if endsPath {
		return
	}

	current.written = inner.written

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
