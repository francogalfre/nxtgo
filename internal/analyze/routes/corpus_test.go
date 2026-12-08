package routes

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyze"
	"github.com/francogalfre/nxtgo/internal/discover/routes"
	"github.com/francogalfre/nxtgo/internal/load/program"
)

var corpus = mergeCases(shapeCases, responseCases)

func mergeCases(groups ...map[string][]wantRoute) map[string][]wantRoute {
	merged := make(map[string][]wantRoute)

	for _, group := range groups {
		for name, routes := range group {
			merged[name] = routes
		}
	}

	return merged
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
