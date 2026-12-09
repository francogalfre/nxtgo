package summary

import (
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestRenderPlain(t *testing.T) {
	got := Render(ui.Plain, Counts{Routes: 3, Types: 13, Output: "types/go", Zod: true, Elapsed: 400 * time.Millisecond}, 80)
	want := "  Routes  3\n  Types   13\n  Output  types/go\n  Zod     yes\n  Time    0.4s\n"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
