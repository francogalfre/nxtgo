package routes

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppDirectory(t *testing.T) {
	cases := []struct {
		name    string
		folders []string
		want    string
		wantErr string
	}{
		{"app", []string{"app"}, "app", ""},
		{"src app", []string{"src/app"}, filepath.Join("src", "app"), ""},
		{"app wins", []string{"app", "src/app"}, "app", ""},
		{"missing", nil, "", "expected app/ or src/app/"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			for _, folder := range testCase.folders {
				if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(folder)), 0o750); err != nil {
					t.Fatal(err)
				}
			}

			got, err := AppDirectory(root)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, testCase.wantErr)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if want := filepath.Join(root, testCase.want); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}
