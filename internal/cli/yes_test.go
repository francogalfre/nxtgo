package cli

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/ui/field"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/wizard/ask"
)

func copyExampleApp(t *testing.T, destination string) {
	t.Helper()

	source := filepath.Join("..", "..", "testdata", "next")

	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		relative, _ := filepath.Rel(source, path)

		if entry.IsDir() && (entry.Name() == "node_modules" || entry.Name() == ".next") {
			return filepath.SkipDir
		}

		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o750)
		}

		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}

		return os.WriteFile(target, content, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRunYesNeverWritesPackageJSON(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	before, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	var standardOutput, standardError bytes.Buffer

	if code := Run([]string{"--yes", "--no-zod"}, &standardOutput, &standardError, "1.2.3"); code != exitSuccess {
		t.Fatalf("exit code = %d, stderr = %s", code, standardError.String())
	}

	after, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Errorf("package.json changed:\n%s", after)
	}

	if _, err := os.Stat(filepath.Join("types", "go", "api", "notes", "route.ts")); err != nil {
		t.Errorf("types were not generated: %v", err)
	}

	if !strings.HasPrefix(standardOutput.String(), "nxtgo  ") || strings.Contains(standardOutput.String(), "\x1b") {
		t.Errorf("unexpected plain output:\n%s", standardOutput.String())
	}
}

func interactiveEnvironment(ask func(config.Config) (config.Config, error)) environment {
	var standardOutput bytes.Buffer

	return environment{standardOutput: &standardOutput, theme: ui.Plain, interactive: true, version: "1.2.3", ask: ask}
}

func TestSettleSavesWizardAnswersAndScripts(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	answers := config.Config{In: "app", Out: "generated", Scope: config.ScopeRoutes, Scripts: true}
	env := interactiveEnvironment(func(config.Config) (config.Config, error) { return answers, nil })

	got, err := settle(config.Overrides{}, env)
	if err != nil || got != answers {
		t.Fatalf("settle = %+v, %v", got, err)
	}

	manifest, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"\"nxtgo\": {", "\"out\": \"generated\"", "\"predev\": \"nxtgo --yes\""} {
		if !strings.Contains(string(manifest), want) {
			t.Errorf("package.json misses %s:\n%s", want, manifest)
		}
	}
}

func TestRunWizardAbortWritesNothing(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	before, _ := os.ReadFile("package.json")
	env := interactiveEnvironment(func(config.Config) (config.Config, error) { return config.Config{}, field.ErrAborted })

	err := execute(context.Background(), config.Overrides{}, env)
	if !ask.Aborted(err) {
		t.Fatalf("err = %v, want an abort", err)
	}

	after, _ := os.ReadFile("package.json")
	if !bytes.Equal(before, after) {
		t.Errorf("package.json changed after abort:\n%s", after)
	}
}
