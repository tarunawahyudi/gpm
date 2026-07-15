package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/tarunawahyudi/gpm/internal/profile"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

func loadConfig() (*profile.Config, error) {
	cfg, err := profile.Load()
	if err != nil {
		return nil, fmt.Errorf("loading profiles: %w", err)
	}
	return cfg, nil
}

func saveConfig(cfg *profile.Config) error {
	if err := profile.Save(cfg); err != nil {
		return fmt.Errorf("saving profiles: %w", err)
	}
	return nil
}

func requireProfile(cfg *profile.Config, name string) (profile.Profile, error) {
	p, ok := cfg.Get(name)
	if !ok {
		return profile.Profile{}, fmt.Errorf("profile %q not found (see 'gpm list')", name)
	}
	return p, nil
}

func printJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// confirmOrForce returns true if the action should proceed: immediately if
// force is set, otherwise via an interactive confirmation prompt. In a
// non-interactive context without --force, it errors rather than guessing.
func confirmOrForce(force bool, prompt string) (bool, error) {
	if force {
		return true, nil
	}
	if !ui.IsInteractive() {
		return false, fmt.Errorf("this is a destructive action and requires confirmation; re-run with --force")
	}
	return ui.Confirm(prompt)
}

func splitHosts(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func joinHosts(hosts []string) string {
	return strings.Join(hosts, ", ")
}
