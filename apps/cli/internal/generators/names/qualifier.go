package names

import (
	"strings"
	"unicode"
)

// routeQualifier drops the route segments that repeat the first word of the type, so "/api/items" with "apiError" keeps "/items".
func routeQualifier(route, typeName string) string {
	first := leadingWord(typeName)

	var kept []string

	for _, segment := range strings.Split(strings.Trim(route, "/"), "/") {
		if !strings.EqualFold(segment, first) {
			kept = append(kept, segment)
		}
	}

	if len(kept) == 0 {
		return route
	}

	return strings.Join(kept, "/")
}

// leadingWord is the part of a camelCase name before its first capital letter.
func leadingWord(name string) string {
	for position, character := range name {
		if position > 0 && unicode.IsUpper(character) {
			return name[:position]
		}
	}

	return name
}
