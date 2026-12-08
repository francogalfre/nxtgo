package files

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/francogalfre/nxtgo/internal/jsonsem"
)

// namer hands out the names a file uses, qualifying a collision with the package name.
type namer struct {
	used  map[string]bool
	names map[jsonsem.Key]string
}

func newNamer(reserved []string) *namer {
	table := &namer{used: map[string]bool{}, names: map[jsonsem.Key]string{}}

	for _, name := range reserved {
		table.used[name] = true
	}

	return table
}

func (table *namer) claim(declaration jsonsem.Declaration) string {
	name := capitalize(declaration.Name)

	if table.used[name] {
		name = capitalize(declaration.PackageName) + name
	}

	for counter := 2; table.used[name]; counter++ {
		name = capitalize(declaration.PackageName) + capitalize(declaration.Name) + strconv.Itoa(counter)
	}

	table.used[name] = true
	table.names[declaration.Key()] = name

	return name
}

func (table *namer) resolve(reference jsonsem.Type) string {
	return table.names[jsonsem.Key{Package: reference.Package, Name: reference.Name}]
}

func capitalize(name string) string {
	first, size := utf8.DecodeRuneInString(name)

	return string(unicode.ToUpper(first)) + name[size:]
}

func lastSegments(importPath string, count int) string {
	segments := strings.Split(importPath, "/")
	if count < len(segments) {
		segments = segments[len(segments)-count:]
	}

	return strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) || character == '-' {
			return character
		}

		return '_'
	}, strings.Join(segments, "_"))
}
