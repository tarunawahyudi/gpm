package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/guard"
	"github.com/tarunawahyudi/gpm/internal/profile"
)

func profilesToHostsMap(cfg *profile.Config) map[string]guard.ProfileHosts {
	m := make(map[string]guard.ProfileHosts, len(cfg.Profiles))
	for name, p := range cfg.Profiles {
		m[name] = guard.ProfileHosts{Email: p.Email, Hosts: p.Hosts}
	}
	return m
}

func newCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "check",
		Short:   "Check the current repo's identity against its remote(s)",
		Example: `  gpm check`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !gitcfg.InRepo() {
				return NewUsageError("not inside a git repository")
			}
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			hostsMap := profilesToHostsMap(cfg)

			email, err := gitcfg.GetEffective("user.email")
			if err != nil {
				if errors.Is(err, gitcfg.ErrNotFound) {
					return fmt.Errorf("no git identity configured for this repo (run 'gpm use <profile>')")
				}
				return err
			}

			remotes, err := gitcfg.Remotes()
			if err != nil {
				return err
			}
			if len(remotes) == 0 {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No remotes configured; nothing to check.")
				return nil
			}

			w := cmd.OutOrStdout()
			var mismatches int
			for _, remote := range remotes {
				url, err := gitcfg.RemoteURL(remote)
				if err != nil || url == "" {
					continue
				}
				res := guard.Check(hostsMap, email, url)
				if res.OK {
					if res.Host != "" {
						_, _ = fmt.Fprintf(w, "OK    %-10s %s (%s)\n", remote, url, email)
					}
				} else {
					mismatches++
					_, _ = fmt.Fprintf(w, "FAIL  %-10s %s\n      %s\n", remote, url, res.Message)
				}
			}
			if mismatches > 0 {
				return fmt.Errorf("%d remote(s) failed the identity check", mismatches)
			}
			_, _ = fmt.Fprintln(w, "All remotes match the configured identity.")
			return nil
		},
	}
	return cmd
}
