package warnings

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestRenderPlain(t *testing.T) {
	items := []Item{
		{File: "app/api/export/route.go", Method: "GET", Message: "response type is unknown", Hint: "add it to the known types"},
		{File: "app/x", Message: "skipped"},
	}
	want := "  warn  app/api/export/route.go GET: response type is unknown\n" +
		"        add it to the known types\n" +
		"  warn  app/x: skipped\n"

	if got := Render(ui.Plain, items); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
