package analyzer

import "go/types"

// HasTypeParam reports whether t still mentions a type parameter, so its concrete type is not known.
func HasTypeParam(t types.Type) bool {
	return mentionsTypeParam(t, make(map[types.Type]bool))
}

func mentionsTypeParam(t types.Type, visited map[types.Type]bool) bool {
	if t == nil || visited[t] {
		return false
	}

	visited[t] = true

	switch typed := t.(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		return typed.TypeParams().Len() > 0 && typed.TypeArgs().Len() == 0 || anyMentions(typed.TypeArgs(), visited)
	case *types.Slice:
		return mentionsTypeParam(typed.Elem(), visited)
	case *types.Array:
		return mentionsTypeParam(typed.Elem(), visited)
	case *types.Pointer:
		return mentionsTypeParam(typed.Elem(), visited)
	case *types.Chan:
		return mentionsTypeParam(typed.Elem(), visited)
	case *types.Map:
		return mentionsTypeParam(typed.Key(), visited) || mentionsTypeParam(typed.Elem(), visited)
	case *types.Struct:
		for field := range typed.Fields() {
			if mentionsTypeParam(field.Type(), visited) {
				return true
			}
		}
	}

	return false
}

func anyMentions(list *types.TypeList, visited map[types.Type]bool) bool {
	for argument := range list.Types() {
		if mentionsTypeParam(argument, visited) {
			return true
		}
	}

	return false
}
