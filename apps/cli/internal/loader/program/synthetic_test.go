package program

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader"
)

const validHeader = "package route\n\nimport \"net/http\"\n\n"

// loadTemporaryProject writes route.go under app/api/thing and loads it; goMod "" means no go.mod.
func loadTemporaryProject(t *testing.T, goMod, routeSource string) loader.Route {
	t.Helper()

	root := t.TempDir()
	if goMod != "" {
		writeTemporary(t, filepath.Join(root, "go.mod"), goMod)
	}

	writeTemporary(t, filepath.Join(root, "app", "api", "thing", "route.go"), routeSource)

	discovered, warnings, err := routes.Find(filepath.Join(root, "app"))
	if err != nil {
		t.Fatal(err)
	}

	if len(warnings) != 0 {
		t.Fatalf("unexpected discover warnings: %+v", warnings)
	}

	program, err := Load(context.Background(), filepath.Join(root, "app"), discovered)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	return program.Routes[0]
}

func writeTemporary(tb testing.TB, path, content string) {
	tb.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		tb.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		tb.Fatal(err)
	}
}

func TestHandlerRulesInTemporaryProjects(t *testing.T) {
	tests := []struct {
		name            string
		goMod           string
		source          string
		wantMethods     string
		wantWarning     string
		wantErrorSubstr string
	}{
		{
			name:        "variable handler is ignored with a warning",
			goMod:       "module example.com/tmp\n\ngo 1.24\n",
			source:      validHeader + "var PUT = func(w http.ResponseWriter, r *http.Request) {}\n",
			wantWarning: "Next ignores handlers declared as variables; declare func PUT(w http.ResponseWriter, r *http.Request)",
		},
		{
			name:        "wrong signature warns",
			goMod:       "module example.com/tmp\n\ngo 1.24\n",
			source:      validHeader + "func GET(w http.ResponseWriter) {}\n",
			wantWarning: "GET is not a handler",
		},
		{
			name:            "package main is an error",
			goMod:           "module example.com/tmp\n\ngo 1.24\n",
			source:          "package main\n\nimport \"net/http\"\n\nfunc GET(w http.ResponseWriter, r *http.Request) {}\n",
			wantMethods:     "GET",
			wantErrorSubstr: "cannot be package main",
		},
		{
			name:        "no go.mod with only the standard library loads",
			source:      validHeader + "func POST(w http.ResponseWriter, r *http.Request) { _ = ParamValues(r, \"x\") }\n",
			wantMethods: "POST",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			route := loadTemporaryProject(t, test.goMod, test.source)
			if got := handlerMethods(route); got != test.wantMethods {
				t.Errorf("handlers %q, want %q", got, test.wantMethods)
			}

			assertWarning(t, route, test.wantWarning)
			assertErrors(t, route, test.wantErrorSubstr)
		})
	}
}

func assertWarning(t *testing.T, route loader.Route, want string) {
	t.Helper()

	if want == "" {
		if len(route.Warnings) != 0 {
			t.Errorf("unexpected warnings: %v", route.Warnings)
		}

		return
	}

	for _, warning := range route.Warnings {
		if strings.Contains(warning.Message, want) {
			return
		}
	}

	t.Errorf("no warning containing %q in %v", want, route.Warnings)
}

func assertErrors(t *testing.T, route loader.Route, want string) {
	t.Helper()

	if want == "" {
		if len(route.Errors) != 0 {
			t.Errorf("unexpected errors: %v", route.Errors)
		}

		return
	}

	for _, routeError := range route.Errors {
		if strings.Contains(routeError.Error(), want) {
			return
		}
	}

	t.Errorf("no error containing %q in %v", want, route.Errors)
}
