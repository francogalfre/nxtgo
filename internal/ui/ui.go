// Package ui holds the palette and shared styles; no other package styles output.
package ui

import (
	"io"
	"os"

	"github.com/charmbracelet/lipgloss"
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

// IsTerminal reports whether the reader or writer is an interactive terminal.
func IsTerminal(stream any) bool {
	file, ok := stream.(*os.File)
	if !ok {
		return false
	}

	info, err := file.Stat()

	return err == nil && info.Mode()&os.ModeCharDevice != 0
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
