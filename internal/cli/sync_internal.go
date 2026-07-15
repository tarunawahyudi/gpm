package cli

import (
	"github.com/tarunawahyudi/gpm/internal/gitcfg"
	"github.com/tarunawahyudi/gpm/internal/profile"
)

// runSync regenerates every per-profile gitconfig file and the managed
// includeIf block in the global gitconfig from the current profiles.toml.
// Called after any mutation that could affect either (add/edit/remove/
// rename/auto/auto remove), and directly by `gpm sync`.
func runSync(cfg *profile.Config) error {
	dir, err := profile.ConfigDir()
	if err != nil {
		return err
	}
	infos := make(map[string]gitcfg.ProfileInfo, len(cfg.Profiles))
	for name, p := range cfg.Profiles {
		infos[name] = gitcfg.ProfileInfo{Name: p.Name, Email: p.Email, SSHKey: p.SSHKey, GPGKey: p.GPGKey}
	}
	return gitcfg.Sync(infos, cfg.Rules, dir)
}
