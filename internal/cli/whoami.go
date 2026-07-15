package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
)

func newWhoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "whoami",
		Short:   "Print the effective git identity as \"name <email>\"",
		Example: `  gpm whoami`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			email, err := gitcfg.GetEffective("user.email")
			if err != nil {
				if errors.Is(err, gitcfg.ErrNotFound) {
					_, _ = fmt.Fprintln(cmd.OutOrStdout(), "(no git identity configured)")
					return nil
				}
				return err
			}
			name, _ := gitcfg.GetEffective("user.name")
			_, _ = fmt.Fprintf(cmd.OutOrStdout(), "%s <%s>\n", name, email)
			return nil
		},
	}
}
