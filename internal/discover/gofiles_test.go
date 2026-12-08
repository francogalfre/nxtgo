package discover

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRoutesRouteFileBuildConstraints(t *testing.T) {
	cases := []struct {
		name       string
		source     string
		wantRoutes int
	}{
		{"no constraint", "package route\n", 1},
		{"matching GOOS", "//go:build " + runtime.GOOS + "\n\npackage route\n", 1},
		{"ignored", "//go:build ignore\n\npackage route\n", 0},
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
			routes, _, err := Routes(app)
			if err != nil {
				t.Fatal(err)
			}
			if len(routes) != testCase.wantRoutes {
				t.Fatalf("got %d routes, want %d", len(routes), testCase.wantRoutes)
			}
		})
	}
}
