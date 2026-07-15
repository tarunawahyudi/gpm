package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/guard"
	"github.com/tarunawahyudi/gpm/internal/profile"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newGuardCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "guard",
		Short: "Manage the pre-commit/pre-push identity guard",
	}
	cmd.AddCommand(newGuardInstallCmd(), newGuardUninstallCmd(), newGuardStatusCmd())
	return cmd
}

func newGuardInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "install",
		Short:   "Install the guard hooks (pre-commit + pre-push)",
		Example: `  gpm guard install`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := profile.ConfigDir()
			if err != nil {
				return err
			}
			prev, err := guard.Install(dir)
			if err != nil {
				return err
			}
			ui.Successf("Guard hooks installed at %s", guard.HooksDir(dir))
			if prev != "" {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Your previous core.hooksPath (%s) is preserved and will still run, chained after gpm's check.\n", prev)
			}
			_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Make sure 'gpm' is on PATH so the installed hooks can find it.")
			return nil
		},
	}
}

func newGuardUninstallCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the guard hooks",
		Example: `  gpm guard uninstall
  gpm guard uninstall --force`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := profile.ConfigDir()
			if err != nil {
				return err
			}
			status, err := guard.GetStatus(dir)
			if err != nil {
				return err
			}
			if !status.ManagedByGPM {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Guard is not currently installed.")
				return nil
			}

			ok, err := confirmOrForce(force, "Remove gpm's guard hooks and unset core.hooksPath?")
			if err != nil {
				return err
			}
			if !ok {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Aborted.")
				return nil
			}

			if err := guard.Uninstall(dir); err != nil {
				return err
			}
			ui.Successf("Guard hooks removed")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation")
	return cmd
}

func newGuardStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show whether the guard hooks are installed",
		Example: `  gpm guard status
  gpm guard status --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, err := profile.ConfigDir()
			if err != nil {
				return err
			}
			status, err := guard.GetStatus(dir)
			if err != nil {
				return err
			}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), status)
			}
			w := cmd.OutOrStdout()
			switch {
			case status.ManagedByGPM:
				_, _ = fmt.Fprintln(w, "Guard: installed")
				_, _ = fmt.Fprintf(w, "Hooks path: %s\n", status.HooksPath)
			case status.HooksPath != "":
				_, _ = fmt.Fprintln(w, "Guard: not installed (a different core.hooksPath is active)")
				_, _ = fmt.Fprintf(w, "Current hooks path: %s\n", status.HooksPath)
			default:
				_, _ = fmt.Fprintln(w, "Guard: not installed")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output as JSON")
	return cmd
}
