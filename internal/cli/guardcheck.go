package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/guard"
)

// newGuardCheckHiddenCmd implements the internal entry point gpm's own
// installed hooks call: "gpm __guard-check <pre-commit|pre-push> [remote-name] [remote-url]".
// It is not part of the public command surface.
func newGuardCheckHiddenCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:    "__guard-check <hook> [remote-name] [remote-url]",
		Hidden: true,
		Args:   cobra.RangeArgs(1, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			hook := args[0]

			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			hostsMap := profilesToHostsMap(cfg)

			email, err := gitcfg.GetEffective("user.email")
			if err != nil {
				// No identity configured: nothing for the guard to enforce.
				return nil
			}

			var urls []string
			if len(args) >= 3 && args[2] != "" {
				urls = []string{args[2]}
			} else {
				remotes, _ := gitcfg.Remotes()
				for _, r := range remotes {
					if u, err := gitcfg.RemoteURL(r); err == nil && u != "" {
						urls = append(urls, u)
					}
				}
			}

			var mismatches []string
			for _, u := range urls {
				res := guard.Check(hostsMap, email, u)
				if !res.OK {
					mismatches = append(mismatches, res.Message)
				}
			}
			if len(mismatches) > 0 {
				return fmt.Errorf("%s hook blocked:\n%s", hook, strings.Join(mismatches, "\n"))
			}
			return nil
		},
	}
	return cmd
}
