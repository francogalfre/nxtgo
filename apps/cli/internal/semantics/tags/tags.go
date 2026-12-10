// Package tags reads the json struct tag the way encoding/json does, and keeps the validate tag as written.
package tags

import (
	"reflect"
	"strings"
	"unicode"
)

type Tag struct {
	// Skip is json:"-".
	Skip      bool
	Name      string
	OmitEmpty bool
	OmitZero  bool
	AsString  bool
	// Validate is the go-playground/validator tag, unparsed.
	Validate string
}

func Parse(raw string) Tag {
	tag := parseJSON(raw)
	tag.Validate = reflect.StructTag(raw).Get("validate")

	return tag
}

func parseJSON(raw string) Tag {
	value, present := reflect.StructTag(raw).Lookup("json")
	if !present {
		return Tag{}
	}

	if value == "-" {
		return Tag{Skip: true}
	}

	name, options, _ := strings.Cut(value, ",")
	if !validName(name) {
		name = ""
	}

	tag := Tag{Name: name}

	for option := range strings.SplitSeq(options, ",") {
		switch option {
		case "omitempty":
			tag.OmitEmpty = true
		case "omitzero":
			tag.OmitZero = true
		case "string":
			tag.AsString = true
		}
	}

	return tag
}

// validName is encoding/json's isValidTag: letters, digits and most punctuation.
func validName(name string) bool {
	if name == "" {
		return false
	}

	for _, character := range name {
		switch {
		case strings.ContainsRune("!#$%&()*+-./:;<=>?@[]^_{|}~ ", character):
		case !unicode.IsLetter(character) && !unicode.IsDigit(character):
			return false
		}
	}

	return true
}
