// Package logo renders the nxtgo logo, static or as a short left-to-right sweep.
package logo

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/francogalfre/nxtgo/internal/ui"
)

const (
	indent      = "  "
	sweepFrames = 12
	frameDelay  = 35 * time.Millisecond
)

var blockLines = []string{
	"███╗   ██╗██╗  ██╗████████╗ ██████╗  ██████╗ ",
	"████╗  ██║╚██╗██╔╝╚══██╔══╝██╔════╝ ██╔═══██╗",
	"██╔██╗ ██║ ╚███╔╝    ██║   ██║  ███╗██║   ██║",
	"██║╚██╗██║ ██╔██╗    ██║   ██║   ██║██║   ██║",
	"██║ ╚████║██╔╝ ██╗   ██║   ╚██████╔╝╚██████╔╝",
	"╚═╝  ╚═══╝╚═╝  ╚═╝   ╚═╝    ╚═════╝  ╚═════╝ ",
}

var gradient = []string{"#0087A8", "#00ADD8", "#5DC9E2"}

// Render returns the full logo and the tagline, with the version, for a terminal width.
func Render(theme ui.Theme, version string, width int) string {
	return frame(theme, width, len([]rune(blockLines[0]))) + tagline(theme, version)
}

// Animate sweeps the logo in from the left, then leaves the full logo on screen.
func Animate(out io.Writer, theme ui.Theme, version string, width int) {
	columns := len([]rune(blockLines[0]))
	if width < columns+len(indent) {
		fmt.Fprint(out, Render(theme, version, width))

		return
	}

	fmt.Fprint(out, "\x1b[?25l")

	for step := 1; step <= sweepFrames; step++ {
		fmt.Fprint(out, frame(theme, width, columns*step/sweepFrames))

		if step < sweepFrames {
			fmt.Fprintf(out, "\x1b[%dA", len(blockLines))
			time.Sleep(frameDelay)
		}
	}

	fmt.Fprint(out, tagline(theme, version)+"\x1b[?25h")
}

func tagline(theme ui.Theme, version string) string {
	return indent + theme.Muted("Go route types for Next.js, "+version) + "\n"
}

func frame(theme ui.Theme, width, revealed int) string {
	if width < len([]rune(blockLines[0]))+len(indent) {
		return indent + theme.Accent("nxtgo") + "\n"
	}

	var out strings.Builder

	for _, line := range blockLines {
		out.WriteString(indent)

		for column, glyph := range []rune(line) {
			out.WriteString(paintColumn(theme, glyph, column, revealed))
		}

		out.WriteString("\n")
	}

	return out.String()
}

func paintColumn(theme ui.Theme, glyph rune, column, revealed int) string {
	if column >= revealed {
		return " "
	}

	if glyph == ' ' {
		return " "
	}

	return theme.Hex(string(glyph), gradient[column*len(gradient)/len([]rune(blockLines[0]))])
}
