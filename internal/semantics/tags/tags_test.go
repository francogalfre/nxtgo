package tags

import "testing"

// The cases follow encoding/json v1 isValidTag, where an invalid name falls back to the Go field name.
func TestParseValidatesTheName(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{`json:"good-name"`, "good-name"},
		{`json:"a b"`, "a b"},
		{`json:"naïve"`, "naïve"},
		{`json:"a'b"`, ""},
		{`json:"price€"`, ""},
		{`json:"a\\b"`, ""},
		{`json:",omitempty"`, ""},
	}

	for _, test := range tests {
		if got := Parse(test.raw).Name; got != test.want {
			t.Errorf("Parse(%s).Name = %q, want %q", test.raw, got, test.want)
		}
	}
}

func TestParseKeepsOptionsOfAnInvalidName(t *testing.T) {
	if tag := Parse(`json:"a'b,omitempty"`); tag.Name != "" || !tag.OmitEmpty {
		t.Errorf("got %+v", tag)
	}
}
