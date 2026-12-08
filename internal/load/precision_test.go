package load

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discover"
)

const tmpModule = "module example.com/tmp\n\ngo 1.24\n"

// loadProjectFiles writes files (paths relative to the project root) and loads the single route at app/api/thing.
func loadProjectFiles(t *testing.T, files map[string]string) Route {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		writeTemporary(t, filepath.Join(root, name), content)
	}
	routes, _, err := discover.Routes(filepath.Join(root, "app"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := Load(context.Background(), filepath.Join(root, "app"), routes)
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

func TestStrippedBodyArtifactsMatchExactly(t *testing.T) {
	tests := map[string]bool{
		"declared and not used: x":                  true,
		`"os" imported and not used`:                true,
		`"os" imported as o and not used`:           true,
		"missing function body":                     true,
		"generic function is missing function body": true,
		"func init must have a body":                true,
		"x declared and not used":                   false,
		"undefined: y":                              false,
	}
	for message, want := range tests {
		if got := isStrippedBodyArtifact(message); got != want {
			t.Errorf("isStrippedBodyArtifact(%q) = %v, want %v", message, got, want)
		}
	}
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

func TestReadModulePathForms(t *testing.T) {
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
			path := filepath.Join(t.TempDir(), "go.mod")
			writeTemporary(t, path, test.content)
			got, err := readModulePath(path)
			if (err != nil) != test.wantErr || got != test.want {
				t.Errorf("got %q, %v; want %q, error %v", got, err, test.want, test.wantErr)
			}
		})
	}
}
