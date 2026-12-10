package box

import (
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

var rows = []Row{{Label: "Routes", Value: "3"}, {Label: "Output", Value: "types/go"}}

func TestRenderPlainAlignsLabelsWithoutABorder(t *testing.T) {
	want := "  Routes  3\n  Output  types/go\n"

	if got := Render(terminal.Plain, rows, 80); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestBorderKeepsEveryLineTheSameWidth(t *testing.T) {
	lines := strings.Split(strings.TrimSuffix(border(terminal.Plain, []string{"Routes  3", "Output  types/go"}, []int{9, 16}, 20), "\n"), "\n")

	for _, line := range lines {
		if len([]rune(line)) != len([]rune(lines[0])) {
			t.Errorf("line %q differs in width from %q", line, lines[0])
		}
	}

	if !strings.HasPrefix(lines[0], "  ╭") || !strings.HasPrefix(lines[len(lines)-1], "  ╰") {
		t.Errorf("unexpected corners: %q", lines)
	}
}
