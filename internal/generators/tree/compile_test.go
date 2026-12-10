package tree

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/filesystem/writer"
)

func TestCorpusCompilesWithTypeScript(t *testing.T) {
	npx, err := exec.LookPath("npx")
	if err != nil {
		t.Skip("npx is not installed, skipping the TypeScript compile check")
	}

	directory := t.TempDir()

	var paths []string

	for _, name := range corpusCases(t) {
		result := generateCaseWith(t, name, 0)

		if _, err := writer.Write(filepath.Join(directory, name), result.Files); err != nil {
			t.Fatal(err)
		}

		for path := range result.Files {
			paths = append(paths, filepath.Join(name, filepath.FromSlash(path)))
		}
	}

	arguments := []string{
		"-y", "-p", "typescript@5", "tsc", "--noEmit", "--strict", "--target", "es2022",
		"--module", "esnext", "--moduleResolution", "bundler", "--lib", "es2022,dom",
	}

	command := exec.Command(npx, append(arguments, paths...)...)
	command.Dir = directory

	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("tsc failed: %v\n%s", err, output)
	}
}
