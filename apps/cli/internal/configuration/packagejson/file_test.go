package packagejson

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/configuration"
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

			if _, err := Write(directory, configuration.Defaults()); err != nil {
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
	saved := configuration.Config{In: "src/app", Out: "types/go", Zod: true, Scope: configuration.ScopeAll}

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

	notes, err := Write(directory, configuration.Defaults())
	if err != nil {
		t.Fatal(err)
	}

	text := readBack(t, directory)
	for _, want := range []string{"\"dev\": \"next dev\"", "\"prebuild\": \"echo hi\"", "\"predev\": \"npx --yes nxtgo --yes\""} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in:\n%s", want, text)
		}
	}

	if len(notes) != 1 || !strings.Contains(notes[0], "prebuild") {
		t.Errorf("notes = %v, want one about prebuild", notes)
	}
}

func TestLegacyScriptsAreMigratedAndCustomOnesKept(t *testing.T) {
	directory := writeManifest(t, "{\n  \"scripts\": {\n    \"predev\": \"nxtgo --yes\",\n    \"prebuild\": \"nxtgo --yes && echo done\"\n  }\n}\n")

	notes, err := Write(directory, configuration.Defaults())
	if err != nil {
		t.Fatal(err)
	}

	text := readBack(t, directory)
	for _, want := range []string{"\"predev\": \"npx --yes nxtgo --yes\"", "\"prebuild\": \"nxtgo --yes && echo done\""} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %s in:\n%s", want, text)
		}
	}

	if len(notes) != 2 || !strings.Contains(notes[0], "updated") || !strings.Contains(notes[1], "prebuild") {
		t.Errorf("notes = %v, want one update for predev and one kept note for prebuild", notes)
	}
}

func TestScriptsSectionCreatedAndRewriteIsStable(t *testing.T) {
	directory := writeManifest(t, "{\n  \"name\": \"app\"\n}\n")

	if _, err := Write(directory, configuration.Defaults()); err != nil {
		t.Fatal(err)
	}

	first := readBack(t, directory)

	notes, err := Write(directory, configuration.Defaults())
	if err != nil || len(notes) != 0 || readBack(t, directory) != first {
		t.Errorf("second write changed the file or noted: %v %v", err, notes)
	}
}

func TestReadWithoutKeyReturnsDefaults(t *testing.T) {
	got, found, err := Read(writeManifest(t, "{}"))
	if err != nil || found || got != configuration.Defaults() {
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

func TestWriteRejectsBrokenDocumentsAndLeavesThemUntouched(t *testing.T) {
	for name, content := range map[string]string{
		"malformed":       "{\"name\": ",
		"array":           "[{}]",
		"scripts as list": "{\"scripts\": []}",
	} {
		t.Run(name, func(t *testing.T) {
			directory := writeManifest(t, content)

			if _, err := Write(directory, configuration.Defaults()); err == nil {
				t.Fatal("want an error")
			}

			if got := readBack(t, directory); got != content {
				t.Errorf("file changed: %s", got)
			}
		})
	}
}

func TestReadRejectsUnexpectedTypes(t *testing.T) {
	for _, content := range []string{`{"nxtgo": "yes"}`, `{"nxtgo": {"in": 3}}`, `{"nxtgo": {"scope": "most"}}`} {
		if _, _, err := Read(writeManifest(t, content)); err == nil {
			t.Errorf("Read(%s) gave no error", content)
		}
	}

	if _, found, err := Read(writeManifest(t, `{"nxtgo": null}`)); found || err != nil {
		t.Errorf("null key: found = %v, err = %v", found, err)
	}
}

func TestWriteHandlesEscapedKeysBOMEmptyScriptsAndCRLF(t *testing.T) {
	original := "\xef\xbb\xbf{\r\n  \"na\\\"me{\": \"a}\",\r\n  \"scripts\": {}\r\n}\r\n"
	directory := writeManifest(t, original)

	if _, err := Write(directory, configuration.Defaults()); err != nil {
		t.Fatal(err)
	}

	got := readBack(t, directory)
	if !strings.HasPrefix(got, "\xef\xbb\xbf{\r\n  \"na\\\"me{\": \"a}\"") || !strings.Contains(got, "\"predev\": \"npx --yes nxtgo --yes\"") {
		t.Errorf("unexpected document:\n%q", got)
	}

	if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
		t.Errorf("mixed newlines:\n%q", got)
	}

	if _, found, err := Read(directory); !found || err != nil {
		t.Errorf("Read after write: %v %v", found, err)
	}
}

func TestWriteKeepsPermissionsAndLeavesNoTemporaryFile(t *testing.T) {
	directory := writeManifest(t, "{}")
	path := filepath.Join(directory, fileName)

	if err := os.Chmod(path, 0o640); err != nil {
		t.Fatal(err)
	}

	if _, err := Write(directory, configuration.Defaults()); err != nil {
		t.Fatal(err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o640 {
		t.Errorf("mode = %v", info.Mode())
	}

	entries, _ := os.ReadDir(directory)
	if len(entries) != 1 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestReadEmptyValuesFallBackToDefaults(t *testing.T) {
	directory := t.TempDir()
	content := []byte(`{"nxtgo":{"in":"","out":"","scope":""}}`)

	if err := os.WriteFile(filepath.Join(directory, "package.json"), content, 0o600); err != nil {
		t.Fatal(err)
	}

	saved, found, err := Read(directory)
	want := configuration.Defaults()

	if err != nil || !found || saved != want {
		t.Errorf("Read = %+v, %v, %v; want %+v", saved, found, err, want)
	}
}
