package schema

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

var (
	text   = semantics.Type{Kind: semantics.KindString}
	number = semantics.Type{Kind: semantics.KindNumber}
)

func resolve(reference semantics.Type) zod.Reference {
	return zod.Reference{Name: reference.Name + "Schema"}
}

func TestExpression(t *testing.T) {
	tests := []struct {
		name string
		kind semantics.Type
		want string
	}{
		{"nullable array", semantics.Nullable(semantics.Type{Kind: semantics.KindArray, Items: []semantics.Type{text}}), "z.array(z.string()).nullable()"},
		{"record", semantics.Type{Kind: semantics.KindRecord, Items: []semantics.Type{number}}, "z.record(z.string(), z.number())"},
		{"unknown", semantics.Type{Kind: semantics.KindUnknown}, "z.unknown()"},
		{"literal union", semantics.Type{Kind: semantics.KindUnion, Items: []semantics.Type{{Kind: semantics.KindLiteral, Name: "a"}, {Kind: semantics.KindLiteral, Name: "b"}}}, `z.enum(["a", "b"])`},
		{"nullable literal union", semantics.Nullable(semantics.Type{Kind: semantics.KindUnion, Items: []semantics.Type{{Kind: semantics.KindLiteral, Name: "a"}, {Kind: semantics.KindLiteral, Name: "b"}}}), `z.enum(["a", "b"]).nullable()`},
		{"mixed union", semantics.Type{Kind: semantics.KindUnion, Items: []semantics.Type{text, number}}, "z.union([z.string(), z.number()])"},
		{"reference with argument", semantics.Type{Kind: semantics.KindRef, Name: "Page", Items: []semantics.Type{{Kind: semantics.KindRef, Name: "Task"}}}, "PageSchema(TaskSchema)"},
		{"type parameter", semantics.Type{Kind: semantics.KindParam, Name: "T"}, "TSchema"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writer := &Writer{Version: zod.Version4, Resolve: resolve}

			if got := writer.Expression(test.kind, 0); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}

func TestObjectOptionalNullableAndValidate(t *testing.T) {
	fields := []semantics.Field{
		{Name: "id", Type: text, Validate: "required,uuid"},
		{Name: "note", Optional: true, Type: semantics.Nullable(text)},
		{Name: "nick", Type: semantics.Nullable(text), Validate: "required"},
		{Name: "full-name", Type: text, Validate: "eqfield=Other"},
	}
	writer := &Writer{Version: zod.Version4, Resolve: resolve, Subject: "Person"}

	want := "z.object({\n" +
		"  id: z.uuid(),\n" +
		"  note: z.string().nullable().optional(),\n" +
		"  nick: z.string().min(1),\n" +
		"  // nxtgo: unsupported validate tag \"eqfield=Other\"\n" +
		"  \"full-name\": z.string(),\n" +
		"})"

	if got := writer.Object(fields, 0); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}

	if len(writer.Warnings) != 1 {
		t.Errorf("warnings = %+v, want one", writer.Warnings)
	}
}

func TestReferenceInsideItsOwnCycleIsLazy(t *testing.T) {
	writer := &Writer{
		Version: zod.Version4, Cycle: 1,
		Resolve: func(semantics.Type) zod.Reference { return zod.Reference{Name: "NodeSchema", Cycle: 1} },
	}

	if got, want := writer.Expression(semantics.Type{Kind: semantics.KindRef, Name: "Node"}, 0), "z.lazy(() => NodeSchema)"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestObjectDropsNullableWhenValidatorRejectsNil(t *testing.T) {
	nullableList := semantics.Nullable(semantics.Type{Kind: semantics.KindArray, Items: []semantics.Type{text}})
	fields := []semantics.Field{
		{Name: "needed", Type: nullableList, Validate: "min=1"},
		{Name: "allowed", Type: nullableList, Validate: "max=5"},
		{Name: "pointer", Type: semantics.Nullable(text), Validate: "min=2"},
	}
	want := "z.object({\n" +
		"  needed: z.array(z.string()).min(1),\n" +
		"  allowed: z.array(z.string()).max(5).nullable(),\n" +
		"  pointer: z.string().min(2),\n" +
		"})"

	writer := &Writer{Version: zod.Version4, Resolve: resolve}

	if got := writer.Object(fields, 0); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestObjectWarnsAtTheFieldPosition(t *testing.T) {
	writer := &Writer{Version: zod.Version4, Resolve: resolve, Subject: "Note"}
	writer.Object([]semantics.Field{{Name: "a", Type: text, Validate: "eqfield=b", Pos: 42}}, 0)

	if len(writer.Warnings) != 1 || writer.Warnings[0].Pos != 42 {
		t.Errorf("warnings = %+v, want one at position 42", writer.Warnings)
	}
}
