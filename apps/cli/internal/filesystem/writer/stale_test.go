package writer

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPruneRemovesOnlyStaleGeneratedFilesAndEmptyFolders(t *testing.T) {
	directory := t.TempDir()
	header := generatedHeader + "\n"

	writeFile(t, filepath.Join(directory, "keep.ts"), header+"a\n")
	writeFile(t, filepath.Join(directory, "old", "deep", "route.ts"), header+"b\n")
	writeFile(t, filepath.Join(directory, "mixed", "route.ts"), header+"c\n")
	writeFile(t, filepath.Join(directory, "mixed", "notes.md"), "mine\n")
	writeFile(t, filepath.Join(directory, "handwritten.ts"), "export const x = 1\n")

	removed, err := Prune(directory, map[string][]byte{"keep.ts": nil})
	if err != nil || removed != 2 {
		t.Fatalf("Prune = %d, %v; want 2, nil", removed, err)
	}

	for _, gone := range []string{"old", filepath.Join("mixed", "route.ts")} {
		if _, err := os.Stat(filepath.Join(directory, gone)); !os.IsNotExist(err) {
			t.Errorf("%s still exists", gone)
		}
	}

	for _, kept := range []string{"keep.ts", "handwritten.ts", filepath.Join("mixed", "notes.md")} {
		if _, err := os.Stat(filepath.Join(directory, kept)); err != nil {
			t.Errorf("%s was removed: %v", kept, err)
		}
	}
}

func TestPruneOnMissingFolderIsANoop(t *testing.T) {
	removed, err := Prune(filepath.Join(t.TempDir(), "absent"), nil)
	if err != nil || removed != 0 {
		t.Errorf("Prune = %d, %v; want 0, nil", removed, err)
	}
}

func TestPruneLeavesOtherPackagesAlone(t *testing.T) {
	directory := t.TempDir()
	header := generatedHeader + "\n"
	foreign := []string{
		filepath.Join("other", "types", "go", "api.ts"),
		filepath.Join("node_modules", "dependency", "api.ts"),
	}

	writeFile(t, filepath.Join(directory, "package.json"), "{}\n")
	writeFile(t, filepath.Join(directory, "other", "package.json"), "{}\n")
	writeFile(t, filepath.Join(directory, "old.ts"), header)

	for _, path := range foreign {
		writeFile(t, filepath.Join(directory, path), header)
	}

	removed, err := Prune(directory, nil)
	if err != nil || removed != 1 {
		t.Fatalf("Prune = %d, %v; want 1, nil", removed, err)
	}

	for _, kept := range foreign {
		if _, err := os.Stat(filepath.Join(directory, kept)); err != nil {
			t.Errorf("%s was removed: %v", kept, err)
		}
	}
}
