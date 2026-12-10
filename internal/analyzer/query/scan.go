package query

import (
	"go/ast"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// formValue reads r.FormValue("key").
func (found *finder) formValue(frame *flow.Frame, call *ast.CallExpr) {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != "FormValue" || len(call.Args) != 1 ||
		!analyzer.IsNamed(frame.Type(selector.X), "net/http", "Request") {
		return
	}

	found.record(frame, call.Args[0], call)
}

func (found *finder) record(frame *flow.Frame, key ast.Expr, at ast.Node) {
	name, ok := frame.ConstString(key)
	if !ok {
		found.warn(at)

		return
	}

	found.keys[name] = true
}

// scan checks every use of a query source in one body: it must end in Get, Has or an index with a key.
func (found *finder) scan(frame *flow.Frame) {
	var stack []ast.Node

	ast.Inspect(frame.Body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]

			return true
		}

		if expression, ok := node.(ast.Expr); ok {
			if recognizable, isSource := sourceOf(frame, expression); isSource {
				found.consume(frame, expression, stack, recognizable)
			}
		}

		stack = append(stack, node)

		return true
	})
}

func (found *finder) consume(frame *flow.Frame, source ast.Expr, stack []ast.Node, recognizable bool) {
	if !recognizable || len(stack) == 0 {
		found.warn(source)

		return
	}

	switch parent := stack[len(stack)-1].(type) {
	case *ast.SelectorExpr:
		if found.consumeMethod(frame, source, parent, stack) {
			return
		}
	case *ast.IndexExpr:
		if parent.X == source {
			found.record(frame, parent.Index, parent)

			return
		}
	case *ast.AssignStmt, *ast.ValueSpec:
		if isSingleVariable(frame, source, parent) {
			return
		}
	case *ast.CallExpr:
		if _, entered := frame.Enter(parent); entered && isArgument(parent, source) {
			return
		}
	}

	found.warn(source)
}

func (found *finder) consumeMethod(frame *flow.Frame, source ast.Expr, method *ast.SelectorExpr, stack []ast.Node) bool {
	if len(stack) < 2 || method.X != source || (method.Sel.Name != "Get" && method.Sel.Name != "Has") {
		return false
	}

	call, ok := stack[len(stack)-2].(*ast.CallExpr)
	if !ok || call.Fun != method || len(call.Args) != 1 {
		return false
	}

	found.record(frame, call.Args[0], call)

	return true
}

func isArgument(call *ast.CallExpr, expr ast.Expr) bool {
	for _, argument := range call.Args {
		if argument == expr {
			return true
		}
	}

	return false
}

// isSingleVariable accepts `values := source` when the variable is never assigned again, so its uses are scanned.
func isSingleVariable(frame *flow.Frame, source ast.Expr, statement ast.Node) bool {
	var targets []ast.Expr

	switch typed := statement.(type) {
	case *ast.AssignStmt:
		targets = typed.Lhs
	case *ast.ValueSpec:
		for _, name := range typed.Names {
			targets = append(targets, name)
		}
	}

	for _, target := range targets {
		if _, traced := frame.Trace(target); traced == source {
			return true
		}
	}

	return false
}
