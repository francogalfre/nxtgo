package known

import "go/types"

// Marshaler returns MarshalJSON or MarshalText when the type or a pointer to it defines it.
func Marshaler(named *types.Named) string {
	for _, name := range []string{"MarshalJSON", "MarshalText"} {
		for _, candidate := range []types.Type{named, types.NewPointer(named)} {
			if hasMethod(candidate, name) {
				return name
			}
		}
	}

	return ""
}

func hasMethod(candidate types.Type, name string) bool {
	selection := types.NewMethodSet(candidate).Lookup(nil, name)
	if selection == nil {
		return false
	}

	signature, ok := selection.Type().(*types.Signature)

	return ok && signature.Params().Len() == 0 && signature.Results().Len() == 2
}
