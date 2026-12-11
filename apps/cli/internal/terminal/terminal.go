// Package terminal holds the palette and shared styles; no other package styles output.
package terminal

import (
	"io"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

// Fixed colors, not adaptive ones: an adaptive color asks the terminal for its background and can block for seconds.
var (
	accentColor  = lipgloss.Color("#10B981")
	mutedColor   = lipgloss.Color("#6E6E6E")
	softColor    = lipgloss.Color("#B0B0B0")
	warningColor = lipgloss.Color("#F59E0B")
	errorColor   = lipgloss.Color("#EF4444")
)

// Theme paints text, or returns it unchanged when color is off.
type Theme struct {
	color bool
}

// Plain is a theme that never adds escape codes.
var Plain = Theme{}

// ForWriter turns color on only for a terminal, and never when NO_COLOR is set.
func ForWriter(writer io.Writer) Theme {
	return Theme{color: IsTerminal(writer) && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"}
}

// IsTerminal reports whether the reader or writer is an interactive terminal, not a pipe or /dev/null.
func IsTerminal(stream any) bool {
	file, ok := stream.(*os.File)

	return ok && term.IsTerminal(file.Fd())
}

// Color reports whether the theme adds escape codes.
func (theme Theme) Color() bool {
	return theme.color
}

// Animated reports whether moving output is welcome: colors on and not in CI.
func (theme Theme) Animated() bool {
	return theme.color && os.Getenv("CI") == ""
}

// Width is the terminal width of the stream, or 80 when it is unknown.
func Width(stream any) int {
	const fallback = 80

	file, ok := stream.(*os.File)
	if !ok {
		return fallback
	}

	columns, _, err := term.GetSize(file.Fd())
	if err != nil || columns <= 0 {
		return fallback
	}

	return columns
}

// Accent marks what is active or done; it is the only brand color.
func (theme Theme) Accent(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(accentColor))
}

// Muted is for labels, hints and finished questions.
func (theme Theme) Muted(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(mutedColor))
}

// Soft is a gray between the muted gray and normal text, used for the middle of the mark.
func (theme Theme) Soft(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(softColor))
}

func (theme Theme) Warning(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(warningColor))
}

func (theme Theme) Error(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(errorColor))
}

func (theme Theme) Bold(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Bold(true))
}

// Selected is the focused choice: accent and underlined.
func (theme Theme) Selected(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(accentColor).Underline(true))
}

// Cursor marks the character under the text cursor.
func (theme Theme) Cursor(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Reverse(true))
}

func (theme Theme) paint(text string, style lipgloss.Style) string {
	if !theme.color {
		return text
	}

	return style.Render(text)
}
