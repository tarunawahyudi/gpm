// Package ui provides terminal output helpers: color/style, table
// rendering, and interactive prompts, all of which respect NO_COLOR and
// non-TTY environments per gpm's CLI requirements.
package ui

import (
	"os"

	"github.com/mattn/go-isatty"
)

// ColorEnabled reports whether ANSI styling should be used: disabled when
// NO_COLOR is set, TERM=dumb, or stdout isn't a terminal.
func ColorEnabled() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	fd := os.Stdout.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}

// IsInteractive reports whether both stdin and stdout are terminals, i.e.
// whether it's safe to launch an interactive prompt/wizard.
func IsInteractive() bool {
	inFd := os.Stdin.Fd()
	outFd := os.Stdout.Fd()
	return (isatty.IsTerminal(inFd) || isatty.IsCygwinTerminal(inFd)) &&
		(isatty.IsTerminal(outFd) || isatty.IsCygwinTerminal(outFd))
}
