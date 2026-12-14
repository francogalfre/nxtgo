// Package questions asks the first-run questions and detects the answers they start with.
package questions

import (
	"errors"
	"io"

	"github.com/francogalfre/nxtgo/internal/configuration"
	"github.com/francogalfre/nxtgo/internal/terminal"
	"github.com/francogalfre/nxtgo/internal/terminal/field"
)

// session stops asking after the first error, so Run reads as a list of questions.
type session struct {
	out   io.Writer
	theme terminal.Theme
	err   error
}

// Run asks the five questions, each starting at the value in suggested.
func Run(out io.Writer, theme terminal.Theme, suggested configuration.Config) (configuration.Config, error) {
	answers := suggested
	asking := &session{out: out, theme: theme}

	answers.In = asking.text("Where are your routes?", answers.In)
	answers.Out = asking.text("Where should the types go?", answers.Out)
	answers.Zod = asking.confirm("Generate Zod schemas?", answers.Zod)
	answers.Scope = asking.scope(answers.Scope)
	answers.Scripts = asking.confirm("Regenerate on dev and build?", answers.Scripts)

	if asking.err != nil {
		return configuration.Config{}, asking.err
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
		{Value: configuration.ScopeRoutes, Label: "Those used by the routes"},
		{Value: configuration.ScopeAll, Label: "Every exported type of the packages routes import", Note: AllScopeWarning},
	}

	answer, err := field.Choose(s.out, s.theme, "Which structs to include?", options, value)
	s.err = err

	return answer
}
