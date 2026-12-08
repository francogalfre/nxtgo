package gofiles

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func writeSource(t *testing.T, directory, name, source string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(directory, name), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestMatchesBuildContext(t *testing.T) {
	cases := []struct {
		name   string
		source string
		want   bool
	}{
		{"no constraint", "package route\n", true},
		{"matching GOOS", "//go:build " + runtime.GOOS + "\n\npackage route\n", true},
		{"ignored", "//go:build ignore\n\npackage route\n", false},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			directory := t.TempDir()
			writeSource(t, directory, "route.go", testCase.source)

			got, err := MatchesBuildContext(directory, "route.go")
			if err != nil {
				t.Fatal(err)
			}

			if got != testCase.want {
				t.Errorf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCompiledSkipsGeneratedTestAndHiddenFiles(t *testing.T) {
	directory := t.TempDir()

	for _, name := range []string{"route.go", "helper.go", "zz_next_route_x.go", "route_test.go", "_ignored.go", ".hidden.go", "notes.txt"} {
		writeSource(t, directory, name, "package route\n")
	}

	files, err := Compiled(directory)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{filepath.Join(directory, "helper.go"), filepath.Join(directory, "route.go")}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("Compiled = %v, want %v", files, want)
	}
}

func TestCompiledSkipsFilesExcludedByBuildConstraints(t *testing.T) {
	directory := t.TempDir()
	writeSource(t, directory, "route.go", "package route\n")
	writeSource(t, directory, "never.go", "//go:build ignore\n\npackage route\n")

	files, err := Compiled(directory)
	if err != nil {
		t.Fatal(err)
	}

	if want := []string{filepath.Join(directory, "route.go")}; !reflect.DeepEqual(files, want) {
		t.Errorf("Compiled = %v, want %v", files, want)
	}
}
