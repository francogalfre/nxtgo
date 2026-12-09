// Package form styles the interactive prompts with the ui palette.
package form

import (
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"

	"github.com/francogalfre/nxtgo/internal/ui"
)

func Theme() *huh.Theme {
	theme := huh.ThemeBase()

	theme.Focused.Title = theme.Focused.Title.Foreground(ui.AccentColor).Bold(true)
	theme.Focused.SelectSelector = theme.Focused.SelectSelector.Foreground(ui.AccentColor)
	theme.Focused.SelectedOption = theme.Focused.SelectedOption.Foreground(ui.AccentColor)
	theme.Focused.Description = theme.Focused.Description.Foreground(ui.MutedColor)
	theme.Focused.FocusedButton = theme.Focused.FocusedButton.Background(ui.AccentColor).Foreground(lipgloss.Color("0"))
	theme.Focused.TextInput.Cursor = theme.Focused.TextInput.Cursor.Foreground(ui.AccentColor)
	theme.Blurred = theme.Focused
	theme.Blurred.Base = theme.Blurred.Base.BorderStyle(lipgloss.HiddenBorder())

	return theme
}
