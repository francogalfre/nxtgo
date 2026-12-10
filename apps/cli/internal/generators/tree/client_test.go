package tree

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestClientRunsInNode runs client/runtime.mjs, which calls the generated client with a stubbed fetch.
func TestClientRunsInNode(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed, skipping the client run")
	}

	directory := t.TempDir()

	probe, err := command(directory, node, "-p", "Boolean(process.features.typescript)").Output()
	if err != nil || strings.TrimSpace(string(probe)) != "true" {
		t.Skip("this node cannot run TypeScript files, skipping the client run")
	}

	writeFiles(t, directory, ".", generateCaseWith(t, "client", 0).Files)
	copyFromCorpus(t, filepath.Join("client", "runtime.mjs"), filepath.Join(directory, "runtime.mjs"))

	if err := os.WriteFile(filepath.Join(directory, "package.json"), []byte(`{"type":"module"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	run(t, directory, node, "runtime.mjs")
}
