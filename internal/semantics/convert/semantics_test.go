package convert

import (
	"encoding/json"
	"go/types"
	"reflect"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/francogalfre/nxtgo/internal/analyzer"
)

func loadTestPackage(t *testing.T) *types.Package {
	t.Helper()

	mode := packages.NeedName | packages.NeedTypes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps

	loaded, err := packages.Load(&packages.Config{Mode: mode, Tests: true}, ".")
	if err != nil {
		t.Fatal(err)
	}

	for _, candidate := range loaded {
		if candidate.Types != nil && candidate.Types.Scope().Lookup("semanticRows") != nil {
			return candidate.Types
		}
	}

	t.Fatal("test package not found")

	return nil
}

func typeOf(t *testing.T, pkg *types.Package, value any) types.Type {
	t.Helper()

	reflected := reflect.TypeOf(value)
	if reflected.Kind() == reflect.Pointer {
		reflected = reflected.Elem()
	}

	object := pkg.Scope().Lookup(reflected.Name())
	if object == nil {
		t.Fatalf("type %s not found", reflected.Name())
	}

	return object.Type()
}

func TestJSONSemantics(t *testing.T) {
	pkg := loadTestPackage(t)

	for _, current := range append(semanticRows(), moreRows()...) {
		t.Run(current.name, func(t *testing.T) {
			converter := New()
			generated := converter.Value(analyzer.Value{Type: typeOf(t, pkg, current.value)})

			encoded, err := json.Marshal(current.value)
			if err != nil {
				t.Fatal(err)
			}

			var decoded any
			if err := json.Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}

			if err := converter.conforms(decoded, generated, "$"); err != nil {
				t.Errorf("%v\njson: %s", err, encoded)
			}

			var messages []string
			for _, warning := range converter.Warnings() {
				messages = append(messages, warning.Message)
			}

			if !reflect.DeepEqual(messages, current.warnings) {
				t.Errorf("warnings = %q, want %q", messages, current.warnings)
			}
		})
	}
}

func TestNonNilCompositeLiteralsAreNotNull(t *testing.T) {
	converter := New()
	slice := converter.Value(analyzer.Value{Type: types.NewSlice(types.Typ[types.String]), NonNil: true})

	if err := converter.conforms([]any{}, slice, "$"); err != nil {
		t.Error(err)
	}

	if err := converter.conforms(nil, slice, "$"); err == nil {
		t.Error("a non-nil literal must not accept null")
	}
}

func TestCheckerRejectsWrongTypes(t *testing.T) {
	pkg := loadTestPackage(t)
	converter := New()
	generated := converter.Value(analyzer.Value{Type: typeOf(t, pkg, scalars{})})

	for name, wrong := range map[string]any{
		"missing key": map[string]any{"S": "a"},
		"wrong type":  map[string]any{"S": 1.0, "B": true, "I": 1.0, "I32": 1.0, "U8": 1.0, "F": 1.0},
		"extra key":   map[string]any{"S": "a", "B": true, "I": 1.0, "I32": 1.0, "U8": 1.0, "F": 1.0, "X": 1.0},
	} {
		if converter.conforms(wrong, generated, "$") == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}
