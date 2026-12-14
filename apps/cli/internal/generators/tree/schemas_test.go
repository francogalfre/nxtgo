package tree

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/generators/zod"
)

// wantParsed is what runtime.cjs must print for each sample of the validated case.
var wantParsed = map[string]string{
	"valid order":                                  "true",
	"empty note is allowed by omitempty":           "true",
	"bad email":                                    "false",
	"null contact with required":                   "false",
	"priority outside oneof":                       "false",
	"no lines":                                     "false",
	"quantity above lte":                           "false",
	"accepted false with required":                 "false",
	"recursive child without name":                 "false",
	"note longer than max":                         "false",
	"update status with a space":                   "true",
	"update status outside oneof":                  "false",
	"params":                                       "true",
	"query":                                        "true",
	"zero values behind pointers with required":    "true",
	"null pointer with required":                   "false",
	"zero behind a pointer with omitempty and min": "false",
	"absent pointer with omitempty and min":        "true",
	"empty string behind a pointer with omitempty and email": "false",
	"empty enum with required":                               "false",
	"empty enum with required and oneof":                     "false",
	"enum outside oneof":                                     "false",
	"empty omitted enum with required":                       "false",
}

func TestSchemasCompileAndValidateWithZod4(t *testing.T) {
	checkSchemas(t, "4", zod.Version4)
}

func TestSchemasCompileAndValidateWithZod3(t *testing.T) {
	checkSchemas(t, "3", zod.Version3)
}

// checkSchemas installs Zod, compiles every generated schema with tsc and runs the samples of the validated case.
func checkSchemas(t *testing.T, major string, version zod.Version) {
	t.Helper()

	npm, npmErr := exec.LookPath("npm")
	node, nodeErr := exec.LookPath("node")

	if npmErr != nil || nodeErr != nil {
		t.Skip("npm and node are needed to check the generated schemas")
	}

	directory := t.TempDir()
	installPackages(t, directory, npm, "zod@"+major, "typescript@5")

	paths := writeCorpus(t, directory, version)

	arguments := []string{
		"--strict", "--outDir", "out", "--target", "es2022", "--module", "commonjs",
		"--moduleResolution", "node10", "--lib", "es2022,dom", "--esModuleInterop",
	}
	run(t, directory, filepath.Join(directory, "node_modules", ".bin", "tsc"), append(arguments, paths...)...)

	copyFromCorpus(t, filepath.Join("validated", "runtime.cjs"), filepath.Join(directory, "runtime.cjs"))

	compareParsed(t, run(t, directory, node, "runtime.cjs"))
}

// writeCorpus writes every case with schemas for version and returns the TypeScript files.
func writeCorpus(t *testing.T, directory string, version zod.Version) []string {
	t.Helper()

	var paths []string

	for _, name := range corpusCases(t) {
		if caseVersion(name) == 0 {
			continue
		}

		result := generateCaseWith(t, name, version)
		paths = append(paths, writeFiles(t, directory, name, result.Files)...)
	}

	return paths
}

func installPackages(t *testing.T, directory, npm string, packages ...string) {
	t.Helper()
	run(t, directory, npm, "init", "-y", "--silent")

	arguments := append([]string{"install", "--no-audit", "--no-fund", "--silent"}, packages...)
	if output, err := command(directory, npm, arguments...).CombinedOutput(); err != nil {
		t.Skipf("cannot install %v, probably offline: %v\n%s", packages, err, output)
	}
}

// copyFromCorpus copies one file of the corpus to target.
func copyFromCorpus(t *testing.T, source, target string) {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(corpusRoot(), source))
	if err != nil {
		t.Fatal(err)
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(target, content, 0o600); err != nil {
		t.Fatal(err)
	}
}

func compareParsed(t *testing.T, output string) {
	t.Helper()

	got := map[string]string{}

	for line := range strings.SplitSeq(strings.TrimSpace(output), "\n") {
		name, parsed, _ := strings.Cut(line, "\t")
		got[name] = parsed
	}

	for name, want := range wantParsed {
		if got[name] != want {
			t.Errorf("sample %q parsed = %q, want %q", name, got[name], want)
		}
	}
}

func command(directory, program string, arguments ...string) *exec.Cmd {
	prepared := exec.Command(program, arguments...)
	prepared.Dir = directory

	return prepared
}

func run(t *testing.T, directory, program string, arguments ...string) string {
	t.Helper()

	output, err := command(directory, program, arguments...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %s failed: %v\n%s", filepath.Base(program), strings.Join(arguments, " "), err, output)
	}

	return string(output)
}
