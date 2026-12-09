package clack

import (
	"reflect"
	"testing"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func TestIntroAndOutroPlain(t *testing.T) {
	if got, want := Intro(ui.Plain, "Set up nxtgo"), "\n┌  Set up nxtgo\n│\n"; got != want {
		t.Errorf("Intro = %q, want %q", got, want)
	}

	if got, want := Outro(ui.Plain, "Saved to package.json"), "└  Saved to package.json\n\n"; got != want {
		t.Errorf("Outro = %q, want %q", got, want)
	}
}

func TestActiveQuestionPlain(t *testing.T) {
	got := Heading(ui.Plain, "Generate Zod schemas?") + Line(ui.Plain, "● Yes / ○ No") + Close(ui.Plain)
	want := "◆  Generate Zod schemas?\n│  ● Yes / ○ No\n└"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnsweredCollapsesToTwoLinesAndASpacer(t *testing.T) {
	got := Answered(ui.Plain, "Where are your routes?", "app", 60)
	want := "◇  Where are your routes?\n│  app\n│\n"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAnsweredTruncatesLongAnswers(t *testing.T) {
	got := Answered(ui.Plain, "q", "abcdefghij", 8)

	if want := "◇  q\n│  abcd…\n│\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWrap(t *testing.T) {
	got := Wrap("one two three four", 9)

	if want := []string{"one two", "three", "four"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
