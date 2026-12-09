package field

import (
	"io"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/clack"
)

// Option is one choice; Note is a dim line under it.
type Option struct {
	Value string
	Label string
	Note  string
}

type choice struct {
	options []Option
	current int
	inline  bool
}

// Choose asks for one option, with the one whose value is selected focused first.
func Choose(out io.Writer, theme ui.Theme, question string, options []Option, selected string) (string, error) {
	return pick(out, theme, question, options, selected, false)
}

// Confirm asks yes or no on one line and returns the answer as a bool.
func Confirm(out io.Writer, theme ui.Theme, question string, defaultYes bool) (bool, error) {
	options := []Option{{Value: "yes", Label: "Yes"}, {Value: "no", Label: "No"}}

	selected := "no"
	if defaultYes {
		selected = "yes"
	}

	value, err := pick(out, theme, question, options, selected, true)

	return value == "yes", err
}

func pick(out io.Writer, theme ui.Theme, question string, options []Option, selected string, inline bool) (string, error) {
	field := &choice{options: options, inline: inline}

	for index, option := range options {
		if option.Value == selected {
			field.current = index
		}
	}

	if _, err := run(out, theme, question, field); err != nil {
		return "", err
	}

	return options[field.current].Value, nil
}

func (c *choice) update(message tea.Msg) bool {
	key, ok := message.(tea.KeyMsg)
	if !ok {
		return false
	}

	switch key.String() {
	case "enter":
		return true
	case "up", "left", "k", "h":
		c.current = (c.current + len(c.options) - 1) % len(c.options)
	case "down", "right", "j", "l", "tab":
		c.current = (c.current + 1) % len(c.options)
	}

	return false
}

func (c *choice) view(theme ui.Theme) []string {
	if c.inline {
		return []string{c.inlineLine(theme)}
	}

	var lines []string

	for index, option := range c.options {
		lines = append(lines, c.marker(theme, index)+" "+c.label(theme, index))

		for _, note := range clack.Wrap(option.Note, 56) {
			if note != "" {
				lines = append(lines, "  "+theme.Muted(note))
			}
		}
	}

	return lines
}

func (c *choice) inlineLine(theme ui.Theme) string {
	var parts []string

	for index := range c.options {
		parts = append(parts, c.marker(theme, index)+" "+c.label(theme, index))
	}

	return strings.Join(parts, theme.Muted(" / "))
}

func (c *choice) marker(theme ui.Theme, index int) string {
	if index == c.current {
		return theme.Accent("●")
	}

	return theme.Muted("○")
}

func (c *choice) label(theme ui.Theme, index int) string {
	if index == c.current {
		return theme.Accent(c.options[index].Label)
	}

	return theme.Muted(c.options[index].Label)
}

func (c *choice) answer() string { return c.options[c.current].Label }
