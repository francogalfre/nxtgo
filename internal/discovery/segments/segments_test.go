package segments

import (
	"fmt"
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/discovery"
)

const testDirectory = "/project/app/api"

func TestMapRejectsInvalidSegments(t *testing.T) {
	invalid := []string{"[[id]]", "[...]", "[[...]]", "[]", "[a b]", "[id.x]", "[id", "id]", "[[...a]", "[...a]]"}

	for _, segment := range invalid {
		t.Run(segment, func(t *testing.T) {
			_, _, err := Map(testDirectory, "api/"+segment)

			want := fmt.Sprintf(
				"invalid dynamic segment %q in %s: use [name], [...name] or [[...name]]",
				segment,
				testDirectory,
			)
			if err == nil || !strings.Contains(err.Error(), want) {
				t.Fatalf("err = %v, want containing %q", err, want)
			}
		})
	}
}

func TestMapAcceptsValidParamNames(t *testing.T) {
	cases := []struct {
		segment string
		want    discovery.Param
	}{
		{"[my-id]", discovery.Param{Name: "my-id", Kind: discovery.ParamSingle}},
		{"[id_2]", discovery.Param{Name: "id_2", Kind: discovery.ParamSingle}},
		{"[...slug]", discovery.Param{Name: "slug", Kind: discovery.ParamCatchAll}},
		{"[[...slug]]", discovery.Param{Name: "slug", Kind: discovery.ParamOptionalCatchAll}},
	}

	for _, testCase := range cases {
		t.Run(testCase.segment, func(t *testing.T) {
			_, params, err := Map(testDirectory, "api/"+testCase.segment)
			if err != nil {
				t.Fatal(err)
			}

			if len(params) != 1 || params[0] != testCase.want {
				t.Fatalf("got %+v, want param %+v", params, testCase.want)
			}
		})
	}
}

func TestMapDropsGroupsAndJoinsTheRest(t *testing.T) {
	outputPath, params, err := Map(testDirectory, "(group)/api/[id]")
	if err != nil {
		t.Fatal(err)
	}

	if outputPath != "api/[id]" || len(params) != 1 {
		t.Errorf("got %q and %+v, want api/[id] and one param", outputPath, params)
	}
}

func TestMapRejectsInvalidLayouts(t *testing.T) {
	cases := []struct {
		name     string
		relative string
		want     string
	}{
		{"repeated param", "api/[id]/[id]", `param "id" is repeated`},
		{"repeated across kinds", "api/[id]/x/[...id]", `param "id" is repeated`},
		{"catch-all not last", "api/[...slug]/edit", "catch-all [...slug] must be the last segment"},
		{"optional catch-all not last", "api/[[...slug]]/edit", "catch-all [...slug] must be the last segment"},
		{"catch-all before param", "api/[...slug]/[id]", "catch-all [...slug] must be the last segment"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, _, err := Map(testDirectory, testCase.relative)
			if err == nil || !strings.Contains(err.Error(), testCase.want) || !strings.Contains(err.Error(), testDirectory) {
				t.Fatalf("err = %v, want containing %q and %s", err, testCase.want, testDirectory)
			}
		})
	}
}

func TestMapAcceptsValidLayouts(t *testing.T) {
	for _, relative := range []string{"[a]/[b]", "[a]/x/[...rest]", "(g)/[[...rest]]", "[a]/(g)/[...rest]"} {
		t.Run(relative, func(t *testing.T) {
			if _, _, err := Map(testDirectory, relative); err != nil {
				t.Fatal(err)
			}
		})
	}
}
