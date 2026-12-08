package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

func (converter *Converter) marshalerType(owner string, marshaler string, at site) jsonsem.Type {
	converter.warn(jsonsem.Warning{
		Message: describe(at) + " is unknown",
		Hint:    owner + " has a custom " + marshaler + "; add it to the known types or annotate the handler",
	})

	return jsonsem.Type{Kind: jsonsem.KindUnknown}
}

// interfaceType is silent only for the empty interface, whose JSON the caller already expects to vary.
func (converter *Converter) interfaceType(goType types.Type, at site) jsonsem.Type {
	if iface, ok := goType.Underlying().(*types.Interface); ok && iface.Empty() {
		return jsonsem.Type{Kind: jsonsem.KindUnknown}
	}

	converter.warn(jsonsem.Warning{
		Message: describe(at) + " is unknown",
		Hint:    goType.String() + " is an interface, so its JSON depends on the value inside; annotate the handler",
	})

	return jsonsem.Type{Kind: jsonsem.KindUnknown}
}
