package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

// Value converts what a handler reads or writes; the warnings of the conversion come from Warnings.
func (converter *Converter) Value(value analyzer.Value) semantics.Type {
	if value.Fields != nil {
		return converter.literalFields(value.Fields)
	}

	if value.Type == nil {
		return semantics.Type{Kind: semantics.KindUnknown}
	}

	result := converter.convert(value.Type, site{})

	if value.NonNil && canBeNil(value.Type) {
		return semantics.NotNull(result)
	}

	return result
}

func (converter *Converter) literalFields(literal []analyzer.Field) semantics.Type {
	object := semantics.Type{Kind: semantics.KindObject}

	for _, field := range literal {
		object.Fields = append(object.Fields, semantics.Field{Name: field.Name, Type: converter.Value(field.Value)})
	}

	return object
}

func canBeNil(goType types.Type) bool {
	if _, isNamed := types.Unalias(goType).(*types.Named); isNamed {
		return false
	}

	switch goType.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map:
		return true
	}

	return false
}
