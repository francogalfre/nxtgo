package spinner

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestRunHidesTheSpinnerWhenNotShown(t *testing.T) {
	var out bytes.Buffer

	if err := Run(&out, ui.Plain, false, "working", func() error { return nil }); err != nil || out.Len() != 0 {
		t.Errorf("err = %v, output = %q", err, out.String())
	}
}

func TestRunDrawsAndClearsTheLineAndReturnsTheError(t *testing.T) {
	var out bytes.Buffer

	want := errors.New("boom")

	err := Run(&out, ui.Plain, true, "working", func() error { return want })
	if !errors.Is(err, want) {
		t.Errorf("err = %v, want %v", err, want)
	}

	if !strings.Contains(out.String(), "⠋ working") || !strings.HasSuffix(out.String(), clearLine) {
		t.Errorf("unexpected output %q", out.String())
	}
}
