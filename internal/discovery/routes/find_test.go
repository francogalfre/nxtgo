package routes

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery"
)

func testdataCase(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "..", "testdata", "go", name, "app")
}

func writeFile(t *testing.T, path string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte("package route\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func tempApp(t *testing.T) string {
	t.Helper()

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	return filepath.Join(root, "app")
}

func baseNames(paths []string) []string {
	names := make([]string, 0, len(paths))
	for _, path := range paths {
		names = append(names, filepath.Base(path))
	}

	return names
}

type expectedRoute struct {
	outputPath string
	params     []discovery.Param
	goFiles    []string
}

func TestRoutesOverCorpus(t *testing.T) {
	route := []string{"route.go"}

	cases := []struct {
		name     string
		expected []expectedRoute
	}{
		{"anonymous", []expectedRoute{{"api/login", nil, route}}},
		{"direct", []expectedRoute{{"api/notes", nil, route}}},
		{"unmarshal", []expectedRoute{{"api/contacts", nil, route}}},
		{"maps", []expectedRoute{{"api/issues", nil, route}}},
		{"marshalers", []expectedRoute{{"api/events", nil, route}}},
		{"statuses", []expectedRoute{{"api/orders", nil, route}}},
		{"unresolvable", []expectedRoute{{"api/report", nil, route}}},
		{"helpers", []expectedRoute{{"api/projects", nil, []string{"respond.go", "route.go"}}}},
		{"generics", []expectedRoute{{"api/tasks", nil, []string{"route.go", "transport.go"}}}},
		{"locations", []expectedRoute{{"api/notes", nil, []string{"route.go", "types.go"}}}},
		{"nonjson", []expectedRoute{
			{"api/health", nil, route},
			{"api/invoice", nil, route},
			{"api/legacy", nil, route},
		}},
		{"dynamic", []expectedRoute{
			{"api/audit/[...path]", []discovery.Param{{Name: "path", Kind: discovery.ParamCatchAll}}, route},
			{"api/users/[id]", []discovery.Param{{Name: "id", Kind: discovery.ParamSingle}}, route},
			{"docs/[[...slug]]", []discovery.Param{{Name: "slug", Kind: discovery.ParamOptionalCatchAll}}, route},
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			routes, _, err := Find(testdataCase(t, testCase.name))
			if err != nil {
				t.Fatal(err)
			}

			if len(routes) != len(testCase.expected) {
				t.Fatalf("got %d routes, want %d: %+v", len(routes), len(testCase.expected), routes)
			}

			for index, want := range testCase.expected {
				got := routes[index]
				if got.OutputPath != want.outputPath {
					t.Errorf("OutputPath = %q, want %q", got.OutputPath, want.outputPath)
				}

				if !reflect.DeepEqual(got.Params, want.params) {
					t.Errorf("Params = %v, want %v", got.Params, want.params)
				}

				if names := baseNames(got.GoFiles); !reflect.DeepEqual(names, want.goFiles) {
					t.Errorf("GoFiles = %v, want %v", names, want.goFiles)
				}

				if !filepath.IsAbs(got.Directory) {
					t.Errorf("Directory %q is not absolute", got.Directory)
				}
			}
		})
	}
}

func TestRoutesSkipsIgnoredFolders(t *testing.T) {
	app := filepath.Join(t.TempDir(), "app")
	for _, folder := range []string{"_private/deep", "node_modules/pkg", ".hidden", "(group)/ok"} {
		writeFile(t, filepath.Join(app, folder, "route.go"))
	}

	routes, _, err := Find(app)
	if err != nil {
		t.Fatal(err)
	}

	if len(routes) != 1 || routes[0].OutputPath != "ok" {
		t.Fatalf("got %+v, want only ok", routes)
	}
}

func TestRoutesRejectTheSharedFolder(t *testing.T) {
	app := tempApp(t)
	writeFile(t, filepath.Join(app, "shared", "route.go"))

	if _, _, err := Find(app); err == nil || !strings.Contains(err.Error(), "shared/") {
		t.Fatalf("err = %v, want a complaint about the shared/ folder", err)
	}

	nested := tempApp(t)
	writeFile(t, filepath.Join(nested, "api", "shared", "route.go"))

	if _, _, err := Find(nested); err != nil {
		t.Errorf("a nested shared folder is fine, got %v", err)
	}
}
