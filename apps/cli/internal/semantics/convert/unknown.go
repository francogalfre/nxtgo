package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

func (converter *Converter) marshalerType(owner string, marshaler string, at site) semantics.Type {
	converter.warn(semantics.Warning{
		Message: describe(at) + " is unknown",
		Hint:    owner + " has a custom " + marshaler + "; return a plain struct whose JSON fields match what MarshalJSON writes",
	})

	return semantics.Type{Kind: semantics.KindUnknown}
}

// interfaceType is silent only for the empty interface, whose JSON the caller already expects to vary.
func (converter *Converter) interfaceType(goType types.Type, at site) semantics.Type {
	if iface, ok := goType.Underlying().(*types.Interface); ok && iface.Empty() {
		return semantics.Type{Kind: semantics.KindUnknown}
	}

	converter.warn(semantics.Warning{
		Message: describe(at) + " is unknown",
		Hint:    goType.String() + " is an interface, so its JSON depends on the value inside; return a concrete type instead",
	})

	return semantics.Type{Kind: semantics.KindUnknown}
}
