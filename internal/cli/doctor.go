package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/guard"
	"github.com/tarunawahyudi/gpm/internal/profile"
	"github.com/tarunawahyudi/gpm/internal/ui"
)

type doctorCheck struct {
	Name    string `json:"name"`
	Status  string `json:"status"` // ok, warn, fail
	Message string `json:"message"`
}

func newDoctorCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Diagnose gpm's setup: git version, config integrity, includeIf sync, SSH key permissions, guard hooks",
		Example: `  gpm doctor
  gpm doctor --json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			checks := runDoctorChecks()
			if asJSON {
				return printJSON(cmd.OutOrStdout(), checks)
			}
			w := cmd.OutOrStdout()
			failed := 0
			for _, c := range checks {
				_, _ = fmt.Fprintf(w, "%s %-20s %s\n", statusGlyph(c.Status), c.Name, c.Message)
				if c.Status == "fail" {
					failed++
				}
			}
			if failed > 0 {
				return fmt.Errorf("%d check(s) failed", failed)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Output as JSON")
	return cmd
}

func statusGlyph(status string) string {
	glyph := "✗"
	color := lipgloss.Color("196")
	switch status {
	case "ok":
		glyph, color = "✓", lipgloss.Color("42")
	case "warn":
		glyph, color = "!", lipgloss.Color("214")
	}
	if !ui.ColorEnabled() {
		return glyph
	}
	return lipgloss.NewStyle().Foreground(color).Render(glyph)
}

func runDoctorChecks() []doctorCheck {
	var checks []doctorCheck

	if !gitcfg.GitAvailable() {
		checks = append(checks, doctorCheck{"git", "fail", "git binary not found on PATH"})
	} else if v, err := gitcfg.GitVersion(); err != nil {
		checks = append(checks, doctorCheck{"git", "fail", "could not run 'git --version'"})
	} else {
		checks = append(checks, doctorCheck{"git", "ok", v})
	}

	cfg, err := profile.Load()
	path, _ := profile.ProfilesPath()
	if err != nil {
		checks = append(checks, doctorCheck{"profiles.toml", "fail", fmt.Sprintf("%s: %s", path, err)})
		return checks
	}
	checks = append(checks, doctorCheck{"profiles.toml", "ok", fmt.Sprintf("%d profile(s) at %s", len(cfg.Profiles), path)})

	configDir, _ := profile.ConfigDir()
	globalPath, _ := gitcfg.GlobalConfigPath()
	expectedBody, err := gitcfg.BuildIncludeIfBody(cfg.Rules, func(name string) (string, error) {
		return filepath.Join(configDir, name+".gitconfig"), nil
	})
	switch {
	case err != nil:
		checks = append(checks, doctorCheck{"includeIf", "fail", err.Error()})
	case len(cfg.Rules) == 0:
		checks = append(checks, doctorCheck{"includeIf", "ok", "no auto-switch rules configured"})
	default:
		actualBody, found, _ := gitcfg.ReadManagedBlock(globalPath)
		switch {
		case !found:
			checks = append(checks, doctorCheck{"includeIf", "warn", "rules exist but no managed block found in " + globalPath + " (run 'gpm sync')"})
		case actualBody != expectedBody:
			checks = append(checks, doctorCheck{"includeIf", "warn", "managed block is out of sync with profiles.toml (run 'gpm sync')"})
		default:
			checks = append(checks, doctorCheck{"includeIf", "ok", fmt.Sprintf("%d rule(s) in sync at %s", len(cfg.Rules), globalPath)})
		}
	}

	for _, name := range cfg.Names() {
		p := cfg.Profiles[name]
		if p.SSHKey == "" {
			continue
		}
		keyPath, err := gitcfg.ExpandHome(p.SSHKey)
		if err != nil {
			checks = append(checks, doctorCheck{"ssh-key:" + name, "warn", err.Error()})
			continue
		}
		info, err := os.Stat(keyPath)
		if err != nil {
			checks = append(checks, doctorCheck{"ssh-key:" + name, "warn", fmt.Sprintf("%s: %s", keyPath, err)})
			continue
		}
		if runtime.GOOS == "windows" {
			checks = append(checks, doctorCheck{"ssh-key:" + name, "ok", keyPath})
			continue
		}
		perm := info.Mode().Perm()
		if perm&0o077 != 0 {
			checks = append(checks, doctorCheck{"ssh-key:" + name, "warn", fmt.Sprintf("%s has permission %#o, expected 600", keyPath, perm)})
		} else {
			checks = append(checks, doctorCheck{"ssh-key:" + name, "ok", fmt.Sprintf("%s (%#o)", keyPath, perm)})
		}
	}

	status, err := guard.GetStatus(configDir)
	switch {
	case err != nil:
		checks = append(checks, doctorCheck{"guard", "warn", err.Error()})
	case status.ManagedByGPM:
		checks = append(checks, doctorCheck{"guard", "ok", "installed at " + status.HooksPath})
	case status.HooksPath != "":
		checks = append(checks, doctorCheck{"guard", "warn", "a different core.hooksPath is active: " + status.HooksPath})
	default:
		checks = append(checks, doctorCheck{"guard", "warn", "not installed (run 'gpm guard install')"})
	}

	return checks
}
