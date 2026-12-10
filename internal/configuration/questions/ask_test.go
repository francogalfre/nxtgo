package questions

import (
	"errors"
	"testing"

	"github.com/francogalfre/nxtgo/internal/terminal/field"
)

func TestAbortedRecognizesTheFieldAbort(t *testing.T) {
	if !Aborted(field.ErrAborted) || Aborted(errors.New("other")) {
		t.Error("Aborted must match only the field abort")
	}
}
