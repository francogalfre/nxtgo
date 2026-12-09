package ui

import (
	"bytes"
	"testing"
)

func TestForWriterIsPlainWhenNotATerminal(t *testing.T) {
	theme := ForWriter(&bytes.Buffer{})

	if got := theme.Accent("nxtgo"); got != "nxtgo" {
		t.Errorf("Accent = %q, want plain text", got)
	}
}

func TestForWriterIsPlainWithNoColor(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	if got := ForWriter(&bytes.Buffer{}).Warning("warn"); got != "warn" {
		t.Errorf("Warning = %q, want plain text", got)
	}
}

func TestColoredThemePaints(t *testing.T) {
	if got := (Theme{color: true}).Muted("x"); got == "" {
		t.Error("Muted returned an empty string")
	}
}
