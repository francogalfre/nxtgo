package warnings

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

func TestRenderPlain(t *testing.T) {
	items := []Item{
		{File: "app/api/export/route.go", Method: "GET", Message: "response type is unknown", Hint: "add it to the known types"},
		{File: "app/x", Message: "skipped"},
		{Message: "no file prefix"},
	}
	want := "  ! app/api/export/route.go GET: response type is unknown\n" +
		"    add it to the known types\n" +
		"  ! app/x: skipped\n" +
		"  ! no file prefix\n"

	if got := Render(terminal.Plain, items, 80); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderWrapsLongTextUnderTheMark(t *testing.T) {
	items := []Item{{Message: "one two three four five six seven eight nine ten", Hint: "eleven twelve"}}
	want := "  ! one two three four five six seven eight nine\n" +
		"    ten\n" +
		"    eleven twelve\n"

	if got := Render(terminal.Plain, items, 50); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
