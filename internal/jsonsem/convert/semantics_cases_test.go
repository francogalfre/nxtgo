package convert

import (
	"database/sql"
	"encoding/json"
	"time"
)

type row struct {
	name  string
	value any
	// warnings are the messages the conversion must raise, in order.
	warnings []string
}

func text() *string { value := "x"; return &value }

func number() *int { value := 5; return &value }

func int64Pointer() *int64 { value := int64(7); return &value }

func semanticRows() []row {
	moment := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	treeLeaf := &treeNode{Value: 2}
	deep := number()

	return []row{
		{name: "scalars", value: scalars{S: "a", B: true, I: 1, I32: 2, U8: 3, F: 1.5}},
		{name: "int64 and uint64 warn unless quoted", value: bigNumbers{Signed: 1, Unsigned: 2, PtrQuoted: int64Pointer()}, warnings: []string{
			"field Signed of bigNumbers is a number but int64 can lose precision above 2^53",
			"field Unsigned of bigNumbers is a number but uint64 can lose precision above 2^53",
		}},
		{name: "int64 quoted with nil pointer", value: bigNumbers{}, warnings: []string{
			"field Signed of bigNumbers is a number but int64 can lose precision above 2^53",
			"field Unsigned of bigNumbers is a number but uint64 can lose precision above 2^53",
		}},
		{name: "nil slices are null", value: sliceFields{}},
		{name: "filled slices", value: sliceFields{Nil: []string{}, Empty: []string{}, Items: []int{1}, Ptrs: []*int{number(), nil}, Nested: [][]string{{"a"}, nil}}},
		{name: "fixed arrays", value: arrays{}},
		{name: "byte slices are base64", value: byteSlices{Data: []byte("hi")}},
		{name: "pointers nil", value: pointers{}},
		{name: "pointers set", value: pointers{Nil: nil, Set: text(), OmitSet: text(), Deep: &deep, Struct: &scalars{}}},
		{name: "omitempty drops zero values", value: omissions{}},
		{name: "omitempty keeps values", value: omissions{
			S: "a", I: 1, B: true, Slice: []int{1}, Map: map[string]int{"a": 1}, Ptr: number(), Struct: scalars{},
			When: moment, Zero: moment, ZeroStruct: scalars{I: 1}, Any: 1, Array: [2]int{1, 2}, NilZero: number(),
		}},
		{name: "json dash and unexported are omitted", value: hidden{Shown: "a", Skipped: "b", private: "c"}},
		{name: "nil map is null", value: maps{}},
		{name: "filled maps", value: maps{Set: map[string]int{"a": 1}, Ints: map[int]string{1: "a"}, Nested: map[string][]string{"a": nil}, Any: map[string]any{"a": 1, "b": nil}}},
		{name: "time and duration", value: clock{At: moment, Took: time.Second}},
		{name: "time pointer set", value: clock{Ptr: &moment}},
		{name: "raw message and any", value: dynamic{Raw: json.RawMessage(`{"a":1}`), Any: "s"}},
		{name: "any holds null", value: dynamic{Raw: json.RawMessage(`null`)}},
		{name: "embedded struct is flattened", value: flattened{base: base{ID: 1, Name: "a"}, Extra: "e"}},
		{name: "embedded with a tag is a field", value: renamedEmbed{base: base{ID: 1}}},
		{name: "shallower field wins", value: shallowWins{base: base{ID: 1, Name: "deep"}, Name: 3}},
		{name: "tagged field wins at equal depth", value: taggedWins{taggedA: taggedA{Name: "a"}, taggedB: taggedB{Name: 2}}},
		{name: "ambiguous fields are dropped", value: ambiguous{plainA: plainA{Name: "a"}, plainB: plainB{Name: 1}, Keep: true}},
		{name: "nil embedded pointer drops its fields", value: pointerEmbed{Z: 1}},
		{name: "set embedded pointer keeps its fields", value: pointerEmbed{base: &base{ID: 1, Name: "a"}, Z: 1}},
		{name: "string constants are a literal union", value: withStatus{Status: StatusPending, Plain: "free", Many: []Status{StatusPaid}}},
		{name: "generic types", value: pages{
			Strings: Page[string]{Items: []string{"a"}}, Nested: Page[Page[int]]{Items: []Page[int]{{Total: 1}}}, Pointer: Page[*scalars]{Items: []*scalars{nil, {}}},
		}},
		{name: "custom marshalers are unknown with a warning", value: &marshalers{Prices: []money{{1}}}, warnings: []string{
			"field Price of marshalers is unknown", "field Tag of marshalers is unknown", "field Prices of marshalers is unknown",
		}},
		{name: "sql null types are plain structs", value: nulls{String: sql.NullString{String: "a", Valid: true}, Generic: sql.Null[string]{V: "b", Valid: true}}, warnings: []string{
			"field Int64 of NullInt64 is a number but int64 can lose precision above 2^53",
		}},
		{name: "recursive types", value: misc{Tree: &treeNode{Value: 1, Children: []*treeNode{treeLeaf}}}},
		{name: "top level nil slice", value: names(nil)},
		{name: "top level filled slice", value: names{"a"}},
		{name: "top level map", value: lookup{"a": 1}},
	}
}
