package query

import (
	"go/ast"

	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// scan checks every use of a query or form source in one body: it must end in Get, Has or an index with a key.
func (found *finder) scan(frame *flow.Frame) {
	var stack []ast.Node

	ast.Inspect(frame.Body, func(node ast.Node) bool {
		if node == nil {
			stack = stack[:len(stack)-1]

			return true
		}

		if expression, ok := node.(ast.Expr); ok {
			if kind, recognizable := sourceOf(frame, expression, found.hasForm); kind != notSource {
				found.consume(frame, expression, stack, kind, recognizable)
			}
		}

		stack = append(stack, node)

		return true
	})
}

func (found *finder) consume(frame *flow.Frame, source ast.Expr, stack []ast.Node, kind sourceKind, recognizable bool) {
	found.multipart = found.multipart || kind == fileSource

	if !recognizable || len(stack) == 0 {
		found.warn(source, kind)

		return
	}

	switch parent := stack[len(stack)-1].(type) {
	case *ast.SelectorExpr:
		if found.consumeMethod(frame, source, parent, stack, kind) {
			return
		}
	case *ast.IndexExpr:
		if parent.X == source {
			found.record(frame, parent.Index, parent, kind)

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

	found.warn(source, kind)
}

func (found *finder) consumeMethod(
	frame *flow.Frame, source ast.Expr, method *ast.SelectorExpr, stack []ast.Node, kind sourceKind,
) bool {
	if len(stack) < 2 || method.X != source || (method.Sel.Name != "Get" && method.Sel.Name != "Has") {
		return false
	}

	call, ok := stack[len(stack)-2].(*ast.CallExpr)
	if !ok || call.Fun != method || len(call.Args) != 1 {
		return false
	}

	found.record(frame, call.Args[0], call, kind)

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
