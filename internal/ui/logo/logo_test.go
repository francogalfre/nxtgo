package logo

import (
	"bytes"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestRenderPlainShowsEveryLineAndTheVersion(t *testing.T) {
	got := Render(ui.Plain, "v1.2.3", 80)
	lines := strings.Split(strings.TrimSuffix(got, "\n"), "\n")

	if len(lines) != len(blockLines)+1 {
		t.Fatalf("got %d lines, want %d", len(lines), len(blockLines)+1)
	}

	if lines[0] != indent+blockLines[0] {
		t.Errorf("first line = %q", lines[0])
	}

	if want := "  Go route types for Next.js, v1.2.3"; lines[len(lines)-1] != want {
		t.Errorf("tagline = %q, want %q", lines[len(lines)-1], want)
	}

	if strings.Contains(got, "\x1b") {
		t.Error("plain logo has escape codes")
	}
}

func TestRenderFallsBackToWordOnNarrowTerminals(t *testing.T) {
	want := "  nxtgo\n  Go route types for Next.js, v1\n"

	if got := Render(ui.Plain, "v1", 30); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnimateEndsOnTheFullLogo(t *testing.T) {
	var out bytes.Buffer

	Animate(&out, ui.Plain, "v1", 80)

	if !strings.HasSuffix(out.String(), Render(ui.Plain, "v1", 80)+"\x1b[?25h") {
		t.Error("animation does not end on the static logo")
	}
}
