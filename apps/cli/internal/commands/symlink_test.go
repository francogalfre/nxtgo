package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const unknownImportRoute = `package route

import (
	"net/http"

	"example.com/nothere/missing"
)

func GET(w http.ResponseWriter, r *http.Request) { missing.Touch() }
`

const typeErrorRoute = `package route

import "net/http"

func GET(w http.ResponseWriter, r *http.Request) { var broken int = "text"; _ = broken }
`

const untypedWriteRoute = `package route

import "net/http"

func GET(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) }
`

// symlinkedProject opens a project through a symlink, the way a shell does, and returns the real folder.
func symlinkedProject(t *testing.T) string {
	t.Helper()

	target, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks are not available: %v", err)
	}

	t.Chdir(link)
	t.Setenv("PWD", link)

	writeProjectFile(t, "go.mod", "module example.com/linked\n\ngo 1.24\n")
	writeProjectFile(t, "package.json", "{\"name\":\"linked\"}\n")

	return target
}

func assertRelative(t *testing.T, output, target string) {
	t.Helper()

	link, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}

	for _, root := range []string{target, link, "../"} {
		if strings.Contains(output, root) {
			t.Errorf("output holds a path outside the project, %s:\n%s", root, output)
		}
	}
}

func TestSkippedRouteWarningIsRelativeThroughASymlink(t *testing.T) {
	target := symlinkedProject(t)

	writeProjectFile(t, filepath.Join("app", "api", "good", "route.go"), untypedWriteRoute)
	writeProjectFile(t, filepath.Join("app", "api", "typed", "route.go"), typeErrorRoute)

	var standardOutput, standardError bytes.Buffer

	if code := Run([]string{"--yes"}, &standardOutput, &standardError, "1.2.3"); code != exitSuccess {
		t.Fatalf("exit code = %d, stderr = %s", code, standardError.String())
	}

	if !strings.Contains(standardOutput.String(), "route skipped") {
		t.Fatalf("no skipped route warning:\n%s", standardOutput.String())
	}

	assertRelative(t, standardOutput.String(), target)
}

func TestNoRouteLoadsErrorIsRelative(t *testing.T) {
	target := symlinkedProject(t)

	writeProjectFile(t, filepath.Join("app", "api", "typed", "route.go"), typeErrorRoute)
	writeProjectFile(t, filepath.Join("app", "api", "missing", "route.go"), unknownImportRoute)

	var standardOutput, standardError bytes.Buffer

	if code := Run([]string{"--yes"}, &standardOutput, &standardError, "1.2.3"); code != exitFailure {
		t.Fatalf("exit code = %d, stderr = %s", code, standardError.String())
	}

	assertRelative(t, standardError.String(), target)
}
