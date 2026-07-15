package cli

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

type listProfileJSON struct {
	Name        string   `json:"name"`
	FullName    string   `json:"full_name"`
	Email       string   `json:"email"`
	SSHKey      string   `json:"ssh_key,omitempty"`
	GPGKey      string   `json:"gpg_key,omitempty"`
	Description string   `json:"description,omitempty"`
	Hosts       []string `json:"hosts,omitempty"`
	Active      bool     `json:"active"`
}

func newListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all profiles",
		Example: `  gpm list
  gpm ls --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}

			activeEmail, _ := gitcfg.GetEffective("user.email")

			names := cfg.Names()
			out := make([]listProfileJSON, 0, len(names))
			for _, n := range names {
				p := cfg.Profiles[n]
				out = append(out, listProfileJSON{
					Name: n, FullName: p.Name, Email: p.Email, SSHKey: p.SSHKey,
					GPGKey: p.GPGKey, Description: p.Description, Hosts: p.Hosts,
					Active: activeEmail != "" && p.Email == activeEmail,
				})
			}

			if asJSON {
				return printJSON(cmd.OutOrStdout(), out)
			}

			if len(out) == 0 {
				cmd.Println("No profiles yet. Create one with 'gpm add'.")
				return nil
			}

			headers := []string{"", "PROFILE", "NAME", "EMAIL", "HOSTS", "DESCRIPTION"}
			rows := make([][]string, 0, len(out))
			activeIdx := -1
			for i, p := range out {
				mark := ""
				if p.Active {
					mark = "*"
					activeIdx = i
				}
				rows = append(rows, []string{mark, p.Name, p.FullName, p.Email, joinHosts(p.Hosts), p.Description})
			}
			ui.PrintTable(os.Stdout, headers, rows, func(row int) bool { return row == activeIdx })
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output as JSON")
	return cmd
}
