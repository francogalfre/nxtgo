// Package semantics holds the neutral TypeScript type model that Go types are mapped to.
package semantics

import "go/token"

type Kind int

const (
	KindString Kind = iota
	KindNumber
	KindBoolean
	KindNull
	KindUnknown
	KindBlob
	// KindArray has its element in Items[0].
	KindArray
	// KindRecord is Record<string, Items[0]>.
	KindRecord
	// KindObject is an anonymous object with Fields.
	KindObject
	// KindUnion is the members in Items.
	KindUnion
	// KindLiteral is a string literal whose value is Name.
	KindLiteral
	// KindRef points at the declaration Package.Name, with type arguments in Items.
	KindRef
	// KindParam is a generic type parameter called Name.
	KindParam
)

type Type struct {
	Kind    Kind
	Name    string
	Package string
	Items   []Type
	Fields  []Field
}

// Scalar is the underlying Go kind of a field that validator checks by value.
type Scalar int

const (
	ScalarNone Scalar = iota
	ScalarString
	ScalarNumber
	ScalarBoolean
)

type Field struct {
	Name     string
	Optional bool
	Type     Type
	// Validate is the validate struct tag of the Go field, empty when there is none.
	Validate string
	// Scalar says what a named type is underneath, since a reference does not.
	Scalar Scalar
	// Nilable fields are empty for validator only when nil, so a zero value behind them counts as set.
	Nilable bool
	// Pos is where the Go field is declared, zero when the field has no Go source.
	Pos token.Pos
}

// Declaration is a named Go type that becomes an interface or a type alias.
type Declaration struct {
	Package     string
	PackageName string
	// Name is the Go name; the generated name is capitalized.
	Name   string
	Params []string
	// IsStruct declarations become interfaces with Fields; the others are aliases of Alias.
	IsStruct bool
	Fields   []Field
	Alias    Type
}

type Key struct {
	Package string
	Name    string
}

func (declaration Declaration) Key() Key {
	return Key{Package: declaration.Package, Name: declaration.Name}
}

type Warning struct {
	Message string
	Hint    string
	// Field is set for a warning to print once per Go field, however many routes reach it.
	Field token.Pos
}

func Nullable(inner Type) Type {
	switch inner.Kind {
	case KindUnknown, KindNull:
		return inner
	case KindUnion:
		for _, member := range inner.Items {
			if member.Kind == KindNull {
				return inner
			}
		}

		members := append(append([]Type{}, inner.Items...), Type{Kind: KindNull})

		return Type{Kind: KindUnion, Items: members}
	}

	return Type{Kind: KindUnion, Items: []Type{inner, {Kind: KindNull}}}
}

// NotNull removes null from a union, as when an omitted field can never carry it.
func NotNull(outer Type) Type {
	if outer.Kind != KindUnion {
		return outer
	}

	var kept []Type

	for _, member := range outer.Items {
		if member.Kind != KindNull {
			kept = append(kept, member)
		}
	}

	if len(kept) == 1 {
		return kept[0]
	}

	return Type{Kind: KindUnion, Items: kept}
}

// Refs lists every declaration the type points at, including inside its arguments and fields.
func Refs(root Type) []Key {
	var keys []Key

	var walk func(Type)

	walk = func(current Type) {
		if current.Kind == KindRef {
			keys = append(keys, Key{Package: current.Package, Name: current.Name})
		}

		for _, item := range current.Items {
			walk(item)
		}

		for _, field := range current.Fields {
			walk(field.Type)
		}
	}

	walk(root)

	return keys
}
