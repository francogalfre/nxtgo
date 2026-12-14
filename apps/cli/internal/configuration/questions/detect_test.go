package questions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/configuration"
)

func project(t *testing.T, folder, manifest string) string {
	t.Helper()

	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(folder)), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(root, "package.json"), []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}

	return root
}

func TestDetect(t *testing.T) {
	tests := []struct {
		name     string
		folder   string
		manifest string
		want     configuration.Config
	}{
		{"app folder without zod", "app", `{}`, configuration.Config{In: "app", Out: "types/go", Scope: configuration.ScopeRoutes, Scripts: true}},
		{"src app folder with zod", "src/app", `{"dependencies":{"zod":"4"}}`, configuration.Config{In: "src/app", Out: "src/types/go", Zod: true, Scope: configuration.ScopeRoutes, Scripts: true}},
		{"zod in devDependencies", "app", `{"devDependencies":{"zod":"4"}}`, configuration.Config{In: "app", Out: "types/go", Zod: true, Scope: configuration.ScopeRoutes, Scripts: true}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Detect(project(t, test.folder, test.manifest)); got != test.want {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}
