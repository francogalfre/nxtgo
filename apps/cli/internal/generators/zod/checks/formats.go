package checks

import (
	"strconv"
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators/zod"
)

// format applies email, url or uuid, which only strings have. Zod 4 has them as top level schemas.
func (plan *Plan) format(name string) bool {
	if plan.named || plan.subject != subjectString {
		return false
	}

	if plan.version == zod.Version3 {
		plan.Calls = append(plan.Calls, "."+name+"()")

		return true
	}

	if plan.Base != "" {
		return false
	}

	plan.Base = "z." + name + "()"

	return true
}

// oneof limits a string or a number to the listed values.
func (plan *Plan) oneof(parameter string) bool {
	if plan.Base != "" {
		return false
	}

	values := splitValues(parameter)
	if len(values) == 0 {
		return false
	}

	switch plan.subject {
	case subjectString:
		quoted := make([]string, len(values))
		for position, value := range values {
			quoted[position] = zod.Quote(value)
		}

		plan.Base = "z.enum([" + strings.Join(quoted, ", ") + "])"

		return true
	case subjectNumber:
		return plan.numberChoices(values)
	case subjectBoolean, subjectArray, subjectOther:
	}

	return false
}

func (plan *Plan) numberChoices(values []string) bool {
	literals := make([]string, len(values))

	for position, value := range values {
		number, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return false
		}

		literals[position] = "z.literal(" + strconv.FormatFloat(number, 'g', -1, 64) + ")"
	}

	if len(literals) == 1 {
		plan.Base = literals[0]
	} else {
		plan.Base = "z.union([" + strings.Join(literals, ", ") + "])"
	}

	return true
}

// splitValues splits on spaces; a value in single quotes may contain spaces, as validator allows.
func splitValues(parameter string) []string {
	var values []string

	for rest := strings.TrimSpace(parameter); rest != ""; rest = strings.TrimSpace(rest) {
		if rest[0] == '\'' {
			end := strings.IndexByte(rest[1:], '\'')
			if end < 0 {
				return nil
			}

			values = append(values, rest[1:end+1])
			rest = rest[end+2:]

			continue
		}

		value, remainder, _ := strings.Cut(rest, " ")
		values = append(values, value)
		rest = remainder
	}

	return values
}
