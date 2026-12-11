package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/packagejson"
)

func runInProject(t *testing.T, arguments ...string) []byte {
	t.Helper()

	var standardOutput, standardError bytes.Buffer

	if code := Run(arguments, &standardOutput, &standardError, "1.2.3"); code != exitSuccess {
		t.Fatalf("Run(%v) exit code = %d, stderr = %s", arguments, code, standardError.String())
	}

	document, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	return document
}

func TestRunYesZodIsSavedForLaterRuns(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	afterZod := runInProject(t, "--yes", "--zod")

	saved, found, err := packagejson.Read(".")
	if err != nil || !found || !saved.Zod {
		t.Fatalf("saved = %+v, found = %v, err = %v; want zod saved", saved, found, err)
	}

	zodFile := filepath.Join("types", "go", "api.zod.ts")
	if _, err := os.Stat(zodFile); err != nil {
		t.Fatalf("--zod did not write %s: %v", zodFile, err)
	}

	afterPlain := runInProject(t, "--yes")

	if !bytes.Equal(afterZod, afterPlain) {
		t.Errorf("plain run changed package.json:\n%s", afterPlain)
	}

	if _, err := os.Stat(zodFile); err != nil {
		t.Errorf("plain run after --zod removed %s: %v", zodFile, err)
	}
}

func TestRunYesNoZodIsSavedForLaterRuns(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	runInProject(t, "--yes", "--no-zod")

	saved, found, err := packagejson.Read(".")
	if err != nil || !found || saved.Zod {
		t.Fatalf("saved = %+v, found = %v, err = %v; want zod off saved", saved, found, err)
	}
}

func TestRunYesAllIsSavedForLaterRuns(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	runInProject(t, "--yes", "--all")

	saved, found, err := packagejson.Read(".")
	if err != nil || !found || saved.Scope != configuration.ScopeAll {
		t.Fatalf("saved = %+v, found = %v, err = %v; want scope all saved", saved, found, err)
	}
}

func TestRunCheckNeverWritesPackageJSON(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	before, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	var standardOutput, standardError bytes.Buffer

	Run([]string{"--check", "--zod", "--all"}, &standardOutput, &standardError, "1.2.3")

	after, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Errorf("--check changed package.json:\n%s", after)
	}
}
