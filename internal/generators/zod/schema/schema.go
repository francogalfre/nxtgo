// Package schema writes the Zod expression of a type of the neutral model.
package schema

import (
	"go/token"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

// Writer writes expressions for one file: how it names references and which Zod version it targets.
type Writer struct {
	Version zod.Version
	Resolve zod.Resolver
	// Cycle is the recursive group of the statement being written, so references inside it are lazy.
	Cycle int
	// Subject names the statement in warnings.
	Subject  string
	Warnings []zod.Warning
}

var simple = map[semantics.Kind]string{
	semantics.KindString:  "z.string()",
	semantics.KindNumber:  "z.number()",
	semantics.KindBoolean: "z.boolean()",
	semantics.KindNull:    "z.null()",
	semantics.KindBlob:    "z.instanceof(Blob)",
}

// Expression writes the schema of a type; depth is the indentation of the line it starts on.
func (writer *Writer) Expression(current semantics.Type, depth int) string {
	if text, ok := simple[current.Kind]; ok {
		return text
	}

	switch current.Kind {
	case semantics.KindArray:
		return "z.array(" + writer.Expression(current.Items[0], depth) + ")"
	case semantics.KindRecord:
		return "z.record(z.string(), " + writer.Expression(current.Items[0], depth) + ")"
	case semantics.KindObject:
		return writer.Object(current.Fields, depth)
	case semantics.KindUnion:
		return writer.union(current.Items, depth)
	case semantics.KindLiteral:
		return "z.literal(" + zod.Quote(current.Name) + ")"
	case semantics.KindRef:
		return writer.reference(current, depth)
	case semantics.KindParam:
		return current.Name + "Schema"
	}

	return "z.unknown()"
}

// union writes a nullable schema, an enum of literals or z.union.
func (writer *Writer) union(members []semantics.Type, depth int) string {
	nullable, core := SplitNull(semantics.Type{Kind: semantics.KindUnion, Items: members})
	expression := writer.core(core, depth)

	if nullable {
		return expression + ".nullable()"
	}

	return expression
}

func (writer *Writer) core(core semantics.Type, depth int) string {
	if core.Kind != semantics.KindUnion {
		return writer.Expression(core, depth)
	}

	if enum, ok := literalEnum(core.Items); ok {
		return enum
	}

	parts := make([]string, len(core.Items))
	for position, member := range core.Items {
		parts[position] = writer.Expression(member, depth)
	}

	return "z.union([" + strings.Join(parts, ", ") + "])"
}

func literalEnum(members []semantics.Type) (string, bool) {
	values := make([]string, len(members))

	for position, member := range members {
		if member.Kind != semantics.KindLiteral {
			return "", false
		}

		values[position] = zod.Quote(member.Name)
	}

	return "z.enum([" + strings.Join(values, ", ") + "])", true
}

func (writer *Writer) reference(reference semantics.Type, depth int) string {
	target := writer.Resolve(reference)
	if target.Opaque {
		writer.warn(token.NoPos, "the recursive generic type "+reference.Name+" cannot be a schema", "it is validated as unknown; write its schema by hand")

		return "z.unknown()"
	}

	if target.Cycle != 0 && target.Cycle == writer.Cycle {
		return "z.lazy(() => " + target.Name + ")"
	}

	if len(reference.Items) == 0 {
		return target.Name
	}

	arguments := make([]string, len(reference.Items))
	for position, argument := range reference.Items {
		arguments[position] = writer.Expression(argument, depth)
	}

	return target.Name + "(" + strings.Join(arguments, ", ") + ")"
}

func (writer *Writer) warn(position token.Pos, message, hint string) {
	writer.Warnings = append(writer.Warnings, zod.Warning{Pos: position, Message: message, Hint: hint})
}

// SplitNull separates null from the rest of a union.
func SplitNull(current semantics.Type) (nullable bool, core semantics.Type) {
	if current.Kind != semantics.KindUnion {
		return false, current
	}

	var kept []semantics.Type

	for _, member := range current.Items {
		if member.Kind == semantics.KindNull {
			nullable = true
		} else {
			kept = append(kept, member)
		}
	}

	switch len(kept) {
	case 0:
		return false, semantics.Type{Kind: semantics.KindNull}
	case 1:
		return nullable, kept[0]
	}

	return nullable, semantics.Type{Kind: semantics.KindUnion, Items: kept}
}
