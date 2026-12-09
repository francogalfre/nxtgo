// Package convert maps Go types to the neutral TypeScript model and collects the named types it meets.
package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
	"github.com/francogalfre/nxtgo/internal/jsonsem/known"
)

// site says where a type was found, so warnings can name the field and its owner.
type site struct {
	owner string
	field string
}

type Converter struct {
	declarations map[jsonsem.Key]*jsonsem.Declaration
	pending      []event
	logs         map[jsonsem.Key][]event
	log          *[]event
	localNames   map[*types.TypeName]string
	localUsed    map[jsonsem.Key]bool
}

func New() *Converter {
	converter := &Converter{
		declarations: make(map[jsonsem.Key]*jsonsem.Declaration),
		logs:         make(map[jsonsem.Key][]event),
		localNames:   make(map[*types.TypeName]string),
		localUsed:    make(map[jsonsem.Key]bool),
	}
	converter.log = &converter.pending

	return converter
}

// Declaration returns a named type collected by an earlier conversion.
func (converter *Converter) Declaration(key jsonsem.Key) jsonsem.Declaration {
	return *converter.declarations[key]
}

func (converter *Converter) convert(goType types.Type, at site) jsonsem.Type {
	switch typed := types.Unalias(goType).(type) {
	case *types.Basic:
		return converter.basic(typed, at)
	case *types.Named:
		return converter.named(typed, at)
	case *types.Pointer:
		return jsonsem.Nullable(converter.convert(typed.Elem(), at))
	case *types.Slice:
		return converter.slice(typed, at)
	case *types.Array:
		return jsonsem.Type{Kind: jsonsem.KindArray, Items: []jsonsem.Type{converter.convert(typed.Elem(), at)}}
	case *types.Map:
		return converter.mapping(typed, at)
	case *types.Struct:
		if marshaler := known.Marshaler(typed); marshaler != "" {
			return converter.marshalerType("an anonymous struct", marshaler, at)
		}

		return jsonsem.Type{Kind: jsonsem.KindObject, Fields: converter.structFields(typed, at.owner)}
	case *types.TypeParam:
		return jsonsem.Type{Kind: jsonsem.KindParam, Name: typed.Obj().Name()}
	case *types.Interface:
		return converter.interfaceType(typed, at)
	}

	converter.unsupported(goType, at)

	return jsonsem.Type{Kind: jsonsem.KindUnknown}
}

func (converter *Converter) unsupported(goType types.Type, at site) {
	converter.warn(jsonsem.Warning{
		Message: describe(at) + " is unknown",
		Hint:    goType.String() + " cannot be encoded as JSON; use a supported type or annotate the handler",
	})
}

func describe(at site) string {
	owner := at.owner
	if owner == "" {
		owner = "the response"
	}

	if at.field == "" {
		return "type of " + owner
	}

	return "field " + at.field + " of " + owner
}
