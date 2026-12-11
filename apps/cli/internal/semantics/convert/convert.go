// Package convert maps Go types to the neutral TypeScript model and collects the named types it meets.
package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/known"
)

// site says where a type was found, so warnings can name the field and its owner.
type site struct {
	owner string
	field string
}

type Converter struct {
	declarations map[semantics.Key]*semantics.Declaration
	pending      []event
	logs         map[semantics.Key][]event
	log          *[]event
	localNames   map[*types.TypeName]string
	localUsed    map[semantics.Key]bool
}

func New() *Converter {
	converter := &Converter{
		declarations: make(map[semantics.Key]*semantics.Declaration),
		logs:         make(map[semantics.Key][]event),
		localNames:   make(map[*types.TypeName]string),
		localUsed:    make(map[semantics.Key]bool),
	}
	converter.log = &converter.pending

	return converter
}

// Declaration returns a named type collected by an earlier conversion.
func (converter *Converter) Declaration(key semantics.Key) semantics.Declaration {
	return *converter.declarations[key]
}

func (converter *Converter) convert(goType types.Type, at site) semantics.Type {
	switch typed := types.Unalias(goType).(type) {
	case *types.Basic:
		return converter.basic(typed, at)
	case *types.Named:
		return converter.named(typed, at)
	case *types.Pointer:
		return semantics.Nullable(converter.pointee(typed.Elem(), at))
	case *types.Slice:
		return converter.slice(typed, at)
	case *types.Array:
		return semantics.Type{Kind: semantics.KindArray, Items: []semantics.Type{converter.convert(typed.Elem(), at)}}
	case *types.Map:
		return converter.mapping(typed, at)
	case *types.Struct:
		if marshaler := known.Marshaler(typed); marshaler != "" {
			return converter.marshalerType("an anonymous struct", marshaler, at)
		}

		return semantics.Type{Kind: semantics.KindObject, Fields: converter.structFields(typed, at.owner)}
	case *types.TypeParam:
		return semantics.Type{Kind: semantics.KindParam, Name: typed.Obj().Name()}
	case *types.Interface:
		return converter.interfaceType(typed, at)
	}

	converter.unsupported(goType, at)

	return semantics.Type{Kind: semantics.KindUnknown}
}

func (converter *Converter) unsupported(goType types.Type, at site) {
	converter.warn(semantics.Warning{
		Message: describe(at) + " is unknown",
		Hint:    goType.String() + " cannot be encoded as JSON; use a struct, map, slice or basic type instead",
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
