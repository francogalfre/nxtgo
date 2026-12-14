package escape

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"github.com/francogalfre/nxtgo/internal/analyzer/flow"
)

// leaks reports whether the value of node may be written, or kept by code nxtgo cannot follow.
func (tracker *tracker) leaks(frame *flow.Frame, node ast.Expr) bool {
	parent := tracker.parent(frame, node)

	if isTarget(parent, node) {
		_, variable := node.(*ast.Ident)

		return !variable
	}

	switch typed := parent.(type) {
	case *ast.ParenExpr, *ast.StarExpr, *ast.CompositeLit:
		return tracker.leaks(frame, typed.(ast.Expr))
	case *ast.KeyValueExpr:
		return typed.Key != node && tracker.leaks(frame, typed)
	case *ast.UnaryExpr:
		return typed.Op == token.AND && tracker.leaks(frame, typed)
	case *ast.IndexExpr:
		return typed.X == node && tracker.part(frame, typed)
	case *ast.SliceExpr:
		return typed.X == node && tracker.leaks(frame, typed)
	case *ast.TypeAssertExpr:
		return tracker.part(frame, typed)
	case *ast.SelectorExpr:
		selection := frame.Info.Selections[typed]

		return selection == nil || selection.Kind() != types.FieldVal || tracker.part(frame, typed)
	case *ast.CallExpr:
		return tracker.call(frame, typed, node)
	}

	return tracker.statement(frame, parent, node)
}

// statement is for a value used directly by a statement; unknown ones leak it.
func (tracker *tracker) statement(frame *flow.Frame, parent ast.Node, node ast.Expr) bool {
	switch typed := parent.(type) {
	case *ast.AssignStmt:
		return tracker.assigned(frame, typed.Lhs, typed.Rhs, node)
	case *ast.ValueSpec:
		return tracker.assigned(frame, identifiers(typed.Names), typed.Values, node)
	case *ast.RangeStmt:
		return typed.Value != nil && !isBasic(frame.Info.TypeOf(typed.Value)) && tracker.follow(frame, typed.Value)
	case *ast.BinaryExpr, *ast.ExprStmt, *ast.IfStmt, *ast.SwitchStmt, *ast.CaseClause, *ast.ForStmt,
		*ast.DeferStmt, *ast.GoStmt:
		return false
	}

	return true
}

// part is for an element or field of the value: a basic one is a copy that cannot change it.
func (tracker *tracker) part(frame *flow.Frame, element ast.Expr) bool {
	if isBasic(frame.Info.TypeOf(element)) && !isTarget(tracker.parent(frame, element), element) {
		parent := tracker.parent(frame, element)
		address, ok := parent.(*ast.UnaryExpr)

		return ok && address.Op == token.AND && tracker.leaks(frame, address)
	}

	return tracker.leaks(frame, element)
}

func (tracker *tracker) assigned(frame *flow.Frame, targets []ast.Expr, values []ast.Expr, node ast.Expr) bool {
	position := slices.Index(values, node)

	return position < 0 || position >= len(targets) || tracker.follow(frame, targets[position])
}

// follow continues through the local variable the value was assigned to.
func (tracker *tracker) follow(frame *flow.Frame, target ast.Expr) bool {
	identifier, ok := target.(*ast.Ident)
	if !ok {
		return true
	}

	if identifier.Name == "_" {
		return false
	}

	object := frame.Info.ObjectOf(identifier)
	if object == nil || object.Parent() == object.Pkg().Scope() {
		return true
	}

	return tracker.variable(frame, object)
}

func isTarget(parent ast.Node, node ast.Expr) bool {
	switch typed := parent.(type) {
	case *ast.AssignStmt:
		return slices.Contains(typed.Lhs, node)
	case *ast.IncDecStmt:
		return typed.X == node
	}

	return false
}

func identifiers(names []*ast.Ident) []ast.Expr {
	expressions := make([]ast.Expr, len(names))
	for position, name := range names {
		expressions[position] = name
	}

	return expressions
}

func isBasic(t types.Type) bool {
	if t == nil {
		return false
	}

	if tuple, ok := t.(*types.Tuple); ok {
		t = tuple.At(0).Type()
	}

	_, basic := t.Underlying().(*types.Basic)

	return basic
}
