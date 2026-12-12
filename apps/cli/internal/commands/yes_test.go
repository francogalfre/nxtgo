package commands

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal/field"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/configuration/questions"
	"github.com/francogalfre/nxtgo/internal/terminal"
)

func copyExampleApp(t *testing.T, destination string) {
	t.Helper()

	copyTree(t, filepath.Join("..", "..", "testdata", "next"), destination)
}

func copyTree(t *testing.T, source, destination string) {
	t.Helper()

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

	if code := Run([]string{"--yes"}, &standardOutput, &standardError, "1.2.3"); code != exitSuccess {
		t.Fatalf("exit code = %d, stderr = %s", code, standardError.String())
	}

	after, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(before, after) {
		t.Errorf("package.json changed:\n%s", after)
	}

	if _, err := os.Stat(filepath.Join("types", "go", "api.ts")); err != nil {
		t.Errorf("types were not generated: %v", err)
	}

	output := standardOutput.String()
	if strings.Contains(output, "\x1b") {
		t.Errorf("plain output has escape codes:\n%s", output)
	}

	for _, want := range []string{
		"  ✓ Found 3 routes in app\n", "  ✓ Type-checked 3 route packages\n", "  ✓ Analyzed 5 handlers\n",
		"  ✓ Wrote 1 file to types/go\n\n  Routes  3\n  Types   ", "  Output  types/go\n  Zod     no\n  Time    ",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output misses %q:\n%s", want, output)
		}
	}
}

func interactiveEnvironment(ask func(configuration.Config) (configuration.Config, error)) environment {
	var standardOutput bytes.Buffer

	return environment{standardOutput: &standardOutput, theme: terminal.Plain, interactive: true, version: "1.2.3", ask: ask}
}

func TestSettleReturnsWizardAnswersWithoutSaving(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	answers := configuration.Config{In: "app", Out: "generated", Scope: configuration.ScopeRoutes, Scripts: true}
	env := interactiveEnvironment(func(configuration.Config) (configuration.Config, error) { return answers, nil })

	got, asked, err := settle(configuration.Overrides{}, env)
	if err != nil || got != answers || !asked {
		t.Fatalf("settle = %+v, asked %v, %v", got, asked, err)
	}

	manifest, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	if strings.Contains(string(manifest), "\"nxtgo\"") {
		t.Errorf("settle saved the wizard answers before the run:\n%s", manifest)
	}
}

func TestFailedWizardRunDoesNotSaveAnswers(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	original, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.RemoveAll(filepath.Join(project, "app")); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(filepath.Join(project, "app"), 0o750); err != nil {
		t.Fatal(err)
	}

	answers := configuration.Config{In: "app", Out: "generated", Scope: configuration.ScopeRoutes, Scripts: true}
	env := interactiveEnvironment(func(configuration.Config) (configuration.Config, error) { return answers, nil })
	env.mode = modeGenerate

	if err := execute(context.Background(), configuration.Overrides{}, env); err == nil {
		t.Fatal("a project without routes must fail")
	}

	manifest, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(manifest, original) {
		t.Errorf("failed wizard run changed package.json:\n%s", manifest)
	}
}

func TestRunWizardAbortWritesNothing(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	before, _ := os.ReadFile("package.json")
	env := interactiveEnvironment(func(configuration.Config) (configuration.Config, error) {
		return configuration.Config{}, field.ErrAborted
	})

	err := execute(context.Background(), configuration.Overrides{}, env)
	if !questions.Aborted(err) {
		t.Fatalf("err = %v, want an abort", err)
	}

	after, _ := os.ReadFile("package.json")
	if !bytes.Equal(before, after) {
		t.Errorf("package.json changed after abort:\n%s", after)
	}
}

func TestRunYesWithZodWritesSchemas(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	var standardOutput, standardError bytes.Buffer

	if code := Run([]string{"--yes", "--zod"}, &standardOutput, &standardError, "1.2.3"); code != exitSuccess {
		t.Fatalf("exit code = %d, stderr = %s", code, standardError.String())
	}

	schema, err := os.ReadFile(filepath.Join("types", "go", "api.zod.ts"))
	if err != nil {
		t.Fatalf("schemas were not generated: %v", err)
	}

	if !strings.HasPrefix(string(schema), "// Code generated by nxtgo. DO NOT EDIT.\n\nimport { z } from \"zod\";\n") {
		t.Errorf("unexpected schema file:\n%s", schema)
	}

	if !strings.Contains(standardOutput.String(), "  Zod     yes\n") {
		t.Errorf("summary misses the Zod row:\n%s", standardOutput.String())
	}
}

func writeProjectFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
