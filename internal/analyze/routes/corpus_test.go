package routes

import (
	"context"
	"fmt"
	"go/types"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/discover/routes"
	"github.com/francogalfre/nxtgo/internal/load/program"
)

type wantField struct {
	name   string
	typeOf string
	nonNil bool
}

type wantResponse struct {
	status int
	kind   analyze.Kind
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

var corpus = map[string][]wantRoute{
	"anonymous": {{"api/login", map[string]wantMethod{"POST": {
		body: "struct", responses: []wantResponse{{status: 0, typeOf: "struct"}},
	}}, nil}},
	"direct": {{"api/notes", map[string]wantMethod{
		"GET":  {responses: []wantResponse{{typeOf: "[]Note"}}, query: []string{"limit"}},
		"POST": {body: "createNoteRequest", responses: []wantResponse{{status: 201, typeOf: "Note"}}},
	}, nil}},
	"dynamic": {
		{"api/users/[id]", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "User"}}}}, nil},
		{"api/audit/[...path]", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "auditEntry"}}}}, nil},
		{"docs/[[...slug]]", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "docPage"}}}}, nil},
	},
	"generics": {{"api/tasks", map[string]wantMethod{
		"GET":   {responses: []wantResponse{{status: 200, typeOf: "Page[Task]"}}},
		"PATCH": {body: "newTask", responses: []wantResponse{{status: 200, typeOf: "Task"}}},
	}, nil}},
	"helpers": {{"api/projects", map[string]wantMethod{
		"GET":  {responses: []wantResponse{{status: 200, typeOf: "projectList"}}},
		"POST": {body: "projectInput", responses: []wantResponse{{status: 201, typeOf: "Project"}}},
	}, nil}},
	"locations": {{"api/notes", map[string]wantMethod{
		"GET":  {responses: []wantResponse{{typeOf: "[]models.Note"}}},
		"POST": {body: "CreateNoteRequest", responses: []wantResponse{{typeOf: "noteResponse"}}},
	}, nil}},
	"maps": {{"api/issues", map[string]wantMethod{"GET": {
		query: []string{"state"},
		responses: []wantResponse{{typeOf: "map[string]any", fields: []wantField{
			{"count", "int", false},
			{"hasMore", "bool", false},
			{"issues", "[]IssueResponse", false},
			{"labels", "[]string", true},
			{"state", "string", false},
		}}},
	}}, nil}},
	"marshalers": {{"api/events", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "Event"}}}}, nil}},
	"nonjson": {
		{"api/health", map[string]wantMethod{"GET": {responses: []wantResponse{{kind: analyze.KindText}}}}, nil},
		{"api/invoice", map[string]wantMethod{"GET": {responses: []wantResponse{{kind: analyze.KindBinary}}}}, nil},
		{"api/legacy", map[string]wantMethod{"GET": {responses: []wantResponse{{status: 301, kind: analyze.KindNone}}}}, nil},
	},
	"statuses": {{"api/orders", map[string]wantMethod{"POST": {
		body: "newOrder",
		responses: []wantResponse{
			{status: 201, typeOf: "Order"},
			{status: 400, kind: analyze.KindText},
			{status: 422, typeOf: "[]validationError", nonNil: true},
		},
	}}, nil}},
	"unmarshal": {{"api/contacts", map[string]wantMethod{"POST": {
		body: "Contact", responses: []wantResponse{{typeOf: "contactCreated"}},
	}}, nil}},
	"unresolvable": {{"api/report", map[string]wantMethod{"GET": {
		query: []string{"kind"}, responses: []wantResponse{{typeOf: ""}},
	}}, []string{
		"app/api/report/route.go GET: response type is unknown | the value passed to Encode has static type any; " +
			"return a concrete type from loadReport or annotate the handler",
	}}},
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

func describeFields(fields []analyze.Field) []wantField {
	described := make([]wantField, 0, len(fields))
	for _, field := range fields {
		described = append(described, wantField{field.Name, typeName(field.Value.Type), field.Value.NonNil})
	}

	return described
}

func describeResponse(response analyze.Response) wantResponse {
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

func describeWarnings(warnings []analyze.Warning) []string {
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

func analyzeCase(t *testing.T, name string) map[string]analyze.Route {
	t.Helper()

	appDirectory := filepath.Join("..", "..", "..", "testdata", "go", name, "app")

	found, _, err := routes.Find(appDirectory)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := program.Load(context.Background(), appDirectory, found)
	if err != nil {
		t.Fatal(err)
	}

	byPath := make(map[string]analyze.Route)
	for _, route := range Analyze(loaded) {
		byPath[route.Route.Route.OutputPath] = route
	}

	return byPath
}

func TestCorpus(t *testing.T) {
	for name, wanted := range corpus {
		t.Run(name, func(t *testing.T) {
			analyzed := analyzeCase(t, name)
			if len(analyzed) != len(wanted) {
				t.Fatalf("got %d routes, want %d", len(analyzed), len(wanted))
			}

			for _, want := range wanted {
				route, ok := analyzed[want.outputPath]
				if !ok {
					t.Fatalf("route %s missing", want.outputPath)
				}

				assertRoute(t, route, want)
			}
		})
	}
}

func assertRoute(t *testing.T, route analyze.Route, want wantRoute) {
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

func assertMethod(t *testing.T, label string, method analyze.Method, want wantMethod) {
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
