package imports

import (
	"context"
	"errors"
	"go/token"
	"testing"
)

func TestLoadWithoutGoOnThePathSaysToInstallIt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := Load(context.Background(), token.NewFileSet(), t.TempDir(), []string{"net/http"})
	if !errors.Is(err, errGoNotFound) {
		t.Fatalf("err = %v, want %v", err, errGoNotFound)
	}
}
