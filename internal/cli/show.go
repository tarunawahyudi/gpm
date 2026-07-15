package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
)

func newShowCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "show <name>",
		Short: "Show details of a single profile",
		Example: `  gpm show kantor
  gpm show pribadi --json`,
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

			activeEmail, _ := gitcfg.GetEffective("user.email")

			if asJSON {
				out := listProfileJSON{
					Name: args[0], FullName: p.Name, Email: p.Email, SSHKey: p.SSHKey,
					GPGKey: p.GPGKey, Description: p.Description, Hosts: p.Hosts,
					Active: activeEmail != "" && p.Email == activeEmail,
				}
				return printJSON(cmd.OutOrStdout(), out)
			}

			w := cmd.OutOrStdout()
			_, _ = fmt.Fprintf(w, "Profile:     %s\n", args[0])
			_, _ = fmt.Fprintf(w, "Name:        %s\n", p.Name)
			_, _ = fmt.Fprintf(w, "Email:       %s\n", p.Email)
			if p.SSHKey != "" {
				_, _ = fmt.Fprintf(w, "SSH key:     %s\n", p.SSHKey)
			}
			if p.GPGKey != "" {
				_, _ = fmt.Fprintf(w, "GPG key:     %s\n", p.GPGKey)
			}
			if p.Description != "" {
				_, _ = fmt.Fprintf(w, "Description: %s\n", p.Description)
			}
			if len(p.Hosts) > 0 {
				_, _ = fmt.Fprintf(w, "Hosts:       %s\n", joinHosts(p.Hosts))
			}
			var rules []string
			for path, prof := range cfg.Rules {
				if prof == args[0] {
					rules = append(rules, path)
				}
			}
			if len(rules) > 0 {
				_, _ = fmt.Fprintf(w, "Auto rules:  %s\n", joinHosts(rules))
			}
			if activeEmail != "" && p.Email == activeEmail {
				_, _ = fmt.Fprintf(w, "Active:      yes\n")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output as JSON")
	return cmd
}
