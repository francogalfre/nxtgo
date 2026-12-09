// Package ask shows the first-run questions one at a time and returns the answers.
package ask

import (
	"errors"
	"fmt"
	"io"

	"github.com/francogalfre/nxtgo/internal/config"
	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/clack"
	"github.com/francogalfre/nxtgo/internal/ui/field"
	"github.com/francogalfre/nxtgo/internal/wizard"
)

// session stops asking after the first error, so Run reads as a list of questions.
type session struct {
	out   io.Writer
	theme ui.Theme
	err   error
}

// Run asks the five questions, each starting at the value in suggested.
func Run(out io.Writer, theme ui.Theme, suggested config.Config) (config.Config, error) {
	answers := suggested
	asking := &session{out: out, theme: theme}

	fmt.Fprint(out, clack.Intro(theme, "Set up nxtgo"))

	answers.In = asking.text("Where are your routes?", answers.In)
	answers.Out = asking.text("Where should the types go?", answers.Out)
	answers.Zod = asking.confirm("Generate Zod schemas?", answers.Zod)
	answers.Scope = asking.scope(answers.Scope)
	answers.Scripts = asking.confirm("Regenerate automatically on dev and build?", answers.Scripts)

	if asking.err != nil {
		return config.Config{}, asking.err
	}

	return answers, nil
}

// Aborted reports whether the user left the wizard with ctrl+c.
func Aborted(err error) bool {
	return errors.Is(err, field.ErrAborted)
}

func (s *session) text(question, value string) string {
	if s.err != nil {
		return value
	}

	answer, err := field.Text(s.out, s.theme, question, value)
	s.err = err

	return answer
}

func (s *session) confirm(question string, value bool) bool {
	if s.err != nil {
		return value
	}

	answer, err := field.Confirm(s.out, s.theme, question, value)
	s.err = err

	return answer
}

func (s *session) scope(value string) string {
	if s.err != nil {
		return value
	}

	options := []field.Option{
		{Value: config.ScopeRoutes, Label: "Those used by the routes"},
		{Value: config.ScopeAll, Label: "All exported structs in the module", Note: wizard.AllScopeWarning},
	}

	answer, err := field.Choose(s.out, s.theme, "Which structs to include?", options, value)
	s.err = err

	return answer
}
