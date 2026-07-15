package ui

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
)

var (
	activeStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("245"))
	errorStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	warnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	okStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
)

func render(s lipgloss.Style, text string) string {
	if !ColorEnabled() {
		return text
	}
	return s.Render(text)
}

// Active renders the "this profile is active" marker/label.
func Active(text string) string { return render(activeStyle, text) }

// Header renders a table header or section title.
func Header(text string) string { return render(headerStyle, text) }

// Dim renders secondary/less important text.
func Dim(text string) string { return render(dimStyle, text) }

// Errorf prints an actionable error message to stderr, styled red.
func Errorf(format string, args ...any) {
	_, _ = fmt.Fprintln(os.Stderr, render(errorStyle, "Error: "+fmt.Sprintf(format, args...)))
}

// Warnf prints a warning message to stderr, styled yellow.
func Warnf(format string, args ...any) {
	_, _ = fmt.Fprintln(os.Stderr, render(warnStyle, "Warning: "+fmt.Sprintf(format, args...)))
}

// Successf prints a success message to stdout, styled green.
func Successf(format string, args ...any) {
	_, _ = fmt.Fprintln(os.Stdout, render(okStyle, fmt.Sprintf(format, args...)))
}
