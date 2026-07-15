package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newAutoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auto <path> <profile>",
		Short: "Manage auto-switch rules (repos under a path use a given profile)",
		Long:  "Without a further subcommand, adds or updates a rule: any repo under\n<path> will automatically use <profile> via a generated includeIf block.",
		Example: `  gpm auto ~/work kantor
  gpm auto list
  gpm auto remove ~/work`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			path, profileName := args[0], args[1]
			key, absPath, err := gitcfg.NormalizeRuleKey(path)
			if err != nil {
				return err
			}
			if err := cfg.SetRule(key, profileName); err != nil {
				return err
			}
			if err := saveConfig(cfg); err != nil {
				return err
			}
			if err := runSync(cfg); err != nil {
				return fmt.Errorf("rule saved, but syncing gitconfig failed: %w", err)
			}
			ui.Successf("Repos under %s will now use profile %q", absPath, profileName)
			return nil
		},
	}

	cmd.AddCommand(newAutoListCmd(), newAutoRemoveCmd())
	return cmd
}

func newAutoListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List auto-switch rules",
		Example: `  gpm auto list
  gpm auto list --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			paths := cfg.RulePaths()

			if asJSON {
				type rule struct {
					Path    string `json:"path"`
					Profile string `json:"profile"`
				}
				out := make([]rule, 0, len(paths))
				for _, p := range paths {
					out = append(out, rule{Path: p, Profile: cfg.Rules[p]})
				}
				return printJSON(cmd.OutOrStdout(), out)
			}

			if len(paths) == 0 {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No auto-switch rules yet. Create one with 'gpm auto <path> <profile>'.")
				return nil
			}
			rows := make([][]string, 0, len(paths))
			for _, p := range paths {
				rows = append(rows, []string{p, cfg.Rules[p]})
			}
			ui.PrintTable(os.Stdout, []string{"PATH", "PROFILE"}, rows, nil)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output as JSON")
	return cmd
}

func newAutoRemoveCmd() *cobra.Command {
	var force bool
	cmd := &cobra.Command{
		Use:   "remove <path>",
		Short: "Remove an auto-switch rule",
		Example: `  gpm auto remove ~/work
  gpm auto remove ~/work --force`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			key, absPath, err := gitcfg.NormalizeRuleKey(args[0])
			if err != nil {
				return err
			}
			if _, exists := cfg.Rules[key]; !exists {
				return fmt.Errorf("no auto-switch rule for %s (see 'gpm auto list')", absPath)
			}

			ok, err := confirmOrForce(force, fmt.Sprintf("Remove auto-switch rule for %s?", absPath))
			if err != nil {
				return err
			}
			if !ok {
				_, _ = fmt.Fprintln(cmd.OutOrStdout(), "Aborted.")
				return nil
			}

			cfg.RemoveRule(key)
			if err := saveConfig(cfg); err != nil {
				return err
			}
			if err := runSync(cfg); err != nil {
				return fmt.Errorf("rule removed, but syncing gitconfig failed: %w", err)
			}
			ui.Successf("Removed auto-switch rule for %s", absPath)
			return nil
		},
	}
	cmd.Flags().BoolVarP(&force, "force", "f", false, "Skip confirmation")
	return cmd
}
