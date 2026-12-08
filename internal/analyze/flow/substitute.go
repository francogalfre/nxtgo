package flow

import "go/types"

// Substitute replaces type parameters by the types the call instantiated them with.
func (frame *Frame) Substitute(t types.Type) types.Type {
	if len(frame.TypeArgs) == 0 {
		return t
	}

	switch typed := t.(type) {
	case *types.TypeParam:
		if replacement, ok := frame.TypeArgs[typed]; ok {
			return replacement
		}
	case *types.Slice:
		return types.NewSlice(frame.Substitute(typed.Elem()))
	case *types.Pointer:
		return types.NewPointer(frame.Substitute(typed.Elem()))
	case *types.Array:
		return types.NewArray(frame.Substitute(typed.Elem()), typed.Len())
	case *types.Map:
		return types.NewMap(frame.Substitute(typed.Key()), frame.Substitute(typed.Elem()))
	}

	return t
}
