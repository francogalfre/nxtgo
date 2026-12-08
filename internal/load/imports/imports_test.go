package imports

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/packages"
)

func TestStrippedBodyArtifactsMatchExactly(t *testing.T) {
	tests := map[string]bool{
		"declared and not used: x":                  true,
		`"os" imported and not used`:                true,
		`"os" imported as o and not used`:           true,
		"missing function body":                     true,
		"generic function is missing function body": true,
		"func init must have a body":                true,
		"x declared and not used":                   false,
		"undefined: y":                              false,
	}

	for message, want := range tests {
		if got := isStrippedBodyArtifact(message); got != want {
			t.Errorf("isStrippedBodyArtifact(%q) = %v, want %v", message, got, want)
		}
	}
}

func TestIsInsideDirectory(t *testing.T) {
	root := filepath.Join(string(filepath.Separator), "project")

	tests := map[string]bool{
		filepath.Join(root, "app", "route.go"): true,
		filepath.Join(root, "route.go"):        true,
		filepath.Join(root, "..", "other.go"):  false,
		filepath.Join("/usr", "lib", "go.go"):  false,
		filepath.Join(root+"-sibling", "x.go"): false,
	}

	for path, want := range tests {
		if got := isInsideDirectory(root, path); got != want {
			t.Errorf("isInsideDirectory(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestImporterReportsPackagesThatWereNotLoaded(t *testing.T) {
	importer := Importer(map[string]*packages.Package{})

	if _, err := importer.Import("example.com/missing"); err == nil {
		t.Fatal("want an error for a package that was not loaded")
	}
}
