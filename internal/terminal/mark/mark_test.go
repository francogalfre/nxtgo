package mark

import (
	"bytes"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

func TestRenderPlainPutsTheTextBesideTheMiddleRows(t *testing.T) {
	got := strings.Split(strings.TrimSuffix(Render(terminal.Plain, "v1.2.3", 80), "\n"), "\n")

	if len(got) != len(lines) {
		t.Fatalf("got %d rows, want %d", len(got), len(lines))
	}

	if want := "  -####="; got[0] != want {
		t.Errorf("first row = %q, want %q", got[0], want)
	}

	for offset, want := range []string{"nxtgo", "Go route types for Next.js", "v1.2.3"} {
		if !strings.HasSuffix(got[textRow+offset], gap+want) {
			t.Errorf("row %d = %q, want it to end with %q", textRow+offset, got[textRow+offset], want)
		}
	}
}

func TestRenderIsPlainAsciiAndNeverWiderThanSixtyColumns(t *testing.T) {
	for _, row := range strings.Split(Render(terminal.Plain, "v1.2.3", 80), "\n") {
		if len(row) > 60 || strings.ContainsAny(row, "\x1b│─█") {
			t.Errorf("row %q is too wide or not plain", row)
		}
	}
}

func TestRenderFallsBackToTextOnNarrowTerminals(t *testing.T) {
	want := "  nxtgo\n  Go route types for Next.js\n  v1\n"

	if got := Render(terminal.Plain, "v1", 30); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnimateEndsOnTheFullHeader(t *testing.T) {
	var out bytes.Buffer

	Animate(&out, terminal.Plain, "v1", 80)

	if !strings.HasSuffix(out.String(), Render(terminal.Plain, "v1", 80)+"\x1b[?25h") {
		t.Error("animation does not end on the static header")
	}
}
