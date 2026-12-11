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

	if got := Render(terminal.Plain, items); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRenderNeverWrapsASentence(t *testing.T) {
	long := "one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen"
	items := []Item{{File: "app/x/route.go", Method: "GET", Message: long}}
	want := "  ! app/x/route.go GET: " + long + "\n"

	if got := Render(terminal.Plain, items); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
