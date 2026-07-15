package gitcfg

import (
	"fmt"
	"os"
	"path/filepath"
)

// ProfileInfo is the subset of profile data needed to render a per-profile
// gitconfig file. Kept separate from internal/profile.Profile so this
// package has no dependency on it.
type ProfileInfo struct {
	Name   string
	Email  string
	SSHKey string // absolute path, already expanded
	GPGKey string
}

// Sync regenerates every per-profile gitconfig file under configDir and
// rewrites the gpm managed includeIf block in the global gitconfig to
// match rules. Stale per-profile gitconfig files (profiles that used to
// exist but were removed) are deleted.
func Sync(profiles map[string]ProfileInfo, rules map[string]string, configDir string) error {
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return fmt.Errorf("creating %s: %w", configDir, err)
	}

	for name, p := range profiles {
		path := filepath.Join(configDir, name+".gitconfig")
		if err := WriteProfileGitconfig(path, p.Name, p.Email, p.SSHKey, p.GPGKey); err != nil {
			return err
		}
	}

	if err := pruneStaleGitconfigs(configDir, profiles); err != nil {
		return err
	}

	body, err := BuildIncludeIfBody(rules, func(name string) (string, error) {
		if _, ok := profiles[name]; !ok {
			return "", fmt.Errorf("no such profile")
		}
		return filepath.Join(configDir, name+".gitconfig"), nil
	})
	if err != nil {
		return err
	}

	globalPath, err := GlobalConfigPath()
	if err != nil {
		return err
	}
	return WriteManagedBlock(globalPath, body)
}

func pruneStaleGitconfigs(configDir string, profiles map[string]ProfileInfo) error {
	entries, err := os.ReadDir(configDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("reading %s: %w", configDir, err)
	}
	const suffix = ".gitconfig"
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if len(name) <= len(suffix) || name[len(name)-len(suffix):] != suffix {
			continue
		}
		profileName := name[:len(name)-len(suffix)]
		if _, ok := profiles[profileName]; ok {
			continue
		}
		_ = os.Remove(filepath.Join(configDir, name))
	}
	return nil
}
