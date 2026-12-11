// Package names merges identical declarations and gives each remaining one a unique TypeScript name.
package names

import (
	"sort"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// reserved are the globals and client names the generated file uses, which a declaration must not shadow.
var reserved = []string{
	"Routes", "Route", "ResponseOf", "Args", "RequiredKey", "OptionalKey", "Rest", "Sent", "ResponseKind", "ApiError",
	"URL", "URLSearchParams", "FormData", "Blob", "Request", "Response", "RequestInit", "Headers",
	"Error", "Record", "Promise", "Array", "Partial", "Required", "Readonly", "Pick", "Omit", "Exclude", "Extract",
	"Date", "Map", "Set", "Object", "String", "Number", "Boolean",
}

// Set is the declarations of the generated file, one per distinct definition.
type Set struct {
	// Declarations is sorted by name, and their references point at each other.
	Declarations []semantics.Declaration
	names        map[semantics.Key]string
	canonical    map[semantics.Key]semantics.Key
}

// Build merges and names the declarations; routeNames maps the package path of a route to its URL path.
func Build(declarations []semantics.Declaration, routeNames map[string]string) Set {
	sorted := append([]semantics.Declaration{}, declarations...)
	sort.Slice(sorted, func(left, right int) bool { return keyLess(sorted[left].Key(), sorted[right].Key()) })

	set := Set{names: map[semantics.Key]string{}, canonical: map[semantics.Key]semantics.Key{}}
	class := classes(sorted)
	first := map[int]semantics.Key{}

	var kept []semantics.Declaration

	for _, declaration := range sorted {
		representative, seen := first[class[declaration.Key()]]
		if !seen {
			representative = declaration.Key()
			first[class[declaration.Key()]] = representative
			kept = append(kept, declaration)
		}

		set.canonical[declaration.Key()] = representative
	}

	set.assign(kept, routeNames)
	set.keep(kept)

	return set
}

// assign lets a name that only one definition wants stay as it is, and prefixes all the others.
func (set *Set) assign(kept []semantics.Declaration, routeNames map[string]string) {
	taken := Taken{}
	for _, name := range reserved {
		taken[name] = true
	}

	wanted := map[string]int{}
	for _, declaration := range kept {
		wanted[capitalize(declaration.Name)]++
	}

	var clashing []semantics.Declaration

	for _, declaration := range kept {
		if name := capitalize(declaration.Name); wanted[name] == 1 && !taken[name] {
			set.names[declaration.Key()] = taken.Claim(name)
		} else {
			clashing = append(clashing, declaration)
		}
	}

	for _, declaration := range clashing {
		set.names[declaration.Key()] = taken.Claim(prefix(declaration, routeNames) + capitalize(declaration.Name))
	}
}

// prefix is the route of a type declared in a route folder, and its package name otherwise.
func prefix(declaration semantics.Declaration, routeNames map[string]string) string {
	if route, ok := routeNames[declaration.Package]; ok {
		return Pascal(routeQualifier(route, declaration.Name))
	}

	return Pascal(declaration.PackageName)
}

func (set *Set) keep(kept []semantics.Declaration) {
	for _, declaration := range kept {
		fields := set.Canonical(semantics.Type{Kind: semantics.KindObject, Fields: declaration.Fields})
		declaration.Fields = fields.Fields
		declaration.Alias = set.Canonical(declaration.Alias)
		set.Declarations = append(set.Declarations, declaration)
	}

	sort.Slice(set.Declarations, func(left, right int) bool {
		return set.names[set.Declarations[left].Key()] < set.names[set.Declarations[right].Key()]
	})
}

// Canonical returns the type with every reference pointing at a declaration of the set.
func (set *Set) Canonical(current semantics.Type) semantics.Type {
	if current.Kind == semantics.KindRef {
		target := set.canonical[semantics.Key{Package: current.Package, Name: current.Name}]
		current.Package, current.Name = target.Package, target.Name
	}

	if current.Items != nil {
		items := make([]semantics.Type, len(current.Items))
		for position, item := range current.Items {
			items[position] = set.Canonical(item)
		}

		current.Items = items
	}

	if current.Fields != nil {
		fields := append([]semantics.Field{}, current.Fields...)
		for position := range fields {
			fields[position].Type = set.Canonical(fields[position].Type)
		}

		current.Fields = fields
	}

	return current
}

// Name is the TypeScript name of a declaration of the set.
func (set *Set) Name(key semantics.Key) string {
	return set.names[key]
}

func keyLess(left, right semantics.Key) bool {
	if left.Package != right.Package {
		return left.Package < right.Package
	}

	return left.Name < right.Name
}
