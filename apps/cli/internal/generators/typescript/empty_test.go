package typescript

import (
	"strings"
	"testing"

	"github.com/francogalfre/nxtgo/internal/semantics"
)

// typescript-eslint rejects {} and empty interfaces in the default Next.js lint setup.
func TestEmptyObjectsPassTheEmptyObjectTypeRule(t *testing.T) {
	resolve := func(reference semantics.Type) string { return reference.Name }
	declarations := []semantics.Declaration{{Name: "Empty", IsStruct: true}}

	got := string(File(declarations, nil, resolve))

	for _, want := range []string{"export type Empty = Record<never, never>;", "export type Routes = Record<never, never>;"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}

	if inline := (printer{resolve: resolve}).object(nil, 0); inline != "Record<never, never>" {
		t.Errorf("inline empty object = %q", inline)
	}
}
