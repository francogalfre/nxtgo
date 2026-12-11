package writer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteSkipsUnchangedFiles(t *testing.T) {
	directory := t.TempDir()
	files := map[string][]byte{"api/route.ts": []byte(generatedHeader + "\na\n"), "shared/models.ts": []byte(generatedHeader + "\nb\n")}

	changed, err := Write(directory, files)
	if err != nil || changed != 2 {
		t.Fatalf("first write = %d, %v; want 2, nil", changed, err)
	}

	target := filepath.Join(directory, "api", "route.ts")
	past := time.Now().Add(-time.Hour)

	if err := os.Chtimes(target, past, past); err != nil {
		t.Fatal(err)
	}

	files["shared/models.ts"] = []byte(generatedHeader + "\nc\n")

	changed, err = Write(directory, files)
	if err != nil || changed != 1 {
		t.Fatalf("second write = %d, %v; want 1, nil", changed, err)
	}

	info, err := os.Stat(target)
	if err != nil || !info.ModTime().Equal(past) {
		t.Errorf("unchanged file was rewritten: %v, %v", info, err)
	}
}
