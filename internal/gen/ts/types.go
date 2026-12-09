package ts

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

var identifier = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

var simpleNames = map[jsonsem.Kind]string{
	jsonsem.KindString:  "string",
	jsonsem.KindNumber:  "number",
	jsonsem.KindBoolean: "boolean",
	jsonsem.KindNull:    "null",
	jsonsem.KindBlob:    "Blob",
}

func typeSource(current jsonsem.Type, depth int, resolve Resolver) string {
	if simple, ok := simpleNames[current.Kind]; ok {
		return simple
	}

	switch current.Kind {
	case jsonsem.KindArray:
		return arraySource(current.Items[0], depth, resolve)
	case jsonsem.KindRecord:
		return "Record<string, " + typeSource(current.Items[0], depth, resolve) + ">"
	case jsonsem.KindObject:
		return objectSource(current.Fields, depth, resolve)
	case jsonsem.KindUnion:
		return unionSource(current.Items, depth, resolve)
	case jsonsem.KindLiteral:
		return quote(current.Name)
	case jsonsem.KindRef:
		return referenceSource(current, depth, resolve)
	case jsonsem.KindParam:
		return current.Name
	}

	return "unknown"
}

func arraySource(element jsonsem.Type, depth int, resolve Resolver) string {
	source := typeSource(element, depth, resolve)

	if element.Kind == jsonsem.KindUnion && len(element.Items) > 1 {
		return "(" + source + ")[]"
	}

	return source + "[]"
}

func unionSource(members []jsonsem.Type, depth int, resolve Resolver) string {
	parts := make([]string, len(members))
	for position, member := range members {
		parts[position] = typeSource(member, depth, resolve)
	}

	return strings.Join(parts, " | ")
}

func referenceSource(reference jsonsem.Type, depth int, resolve Resolver) string {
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

func objectSource(fields []jsonsem.Field, depth int, resolve Resolver) string {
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
