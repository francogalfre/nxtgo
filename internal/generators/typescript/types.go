package typescript

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

var identifier = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

var simpleNames = map[semantics.Kind]string{
	semantics.KindString:  "string",
	semantics.KindNumber:  "number",
	semantics.KindBoolean: "boolean",
	semantics.KindNull:    "null",
	semantics.KindBlob:    "Blob",
}

func typeSource(current semantics.Type, depth int, resolve Resolver) string {
	if simple, ok := simpleNames[current.Kind]; ok {
		return simple
	}

	switch current.Kind {
	case semantics.KindArray:
		return arraySource(current.Items[0], depth, resolve)
	case semantics.KindRecord:
		return "Record<string, " + typeSource(current.Items[0], depth, resolve) + ">"
	case semantics.KindObject:
		return objectSource(current.Fields, depth, resolve)
	case semantics.KindUnion:
		return unionSource(current.Items, depth, resolve)
	case semantics.KindLiteral:
		return quote(current.Name)
	case semantics.KindRef:
		return referenceSource(current, depth, resolve)
	case semantics.KindParam:
		return current.Name
	}

	return "unknown"
}

func arraySource(element semantics.Type, depth int, resolve Resolver) string {
	source := typeSource(element, depth, resolve)

	if element.Kind == semantics.KindUnion && len(element.Items) > 1 {
		return "(" + source + ")[]"
	}

	return source + "[]"
}

func unionSource(members []semantics.Type, depth int, resolve Resolver) string {
	parts := make([]string, len(members))
	for position, member := range members {
		parts[position] = typeSource(member, depth, resolve)
	}

	return strings.Join(parts, " | ")
}

func referenceSource(reference semantics.Type, depth int, resolve Resolver) string {
	name := resolve(reference)
	if len(reference.Items) == 0 {
		return name
	}

	arguments := make([]string, len(reference.Items))
	for position, argument := range reference.Items {
		arguments[position] = typeSource(argument, depth, resolve)
	}

	return name + "<" + strings.Join(arguments, ", ") + ">"
}

func objectSource(fields []semantics.Field, depth int, resolve Resolver) string {
	if len(fields) == 0 {
		return "{}"
	}

	inner := strings.Repeat("  ", depth+1)

	var out strings.Builder

	out.WriteString("{\n")

	for _, field := range fields {
		optional := ""
		if field.Optional {
			optional = "?"
		}

		out.WriteString(inner + propertyName(field.Name) + optional + ": " + typeSource(field.Type, depth+1, resolve) + ";\n")
	}

	out.WriteString(strings.Repeat("  ", depth) + "}")

	return out.String()
}

func propertyName(name string) string {
	if identifier.MatchString(name) {
		return name
	}

	return quote(name)
}

func quote(text string) string {
	var buffer bytes.Buffer

	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(text); err != nil {
		return `""`
	}

	return strings.TrimSuffix(buffer.String(), "\n")
}
