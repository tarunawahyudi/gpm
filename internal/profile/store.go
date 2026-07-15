package profile

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/BurntSushi/toml"
)

// ConfigDir returns the directory gpm stores its config in:
// ~/.config/gpm on Unix (respecting $XDG_CONFIG_HOME), %APPDATA%\gpm on Windows.
func ConfigDir() (string, error) {
	if runtime.GOOS == "windows" {
		appData := os.Getenv("APPDATA")
		if appData == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("resolving config dir: %w", err)
			}
			appData = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(appData, "gpm"), nil
	}

	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "gpm"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving config dir: %w", err)
	}
	return filepath.Join(home, ".config", "gpm"), nil
}

// ProfilesPath returns the full path to profiles.toml.
func ProfilesPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "profiles.toml"), nil
}

// ProfileGitconfigPath returns the path to the per-profile gitconfig file
// used by includeIf blocks, e.g. ~/.config/gpm/kantor.gitconfig.
func ProfileGitconfigPath(profileName string) (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, profileName+".gitconfig"), nil
}

// Load reads profiles.toml from disk. If the file does not exist, an empty
// Config (version 1) is returned without error.
func Load() (*Config, error) {
	path, err := ProfilesPath()
	if err != nil {
		return nil, err
	}
	return LoadFrom(path)
}

// LoadFrom reads a Config from an explicit path (used by tests).
func LoadFrom(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewConfig(), nil
		}
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	cfg := NewConfig()
	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}
	if cfg.Rules == nil {
		cfg.Rules = map[string]string{}
	}
	if cfg.Version == 0 {
		cfg.Version = CurrentVersion
	}
	return cfg, nil
}

// Save writes the Config to profiles.toml atomically (write to a temp file
// in the same directory, then rename).
func Save(cfg *Config) error {
	path, err := ProfilesPath()
	if err != nil {
		return err
	}
	return SaveTo(path, cfg)
}

// SaveTo writes a Config to an explicit path (used by tests).
func SaveTo(path string, cfg *Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating config dir %s: %w", dir, err)
	}

	tmp, err := os.CreateTemp(dir, ".profiles-*.toml.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()

	enc := toml.NewEncoder(tmp)
	if err := enc.Encode(cfg); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("encoding profiles: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("writing profiles: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return fmt.Errorf("setting permissions: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("saving %s: %w", path, err)
	}
	return nil
}

// Exists reports whether profiles.toml has been created yet.
func Exists() (bool, error) {
	path, err := ProfilesPath()
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
