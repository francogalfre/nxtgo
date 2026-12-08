// Package literal turns an expression into a Value: its static type, whether it is a literal, and map literal fields.
package literal

import (
	"go/ast"
	"go/types"
	"sort"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/analyze/flow"
)

// Of uses the static type of expr at its call site, never the type of the helper parameter that carries it.
func Of(frame *flow.Frame, expr ast.Expr) analyze.Value {
	resolved, expression := frame.Resolve(expr)
	value := analyze.Value{Type: concreteType(resolved, expression)}

	tracedFrame, traced := resolved.Trace(expression)
	composite, ok := traced.(*ast.CompositeLit)

	if !ok {
		return value
	}

	switch underlying := tracedFrame.Type(composite).Underlying().(type) {
	case *types.Slice:
		value.NonNil = true
	case *types.Map:
		value.NonNil = true
		value.Fields = mapFields(tracedFrame, composite, underlying)
	}

	return value
}

// concreteType is nil for an interface with no visible concrete value, and for untyped nil.
func concreteType(frame *flow.Frame, expr ast.Expr) types.Type {
	t := frame.Type(expr)

	if isUnknown(t) {
		tracedFrame, traced := frame.Trace(expr)
		if traced == expr {
			return nil
		}

		t = tracedFrame.Type(traced)
	}

	if isUnknown(t) {
		return nil
	}

	return types.Default(t)
}

func isUnknown(t types.Type) bool {
	if t == nil {
		return true
	}

	if basic, ok := t.(*types.Basic); ok && basic.Kind() == types.UntypedNil {
		return true
	}

	if _, isTuple := t.(*types.Tuple); isTuple {
		return true
	}

	_, isParameter := t.(*types.TypeParam)

	return !isParameter && types.IsInterface(t)
}

// mapFields applies only to map[string]<interface> literals with constant keys.
func mapFields(frame *flow.Frame, composite *ast.CompositeLit, mapType *types.Map) []analyze.Field {
	if !types.IsInterface(mapType.Elem()) || !isString(mapType.Key()) {
		return nil
	}

	fields := make([]analyze.Field, 0, len(composite.Elts))

	for _, element := range composite.Elts {
		pair, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}

		name, constantKey := frame.ConstString(pair.Key)
		if !constantKey {
			return nil
		}

		fields = append(fields, analyze.Field{Name: name, Value: Of(frame, pair.Value)})
	}

	sort.Slice(fields, func(left int, right int) bool { return fields[left].Name < fields[right].Name })

	return fields
}

func isString(t types.Type) bool {
	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Kind() == types.String
}
