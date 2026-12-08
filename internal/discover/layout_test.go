package discover

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestRoutesRejectsInvalidLayouts(t *testing.T) {
	cases := []struct {
		name   string
		folder string
		want   string
	}{
		{"repeated param", "[id]/[id]", `param "id" is repeated`},
		{"repeated across kinds", "[id]/x/[...id]", `param "id" is repeated`},
		{"catch-all not last", "[...slug]/edit", "catch-all [...slug] must be the last segment"},
		{"optional catch-all not last", "[[...slug]]/edit", "catch-all [...slug] must be the last segment"},
		{"catch-all before param", "[...slug]/[id]", "catch-all [...slug] must be the last segment"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			app := filepath.Join(t.TempDir(), "app")
			folder := filepath.Join(app, "api", filepath.FromSlash(testCase.folder))
			writeFile(t, filepath.Join(folder, "route.go"))
			_, _, err := Routes(app)
			if err == nil || !strings.Contains(err.Error(), testCase.want) || !strings.Contains(err.Error(), folder) {
				t.Fatalf("err = %v, want containing %q and %s", err, testCase.want, folder)
			}
		})
	}
}

func TestRoutesAcceptsValidLayouts(t *testing.T) {
	for _, folder := range []string{"[a]/[b]", "[a]/x/[...rest]", "(g)/[[...rest]]", "[a]/(g)/[...rest]"} {
		t.Run(folder, func(t *testing.T) {
			app := filepath.Join(t.TempDir(), "app")
			writeFile(t, filepath.Join(app, filepath.FromSlash(folder), "route.go"))
			if routes, _, err := Routes(app); err != nil || len(routes) != 1 {
				t.Fatalf("routes = %+v, err = %v", routes, err)
			}
		})
	}
}
