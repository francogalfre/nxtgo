package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
	"github.com/francogalfre/nxtgo/internal/jsonsem/fields"
)

func (converter *Converter) structFields(structure *types.Struct, owner string) []jsonsem.Field {
	var result []jsonsem.Field

	for _, field := range fields.Flatten(structure) {
		omitted := canBeOmitted(field)
		fieldType := converter.fieldType(field, site{owner: owner, field: field.Name})

		if omitted && neverNullWhenPresent(field.Var.Type()) {
			fieldType = jsonsem.NotNull(fieldType)
		}

		result = append(result, jsonsem.Field{Name: field.Name, Optional: omitted || field.ViaPointer, Type: fieldType})
	}

	return result
}

func (converter *Converter) fieldType(field fields.Field, at site) jsonsem.Type {
	if field.Tag.AsString {
		if quoted, ok := quotedType(field.Var.Type()); ok {
			return quoted
		}
	}

	return converter.convert(field.Var.Type(), at)
}

// quotedType handles the ,string option, which only applies to booleans, numbers and strings.
func quotedType(goType types.Type) (jsonsem.Type, bool) {
	text := jsonsem.Type{Kind: jsonsem.KindString}

	if pointer, ok := goType.Underlying().(*types.Pointer); ok {
		inner, valid := quotedType(pointer.Elem())

		return jsonsem.Nullable(inner), valid
	}

	basic, ok := goType.Underlying().(*types.Basic)
	if !ok || basic.Info()&(types.IsString|types.IsBoolean|types.IsInteger|types.IsFloat) == 0 {
		return text, false
	}

	return text, true
}

func canBeOmitted(field fields.Field) bool {
	if field.Tag.OmitZero {
		return true
	}

	if !field.Tag.OmitEmpty {
		return false
	}

	switch typed := field.Var.Type().Underlying().(type) {
	case *types.Basic, *types.Pointer, *types.Interface, *types.Slice, *types.Map:
		return true
	case *types.Array:
		return typed.Len() == 0
	}

	return false
}

// neverNullWhenPresent is true for types whose null comes only from being nil, and nil is what omission drops.
func neverNullWhenPresent(goType types.Type) bool {
	if _, isNamed := types.Unalias(goType).(*types.Named); isNamed {
		return false
	}

	switch goType.Underlying().(type) {
	case *types.Pointer, *types.Slice, *types.Map:
		return true
	}

	return false
}
