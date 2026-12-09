package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

// Value converts what a handler reads or writes; the warnings of the conversion come from Warnings.
func (converter *Converter) Value(value analyze.Value) jsonsem.Type {
	if value.Fields != nil {
		return converter.literalFields(value.Fields)
	}

	if value.Type == nil {
		return jsonsem.Type{Kind: jsonsem.KindUnknown}
	}

	result := converter.convert(value.Type, site{})

	if value.NonNil && canBeNil(value.Type) {
		return jsonsem.NotNull(result)
	}

	return result
}

func (converter *Converter) literalFields(literal []analyze.Field) jsonsem.Type {
	object := jsonsem.Type{Kind: jsonsem.KindObject}

	for _, field := range literal {
		object.Fields = append(object.Fields, jsonsem.Field{Name: field.Name, Type: converter.Value(field.Value)})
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
