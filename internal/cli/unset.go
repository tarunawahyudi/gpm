package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newUnsetCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "unset",
		Short: "Remove the local git identity for the current repo",
		Example: `  gpm unset
  gpm unset --force`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !gitcfg.InRepo() {
				return NewUsageError("not inside a git repository")
			}

			ok, err := confirmOrForce(force, "Remove the local git identity (user.name/user.email/sshCommand/signingkey) for this repo?")
			if err != nil {
				return err
			}
			if !ok {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Aborted.")
				return nil
			}

			for _, key := range []string{"user.name", "user.email", "user.signingkey", "core.sshCommand"} {
				if err := gitcfg.Unset(gitcfg.ScopeLocal, key); err != nil {
					return err
				}
			}
			for _, section := range []string{"user", "core"} {
				if err := gitcfg.PruneEmptySectionIfEmpty(gitcfg.ScopeLocal, section); err != nil {
					return err
				}
			}
			ui.Successf("Removed local git identity for this repo")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation")
	return cmd
}
