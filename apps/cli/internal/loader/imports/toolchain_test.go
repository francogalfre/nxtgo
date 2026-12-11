package imports

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"
)

func versionNote() packages.Error {
	return packages.Error{
		Pos:  "-",
		Msg:  "This application uses version go1.24 of the source-processing packages but runs version go1.27 of 'go list'.",
		Kind: packages.UnknownError,
	}
}

func TestStandardLibraryErrorsAreIgnored(t *testing.T) {
	standard := &packages.Package{
		PkgPath: "net/http",
		Errors:  []packages.Error{{Pos: "/go/src/net/http/x.go:1:1", Msg: "method must have no type parameters"}, versionNote()},
	}
	vendored := &packages.Package{
		PkgPath: "vendor/golang.org/x/crypto/chacha20poly1305",
		Errors:  []packages.Error{{Pos: "-", Msg: "file requires newer Go version go1.26"}, versionNote()},
	}
	loaded := map[string]*packages.Package{"net/http": standard, "vendor/golang.org/x/crypto/chacha20poly1305": vendored}
	standard.Imports = map[string]*packages.Package{"vendor/golang.org/x/crypto/chacha20poly1305": vendored}

	if problems := Problems([]string{"net/http"}, loaded, "/project"); len(problems) != 0 {
		t.Fatalf("want no problems for standard library errors, got %v", problems)
	}
}

func TestVersionNotesCollapseIntoOneError(t *testing.T) {
	loaded := map[string]*packages.Package{}
	var importPaths []string

	for _, name := range []string{"a", "b", "c"} {
		importPath := "example.com/dep/" + name
		importPaths = append(importPaths, importPath)
		loaded[importPath] = &packages.Package{
			PkgPath: importPath,
			Module:  &packages.Module{Path: "example.com/dep"},
			Errors:  []packages.Error{{Pos: "-", Msg: "undefined: x"}, versionNote()},
		}
	}

	problems := Problems(importPaths, loaded, "/project")

	notes := 0

	for _, problem := range problems {
		if strings.Contains(problem.Error(), "source-processing") {
			notes++
		}
	}

	if notes != 0 {
		t.Errorf("want no raw version notes, got %d", notes)
	}

	if len(problems) != 4 || !errors.Is(problems[3], errToolchainNewerThanBuild) {
		t.Fatalf("want 3 real errors and one toolchain error, got %v", problems)
	}
}

func TestStandardLibraryDetection(t *testing.T) {
	tests := map[string]bool{
		"net/http": true, "encoding/json": true, "vendor/golang.org/x/net/idna": true,
		"example.com/app": false, "github.com/x/y": false,
	}

	for importPath, want := range tests {
		if got := isStandardLibrary(&packages.Package{PkgPath: importPath}); got != want {
			t.Errorf("isStandardLibrary(%q) = %v, want %v", importPath, got, want)
		}
	}
}
