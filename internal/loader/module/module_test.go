package module

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGoMod(t *testing.T, directory, content string) string {
	t.Helper()

	if err := os.MkdirAll(directory, 0o750); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(directory, "go.mod")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}

func TestReadPathForms(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
		wantErr bool
	}{
		{"plain", "module example.com/a\n", "example.com/a", false},
		{"BOM", "\ufeffmodule example.com/b\n", "example.com/b", false},
		{"double quotes", "module \"example.com/c\"\n", "example.com/c", false},
		{"backticks", "module `example.com/d`\n", "example.com/d", false},
		{"block", "module (\n\t// note\n\texample.com/e\n)\n", "example.com/e", false},
		{"block quoted", "module (\n\t\"example.com/f\"\n)\n", "example.com/f", false},
		{"bad quote", "module \"example.com/g\n", "", true},
		{"missing", "go 1.24\n", "", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeGoMod(t, t.TempDir(), test.content)

			got, err := readPath(path)
			if (err != nil) != test.wantErr || got != test.want {
				t.Errorf("got %q, %v; want %q, error %v", got, err, test.want, test.wantErr)
			}
		})
	}
}

func TestFindWalksUpToTheClosestGoMod(t *testing.T) {
	root := t.TempDir()
	writeGoMod(t, root, "module example.com/root\n")

	nested := filepath.Join(root, "app", "api")
	if err := os.MkdirAll(nested, 0o750); err != nil {
		t.Fatal(err)
	}

	gotRoot, gotPath, err := Find(nested)
	if err != nil {
		t.Fatal(err)
	}

	if gotRoot != root || gotPath != "example.com/root" {
		t.Errorf("got %q and %q, want %q and example.com/root", gotRoot, gotPath, root)
	}
}
