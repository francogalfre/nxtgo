package cli

import (
	"bytes"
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
