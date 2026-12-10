package program

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/loader"
)

const tmpModule = "module example.com/tmp\n\ngo 1.24\n"

// loadProjectFiles writes files (paths relative to the project root) and loads the single route at app/api/thing.
func loadProjectFiles(t *testing.T, files map[string]string) loader.Route {
	t.Helper()

	root := t.TempDir()
	for name, content := range files {
		writeTemporary(t, filepath.Join(root, name), content)
	}

	discovered, _, err := routes.Find(filepath.Join(root, "app"))
	if err != nil {
		t.Fatal(err)
	}

	program, err := Load(context.Background(), filepath.Join(root, "app"), discovered)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	return program.Routes[0]
}

func TestLocalAndTransitivePackageErrors(t *testing.T) {
	route := validHeader + "import _ \"example.com/tmp/a\"\n\nfunc GET(w http.ResponseWriter, r *http.Request) {}\n"

	tests := []struct {
		name      string
		files     map[string]string
		wantError string
	}{
		{
			name: "unused import in a local helper is an error",
			files: map[string]string{
				"helper/helper.go": "package helper\n\nimport \"os\"\n\nfunc Name() string { return \"x\" }\n",
			},
			wantError: "package example.com/tmp/helper",
		},
		{
			name: "type error two local levels deep is an error",
			files: map[string]string{
				"a/a.go": "package a\n\nimport _ \"example.com/tmp/b\"\n",
				"b/b.go": "package b\n\nvar Broken int = \"text\"\n",
			},
			wantError: "package example.com/tmp/b",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := route
			if _, isHelper := test.files["helper/helper.go"]; isHelper {
				source = validHeader + "import \"example.com/tmp/helper\"\n\n" +
					"func GET(w http.ResponseWriter, r *http.Request) { _ = helper.Name() }\n"
			}

			test.files["go.mod"] = tmpModule
			test.files["app/api/thing/route.go"] = source
			assertErrors(t, loadProjectFiles(t, test.files), test.wantError)
		})
	}
}

func TestValidLocalChainHasNoErrors(t *testing.T) {
	route := loadProjectFiles(t, map[string]string{
		"go.mod": tmpModule,
		"a/a.go": "package a\n\nimport \"example.com/tmp/b\"\n\nfunc Name() string { return b.Name() }\n",
		"b/b.go": "package b\n\nfunc Name() string { return \"x\" }\n",
		"app/api/thing/route.go": validHeader + "import \"example.com/tmp/a\"\n\n" +
			"func GET(w http.ResponseWriter, r *http.Request) { _ = a.Name() }\n",
	})
	assertErrors(t, route, "")
}

func TestUserParamValuesIsAnError(t *testing.T) {
	declarations := map[string]string{
		"func":  "func ParamValues(r *http.Request, name string) []string { return nil }\n",
		"var":   "var ParamValues = 1\n",
		"const": "const ParamValues = 1\n",
		"type":  "type ParamValues struct{}\n",
	}
	for kind, declaration := range declarations {
		t.Run(kind, func(t *testing.T) {
			route := loadTemporaryProject(t, tmpModule, validHeader+declaration)
			assertErrors(t, route, "Next injects its own ParamValues")
		})
	}
}

func TestAliasedResponseWriterIsAHandler(t *testing.T) {
	source := validHeader + "type W = http.ResponseWriter\ntype R = http.Request\ntype P = *http.Request\n\n" +
		"func GET(w W, r *R) {}\nfunc POST(w W, r P) {}\n"

	route := loadTemporaryProject(t, tmpModule, source)
	if got := handlerMethods(route); got != "GET POST" {
		t.Errorf("handlers %q, want GET POST", got)
	}

	assertWarning(t, route, "")
	assertErrors(t, route, "")
}
