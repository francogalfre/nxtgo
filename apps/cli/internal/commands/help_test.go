package commands

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

func TestHelpTextListsFlagsWithDoubleDashes(t *testing.T) {
	text := helpText(terminal.Plain)

	for _, want := range []string{"--in <dir>", "--out <dir>", "--zod", "--no-zod", "--all", "--yes", "--watch", "--check", "--version", "--help"} {
		if !strings.Contains(text, want) {
			t.Errorf("help misses %s:\n%s", want, text)
		}
	}

	singleDash := regexp.MustCompile(`(?m)^\s+-[a-z]`)
	if singleDash.MatchString(text) {
		t.Errorf("help has a single-dash flag:\n%s", text)
	}
}

func TestHelpTextHasDescriptionUsageAndExamples(t *testing.T) {
	text := helpText(terminal.Plain)

	for _, want := range []string{"generates TypeScript types", "Usage:", "npx nxtgo [flags]", "Examples:", "npx nxtgo --watch", "npx nxtgo --check"} {
		if !strings.Contains(text, want) {
			t.Errorf("help misses %q:\n%s", want, text)
		}
	}

	if strings.Contains(text, "Usage of") {
		t.Errorf("help still uses the Go flag header:\n%s", text)
	}
}

func TestUnknownFlagPrintsFriendlyHelpAndExitsWithUsageCode(t *testing.T) {
	var standardOutput, standardError bytes.Buffer

	code := Run([]string{"--bogus"}, &standardOutput, &standardError, "1.2.3")

	if code != exitUsage {
		t.Errorf("exit code = %d, want %d", code, exitUsage)
	}

	if !strings.Contains(standardError.String(), "Examples:") || !strings.Contains(standardError.String(), "--in <dir>") {
		t.Errorf("stderr misses the help:\n%s", standardError.String())
	}
}
