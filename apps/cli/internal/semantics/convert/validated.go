package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// scalarOf looks through one pointer, as validator does.
func scalarOf(goType types.Type) semantics.Scalar {
	if pointer, ok := goType.Underlying().(*types.Pointer); ok {
		goType = pointer.Elem()
	}

	basic, ok := goType.Underlying().(*types.Basic)

	switch {
	case !ok:
		return semantics.ScalarNone
	case basic.Info()&types.IsString != 0:
		return semantics.ScalarString
	case basic.Info()&types.IsBoolean != 0:
		return semantics.ScalarBoolean
	case basic.Info()&(types.IsInteger|types.IsFloat) != 0:
		return semantics.ScalarNumber
	}

	return semantics.ScalarNone
}

func isNilable(goType types.Type) bool {
	switch goType.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map, *types.Interface:
		return true
	}

	return false
}
