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

// Parse reads a validate tag for a property whose type, without null, is core.
func Parse(raw string, core semantics.Type, version zod.Version) Plan {
	plan := Plan{subject: subjectOf(core), version: version}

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
	switch plan.subject {
	case subjectString:
		if !plan.lowerBound && plan.Base == "" {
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
