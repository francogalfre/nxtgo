package convert

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/semantics"
)

type pointerMoney struct{ Cents int64 }

func (value *pointerMoney) MarshalJSON() ([]byte, error) { return []byte(`"5 USD"`), nil }

type genericMoney[T any] struct{ Value T }

func (value genericMoney[T]) MarshalJSON() ([]byte, error) { return []byte(`"5 USD"`), nil }

type wrapsMoney struct {
	money
	Note string
}

type holdsMarshalers struct {
	Pointer pointerMoney
	Generic genericMoney[int]
	Wrapped wrapsMoney
	Inner   *money
	Lookup  map[string]money
}

func TestMarshalerEdgesAreUnknownWithWarning(t *testing.T) {
	pkg := loadTestPackage(t)

	converter := New()
	generated := converter.Value(analyzer.Value{Type: typeOf(t, pkg, holdsMarshalers{})})

	if generated.Kind != semantics.KindRef {
		t.Fatalf("kind = %d, want a reference", generated.Kind)
	}

	declaration := converter.Declaration(semantics.Key{Package: pkg.Path(), Name: "holdsMarshalers"})
	for _, field := range declaration.Fields {
		if field.Name == "Lookup" {
			continue
		}

		if field.Type.Kind != semantics.KindUnknown {
			t.Errorf("field %s kind = %d, want unknown", field.Name, field.Type.Kind)
		}
	}

	if len(converter.Warnings()) != len(declaration.Fields) {
		t.Errorf("warnings = %d, want one per field (%d)", len(converter.Warnings()), len(declaration.Fields))
	}
}
