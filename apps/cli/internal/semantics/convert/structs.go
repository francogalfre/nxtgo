package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/fields"
	"github.com/francogalfre/nxtgo/internal/semantics/known"
)

func (converter *Converter) structFields(structure *types.Struct, owner string) []semantics.Field {
	var result []semantics.Field

	for _, field := range fields.Flatten(structure) {
		omitted := canBeOmitted(field)
		_, isNamed := types.Unalias(field.Var.Type()).(*types.Named)
		fieldType := converter.fieldType(field, site{owner: owner, field: field.Name, pos: field.Var.Pos(), omitted: omitted && isNamed})

		if omitted && neverNullWhenPresent(field.Var.Type()) {
			fieldType = semantics.NotNull(fieldType)
		}

		result = append(result, semantics.Field{
			Name: field.Name, Optional: omitted || field.ViaPointer, Type: fieldType, Pos: field.Var.Pos(),
			Validate: field.Tag.Validate, Scalar: scalarOf(field.Var.Type()), Nilable: isNilable(field.Var.Type()),
		})
	}

	return result
}

func (converter *Converter) fieldType(field fields.Field, at site) semantics.Type {
	if !field.Tag.AsString {
		return converter.convert(field.Var.Type(), at)
	}

	return converter.quoted(field.Var.Type(), at)
}

// quoted applies the ,string option the way encoding/json does: one unnamed pointer is skipped and a marshaler wins.
func (converter *Converter) quoted(goType types.Type, at site) semantics.Type {
	target := goType
	pointer, isPointer := types.Unalias(goType).(*types.Pointer)

	if isPointer {
		target = pointer.Elem()
	}

	if _, isParam := types.Unalias(target).(*types.TypeParam); isParam {
		converter.warn(semantics.Warning{
			Message: describe(at) + " is unknown",
			Hint:    "the ,string option on a type parameter depends on the type argument; use a concrete type argument instead",
		})

		return semantics.Type{Kind: semantics.KindUnknown}
	}

	if !quotable(target) {
		return converter.convert(goType, at)
	}

	text := semantics.Type{Kind: semantics.KindString}
	if isPointer {
		return semantics.Nullable(text)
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
