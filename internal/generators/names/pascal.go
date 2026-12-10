package names

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Pascal joins the words of a text in PascalCase: "/users/[id]" is "UsersId", and "/" is "Root".
func Pascal(text string) string {
	words := strings.FieldsFunc(text, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character)
	})
	if len(words) == 0 {
		return "Root"
	}

	for position, word := range words {
		words[position] = capitalize(word)
	}

	return strings.Join(words, "")
}

func capitalize(name string) string {
	first, size := utf8.DecodeRuneInString(name)

	return string(unicode.ToUpper(first)) + name[size:]
}
