package schema

import (
	"regexp"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/generators/zod/checks"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

var identifier = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// Object writes z.object with one property per line; depth is the indentation of the line it starts on.
func (writer *Writer) Object(fields []semantics.Field, depth int) string {
	if len(fields) == 0 {
		return "z.object({})"
	}

	inner := strings.Repeat("  ", depth+1)

	var out strings.Builder

	out.WriteString("z.object({\n")

	for _, field := range fields {
		plan := checks.Parse(field, coreOf(field.Type), writer.Version)

		for _, tag := range plan.Unsupported {
			out.WriteString(inner + "// nxtgo: unsupported validate tag " + zod.Quote(tag) + "\n")
			writer.warn(
				field.Pos,
				"unsupported validate tag "+zod.Quote(tag)+" on field "+field.Name+" of "+writer.Subject,
				"the schema keeps the type and skips this check; add it by hand if you need it",
			)
		}

		out.WriteString(inner + propertyName(field.Name) + ": " + writer.property(field, plan, depth+1) + ",\n")
	}

	out.WriteString(strings.Repeat("  ", depth) + "})")

	return out.String()
}

func coreOf(current semantics.Type) semantics.Type {
	_, core := SplitNull(current)

	return core
}

// property writes the schema of one field: the type, the validate checks, then null and absence.
func (writer *Writer) property(field semantics.Field, plan checks.Plan, depth int) string {
	nullable, core := SplitNull(field.Type)

	expression := plan.Base
	if expression == "" {
		expression = writer.Expression(core, depth)
	}

	expression += strings.Join(plan.Calls, "")

	if skipped := plan.SkippedValue(); skipped != "" {
		expression = "z.union([z.literal(" + skipped + "), " + expression + "])"
	}

	if nullable && !plan.Required && !plan.RejectsNil {
		expression += ".nullable()"
	}

	if (field.Optional || plan.Omitempty) && !plan.Required {
		expression += ".optional()"
	}

	return expression
}

func propertyName(name string) string {
	if identifier.MatchString(name) {
		return name
	}

	return zod.Quote(name)
}
