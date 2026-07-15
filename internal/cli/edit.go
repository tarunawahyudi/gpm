package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newEditCmd() *cobra.Command {
	var name, email, sshKey, gpgKey, description string
	var hosts []string

	cmd := &cobra.Command{
		Use:   "edit <name>",
		Short: "Edit an existing profile",
		Example: `  gpm edit kantor
  gpm edit kantor --email new@ktr.co.id --host gitlab.ktr.co.id`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			key := args[0]
			p, err := requireProfile(cfg, key)
			if err != nil {
				return err
			}

			flagsGiven := cmd.Flags().Changed("name") || cmd.Flags().Changed("email") ||
				cmd.Flags().Changed("ssh-key") || cmd.Flags().Changed("gpg-key") ||
				cmd.Flags().Changed("host") || cmd.Flags().Changed("description")

			if !flagsGiven {
				if !ui.IsInteractive() {
					return NewUsageError("no flags provided; pass at least one of --name/--email/--ssh-key/--gpg-key/--host/--description, or run interactively")
				}
				form := &ui.ProfileForm{
					Name: p.Name, Email: p.Email, SSHKey: p.SSHKey, GPGKey: p.GPGKey,
					Description: p.Description, Hosts: joinHosts(p.Hosts),
				}
				if err := ui.RunProfileForm(key, form); err != nil {
					return fmt.Errorf("prompt cancelled: %w", err)
				}
				p.Name, p.Email, p.SSHKey, p.GPGKey, p.Description = form.Name, form.Email, form.SSHKey, form.GPGKey, form.Description
				p.Hosts = splitHosts(form.Hosts)
			} else {
				if cmd.Flags().Changed("name") {
					p.Name = name
				}
				if cmd.Flags().Changed("email") {
					p.Email = email
				}
				if cmd.Flags().Changed("ssh-key") {
					p.SSHKey = sshKey
				}
				if cmd.Flags().Changed("gpg-key") {
					p.GPGKey = gpgKey
				}
				if cmd.Flags().Changed("description") {
					p.Description = description
				}
				if cmd.Flags().Changed("host") {
					p.Hosts = hosts
				}
			}

			if err := cfg.Set(key, p); err != nil {
				return err
			}
			if err := saveConfig(cfg); err != nil {
				return err
			}
			if err := runSync(cfg); err != nil {
				return fmt.Errorf("profile saved, but syncing gitconfig failed: %w", err)
			}
			ui.Successf("Updated profile %q", key)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Display name (git user.name)")
	cmd.Flags().StringVar(&email, "email", "", "Email address (git user.email)")
	cmd.Flags().StringVar(&sshKey, "ssh-key", "", "Path to SSH private key")
	cmd.Flags().StringVar(&gpgKey, "gpg-key", "", "GPG signing key ID")
	cmd.Flags().StringVar(&description, "description", "", "Short description of this profile")
	cmd.Flags().StringSliceVar(&hosts, "host", nil, "Remote host this profile owns (repeatable; replaces the existing list)")

	return cmd
}
