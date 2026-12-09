package field

import (
	"io"
	"strings"

	"github.com/francogalfre/nxtgo/internal/ui"
	"github.com/francogalfre/nxtgo/internal/ui/wrap"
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

func (c *choice) update(pressed key) bool {
	switch pressed.kind {
	case keyEnter:
		return true
	case keyUp, keyLeft:
		c.current = (c.current + len(c.options) - 1) % len(c.options)
	case keyDown, keyRight, keyTab:
		c.current = (c.current + 1) % len(c.options)
	case keyRune:
		c.press(pressed.char)
	}

	return false
}

// press moves with vim keys and answers yes or no with y and n.
func (c *choice) press(char rune) {
	switch char {
	case 'k', 'h':
		c.update(key{kind: keyUp})
	case 'j', 'l':
		c.update(key{kind: keyDown})
	case 'y', 'Y':
		c.jump("yes")
	case 'n', 'N':
		c.jump("no")
	}
}

func (c *choice) view(theme ui.Theme) (string, []string) {
	if c.inline {
		return c.inlineOptions(theme), nil
	}

	var lines []string

	for index, option := range c.options {
		if index != c.current {
			lines = append(lines, optionIndent+"  "+option.Label)

			continue
		}

		lines = append(lines, optionIndent+theme.Accent("›")+" "+theme.Accent(option.Label))

		for _, note := range wrap.Lines(option.Note, 60) {
			if note != "" {
				lines = append(lines, optionIndent+"  "+theme.Muted(note))
			}
		}
	}

	return "", lines
}

func (c *choice) inlineOptions(theme ui.Theme) string {
	var parts []string

	for index, option := range c.options {
		if index == c.current {
			parts = append(parts, theme.Selected(option.Label))
		} else {
			parts = append(parts, theme.Muted(option.Label))
		}
	}

	return strings.Join(parts, theme.Muted(" / "))
}

// jump focuses the option with value; it only matters for yes and no.
func (c *choice) jump(value string) {
	for index, option := range c.options {
		if option.Value == value {
			c.current = index
		}
	}
}

func (c *choice) answer() string { return c.options[c.current].Label }
