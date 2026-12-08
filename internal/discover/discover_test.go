package discover

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func testdataCase(t *testing.T, name string) string {
	t.Helper()
	return filepath.Join("..", "..", "testdata", "go", name, "app")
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

func baseNames(paths []string) []string {
	names := make([]string, 0, len(paths))
	for _, path := range paths {
		names = append(names, filepath.Base(path))
	}
	return names
}

type expectedRoute struct {
	outputPath string
	params     []Param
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
			{"api/audit/[...path]", []Param{{"path", ParamCatchAll}}, route},
			{"api/users/[id]", []Param{{"id", ParamSingle}}, route},
			{"docs/[[...slug]]", []Param{{"slug", ParamOptionalCatchAll}}, route},
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			routes, err := Routes(testdataCase(t, testCase.name))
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

func TestRoutesExcludesGeneratedFiles(t *testing.T) {
	app := filepath.Join(t.TempDir(), "app")
	writeFile(t, filepath.Join(app, "api", "x", "route.go"))
	writeFile(t, filepath.Join(app, "api", "x", "zz_next_route_x.go"))
	writeFile(t, filepath.Join(app, "api", "x", "helper.go"))
	routes, err := Routes(app)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 {
		t.Fatalf("got %d routes, want 1", len(routes))
	}
	if names, want := baseNames(routes[0].GoFiles), []string{"helper.go", "route.go"}; !reflect.DeepEqual(names, want) {
		t.Errorf("GoFiles = %v, want %v", names, want)
	}
}

func TestRoutesSkipsIgnoredFolders(t *testing.T) {
	app := filepath.Join(t.TempDir(), "app")
	for _, folder := range []string{"_private/deep", "node_modules/pkg", ".hidden", "(group)/ok"} {
		writeFile(t, filepath.Join(app, folder, "route.go"))
	}
	routes, err := Routes(app)
	if err != nil {
		t.Fatal(err)
	}
	if len(routes) != 1 || routes[0].OutputPath != "ok" {
		t.Fatalf("got %+v, want only ok", routes)
	}
}

func TestAppDirectory(t *testing.T) {
	cases := []struct {
		name    string
		folders []string
		want    string
		wantErr string
	}{
		{"app", []string{"app"}, "app", ""},
		{"src app", []string{"src/app"}, filepath.Join("src", "app"), ""},
		{"app wins", []string{"app", "src/app"}, "app", ""},
		{"missing", nil, "", "expected app/ or src/app/"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			for _, folder := range testCase.folders {
				if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(folder)), 0o750); err != nil {
					t.Fatal(err)
				}
			}
			got, err := AppDirectory(root)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if want := filepath.Join(root, testCase.want); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
