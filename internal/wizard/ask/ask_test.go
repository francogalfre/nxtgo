package ask

import (
	"testing"

	"github.com/francogalfre/nxtgo/internal/config"
)

func TestFormBindsToTheSuggestedAnswers(t *testing.T) {
	answers := config.Defaults()

	if newForm(&answers) == nil {
		t.Fatal("no form built")
	}

	if err := required(""); err == nil {
		t.Error("an empty path must be rejected")
	}

	if err := required("app"); err != nil {
		t.Errorf("a path must be accepted: %v", err)
	}
}
