package commands

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name           string
		arguments      []string
		wantExitCode   int
		wantStdoutText string
	}{
		{"version flag prints the version", []string{"--version"}, exitSuccess, "nxtgo 1.2.3\n"},
		{"help exits successfully", []string{"-h"}, exitSuccess, ""},
		{"unknown flag is a usage error", []string{"--nope"}, exitUsage, ""},
		{"zod with no-zod is a usage error", []string{"--zod", "--no-zod"}, exitUsage, ""},
		{"extra argument is a usage error", []string{"nope"}, exitUsage, ""},
		{"run alias accepts the version flag", []string{"run", "--version"}, exitSuccess, "nxtgo 1.2.3\n"},
		{"missing app folder fails", []string{"--in", "does-not-exist"}, exitFailure, ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var standardOutput, standardError bytes.Buffer

			gotExitCode := Run(test.arguments, &standardOutput, &standardError, "1.2.3")

			if gotExitCode != test.wantExitCode {
				t.Errorf("exit code = %d, want %d", gotExitCode, test.wantExitCode)
			}

			if standardOutput.String() != test.wantStdoutText {
				t.Errorf("stdout = %q, want %q", standardOutput.String(), test.wantStdoutText)
			}
		})
	}
}

func TestMissingRoutesFolderNamesItAndSuggestsFolders(t *testing.T) {
	project := t.TempDir()
	copyExampleApp(t, project)
	t.Chdir(project)

	var standardOutput, standardError bytes.Buffer

	Run([]string{"--yes", "--in", "does-not-exist"}, &standardOutput, &standardError, "1.2.3")

	for _, want := range []string{"does-not-exist", "app", "src/app"} {
		if !strings.Contains(standardError.String(), want) {
			t.Errorf("stderr misses %q: %s", want, standardError.String())
		}
	}
}

func TestRoutesFolderWithoutRouteFailsAndWritesNothing(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "app"), 0o750); err != nil {
		t.Fatal(err)
	}

	t.Chdir(project)

	var standardOutput, standardError bytes.Buffer

	if code := Run([]string{"--yes"}, &standardOutput, &standardError, "1.2.3"); code != exitFailure {
		t.Fatalf("exit code = %d, want %d", code, exitFailure)
	}

	if _, err := os.Stat(filepath.Join(project, "types", "go", "api.ts")); !os.IsNotExist(err) {
		t.Errorf("a run without routes wrote api.ts (stat err %v)", err)
	}
}
