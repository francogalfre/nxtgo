package writer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteAndCompareRefuseToOverwriteAHandwrittenFile(t *testing.T) {
	directory := t.TempDir()
	handwritten := filepath.Join(directory, "api.ts")

	if err := os.WriteFile(handwritten, []byte("export const mine = 1\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	files := map[string][]byte{"api.ts": []byte(generatedHeader + "\n"), "api.zod.ts": []byte(generatedHeader + "\n")}

	_, writeErr := Write(directory, files)
	_, compareErr := Compare(directory, files)

	for _, err := range []error{writeErr, compareErr} {
		if !errors.Is(err, ErrNotGenerated) || !strings.Contains(err.Error(), handwritten) || !strings.Contains(err.Error(), "--out") {
			t.Errorf("error = %v, want ErrNotGenerated naming %s and the fix", err, handwritten)
		}
	}

	content, err := os.ReadFile(handwritten)
	if err != nil || string(content) != "export const mine = 1\n" {
		t.Errorf("handwritten file changed: %q, %v", content, err)
	}

	if _, err := os.Stat(filepath.Join(directory, "api.zod.ts")); !os.IsNotExist(err) {
		t.Errorf("another file was written anyway: %v", err)
	}
}

func TestWriteOverwritesAGeneratedFileWithWindowsLineEndings(t *testing.T) {
	directory := t.TempDir()
	target := filepath.Join(directory, "api.ts")

	if err := os.WriteFile(target, []byte(generatedHeader+"\r\nold\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	changed, err := Write(directory, map[string][]byte{"api.ts": []byte(generatedHeader + "\nnew\n")})
	if err != nil || changed != 1 {
		t.Fatalf("write = %d, %v; want 1, nil", changed, err)
	}
}
