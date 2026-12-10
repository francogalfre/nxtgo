package commands

import (
	"bytes"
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
