// Package ui holds the palette and shared styles; no other package styles output.
package ui

import (
	"io"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/term"
)

var (
	// AccentColor and MutedColor are shared with the prompt theme.
	AccentColor  = lipgloss.AdaptiveColor{Light: "#007D9C", Dark: "#00ADD8"}
	MutedColor   = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	warningColor = lipgloss.AdaptiveColor{Light: "#B45309", Dark: "#FBBF24"}
	successColor = lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"}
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

// Hex paints text with one exact color, for the logo gradient.
func (theme Theme) Hex(text, hex string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(lipgloss.Color(hex)))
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

func (theme Theme) Accent(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(AccentColor).Bold(true))
}

func (theme Theme) Muted(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(MutedColor))
}

func (theme Theme) Warning(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(warningColor))
}

func (theme Theme) Success(text string) string {
	return theme.paint(text, lipgloss.NewStyle().Foreground(successColor))
}

func (theme Theme) paint(text string, style lipgloss.Style) string {
	if !theme.color {
		return text
	}

	return style.Render(text)
}
