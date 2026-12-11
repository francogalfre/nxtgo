package program

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader"
)

func loadCorpusCase(t *testing.T, name string) *loader.Program {
	t.Helper()

	projectRoot := filepath.Join("..", "..", "..", "testdata", "go", name)

	appDirectory, err := routes.AppDirectory(projectRoot)
	if err != nil {
		t.Fatal(err)
	}

	discovered, warnings, err := routes.Find(appDirectory)
	if err != nil {
		t.Fatal(err)
	}

	if len(warnings) != 0 {
		t.Fatalf("unexpected discover warnings: %+v", warnings)
	}

	started := time.Now()

	program, err := Load(context.Background(), appDirectory, discovered)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	t.Logf("%s: Load took %s for %d routes", name, time.Since(started), len(discovered))
	return program
}

func handlerMethods(route loader.Route) string {
	methods := make([]string, 0, len(route.Handlers))
	for _, handler := range route.Handlers {
		methods = append(methods, handler.Method)
	}

	return strings.Join(methods, " ")
}

func TestLoadCorpusCases(t *testing.T) {
	tests := []struct {
		name            string
		expectedMethods []string
	}{
		{"direct", []string{"GET POST"}},
		{"unmarshal", []string{"POST"}},
		{"helpers", []string{"GET POST"}},
		{"generics", []string{"GET PATCH"}},
		{"maps", []string{"GET"}},
		{"locations", []string{"GET POST"}},
		{"dynamic", []string{"GET", "GET", "GET"}},
		{"statuses", []string{"POST"}},
		{"nonjson", []string{"GET", "GET", "GET"}},
		{"anonymous", []string{"POST"}},
		{"marshalers", []string{"GET"}},
		{"unresolvable", []string{"GET"}},
		{"deletes", []string{"DELETE"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := loadCorpusCase(t, test.name)
			if len(program.Routes) != len(test.expectedMethods) {
				t.Fatalf("got %d routes, want %d", len(program.Routes), len(test.expectedMethods))
			}

			for index, route := range program.Routes {
				for _, routeError := range route.Errors {
					t.Errorf("route %s: unexpected error: %v", route.Route.OutputPath, routeError)
				}

				if got := handlerMethods(route); got != test.expectedMethods[index] {
					t.Errorf("route %s: handlers %q, want %q", route.Route.OutputPath, got, test.expectedMethods[index])
				}
			}
		})
	}
}
