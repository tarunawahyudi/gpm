// Package cli wires up every gpm subcommand (cobra) and owns the process
// exit-code contract: 0 success, 1 error, 2 usage error.
package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

// Version is set at build time via -ldflags "-X ...cli.Version=...".
var Version = "dev"

// UsageError marks an error as a usage problem (exit code 2) rather than a
// runtime failure (exit code 1).
type UsageError struct{ msg string }

func (e *UsageError) Error() string { return e.msg }

// NewUsageError builds a UsageError from a format string.
func NewUsageError(format string, args ...any) error {
	return &UsageError{msg: fmt.Sprintf(format, args...)}
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "gpm",
		Short:         "Manage multiple git identities on one machine",
		Long:          "gpm (Git Profile Manager) creates, switches, and audits multiple git\nidentities (name, email, SSH key, GPG key) on a single machine, with\nauto-switching per directory and a guard hook that blocks pushes made\nwith the wrong identity.",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       Version,
	}
	root.SetVersionTemplate("gpm {{.Version}}\n")
	root.CompletionOptions.DisableDefaultCmd = true

	root.AddCommand(
		newAddCmd(),
		newListCmd(),
		newShowCmd(),
		newEditCmd(),
		newRemoveCmd(),
		newRenameCmd(),
		newImportCmd(),
		newUseCmd(),
		newCurrentCmd(),
		newWhoamiCmd(),
		newUnsetCmd(),
		newAutoCmd(),
		newSyncCmd(),
		newGuardCmd(),
		newCheckCmd(),
		newDoctorCmd(),
		newCompletionCmd(),
		newVersionCmd(),
		newGuardCheckHiddenCmd(),
	)
	return root
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	root := newRootCmd()
	cmd, err := root.ExecuteC()
	if err == nil {
		return 0
	}
	ui.Errorf("%s", err)
	if isUsageError(err) {
		_, _ = fmt.Fprintln(os.Stderr)
		_, _ = fmt.Fprint(os.Stderr, cmd.UsageString())
		return 2
	}
	return 1
}

func isUsageError(err error) bool {
	var uerr *UsageError
	if errors.As(err, &uerr) {
		return true
	}
	msg := err.Error()
	patterns := []string{
		"unknown command", "unknown flag", "unknown shorthand flag",
		"requires at least", "accepts at most", "accepts between",
		"arg(s), received", "flag needs an argument", "invalid argument",
		"requires exactly",
	}
	for _, p := range patterns {
		if strings.Contains(msg, p) {
			return true
		}
	}
	return false
}
