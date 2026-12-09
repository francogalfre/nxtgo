package wrap

import (
	"reflect"
	"testing"
)

func TestLines(t *testing.T) {
	got := Lines("one two three four", 9)

	if want := []string{"one two", "three", "four"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTruncate(t *testing.T) {
	if got, want := Truncate("abcdefghij", 5), "abcd…"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	if got := Truncate("abc", 5); got != "abc" {
		t.Errorf("got %q", got)
	}
}
