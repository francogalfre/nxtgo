// Package tags reads the json struct tag the way encoding/json does.
package tags

import (
	"reflect"
	"strings"
)

type Tag struct {
	// Skip is json:"-".
	Skip      bool
	Name      string
	OmitEmpty bool
	OmitZero  bool
	AsString  bool
}

func Parse(raw string) Tag {
	value, present := reflect.StructTag(raw).Lookup("json")
	if !present {
		return Tag{}
	}

	if value == "-" {
		return Tag{Skip: true}
	}

	name, options, _ := strings.Cut(value, ",")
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
