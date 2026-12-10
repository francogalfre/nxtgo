package program

import (
	"go/types"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/loader"
)

func routeNamed(t *testing.T, route loader.Route, typeName string) *types.Struct {
	t.Helper()

	object := route.Types.Scope().Lookup(typeName)
	if object == nil {
		t.Fatalf("type %s not found in route package", typeName)
	}

	structType, isStruct := object.Type().Underlying().(*types.Struct)
	if !isStruct {
		t.Fatalf("%s is not a struct", typeName)
	}

	return structType
}

func fieldNamed(t *testing.T, structType *types.Struct, name string) *types.Var {
	t.Helper()

	for index := range structType.NumFields() {
		if structType.Field(index).Name() == name {
			return structType.Field(index)
		}
	}

	t.Fatalf("field %s not found", name)
	return nil
}

func TestImportedTypeFromLocalPackageResolves(t *testing.T) {
	route := loadCorpusCase(t, "locations").Routes[0]
	field := fieldNamed(t, routeNamed(t, route, "noteResponse"), "Note")

	named, isNamed := field.Type().(*types.Named)
	if !isNamed {
		t.Fatalf("Note has type %s, want a named type", field.Type())
	}

	if got := named.Obj().Pkg().Path(); got != "example.com/locations/internal/models" {
		t.Errorf("Note package path %q", got)
	}
}

func TestImportedTypeFromDependencyResolves(t *testing.T) {
	route := loadCorpusCase(t, "marshalers").Routes[0]

	field := fieldNamed(t, routeNamed(t, route, "Event"), "ID")
	if got := field.Type().String(); got != "github.com/google/uuid.UUID" {
		t.Errorf("ID has type %s", got)
	}
}

func TestParamValuesResolvesWithoutDeclaration(t *testing.T) {
	program := loadCorpusCase(t, "dynamic")
	resolved := 0

	for _, route := range program.Routes {
		for identifier, object := range route.Info.Uses {
			if identifier.Name == "ParamValues" && object != nil {
				resolved++
			}
		}
	}

	if resolved == 0 {
		t.Fatal("no use of ParamValues was resolved")
	}
}

func TestTypeIdentityIsSharedAcrossRoutes(t *testing.T) {
	program := loadCorpusCase(t, "dynamic")

	first := program.Packages["net/http"]
	if first == nil || !strings.HasSuffix(first.PkgPath, "net/http") {
		t.Fatal("net/http missing from Packages")
	}

	for _, route := range program.Routes {
		for _, imported := range route.Types.Imports() {
			if imported.Path() == "net/http" && imported != first.Types {
				t.Errorf("route %s sees another net/http package instance", route.Route.OutputPath)
			}
		}
	}
}
