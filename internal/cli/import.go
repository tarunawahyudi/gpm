package cli

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/profile"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

type importCandidate struct {
	source string // "global" or "local"
	name   string
	email  string
}

func newImportCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "import",
		Short: "Detect existing git identities and offer to save them as profiles",
		Example: `  gpm import
  gpm import --yes`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}

			var candidates []importCandidate
			if email, err := gitcfg.Get(gitcfg.ScopeGlobal, "user.email"); err == nil && email != "" {
				name, _ := gitcfg.Get(gitcfg.ScopeGlobal, "user.name")
				candidates = append(candidates, importCandidate{"global", name, email})
			}
			if gitcfg.InRepo() {
				if email, err := gitcfg.Get(gitcfg.ScopeLocal, "user.email"); err == nil && email != "" {
					name, _ := gitcfg.Get(gitcfg.ScopeLocal, "user.name")
					candidates = append(candidates, importCandidate{"local", name, email})
				}
			}

			existing := map[string]bool{}
			for _, p := range cfg.Profiles {
				existing[strings.ToLower(p.Email)] = true
			}

			var fresh []importCandidate
			for _, c := range candidates {
				if !existing[strings.ToLower(c.email)] {
					fresh = append(fresh, c)
				}
			}

			if len(fresh) == 0 {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No new identities found: nothing configured outside of existing profiles.")
				return nil
			}

			created := 0
			for _, c := range fresh {
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Found %s identity: %s <%s>\n", c.source, c.name, c.email)
				suggested := uniqueKey(cfg, defaultKeyFromEmail(c.email))

				key := suggested
				if !yes {
					if !ui.IsInteractive() {
						_, _ = fmt.Fprintln(cmd.OutOrStdout(), "  Skipped (non-interactive; re-run with --yes to import automatically).")
						continue
					}
					ok, err := ui.Confirm(fmt.Sprintf("  Import as profile %q?", suggested))
					if err != nil {
						return fmt.Errorf("prompt cancelled: %w", err)
					}
					if !ok {
						_, _ = fmt.Fprintln(cmd.OutOrStdout(), "  Skipped.")
						continue
					}
					k, err := ui.AskRequiredDefault("  Profile name", suggested)
					if err != nil {
						return fmt.Errorf("prompt cancelled: %w", err)
					}
					key = k
				}

				if err := profile.ValidateName(key); err != nil {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "  Skipped: %s\n", err)
					continue
				}
				p := profile.Profile{Name: c.name, Email: c.email, Description: fmt.Sprintf("Imported from %s git config", c.source)}
				if err := cfg.Add(key, p); err != nil {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "  Skipped: %s\n", err)
					continue
				}
				_, _ = fmt.Fprintf(cmd.OutOrStdout(), "  Created profile %q\n", key)
				created++
			}

			if created > 0 {
				if err := saveConfig(cfg); err != nil {
					return err
				}
				if err := runSync(cfg); err != nil {
					return fmt.Errorf("profiles saved, but syncing gitconfig failed: %w", err)
				}
			}
			ui.Successf("Imported %d profile(s)", created)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Import all detected identities without prompting")
	return cmd
}

var nonAlnum = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func defaultKeyFromEmail(email string) string {
	local := email
	if i := strings.Index(email, "@"); i >= 0 {
		local = email[:i]
	}
	key := strings.ToLower(nonAlnum.ReplaceAllString(local, "-"))
	key = strings.Trim(key, "-")
	if key == "" {
		key = "imported"
	}
	return key
}

func uniqueKey(cfg *profile.Config, base string) string {
	key := base
	for i := 2; ; i++ {
		if _, exists := cfg.Get(key); !exists {
			return key
		}
		key = fmt.Sprintf("%s-%d", base, i)
	}
}
