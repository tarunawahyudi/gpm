package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newRemoveCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:     "remove <name>",
		Aliases: []string{"rm"},
		Short:   "Delete a profile and its auto-switch rules",
		Example: `  gpm remove kantor
  gpm rm kantor --force`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			key := args[0]
			if _, err := requireProfile(cfg, key); err != nil {
				return err
			}

			ok, err := confirmOrForce(force, fmt.Sprintf("Delete profile %q? This also removes any auto-switch rules pointing at it.", key))
			if err != nil {
				return err
			}
			if !ok {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Aborted.")
				return nil
			}

			removedRules, err := cfg.Remove(key)
			if err != nil {
				return err
			}
			if err := saveConfig(cfg); err != nil {
				return err
			}
			if err := runSync(cfg); err != nil {
				return fmt.Errorf("profile removed, but syncing gitconfig failed: %w", err)
			}

			ui.Successf("Removed profile %q", key)
			if len(removedRules) > 0 {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Also removed %d auto-switch rule(s): %s\n", len(removedRules), joinHosts(removedRules))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation")
	return cmd
}
