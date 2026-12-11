package tree

import (
	"context"
	"flag"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/analyzer/routes"
	discover "github.com/francogalfre/nxtgo/internal/discovery/routes"
	"github.com/francogalfre/nxtgo/internal/generators"
	"github.com/francogalfre/nxtgo/internal/generators/zod"
	"github.com/francogalfre/nxtgo/internal/loader/program"
)

var update = flag.Bool("update", false, "rewrite the expected files of the corpus")

const warningsFile = "warnings.txt"

func corpusRoot() string {
	return filepath.Join("..", "..", "..", "testdata", "go")
}

func corpusCases(t *testing.T) []string {
	t.Helper()

	entries, err := os.ReadDir(corpusRoot())
	if err != nil {
		t.Fatal(err)
	}

	var names []string

	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}

	return names
}

func generateCase(t *testing.T, name string) generators.Result {
	t.Helper()

	return generateCaseWith(t, name, caseVersion(name))
}

func generateCaseWith(t *testing.T, name string, version zod.Version) generators.Result {
	t.Helper()

	appDirectory := filepath.Join(corpusRoot(), name, "app")

	found, _, err := discover.Find(appDirectory)
	if err != nil {
		t.Fatal(err)
	}

	loaded, err := program.Load(context.Background(), appDirectory, found)
	if err != nil {
		t.Fatal(err)
	}

	program.SkipBrokenRoutes(loaded)

	var extra []*types.Package

	if _, err := os.Stat(filepath.Join(corpusRoot(), name, "scope-all")); err == nil {
		extra = ModulePackages(loaded)
	}

	return Generate(loaded.FileSet, loaded.ModuleRoot, routes.Analyze(loaded), extra, version)
}

// caseVersion reads the zod marker file: absent means no schemas, empty means Zod 4, "3" means Zod 3.
func caseVersion(name string) zod.Version {
	marker, err := os.ReadFile(filepath.Join(corpusRoot(), name, "zod"))
	if err != nil {
		return 0
	}

	return zod.VersionOf(strings.TrimSpace(string(marker)))
}

func warningLocation(warning generators.Warning) string {
	if warning.Method == "" {
		return warning.File + ": "
	}

	return warning.File + " " + warning.Method + ": "
}

func warningsText(warnings []generators.Warning) string {
	var out strings.Builder

	for _, warning := range warnings {
		out.WriteString(warningLocation(warning) + warning.Message + "\n  " + warning.Hint + "\n")
	}

	return out.String()
}

// expectedTree reads every file under expected/, plus warnings.txt when it exists.
func expectedTree(t *testing.T, name string) map[string]string {
	t.Helper()

	tree := make(map[string]string)
	expected := filepath.Join(corpusRoot(), name, "expected")

	err := filepath.WalkDir(expected, func(current string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}

		content, readErr := os.ReadFile(current)
		relative, _ := filepath.Rel(expected, current)
		tree[filepath.ToSlash(relative)] = string(content)

		return readErr
	})
	if err != nil {
		t.Fatal(err)
	}

	return tree
}

func generatedTree(result generators.Result) map[string]string {
	tree := make(map[string]string)

	for path, source := range result.Files {
		tree[path] = string(source)
	}

	if len(result.Warnings) > 0 {
		tree[warningsFile] = warningsText(result.Warnings)
	}

	return tree
}

func writeExpected(t *testing.T, name string, tree map[string]string) {
	t.Helper()

	if err := os.RemoveAll(filepath.Join(corpusRoot(), name, "expected")); err != nil {
		t.Fatal(err)
	}

	for path, content := range tree {
		target := filepath.Join(corpusRoot(), name, "expected", filepath.FromSlash(path))

		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGoldens(t *testing.T) {
	for _, name := range corpusCases(t) {
		t.Run(name, func(t *testing.T) {
			got := generatedTree(generateCase(t, name))
			if *update {
				writeExpected(t, name, got)
			}

			want := expectedTree(t, name)

			for _, path := range sortedKeys(want) {
				if got[path] != want[path] {
					t.Errorf("%s differs\n--- want\n%s--- got\n%s", path, want[path], got[path])
				}
			}

			for _, path := range sortedKeys(got) {
				if _, expected := want[path]; !expected {
					t.Errorf("unexpected file %s\n%s", path, got[path])
				}
			}
		})
	}
}

func sortedKeys(tree map[string]string) []string {
	keys := make([]string, 0, len(tree))
	for key := range tree {
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}
