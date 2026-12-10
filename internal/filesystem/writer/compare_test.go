package writer

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestCompareReportsChangedMissingAndStale(t *testing.T) {
	directory := t.TempDir()
	header := generatedHeader + "\n"

	writeFile(t, filepath.Join(directory, "same.ts"), header+"a\n")
	writeFile(t, filepath.Join(directory, "changed.ts"), header+"old\n")
	writeFile(t, filepath.Join(directory, "stale.ts"), header+"x\n")
	writeFile(t, filepath.Join(directory, "other.ts"), "not generated\n")

	files := map[string][]byte{
		"same.ts":    []byte(header + "a\n"),
		"changed.ts": []byte(header + "new\n"),
		"missing.ts": []byte(header),
	}

	got, err := Compare(directory, files)
	if err != nil {
		t.Fatal(err)
	}

	want := []Difference{{"changed.ts", Changed}, {"missing.ts", Missing}, {"stale.ts", Stale}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Compare = %v, want %v", got, want)
	}
}
