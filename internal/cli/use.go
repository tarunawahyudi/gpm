package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newUseCmd() *cobra.Command {
	var global, local bool
	cmd := &cobra.Command{
		Use:     "use <name>",
		Aliases: []string{"u"},
		Short:   "Make a profile active",
		Long:    "Sets git user.name/user.email (and core.sshCommand / user.signingkey if\nconfigured) for the chosen profile. Inside a repo this defaults to the\nrepo's local config; outside a repo it defaults to the global config.",
		Example: `  gpm use kantor
  gpm use pribadi --global`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			p, err := requireProfile(cfg, args[0])
			if err != nil {
				return err
			}

			if global && local {
				return NewUsageError("--global and --local are mutually exclusive")
			}

			var scope gitcfg.Scope
			var scopeName string
			inRepo := gitcfg.InRepo()
			switch {
			case global:
				scope, scopeName = gitcfg.ScopeGlobal, "global"
			case local:
				if !inRepo {
					return NewUsageError("--local requires being inside a git repository")
				}
				scope, scopeName = gitcfg.ScopeLocal, "local"
			default:
				if inRepo {
					scope, scopeName = gitcfg.ScopeLocal, "local"
				} else {
					scope, scopeName = gitcfg.ScopeGlobal, "global"
				}
			}

			if err := gitcfg.Set(scope, "user.name", p.Name); err != nil {
				return err
			}
			if err := gitcfg.Set(scope, "user.email", p.Email); err != nil {
				return err
			}
			if p.GPGKey != "" {
				if err := gitcfg.Set(scope, "user.signingkey", p.GPGKey); err != nil {
					return err
				}
			}
			if p.SSHKey != "" {
				if err := gitcfg.Set(scope, "core.sshCommand", fmt.Sprintf("ssh -i %s -o IdentitiesOnly=yes", p.SSHKey)); err != nil {
					return err
				}
			}

			ui.Successf("Now using profile %q (%s <%s>) at %s scope", args[0], p.Name, p.Email, scopeName)
			return nil
		},
	}
	cmd.Flags().BoolVar(&global, "global", false, "Always write to the global gitconfig")
	cmd.Flags().BoolVar(&local, "local", false, "Write to the current repo's local gitconfig (requires being inside a repo)")
	return cmd
}
