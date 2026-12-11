//go:build unix

package writer

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestWriteUsesReadablePermissionsAndReplacesAtomically(t *testing.T) {
	previous := syscall.Umask(0)
	defer syscall.Umask(previous)

	directory := t.TempDir()
	target := filepath.Join(directory, "api", "route.ts")

	if _, err := Write(directory, map[string][]byte{"api/route.ts": []byte(generatedHeader + "\na\n")}); err != nil {
		t.Fatal(err)
	}

	before, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := Write(directory, map[string][]byte{"api/route.ts": []byte(generatedHeader + "\nb\n")}); err != nil {
		t.Fatal(err)
	}

	after, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}

	folder, err := os.Stat(filepath.Dir(target))
	if err != nil {
		t.Fatal(err)
	}

	if folder.Mode().Perm() != 0o755 || after.Mode().Perm() != 0o644 {
		t.Errorf("modes = %v folder, %v file; want 0755 and 0644", folder.Mode().Perm(), after.Mode().Perm())
	}

	if os.SameFile(before, after) {
		t.Error("the file was rewritten in place instead of replaced")
	}

	entries, err := os.ReadDir(filepath.Dir(target))
	if err != nil || len(entries) != 1 {
		t.Errorf("folder holds %d entries (%v), want only route.ts", len(entries), err)
	}
}
