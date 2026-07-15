package cli

import (
	"github.com/spf13/cobra"
)

func newCompletionCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion <bash|zsh|fish|powershell>",
		Short: "Generate a shell completion script",
		Long: `To load completions:

Bash:
  source <(gpm completion bash)
  # or, to load for every session:
  gpm completion bash > /etc/bash_completion.d/gpm

Zsh:
  gpm completion zsh > "${fpath[1]}/_gpm"

Fish:
  gpm completion fish > ~/.config/fish/completions/gpm.fish

PowerShell:
  gpm completion powershell | Out-String | Invoke-Expression`,
		Example: `  gpm completion bash
  gpm completion zsh > "${fpath[1]}/_gpm"`,
		ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
		Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
		RunE: func(cmd *cobra.Command, args []string) error {
			root := cmd.Root()
			out := cmd.OutOrStdout()
			switch args[0] {
			case "bash":
				return root.GenBashCompletion(out)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			case "powershell":
				return root.GenPowerShellCompletionWithDesc(out)
			}
			return nil
		},
	}
	return cmd
}
