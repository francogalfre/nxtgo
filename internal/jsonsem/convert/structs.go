package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
	"github.com/francogalfre/nxtgo/internal/jsonsem/fields"
	"github.com/francogalfre/nxtgo/internal/jsonsem/known"
)

func (converter *Converter) structFields(structure *types.Struct, owner string) []jsonsem.Field {
	var result []jsonsem.Field

	for _, field := range fields.Flatten(structure) {
		omitted := canBeOmitted(field)
		fieldType := converter.fieldType(field, site{owner: owner, field: field.Name})

		if omitted && neverNullWhenPresent(field.Var.Type()) {
			fieldType = jsonsem.NotNull(fieldType)
		}

		result = append(result, jsonsem.Field{Name: field.Name, Optional: omitted || field.ViaPointer, Type: fieldType, Validate: field.Tag.Validate, Pos: field.Var.Pos()})
	}

	return result
}

func (converter *Converter) fieldType(field fields.Field, at site) jsonsem.Type {
	if !field.Tag.AsString {
		return converter.convert(field.Var.Type(), at)
	}

	return converter.quoted(field.Var.Type(), at)
}

// quoted applies the ,string option the way encoding/json does: one unnamed pointer is skipped and a marshaler wins.
func (converter *Converter) quoted(goType types.Type, at site) jsonsem.Type {
	target := goType
	pointer, isPointer := types.Unalias(goType).(*types.Pointer)

	if isPointer {
		target = pointer.Elem()
	}

	if _, isParam := types.Unalias(target).(*types.TypeParam); isParam {
		converter.warn(jsonsem.Warning{
			Message: describe(at) + " is unknown",
			Hint:    "the ,string option on a type parameter depends on the type argument; annotate the handler",
		})

		return jsonsem.Type{Kind: jsonsem.KindUnknown}
	}

	if !quotable(target) {
		return converter.convert(goType, at)
	}

	text := jsonsem.Type{Kind: jsonsem.KindString}
	if isPointer {
		return jsonsem.Nullable(text)
	}

	return text
}

// quotable is true for booleans, numbers and strings that no marshaler encodes.
func quotable(goType types.Type) bool {
	if named, ok := types.Unalias(goType).(*types.Named); ok && known.Marshaler(named) != "" {
		return false
	}

	basic, ok := goType.Underlying().(*types.Basic)

	return ok && basic.Info()&(types.IsString|types.IsBoolean|types.IsInteger|types.IsFloat) != 0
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
