package cli

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/profile"
)

type currentJSON struct {
	Profile string `json:"profile,omitempty"`
	Name    string `json:"name,omitempty"`
	Email   string `json:"email,omitempty"`
	Source  string `json:"source"` // local, global, include, unknown, none
	File    string `json:"file,omitempty"`
}

func newCurrentCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:     "current",
		Aliases: []string{"c"},
		Short:   "Show the effective profile in the current directory and where it came from",
		Example: `  gpm current
  gpm c --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}

			email, origin, err := gitcfg.GetEffectiveWithOrigin("user.email")
			if err != nil {
				if errors.Is(err, gitcfg.ErrNotFound) {
					out := currentJSON{Source: "none"}
					if asJSON {
						return printJSON(cmd.OutOrStdout(), out)
					}
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "No git identity configured here (neither local nor global user.email is set).")
					return nil
				}
				return err
			}
			name, _ := gitcfg.GetEffective("user.name")

			profileName := matchProfileFromOrigin(cfg, email, origin)

			out := currentJSON{Profile: profileName, Name: name, Email: email, Source: origin.Kind, File: origin.File}
			if asJSON {
				return printJSON(cmd.OutOrStdout(), out)
			}

			w := cmd.OutOrStdout()
			if profileName != "" {
				_, _ = fmt.Fprintf(w, "Active profile: %s\n", profileName)
			} else {
				_, _ = fmt.Fprintln(w, "Active profile: (none matched in profiles.toml)")
			}
			_, _ = fmt.Fprintf(w, "Identity:       %s <%s>\n", name, email)
			_, _ = fmt.Fprintf(w, "Source:         %s\n", describeOrigin(origin))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output as JSON")
	return cmd
}

func matchProfileFromOrigin(cfg *profile.Config, email string, origin gitcfg.Origin) string {
	if origin.Kind == "include" {
		base := filepath.Base(origin.File)
		name := strings.TrimSuffix(base, ".gitconfig")
		if _, ok := cfg.Get(name); ok {
			return name
		}
	}
	for _, name := range cfg.Names() {
		p, _ := cfg.Get(name)
		if strings.EqualFold(p.Email, email) {
			return name
		}
	}
	return ""
}

func describeOrigin(o gitcfg.Origin) string {
	switch o.Kind {
	case "local":
		return fmt.Sprintf("local repo config (%s)", o.File)
	case "global":
		return fmt.Sprintf("global gitconfig (%s)", o.File)
	case "include":
		return fmt.Sprintf("conditional include (%s)", o.File)
	default:
		return fmt.Sprintf("%s (%s)", o.Kind, o.File)
	}
}
