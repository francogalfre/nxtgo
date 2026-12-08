package parse

import (
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeSource(t *testing.T, name, source string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestFilesCollectsOneErrorPerBrokenFile(t *testing.T) {
	good := writeSource(t, "good.go", "package route\n")
	bad := writeSource(t, "bad.go", "package route\n\nfunc {\n")

	files, parseErrors := Files(token.NewFileSet(), []string{good, bad})

	if len(files) != 1 || len(parseErrors) != 1 {
		t.Fatalf("got %d files and %d errors, want 1 and 1", len(files), len(parseErrors))
	}
}

func TestImportPathsAreSortedUniqueAndSkipPseudoPackages(t *testing.T) {
	source := "package route\n\nimport (\n\t\"net/http\"\n\t\"C\"\n\t\"unsafe\"\n\t\"encoding/json\"\n\t_ \"net/http\"\n)\n"
	files, parseErrors := Files(token.NewFileSet(), []string{writeSource(t, "route.go", source)})

	if len(parseErrors) != 0 {
		t.Fatal(parseErrors)
	}

	want := []string{"encoding/json", "net/http"}
	if got := ImportPaths(files); !reflect.DeepEqual(got, want) {
		t.Errorf("ImportPaths = %v, want %v", got, want)
	}
}
