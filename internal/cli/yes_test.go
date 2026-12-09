package cli

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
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

func TestRunYesSavesConfigAndGenerates(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	var standardOutput, standardError bytes.Buffer

	if code := Run([]string{"--yes", "--no-zod"}, &standardOutput, &standardError, "1.2.3"); code != exitSuccess {
		t.Fatalf("exit code = %d, stderr = %s", code, standardError.String())
	}

	manifest, err := os.ReadFile("package.json")
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"\"nxtgo\": {", "\"in\": \"app\"", "\"predev\": \"nxtgo --yes\"", "\"dev\": \"next dev --turbopack\""} {
		if !strings.Contains(string(manifest), want) {
			t.Errorf("package.json misses %s:\n%s", want, manifest)
		}
	}

	if _, err := os.Stat(filepath.Join("types", "go", "api", "notes", "route.ts")); err != nil {
		t.Errorf("types were not generated: %v", err)
	}

	if !strings.HasPrefix(standardOutput.String(), "nxtgo  ") || strings.Contains(standardOutput.String(), "\x1b") {
		t.Errorf("unexpected plain output:\n%s", standardOutput.String())
	}
}
