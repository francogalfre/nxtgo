// Package checks turns a go-playground/validator tag into the Zod checks that match it.
package checks

import (
	"strings"

	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

// Plan is what a validate tag changes in the schema of one property.
type Plan struct {
	// Base replaces the schema of the type, as in z.email() or z.enum([...]).
	Base string
	// Calls are chained after the schema, such as .min(3).
	Calls []string
	// Required drops optional and nullable: the value must be present and not null.
	Required bool
	// RejectsNil is set when validator fails a nil value for these checks, so null must fail too.
	RejectsNil bool
	// Omitempty makes the property optional and accepts the empty value without running the checks.
	Omitempty bool
	// Unsupported lists the tags that were left out, as written.
	Unsupported []string

	subject subject
	// named types are written as their own schema, which may be a z.enum without string checks.
	named bool
	// nilable fields are empty only when nil, so their zero value is checked like any other.
	nilable bool
	version zod.Version
	// lowerBound is set when a check already rejects the zero value, so required adds nothing.
	lowerBound bool
	// afterDive is set once dive is seen: what follows it checks the elements, which a schema here does not.
	afterDive bool
}

type subject int

const (
	subjectOther subject = iota
	subjectString
	subjectNumber
	subjectBoolean
	subjectArray
)

// Parse reads the validate tag of a property whose type, without null, is core.
func Parse(field semantics.Field, core semantics.Type, version zod.Version) Plan {
	plan := Plan{subject: subjectOf(core), nilable: field.Nilable, version: version}
	raw := field.Validate

	if core.Kind == semantics.KindRef {
		plan.named = true
		plan.subject = scalarSubjects[field.Scalar]
	}

	if raw == "" || raw == "-" {
		return plan
	}

	for tag := range strings.SplitSeq(raw, ",") {
		if tag != "" && !plan.apply(tag) {
			plan.Unsupported = append(plan.Unsupported, tag)
		}
	}

	if plan.Omitempty {
		plan.Required = false
	}

	plan.RejectsNil = plan.rejectsNil()

	if plan.Required {
		plan.requireValue()
	}

	return plan
}

// rejectsNil follows validator: a nil pointer fails any tag, a nil slice only the tags that reject length zero.
func (plan *Plan) rejectsNil() bool {
	if plan.Omitempty || (plan.Base == "" && len(plan.Calls) == 0) {
		return false
	}

	return plan.subject != subjectArray || plan.lowerBound
}

var scalarSubjects = map[semantics.Scalar]subject{
	semantics.ScalarString:  subjectString,
	semantics.ScalarNumber:  subjectNumber,
	semantics.ScalarBoolean: subjectBoolean,
}

func subjectOf(core semantics.Type) subject {
	switch core.Kind {
	case semantics.KindString:
		return subjectString
	case semantics.KindNumber:
		return subjectNumber
	case semantics.KindBoolean:
		return subjectBoolean
	case semantics.KindArray:
		return subjectArray
	}

	return subjectOther
}

// apply returns false when the tag cannot be expressed for this type.
func (plan *Plan) apply(tag string) bool {
	name, parameter, hasParameter := strings.Cut(tag, "=")

	if plan.afterDive {
		return false
	}

	switch name {
	case "dive":
		plan.afterDive = true

		return false
	case "required":
		plan.Required = !hasParameter

		return !hasParameter
	case "omitempty":
		plan.Omitempty = !hasParameter

		return !hasParameter
	case "min", "gte":
		return hasParameter && plan.bound(parameter, "min")
	case "max", "lte":
		return hasParameter && plan.bound(parameter, "max")
	case "len":
		return hasParameter && plan.bound(parameter, "len")
	case "email", "url", "uuid":
		return !hasParameter && plan.format(name)
	case "oneof":
		return hasParameter && plan.oneof(parameter)
	}

	return false
}

// requireValue adds the check that makes a Go zero value fail, for the types where that is expressible.
func (plan *Plan) requireValue() {
	if plan.nilable {
		return
	}

	switch plan.subject {
	case subjectString:
		switch {
		case plan.lowerBound || plan.Base != "":
		case plan.named:
			// String() keeps TypeScript from rejecting the comparison when the union has no "".
			plan.Calls = append(plan.Calls, `.refine((value) => String(value) !== "")`)
		default:
			plan.Calls = append([]string{".min(1)"}, plan.Calls...)
		}
	case subjectNumber:
		if !plan.lowerBound {
			plan.Calls = append(plan.Calls, ".refine((value) => value !== 0)")
		}
	case subjectBoolean:
		plan.Calls = append(plan.Calls, ".refine((value) => value)")
	case subjectOther, subjectArray:
	}
}

// SkippedValue is the literal omitempty lets through without checks, empty when there is none.
func (plan *Plan) SkippedValue() string {
	if !plan.Omitempty || plan.nilable || (plan.Base == "" && len(plan.Calls) == 0) {
		return ""
	}

	switch plan.subject {
	case subjectString:
		return `""`
	case subjectNumber:
		return "0"
	case subjectBoolean, subjectArray, subjectOther:
	}

	return ""
}
