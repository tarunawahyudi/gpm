package cli

import (
	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "sync",
		Short:   "Regenerate the includeIf block and per-profile gitconfigs from profiles.toml",
		Example: `  gpm sync`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			if err := runSync(cfg); err != nil {
				return err
			}
			ui.Successf("Synced %d profile(s) and %d auto-switch rule(s)", len(cfg.Profiles), len(cfg.Rules))
			return nil
		},
	}
}
