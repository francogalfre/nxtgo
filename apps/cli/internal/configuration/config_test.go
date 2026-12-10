package configuration

import "testing"

func TestMergeFlagsOverSaved(t *testing.T) {
	enabled := true
	saved := Config{In: "app", Out: "types/go", Scope: ScopeRoutes}

	got := Merge(saved, Overrides{In: "src/app", Zod: &enabled, All: true})
	want := Config{In: "src/app", Out: "types/go", Zod: true, Scope: ScopeAll}

	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestMergeKeepsSavedWithoutFlags(t *testing.T) {
	saved := Config{In: "app", Out: "x", Zod: true, Scope: ScopeAll, Scripts: true}

	if got := Merge(saved, Overrides{}); got != saved {
		t.Errorf("got %+v, want %+v", got, saved)
	}
}
