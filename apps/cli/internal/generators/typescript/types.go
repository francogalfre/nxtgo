package typescript

import (
	"bytes"
	"encoding/json"
	"regexp"
	"slices"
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

// printer writes types; inline keeps objects on one line.
type printer struct {
	resolve Resolver
	inline  bool
}

// emptyObject means the same as {}, which the default Next.js lint rejects.
const emptyObject = "Record<never, never>"

func (current printer) typeSource(written semantics.Type, depth int) string {
	if simple, ok := simpleNames[written.Kind]; ok {
		return simple
	}

	switch written.Kind {
	case semantics.KindArray:
		return current.array(written.Items[0], depth)
	case semantics.KindRecord:
		return "Record<string, " + current.typeSource(written.Items[0], depth) + ">"
	case semantics.KindObject:
		return current.object(written.Fields, depth)
	case semantics.KindUnion:
		return current.union(written.Items, depth)
	case semantics.KindLiteral:
		return quote(written.Name)
	case semantics.KindRef:
		return current.reference(written, depth)
	case semantics.KindParam:
		return written.Name
	}

	return "unknown"
}

func (current printer) array(element semantics.Type, depth int) string {
	source := current.typeSource(element, depth)

	if element.Kind == semantics.KindUnion && len(element.Items) > 1 {
		return "(" + source + ")[]"
	}

	return source + "[]"
}

// union writes each member once, since two Go types can look the same in TypeScript.
func (current printer) union(members []semantics.Type, depth int) string {
	var parts []string

	for _, member := range members {
		if part := current.typeSource(member, depth); !slices.Contains(parts, part) {
			parts = append(parts, part)
		}
	}

	return strings.Join(parts, " | ")
}

func (current printer) reference(reference semantics.Type, depth int) string {
	name := current.resolve(reference)
	if len(reference.Items) == 0 {
		return name
	}

	arguments := make([]string, len(reference.Items))
	for position, argument := range reference.Items {
		arguments[position] = current.typeSource(argument, depth)
	}

	return name + "<" + strings.Join(arguments, ", ") + ">"
}

func (current printer) object(fields []semantics.Field, depth int) string {
	if len(fields) == 0 {
		return emptyObject
	}

	properties := make([]string, len(fields))

	for position, field := range fields {
		optional := ""
		if field.Optional {
			optional = "?"
		}

		properties[position] = propertyName(field.Name) + optional + ": " + current.typeSource(field.Type, depth+1)
	}

	if current.inline {
		return "{ " + strings.Join(properties, "; ") + " }"
	}

	inner := strings.Repeat("  ", depth+1)

	return "{\n" + inner + strings.Join(properties, ";\n"+inner) + ";\n" + strings.Repeat("  ", depth) + "}"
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
