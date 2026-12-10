package summary

import (
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

func TestRenderPlain(t *testing.T) {
	got := Render(terminal.Plain, Counts{Routes: 3, Types: 13, Output: "types/go", Zod: true, Elapsed: 400 * time.Millisecond}, 80)
	want := "  Routes  3\n  Types   13\n  Output  types/go\n  Zod     yes\n  Time    0.4s\n"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderShowsRemovedOnlyWhenFilesWereRemoved(t *testing.T) {
	got := Render(terminal.Plain, Counts{Routes: 1, Types: 2, Output: "out", Removed: 3, Elapsed: time.Second}, 80)
	want := "  Routes   1\n  Types    2\n  Output   out\n  Zod      no\n  Removed  3\n  Time     1.0s\n"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
