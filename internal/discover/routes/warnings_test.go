package routes

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRoutesRejectsDuplicateOutputPaths(t *testing.T) {
	cases := []struct {
		name    string
		folders []string
		wantOK  bool
	}{
		{"two groups", []string{"(a)/x", "(b)/x"}, false},
		{"group and plain", []string{"(a)/x", "x"}, false},
		{"different paths", []string{"(a)/x", "(b)/y"}, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			app := filepath.Join(t.TempDir(), "app")
			for _, folder := range testCase.folders {
				writeFile(t, filepath.Join(app, filepath.FromSlash(folder), "route.go"))
			}

			_, _, err := Find(app)
			if testCase.wantOK {
				if err != nil {
					t.Fatal(err)
				}

				return
			}

			if err == nil {
				t.Fatal("want duplicate error")
			}

			for _, folder := range testCase.folders {
				if !strings.Contains(err.Error(), filepath.Join(app, filepath.FromSlash(folder))) {
					t.Errorf("err = %v, want it to name %s", err, folder)
				}
			}
		})
	}
}

func TestRoutesWarnsOnExcludedRoute(t *testing.T) {
	cases := []struct {
		name         string
		source       string
		wantWarnings int
		wantRoutes   int
	}{
		{"never built", "//go:build ignore\n\npackage route\n", 1, 0},
		{"always built", "package route\n", 0, 1},
		{"other os", "//go:build !" + runtime.GOOS + "\n\npackage route\n", 1, 0},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			app := filepath.Join(t.TempDir(), "app")

			folder := filepath.Join(app, "api", "x")
			if err := os.MkdirAll(folder, 0o750); err != nil {
				t.Fatal(err)
			}

			if err := os.WriteFile(filepath.Join(folder, "route.go"), []byte(testCase.source), 0o600); err != nil {
				t.Fatal(err)
			}

			routes, warnings, err := Find(app)
			if err != nil {
				t.Fatal(err)
			}

			if len(routes) != testCase.wantRoutes || len(warnings) != testCase.wantWarnings {
				t.Fatalf("routes = %d, warnings = %+v", len(routes), warnings)
			}

			if testCase.wantWarnings == 1 {
				want := "excluded by its build constraints for " + runtime.GOOS + "/" + runtime.GOARCH
				if warnings[0].Directory != folder || !strings.Contains(warnings[0].Message, want) {
					t.Errorf("warning = %+v, want directory %s and %q", warnings[0], folder, want)
				}
			}
		})
	}
}

func TestRoutesFollowsSymlinkedAppDirectory(t *testing.T) {
	target := filepath.Join(t.TempDir(), "target")
	writeFile(t, filepath.Join(target, "api", "x", "route.go"))

	link := filepath.Join(t.TempDir(), "app")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	routes, _, err := Find(link)
	if err != nil {
		t.Fatal(err)
	}

	if len(routes) != 1 || routes[0].OutputPath != "api/x" {
		t.Fatalf("got %+v, want api/x", routes)
	}
}
