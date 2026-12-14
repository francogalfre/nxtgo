package routes

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer"
	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader/program"
)

const handlerHeader = "package route\n\nimport (\n\t\"bytes\"\n\t\"encoding/json\"\n\t\"fmt\"\n\t\"io\"\n\t\"log/slog\"\n\t\"net/http\"\n)\n\nvar (\n\t_ = json.Marshal\n\t_ bytes.Buffer\n\t_ io.Reader\n\t_ = fmt.Sprint\n\t_ = slog.Info\n)\n\n"

// analyzeHandler analyzes one route.go made of handlerHeader plus source.
func analyzeHandler(t *testing.T, source string) analyzer.Route {
	t.Helper()

	return analyzeHandlers(t, map[string]string{"item": source})["item"]
}

// analyzeHandlers loads every source as one route of a single project, so the Go packages load only once.
func analyzeHandlers(t *testing.T, sources map[string]string) map[string]analyzer.Route {
	t.Helper()

	names := slices.Sorted(maps.Keys(sources))
	files := map[string]string{}

	for index, name := range names {
		files[fmt.Sprintf("app/api/case%02d/route.go", index)] = handlerHeader + sources[name]
	}

	analyzed := analyzeProject(t, files)
	if len(analyzed) != len(names) {
		t.Fatalf("got %d routes, want %d", len(analyzed), len(names))
	}

	byName := map[string]analyzer.Route{}
	for index, name := range names {
		byName[name] = analyzed[index]
	}

	return byName
}

// analyzeFiles analyzes a module with one route.
func analyzeFiles(t *testing.T, files map[string]string) analyzer.Route {
	t.Helper()

	return analyzeProject(t, files)[0]
}

func analyzeProject(t *testing.T, files map[string]string) []analyzer.Route {
	t.Helper()

	files["go.mod"] = "module example.com/silent\n\ngo 1.24\n"
	appDirectory := writeProject(t, t.TempDir(), files)

	found, _, err := routes.Find(appDirectory)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := program.Load(context.Background(), appDirectory, found)
	if err != nil {
		t.Fatal(err)
	}

	return Analyze(loaded)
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

// assertWarned fails when no warning mentions fragment.
func assertWarned(t *testing.T, route analyzer.Route, fragment string) {
	t.Helper()

	if !hasWarning(route, fragment) {
		t.Fatalf("want a warning containing %q, got %+v (responses %v)", fragment, route.Warnings, responseTypes(route))
	}
}
