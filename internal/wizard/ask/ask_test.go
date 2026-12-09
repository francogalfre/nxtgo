package ask

import (
	"errors"
	"testing"

	"github.com/francogalfre/nxtgo/internal/ui/field"
)

func TestAbortedRecognizesTheFieldAbort(t *testing.T) {
	if !Aborted(field.ErrAborted) || Aborted(errors.New("other")) {
		t.Error("Aborted must match only the field abort")
	}
}
