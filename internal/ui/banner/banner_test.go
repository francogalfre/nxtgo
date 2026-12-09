package banner

import (
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestRenderPlainHasVersion(t *testing.T) {
	got := Render(ui.Plain, "v1.2.3")

	if !strings.Contains(got, "v1.2.3") || strings.Contains(got, "\x1b") {
		t.Errorf("unexpected banner %q", got)
	}
}
