package convert

import (
	"fmt"
	"slices"
	"strings"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

// conforms checks a decoded JSON value against a generated type, as TypeScript would with excess property checks.
func (converter *Converter) conforms(value any, expected jsonsem.Type, where string) error {
	switch expected.Kind {
	case jsonsem.KindString:
		return need[string](value, where, "string")
	case jsonsem.KindNumber:
		return need[float64](value, where, "number")
	case jsonsem.KindBoolean:
		return need[bool](value, where, "boolean")
	case jsonsem.KindNull:
		return needNull(value, where)
	case jsonsem.KindUnknown:
		return nil
	case jsonsem.KindLiteral:
		if value != expected.Name {
			return fmt.Errorf("%s: %v is not the literal %q", where, value, expected.Name)
		}

		return nil
	case jsonsem.KindArray:
		return converter.elements(value, expected.Items[0], where)
	case jsonsem.KindRecord:
		return converter.record(value, expected.Items[0], where)
	case jsonsem.KindObject:
		return converter.object(value, expected.Fields, where)
	case jsonsem.KindUnion:
		return converter.union(value, expected.Items, where)
	case jsonsem.KindRef:
		return converter.conforms(value, converter.resolve(expected), where)
	}

	return fmt.Errorf("%s: cannot check kind %d", where, expected.Kind)
}

func need[Want any](value any, where string, name string) error {
	if _, ok := value.(Want); !ok {
		return fmt.Errorf("%s: %v (%T) is not a %s", where, value, value, name)
	}

	return nil
}

func needNull(value any, where string) error {
	if value != nil {
		return fmt.Errorf("%s: %v is not null", where, value)
	}

	return nil
}

func (converter *Converter) elements(value any, element jsonsem.Type, where string) error {
	items, ok := value.([]any)
	if !ok {
		return fmt.Errorf("%s: %v (%T) is not an array", where, value, value)
	}

	for position, item := range items {
		if err := converter.conforms(item, element, fmt.Sprintf("%s[%d]", where, position)); err != nil {
			return err
		}
	}

	return nil
}

func (converter *Converter) record(value any, element jsonsem.Type, where string) error {
	entries, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: %v (%T) is not an object", where, value, value)
	}

	for key, item := range entries {
		if err := converter.conforms(item, element, where+"."+key); err != nil {
			return err
		}
	}

	return nil
}

func (converter *Converter) object(value any, fields []jsonsem.Field, where string) error {
	entries, ok := value.(map[string]any)
	if !ok {
		return fmt.Errorf("%s: %v (%T) is not an object", where, value, value)
	}

	declared := map[string]bool{}

	for _, field := range fields {
		declared[field.Name] = true
		item, present := entries[field.Name]

		if !present {
			if !field.Optional {
				return fmt.Errorf("%s: required key %q is missing", where, field.Name)
			}

			continue
		}

		if err := converter.conforms(item, field.Type, where+"."+field.Name); err != nil {
			return err
		}
	}

	for key := range entries {
		if !declared[key] {
			return fmt.Errorf("%s: key %q is not in the type", where, key)
		}
	}

	return nil
}

func (converter *Converter) union(value any, members []jsonsem.Type, where string) error {
	var failures []string

	for _, member := range members {
		err := converter.conforms(value, member, where)
		if err == nil {
			return nil
		}

		failures = append(failures, err.Error())
	}

	return fmt.Errorf("no union member fits: %s", strings.Join(failures, "; "))
}

// resolve expands a reference into the shape of its declaration, with type arguments substituted.
func (converter *Converter) resolve(reference jsonsem.Type) jsonsem.Type {
	declaration := converter.Declaration(jsonsem.Key{Package: reference.Package, Name: reference.Name})
	body := declaration.Alias

	if declaration.IsStruct {
		body = jsonsem.Type{Kind: jsonsem.KindObject, Fields: declaration.Fields}
	}

	bound := map[string]jsonsem.Type{}
	for position, name := range declaration.Params {
		bound[name] = reference.Items[position]
	}

	return substitute(body, bound)
}

func substitute(current jsonsem.Type, bound map[string]jsonsem.Type) jsonsem.Type {
	if current.Kind == jsonsem.KindParam {
		return bound[current.Name]
	}

	current.Items = slices.Clone(current.Items)
	for position := range current.Items {
		current.Items[position] = substitute(current.Items[position], bound)
	}

	current.Fields = slices.Clone(current.Fields)
	for position := range current.Fields {
		current.Fields[position].Type = substitute(current.Fields[position].Type, bound)
	}

	return current
}
