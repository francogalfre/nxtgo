package summary

import (
	"testing"
	"time"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestRenderPlain(t *testing.T) {
	got := Render(ui.Plain, Counts{Routes: 12, Types: 31, Elapsed: 400 * time.Millisecond})
	want := "nxtgo  12 routes, 31 types generated in 0.4s\n"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
