package zod

import "testing"

func TestVersionOf(t *testing.T) {
	tests := map[string]Version{
		"^3.23.8": Version3, "~3.22.0": Version3, "3": Version3, ">=3 <4": Version3,
		"^4.0.0": Version4, "4.1.0": Version4, "latest": Version4, "": Version4, "workspace:*": Version4,
	}

	for specifier, want := range tests {
		if got := VersionOf(specifier); got != want {
			t.Errorf("VersionOf(%q) = %d, want %d", specifier, got, want)
		}
	}
}
