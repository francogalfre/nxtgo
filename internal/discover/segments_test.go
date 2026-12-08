package discover

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestRoutesRejectsInvalidSegments(t *testing.T) {
	segments := []string{"[[id]]", "[...]", "[[...]]", "[]", "[a b]", "[id.x]", "[id", "id]", "[[...a]", "[...a]]"}
	for _, segment := range segments {
		t.Run(segment, func(t *testing.T) {
			app := filepath.Join(t.TempDir(), "app")
			folder := filepath.Join(app, "api", segment)
			writeFile(t, filepath.Join(folder, "route.go"))
			_, _, err := Routes(app)
			want := fmt.Sprintf(
				"invalid dynamic segment %q in %s: use [name], [...name] or [[...name]]",
				segment,
				folder,
			)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err = %v, want containing %q", err, want)
			}
		})
	}
}

func TestRoutesAcceptsValidParamNames(t *testing.T) {
	cases := []struct {
		segment string
		want    Param
	}{
		{"[my-id]", Param{"my-id", ParamSingle}},
		{"[id_2]", Param{"id_2", ParamSingle}},
		{"[...slug]", Param{"slug", ParamCatchAll}},
		{"[[...slug]]", Param{"slug", ParamOptionalCatchAll}},
	}
	for _, testCase := range cases {
		t.Run(testCase.segment, func(t *testing.T) {
			app := filepath.Join(t.TempDir(), "app")
			writeFile(t, filepath.Join(app, "api", testCase.segment, "route.go"))
			routes, _, err := Routes(app)
			if err != nil {
				t.Fatal(err)
			}
			if len(routes) != 1 || len(routes[0].Params) != 1 || routes[0].Params[0] != testCase.want {
				t.Fatalf("got %+v, want param %+v", routes, testCase.want)
			}
		})
	}
}
