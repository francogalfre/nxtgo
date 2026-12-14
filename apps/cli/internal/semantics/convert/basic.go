package convert

import (
	"go/types"

	"github.com/francogalfre/nxtgo/internal/semantics"
	"github.com/francogalfre/nxtgo/internal/semantics/known"
)

func (converter *Converter) basic(basic *types.Basic, at site) semantics.Type {
	info := basic.Info()

	switch {
	case info&types.IsString != 0:
		return semantics.Type{Kind: semantics.KindString}
	case info&types.IsBoolean != 0:
		return semantics.Type{Kind: semantics.KindBoolean}
	case info&(types.IsInteger|types.IsFloat) != 0:
		if basic.Kind() == types.Int64 || basic.Kind() == types.Uint64 {
			converter.warnPrecision(basic.Name(), `add the ",string" tag to send it as a string, or keep the value below 2^53`, at)
		}

		return semantics.Type{Kind: semantics.KindNumber}
	}

	converter.unsupported(basic, at)

	return semantics.Type{Kind: semantics.KindUnknown}
}

func (converter *Converter) warnPrecision(typeName string, hint string, at site) {
	converter.warn(semantics.Warning{
		Message: describe(at) + " is a number but " + typeName + " can lose precision above 2^53",
		Hint:    hint,
		Field:   at.pos,
	})
}

// pointee converts what a pointer points at. big.Int marshals as a number only through a pointer.
func (converter *Converter) pointee(element types.Type, at site) semantics.Type {
	if !known.IsBigInt(element) {
		return converter.convert(element, at)
	}

	converter.warnPrecision("big.Int", "send it as a string with its String method, or keep the value below 2^53", at)

	return semantics.Type{Kind: semantics.KindNumber}
}

func (converter *Converter) slice(slice *types.Slice, at site) semantics.Type {
	if isByte(slice.Elem()) {
		return semantics.Nullable(semantics.Type{Kind: semantics.KindString})
	}

	element := converter.convert(slice.Elem(), at)

	return semantics.Nullable(semantics.Type{Kind: semantics.KindArray, Items: []semantics.Type{element}})
}

// isByte is true for the element types encoding/json writes as base64.
func isByte(element types.Type) bool {
	basic, ok := element.Underlying().(*types.Basic)
	if !ok || basic.Kind() != types.Uint8 {
		return false
	}

	named, isNamed := types.Unalias(element).(*types.Named)

	return !isNamed || known.Marshaler(named) == ""
}

func (converter *Converter) mapping(mapping *types.Map, at site) semantics.Type {
	if !validKey(mapping.Key()) {
		converter.unsupported(mapping, at)

		return semantics.Type{Kind: semantics.KindUnknown}
	}

	element := converter.convert(mapping.Elem(), at)

	return semantics.Nullable(semantics.Type{Kind: semantics.KindRecord, Items: []semantics.Type{element}})
}

// validKey follows encoding/json: string and integer kinds, or MarshalText on the key itself.
func validKey(key types.Type) bool {
	if basic, ok := key.Underlying().(*types.Basic); ok && basic.Info()&(types.IsString|types.IsInteger) != 0 {
		return true
	}

	return known.TextMarshaler(key)
}
