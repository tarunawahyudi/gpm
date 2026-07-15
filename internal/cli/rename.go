package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newRenameCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rename <old-name> <new-name>",
		Short: "Rename a profile",
		Example: `  gpm rename kantor kantor-lama
  gpm rename pribadi personal`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			oldName, newName := args[0], args[1]
			if err := cfg.Rename(oldName, newName); err != nil {
				return err
			}
			if err := saveConfig(cfg); err != nil {
				return err
			}
			if err := runSync(cfg); err != nil {
				return fmt.Errorf("profile renamed, but syncing gitconfig failed: %w", err)
			}
			ui.Successf("Renamed profile %q to %q", oldName, newName)
			return nil
		},
	}
	return cmd
}
