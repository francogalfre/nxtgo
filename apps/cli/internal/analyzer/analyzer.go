// Package analyzer holds the types every analysis step shares.
package analyzer

import (
	"go/token"
	"go/types"

	"github.com/francogalfre/nxtgo/internal/loader"
)

type Kind int

const (
	KindJSON Kind = iota
	KindText
	KindBinary
	// KindNone is a response without a body, such as a redirect.
	KindNone
	// KindUnknown is a body whose content type nxtgo cannot read.
	KindUnknown
)

func (kind Kind) String() string {
	return [...]string{"JSON", "Text", "Binary", "None", "Unknown"}[kind]
}

type Field struct {
	Name  string
	Value Value
}

type Value struct {
	// Type is the static type at the call site; nil means unknown.
	Type types.Type
	// NonNil marks a composite literal, so a slice or map is never null.
	NonNil bool
	// Fields is set for a map[string]any literal, sorted by key.
	Fields []Field
	// Changed marks a map literal that may be written after it is built; its Type is nil.
	Changed bool
}

type Response struct {
	// Status 0 is the implicit 200.
	Status int
	Kind   Kind
	Value  Value
}

type FormField struct {
	Name string
	// File marks an uploaded file; the other fields are strings.
	File bool
	// Repeated marks a field read as a list, such as r.PostForm["tag"].
	Repeated bool
}

// Form is the form body of a POST, PUT or PATCH handler.
type Form struct {
	// Fields is sorted by name and unique.
	Fields []FormField
	// Multipart means the handler only accepts multipart/form-data.
	Multipart bool
}

type Method struct {
	Name string
	Body *Value
	// Form is nil when the handler reads no form field and does not need multipart.
	Form      *Form
	Responses []Response
	// Query is sorted and unique.
	Query []string
	// RepeatedQuery lists the Query keys the handler reads as a list, such as query["tag"].
	RepeatedQuery []string
}

type Warning struct {
	Position token.Position
	Method   string
	Message  string
	Hint     string
}

type Route struct {
	Route    *loader.Route
	Methods  []Method
	Warnings []Warning
}
