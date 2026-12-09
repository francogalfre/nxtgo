package schema

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/gen/zod"
	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

var (
	text   = jsonsem.Type{Kind: jsonsem.KindString}
	number = jsonsem.Type{Kind: jsonsem.KindNumber}
)

func resolve(reference jsonsem.Type) zod.Reference {
	return zod.Reference{Name: reference.Name + "Schema"}
}

func TestExpression(t *testing.T) {
	tests := []struct {
		name string
		kind jsonsem.Type
		want string
	}{
		{"nullable array", jsonsem.Nullable(jsonsem.Type{Kind: jsonsem.KindArray, Items: []jsonsem.Type{text}}), "z.array(z.string()).nullable()"},
		{"record", jsonsem.Type{Kind: jsonsem.KindRecord, Items: []jsonsem.Type{number}}, "z.record(z.string(), z.number())"},
		{"unknown", jsonsem.Type{Kind: jsonsem.KindUnknown}, "z.unknown()"},
		{"literal union", jsonsem.Type{Kind: jsonsem.KindUnion, Items: []jsonsem.Type{{Kind: jsonsem.KindLiteral, Name: "a"}, {Kind: jsonsem.KindLiteral, Name: "b"}}}, `z.enum(["a", "b"])`},
		{"nullable literal union", jsonsem.Nullable(jsonsem.Type{Kind: jsonsem.KindUnion, Items: []jsonsem.Type{{Kind: jsonsem.KindLiteral, Name: "a"}, {Kind: jsonsem.KindLiteral, Name: "b"}}}), `z.enum(["a", "b"]).nullable()`},
		{"mixed union", jsonsem.Type{Kind: jsonsem.KindUnion, Items: []jsonsem.Type{text, number}}, "z.union([z.string(), z.number()])"},
		{"reference with argument", jsonsem.Type{Kind: jsonsem.KindRef, Name: "Page", Items: []jsonsem.Type{{Kind: jsonsem.KindRef, Name: "Task"}}}, "PageSchema(TaskSchema)"},
		{"type parameter", jsonsem.Type{Kind: jsonsem.KindParam, Name: "T"}, "TSchema"},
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
	fields := []jsonsem.Field{
		{Name: "id", Type: text, Validate: "required,uuid"},
		{Name: "note", Optional: true, Type: jsonsem.Nullable(text)},
		{Name: "nick", Type: jsonsem.Nullable(text), Validate: "required"},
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
		Resolve: func(jsonsem.Type) zod.Reference { return zod.Reference{Name: "NodeSchema", Cycle: 1} },
	}

	if got, want := writer.Expression(jsonsem.Type{Kind: jsonsem.KindRef, Name: "Node"}, 0), "z.lazy(() => NodeSchema)"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestObjectDropsNullableWhenValidatorRejectsNil(t *testing.T) {
	nullableList := jsonsem.Nullable(jsonsem.Type{Kind: jsonsem.KindArray, Items: []jsonsem.Type{text}})
	fields := []jsonsem.Field{
		{Name: "needed", Type: nullableList, Validate: "min=1"},
		{Name: "allowed", Type: nullableList, Validate: "max=5"},
		{Name: "pointer", Type: jsonsem.Nullable(text), Validate: "min=2"},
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
	writer.Object([]jsonsem.Field{{Name: "a", Type: text, Validate: "eqfield=b", Pos: 42}}, 0)

	if len(writer.Warnings) != 1 || writer.Warnings[0].Pos != 42 {
		t.Errorf("warnings = %+v, want one at position 42", writer.Warnings)
	}
}
