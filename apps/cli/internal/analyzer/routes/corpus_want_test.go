package routes

import (
	"fmt"
	"go/types"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer"
)

type wantField struct {
	name   string
	typeOf string
	nonNil bool
}

type wantResponse struct {
	status int
	kind   analyzer.Kind
	typeOf string
	nonNil bool
	fields []wantField
}

type wantMethod struct {
	body      string
	responses []wantResponse
	query     []string
}

type wantRoute struct {
	outputPath string
	methods    map[string]wantMethod
	warnings   []string
}

func typeName(t types.Type) string {
	if t == nil {
		return ""
	}

	name := types.TypeString(t, func(pkg *types.Package) string {
		if pkg.Name() == "route" {
			return ""
		}

		return pkg.Name()
	})

	if strings.HasPrefix(name, "struct{") {
		return "struct"
	}

	return name
}

func describeFields(fields []analyzer.Field) []wantField {
	described := make([]wantField, 0, len(fields))
	for _, field := range fields {
		described = append(described, wantField{field.Name, typeName(field.Value.Type), field.Value.NonNil})
	}

	return described
}

func describeResponse(response analyzer.Response) wantResponse {
	return wantResponse{
		status: response.Status, kind: response.Kind, typeOf: typeName(response.Value.Type),
		nonNil: response.Value.NonNil && response.Value.Fields == nil, fields: nilIfEmpty(describeFields(response.Value.Fields)),
	}
}

func nilIfEmpty(fields []wantField) []wantField {
	if len(fields) == 0 {
		return nil
	}

	return fields
}

func describeWarnings(warnings []analyzer.Warning) []string {
	described := make([]string, 0, len(warnings))

	for _, warning := range warnings {
		file := filepath.ToSlash(warning.Position.Filename)
		_, file, _ = strings.Cut(file, "/app/")
		file = "app/" + file
		described = append(described, fmt.Sprintf("%s %s: %s | %s", file, warning.Method, warning.Message, warning.Hint))
	}

	sort.Strings(described)

	return described
}

func assertRoute(t *testing.T, route analyzer.Route, want wantRoute) {
	t.Helper()

	if len(route.Methods) != len(want.methods) {
		t.Fatalf("%s: got %d methods, want %d", want.outputPath, len(route.Methods), len(want.methods))
	}

	for _, method := range route.Methods {
		expected, ok := want.methods[method.Name]
		if !ok {
			t.Fatalf("%s: unexpected method %s", want.outputPath, method.Name)
		}

		assertMethod(t, want.outputPath+" "+method.Name, method, expected)
	}

	if got := describeWarnings(route.Warnings); !reflect.DeepEqual(got, orEmpty(want.warnings)) {
		t.Errorf("%s warnings:\n got %q\nwant %q", want.outputPath, got, want.warnings)
	}
}

func orEmpty(values []string) []string {
	if values == nil {
		return []string{}
	}

	return values
}

func assertMethod(t *testing.T, label string, method analyzer.Method, want wantMethod) {
	t.Helper()

	gotBody := ""
	if method.Body != nil {
		gotBody = typeName(method.Body.Type)
	}

	if gotBody != want.body {
		t.Errorf("%s body: got %q, want %q", label, gotBody, want.body)
	}

	if !reflect.DeepEqual(method.Query, want.query) && (len(method.Query) != 0 || len(want.query) != 0) {
		t.Errorf("%s query: got %v, want %v", label, method.Query, want.query)
	}

	var got []wantResponse
	for _, response := range method.Responses {
		got = append(got, describeResponse(response))
	}

	if !reflect.DeepEqual(got, want.responses) {
		t.Errorf("%s responses:\n got %+v\nwant %+v", label, got, want.responses)
	}
}
