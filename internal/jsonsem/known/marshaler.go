package known

import "go/types"

// Marshaler returns MarshalJSON or MarshalText when the type, a pointer to it or a promoted embedded type defines it.
func Marshaler(candidateType types.Type) string {
	for _, name := range []string{"MarshalJSON", "MarshalText"} {
		for _, candidate := range []types.Type{candidateType, types.NewPointer(candidateType)} {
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

// TextMarshaler reports MarshalText in the method set of the type itself, which is what a map key needs.
func TextMarshaler(candidate types.Type) bool {
	return hasMethod(candidate, "MarshalText")
}
