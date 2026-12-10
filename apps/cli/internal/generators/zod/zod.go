// Package zod holds what the Zod schema generator shares: the version, the statement model and small helpers.
package zod

import (
	"bytes"
	"encoding/json"
	"go/token"
	"strings"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// Version is the Zod major version the schemas are written for; the zero value means no schemas.
type Version int

const (
	Version3 Version = 3
	Version4 Version = 4
)

// VersionOf reads the major version from a package.json range such as "^3.23.0"; anything else is Zod 4.
func VersionOf(specifier string) Version {
	if strings.HasPrefix(strings.TrimLeft(specifier, "^~>=v< "), "3") {
		return Version3
	}

	return Version4
}

// Import is one import line; TypeOnly imports only types.
type Import struct {
	Path     string
	Names    []string
	TypeOnly bool
}

// Statement is one exported schema.
type Statement struct {
	// Name is the exported constant, such as NoteSchema.
	Name string
	// Subject names the Go type or route export in warnings.
	Subject string
	// Params are the type parameters of a generic Go type; they become function parameters.
	Params []string
	// IsObject statements are z.object of Fields; the others are the schema of Alias.
	IsObject bool
	Fields   []semantics.Field
	Alias    semantics.Type
	// Cycle is the id of the recursive group the statement belongs to, 0 when it is not recursive.
	Cycle int
	// Annotation is the TypeScript type a recursive schema is annotated with.
	Annotation string
}

// File is the schemas of one route or shared package.
type File struct {
	Imports    []Import
	Statements []Statement
}

// Reference tells how a named type is written inside the file being rendered.
type Reference struct {
	// Name is the schema constant of the type.
	Name string
	// Cycle is the recursive group of the type, 0 when it is not recursive.
	Cycle int
	// Opaque types have no schema and are written as z.unknown().
	Opaque bool
}

// Resolver gives the Reference of a named type.
type Resolver func(reference semantics.Type) Reference

// Warning is something the schema could not express exactly.
type Warning struct {
	// Pos is the Go field the warning is about, zero when it has none.
	Pos     token.Pos
	Message string
	Hint    string
}

// Quote writes text as a double quoted JavaScript string.
func Quote(text string) string {
	var buffer bytes.Buffer

	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(text); err != nil {
		return `""`
	}

	return strings.TrimSuffix(buffer.String(), "\n")
}
