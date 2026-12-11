package step

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal"
)

func finish(text string) func() (string, error) {
	return func() (string, error) { return text, nil }
}

func TestRunPrintsOneCheckLinePerTask(t *testing.T) {
	var out bytes.Buffer

	tasks := []Task{{Working: "Finding routes", Do: finish("Found 3 routes in app")}, {Working: "Writing", Do: finish("Wrote 4 files to types/go")}}

	if err := Run(&out, terminal.Plain, false, tasks); err != nil {
		t.Fatal(err)
	}

	want := "  ✓ Found 3 routes in app\n  ✓ Wrote 4 files to types/go\n"
	if out.String() != want {
		t.Errorf("got %q, want %q", out.String(), want)
	}
}

func TestRunStopsAtTheFirstErrorAndMarksIt(t *testing.T) {
	var out bytes.Buffer

	boom := errors.New("boom")
	tasks := []Task{
		{Working: "Type-checking", Do: func() (string, error) { return "", boom }},
		{Working: "Never runs", Do: finish("no")},
	}

	if err := Run(&out, terminal.Plain, false, tasks); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}

	if !strings.HasSuffix(out.String(), "  ✗ Type-checking\n") || strings.Contains(out.String(), "Never") {
		t.Errorf("unexpected output %q", out.String())
	}
}

func TestRunAnimatesWhileATaskRuns(t *testing.T) {
	var out bytes.Buffer

	if err := Run(&out, terminal.Plain, true, []Task{{Working: "Working", Do: finish("Worked")}}); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(out.String(), "⠋ Working") || !strings.HasSuffix(out.String(), "  ✓ Worked\n") {
		t.Errorf("unexpected output %q", out.String())
	}
}
