package packagejson

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/config"
)

func writeManifest(t *testing.T, content string) string {
	t.Helper()

	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, fileName), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	return directory
}

func readBack(t *testing.T, directory string) string {
	t.Helper()

	content, err := os.ReadFile(filepath.Join(directory, fileName))
	if err != nil {
		t.Fatal(err)
	}

	return string(content)
}

func TestWriteKeepsFormattingForEachIndent(t *testing.T) {
	for name, unit := range map[string]string{"tabs": "\t", "two spaces": "  ", "four spaces": "    "} {
		t.Run(name, func(t *testing.T) {
			original := "{\n" + unit + "\"name\": \"app\",\n" + unit + "\"dependencies\": {\n" + unit + unit + "\"next\": \"16\"\n" + unit + "}\n}\n"
			directory := writeManifest(t, original)

			if _, err := Write(directory, config.Defaults()); err != nil {
				t.Fatal(err)
			}

			got := readBack(t, directory)
			wantPrefix := strings.TrimSuffix(original, "\n}\n") + ",\n" + unit + "\"nxtgo\": {\n" + unit + unit + "\"in\": \"app\""

			if !strings.HasPrefix(got, wantPrefix) || !strings.HasSuffix(got, "\n}\n") {
				t.Errorf("formatting not preserved:\n%s", got)
			}
		})
	}
}

func TestRoundTripKeepsOtherKeysAndOrder(t *testing.T) {
	original := "{\n  \"name\": \"app\",\n  \"nxtgo\": {\"in\": \"x\"},\n  \"version\": \"1.0.0\"\n}\n"
	directory := writeManifest(t, original)
	saved := config.Config{In: "src/app", Out: "types/go", Zod: true, Scope: config.ScopeAll}

	if _, err := Write(directory, saved); err != nil {
		t.Fatal(err)
	}

	got, found, err := Read(directory)
	if err != nil || !found || got != saved {
		t.Fatalf("Read = %+v, %v, %v; want %+v", got, found, err, saved)
	}

	text := readBack(t, directory)
	if !strings.HasPrefix(text, "{\n  \"name\": \"app\",\n  \"nxtgo\": {\n    \"in\": \"src/app\"") || !strings.HasSuffix(text, "},\n  \"version\": \"1.0.0\"\n}\n") {
		t.Errorf("unexpected document:\n%s", text)
	}
}

func TestScriptsAddedWithoutTouchingDevAndBuild(t *testing.T) {
	directory := writeManifest(t, "{\n  \"scripts\": {\n    \"dev\": \"next dev\",\n    \"prebuild\": \"echo hi\"\n  }\n}\n")

	notes, err := Write(directory, config.Defaults())
	if err != nil {
		t.Fatal(err)
	}

	text := readBack(t, directory)
	for _, want := range []string{"\"dev\": \"next dev\"", "\"prebuild\": \"echo hi\"", "\"predev\": \"nxtgo --yes\""} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in:\n%s", want, text)
		}
	}

	if len(notes) != 1 || !strings.Contains(notes[0], "prebuild") {
		t.Errorf("notes = %v, want one about prebuild", notes)
	}
}

func TestScriptsSectionCreatedAndRewriteIsStable(t *testing.T) {
	directory := writeManifest(t, "{\n  \"name\": \"app\"\n}\n")

	if _, err := Write(directory, config.Defaults()); err != nil {
		t.Fatal(err)
	}

	first := readBack(t, directory)

	notes, err := Write(directory, config.Defaults())
	if err != nil || len(notes) != 0 || readBack(t, directory) != first {
		t.Errorf("second write changed the file or noted: %v %v", err, notes)
	}
}

func TestReadWithoutKeyReturnsDefaults(t *testing.T) {
	got, found, err := Read(writeManifest(t, "{}"))
	if err != nil || found || got != config.Defaults() {
		t.Errorf("Read = %+v, %v, %v", got, found, err)
	}
}

func TestHasDependency(t *testing.T) {
	directory := writeManifest(t, `{"devDependencies": {"zod": "^4"}}`)

	if !HasDependency(directory, "zod") || HasDependency(directory, "next") {
		t.Error("HasDependency gave the wrong answer")
	}
}

func TestMissingPackageJSONIsAnActionableError(t *testing.T) {
	if _, _, err := Read(t.TempDir()); err == nil || !strings.Contains(err.Error(), "root of your Next.js project") {
		t.Errorf("err = %v", err)
	}
}
