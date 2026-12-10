package routes

import (
	"context"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader/program"
)

const handlerHeader = "package route\n\nimport (\n\t\"bytes\"\n\t\"encoding/json\"\n\t\"io\"\n\t\"net/http\"\n)\n\nvar (\n\t_ = json.Marshal\n\t_ bytes.Buffer\n\t_ io.Reader\n)\n\n"

// analyzeHandler analyzes one route.go made of handlerHeader plus source.
func analyzeHandler(t *testing.T, source string) analyzer.Route {
	t.Helper()

	appDirectory := writeProject(t, t.TempDir(), map[string]string{
		"go.mod":                "module example.com/silent\n\ngo 1.24\n",
		"app/api/item/route.go": handlerHeader + source,
	})

	found, _, err := routes.Find(appDirectory)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := program.Load(context.Background(), appDirectory, found)
	if err != nil {
		t.Fatal(err)
	}

	return Analyze(loaded)[0]
}

func responseTypes(route analyzer.Route) []string {
	var described []string

	for _, response := range route.Methods[0].Responses {
		described = append(described, response.Kind.String()+":"+typeName(response.Value.Type))
	}

	return described
}

func hasWarning(route analyzer.Route, fragment string) bool {
	for _, warning := range route.Warnings {
		if strings.Contains(warning.Message+" "+warning.Hint, fragment) {
			return true
		}
	}

	return false
}

// assertNoSilentLie fails when a concrete type came out without any warning.
func assertWarned(t *testing.T, route analyzer.Route, fragment string) {
	t.Helper()

	if !hasWarning(route, fragment) {
		t.Fatalf("want a warning containing %q, got %+v (responses %v)", fragment, route.Warnings, responseTypes(route))
	}
}
