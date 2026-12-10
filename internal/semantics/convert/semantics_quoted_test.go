package convert

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer"
)

type cents int64

func (value cents) MarshalJSON() ([]byte, error) { return []byte(`"5 USD"`), nil }

type intPointer *int

type quotedGeneric[T any] struct {
	V T `json:",string"` //nolint:staticcheck // the option on a type parameter is what this test checks
}

type quotedEdges struct {
	Money   cents `json:",string"`
	Double  **int `json:",string"` //nolint:staticcheck // a double pointer is the case under test
	Pointer *int  `json:",string"`
}

type genericHolder struct {
	Quoted quotedGeneric[int]
}

type namedPointerField struct {
	Named intPointer `json:",string"`
}

func TestStringOptionSkipsNamedPointers(t *testing.T) {
	converter := New()
	generated := converter.Value(analyzer.Value{Type: typeOf(t, loadTestPackage(t), namedPointerField{})})

	// encoding/json v1 follows only unnamed pointers, so the number is not quoted.
	value := 5
	if err := converter.conforms(map[string]any{"Named": float64(value)}, generated, "$"); err != nil {
		t.Error(err)
	}
}

func quotedRows() []row {
	value := number()
	double := &value

	return []row{
		{name: "string option yields to a marshaler", value: quotedEdges{Money: 5, Double: double, Pointer: number()}, warnings: []string{
			"field Money of quotedEdges is unknown",
		}},
		{name: "string option on a type parameter is unknown", value: genericHolder{Quoted: quotedGeneric[int]{V: 1}}, warnings: []string{
			"field V of quotedGeneric is unknown",
		}},
	}
}
