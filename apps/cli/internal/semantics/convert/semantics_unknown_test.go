package convert

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

type shape interface{ Area() int }

type anything interface{}

type interfaces struct {
	Err   error
	Shape shape
	Any   anything
	Empty any
}

type anonymousMarshaler struct {
	Inner struct{ time.Time }
}

type valueKey struct{ Name string }

func (key valueKey) MarshalText() ([]byte, error) { return []byte(key.Name), nil }

type pointerKey struct{ Name string }

func (key *pointerKey) MarshalText() ([]byte, error) { return []byte(key.Name), nil }

type valueKeyMap map[valueKey]int

type pointerKeyMap map[pointerKey]int

func unknownRows() []row {
	return []row{
		{name: "interfaces other than any are unknown with a warning", value: interfaces{}, warnings: []string{
			"field Err of interfaces is unknown", "field Shape of interfaces is unknown",
		}},
		{name: "anonymous struct applies a promoted marshaler", value: anonymousMarshaler{}, warnings: []string{
			"field Inner of anonymousMarshaler is unknown",
		}},
		{name: "map keys with MarshalText on the value", value: valueKeyMap{{Name: "a"}: 1}},
	}
}

func TestMapKeyNeedsMarshalTextOnTheValue(t *testing.T) {
	converter := New()
	generated := converter.Value(analyzer.Value{Type: typeOf(t, loadTestPackage(t), pointerKeyMap{})})

	//nolint:staticcheck // the unsupported key is exactly what this test checks
	if _, err := json.Marshal(pointerKeyMap{{Name: "a"}: 1}); err == nil {
		t.Fatal("encoding/json accepted a key whose MarshalText has a pointer receiver")
	}

	if converter.resolve(generated).Kind != semantics.KindUnknown || len(converter.Warnings()) != 1 {
		t.Errorf("got %+v, want unknown with one warning", generated)
	}
}
