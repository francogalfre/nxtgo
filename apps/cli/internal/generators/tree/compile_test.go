package tree

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/filesystem/writer"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
)

// TestCorpusCompilesWithTypeScript type checks api.ts and api.zod.ts of every case, an app without routes,
// and the calls in client/usage.ts.
func TestCorpusCompilesWithTypeScript(t *testing.T) {
	npm, err := exec.LookPath("npm")
	if err != nil {
		t.Skip("npm is not installed, skipping the TypeScript compile check")
	}

	directory := t.TempDir()
	installPackages(t, directory, npm, "zod@4", "typescript@5")

	var paths []string

	for _, name := range corpusCases(t) {
		result := generateCaseWith(t, name, zod.Version4)
		paths = append(paths, writeFiles(t, directory, name, result.Files)...)
	}

	empty := Generate(nil, "", nil, nil, zod.Version4)
	paths = append(paths, writeFiles(t, directory, "empty", empty.Files)...)

	usage := filepath.Join("client", "usage.ts")
	copyFromCorpus(t, usage, filepath.Join(directory, usage))

	arguments := []string{
		"--noEmit", "--strict", "--target", "es2022", "--module", "esnext",
		"--moduleResolution", "bundler", "--lib", "es2022,dom",
	}
	run(t, directory, filepath.Join(directory, "node_modules", ".bin", "tsc"), append(arguments, append(paths, usage)...)...)
}

// writeFiles writes the files of one case under its folder and returns their paths relative to directory.
func writeFiles(t *testing.T, directory, name string, files map[string][]byte) []string {
	t.Helper()

	if _, err := writer.Write(filepath.Join(directory, name), files); err != nil {
		t.Fatal(err)
	}

	var paths []string

	for path := range files {
		paths = append(paths, filepath.Join(name, filepath.FromSlash(path)))
	}

	return paths
}
