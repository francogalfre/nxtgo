// Package fields lists the JSON fields of a struct the way encoding/json does, embedded structs included.
package fields

import (
	"go/types"
	"slices"
	"sort"

	"github.com/francogalfre/nxtgo/internal/jsonsem/tags"
)

type Field struct {
	Name  string
	Var   *types.Var
	Tag   tags.Tag
	Index []int
	// ViaPointer is set when an embedded pointer may be nil, which drops the field.
	ViaPointer bool
}

type level struct {
	structure  *types.Struct
	index      []int
	viaPointer bool
}

// Flatten returns the fields in the order encoding/json writes them.
func Flatten(root *types.Struct) []Field {
	var found []Field

	visited := map[*types.Named]bool{}
	current := []level{{structure: root}}

	for len(current) > 0 {
		var next []level

		for _, entry := range current {
			fresh, deeper := scan(entry, visited)
			found = append(found, fresh...)
			next = append(next, deeper...)
		}

		current = next
	}

	return dominant(found)
}

func scan(entry level, visited map[*types.Named]bool) ([]Field, []level) {
	var fresh []Field
	var deeper []level

	for position := range entry.structure.NumFields() {
		field := entry.structure.Field(position)
		tag := tags.Parse(entry.structure.Tag(position))
		fieldType, viaPointer := dereference(field.Type())
		inner, isStruct := fieldType.Underlying().(*types.Struct)

		if tag.Skip || (!field.Exported() && (!field.Embedded() || !isStruct)) {
			continue
		}

		index := append(slices.Clone(entry.index), position)
		pointer := entry.viaPointer || viaPointer

		if field.Embedded() && isStruct && tag.Name == "" {
			if named, ok := fieldType.(*types.Named); ok {
				if visited[named] {
					continue
				}

				visited[named] = true
			}

			deeper = append(deeper, level{structure: inner, index: index, viaPointer: pointer})

			continue
		}

		fresh = append(fresh, Field{Name: nameOf(field, tag), Var: field, Tag: tag, Index: index, ViaPointer: entry.viaPointer})
	}

	return fresh, deeper
}

func nameOf(field *types.Var, tag tags.Tag) string {
	if tag.Name != "" {
		return tag.Name
	}

	return field.Name()
}

func dereference(fieldType types.Type) (types.Type, bool) {
	if pointer, ok := fieldType.(*types.Pointer); ok {
		return pointer.Elem(), true
	}

	return fieldType, false
}

// dominant applies the encoding/json rules: shallower wins, then tagged, ambiguous names are dropped.
func dominant(found []Field) []Field {
	sort.SliceStable(found, func(left, right int) bool {
		a, b := found[left], found[right]
		if a.Name != b.Name {
			return a.Name < b.Name
		}

		if len(a.Index) != len(b.Index) {
			return len(a.Index) < len(b.Index)
		}

		return a.Tag.Name != "" && b.Tag.Name == ""
	})

	var kept []Field

	for start := 0; start < len(found); {
		end := start + 1
		for end < len(found) && found[end].Name == found[start].Name {
			end++
		}

		if winner, ok := pick(found[start:end]); ok {
			kept = append(kept, winner)
		}

		start = end
	}

	sort.Slice(kept, func(left, right int) bool { return slices.Compare(kept[left].Index, kept[right].Index) < 0 })

	return kept
}

func pick(group []Field) (Field, bool) {
	if len(group) > 1 && len(group[0].Index) == len(group[1].Index) && (group[0].Tag.Name != "") == (group[1].Tag.Name != "") {
		return Field{}, false
	}

	return group[0], true
}
