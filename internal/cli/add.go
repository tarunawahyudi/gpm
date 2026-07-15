package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/profile"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func newAddCmd() *cobra.Command {
	var name, email, sshKey, gpgKey, description string
	var hosts []string

	cmd := &cobra.Command{
		Use:     "add [profile-name]",
		Aliases: []string{"new"},
		Short:   "Create a new git profile",
		Example: `  gpm add
  gpm add kantor --name "Taruna W" --email taruna@ktr.co.id --ssh-key ~/.ssh/id_ed25519_kantor --host gitlab.ktr.co.id`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}

			var key string
			if len(args) == 1 {
				key = args[0]
			}

			nonInteractive := cmd.Flags().Changed("name") || cmd.Flags().Changed("email") ||
				cmd.Flags().Changed("ssh-key") || cmd.Flags().Changed("gpg-key") ||
				cmd.Flags().Changed("host") || cmd.Flags().Changed("description")

			if key == "" && !nonInteractive && !ui.IsInteractive() {
				return NewUsageError("profile name is required (non-interactive context): gpm add <name> --name ... --email ...")
			}

			if key == "" || !nonInteractive {
				if !ui.IsInteractive() {
					return NewUsageError("missing required flags for non-interactive use: --name and --email are required")
				}
				form := &ui.ProfileForm{
					Name:        name,
					Email:       email,
					SSHKey:      sshKey,
					GPGKey:      gpgKey,
					Description: description,
					Hosts:       joinHosts(hosts),
				}
				if key == "" {
					fmt.Println("Let's create a new git profile.")
					var err error
					key, err = promptProfileKey()
					if err != nil {
						return fmt.Errorf("prompt cancelled: %w", err)
					}
				}
				if err := ui.RunProfileForm(key, form); err != nil {
					return fmt.Errorf("prompt cancelled: %w", err)
				}
				name, email, sshKey, gpgKey, description = form.Name, form.Email, form.SSHKey, form.GPGKey, form.Description
				hosts = splitHosts(form.Hosts)
			} else {
				if name == "" || email == "" {
					return NewUsageError("--name and --email are required in non-interactive mode")
				}
			}

			p := profile.Profile{
				Name:        name,
				Email:       email,
				SSHKey:      sshKey,
				GPGKey:      gpgKey,
				Description: description,
				Hosts:       hosts,
			}
			if err := cfg.Add(key, p); err != nil {
				return err
			}
			if err := saveConfig(cfg); err != nil {
				return err
			}
			if err := runSync(cfg); err != nil {
				return fmt.Errorf("profile saved, but syncing gitconfig failed: %w", err)
			}

			ui.Successf("Created profile %q (%s <%s>)", key, name, email)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Display name (git user.name)")
	cmd.Flags().StringVar(&email, "email", "", "Email address (git user.email)")
	cmd.Flags().StringVar(&sshKey, "ssh-key", "", "Path to SSH private key")
	cmd.Flags().StringVar(&gpgKey, "gpg-key", "", "GPG signing key ID")
	cmd.Flags().StringVar(&description, "description", "", "Short description of this profile")
	cmd.Flags().StringSliceVar(&hosts, "host", nil, "Remote host this profile owns (repeatable)")

	return cmd
}

func promptProfileKey() (string, error) {
	for {
		key, err := ui.RunKeyPrompt("Profile name (short identifier, e.g. \"kantor\")")
		if err != nil {
			return "", err
		}
		if err := profile.ValidateName(key); err != nil {
			fmt.Printf("  %s\n", err)
			continue
		}
		return key, nil
	}
}
