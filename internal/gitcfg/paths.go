package gitcfg

import (
	"os"
	"path/filepath"
	"strings"
)

// GlobalConfigPath returns the path gpm treats as "the" global gitconfig
// file: $GIT_CONFIG_GLOBAL if set, otherwise ~/.gitconfig. gpm always
// writes its includeIf managed block here, matching git's default resolution
// when no XDG git config is in use.
func GlobalConfigPath() (string, error) {
	if v := os.Getenv("GIT_CONFIG_GLOBAL"); v != "" {
		return v, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gitconfig"), nil
}

// ExpandHome expands a leading ~ or ~/ to the user's home directory.
func ExpandHome(path string) (string, error) {
	if path == "~" {
		return os.UserHomeDir()
	}
	if strings.HasPrefix(path, "~/") || strings.HasPrefix(path, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, path[2:]), nil
	}
	return path, nil
}

// CollapseHome replaces a leading home-directory prefix with ~, the inverse
// of ExpandHome, for readable storage in profiles.toml.
func CollapseHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	home = filepath.Clean(home)
	path = filepath.Clean(path)
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+string(filepath.Separator)) {
		return "~" + path[len(home):]
	}
	return path
}

func samePath(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if absA, err := filepath.Abs(a); err == nil {
		a = absA
	}
	if absB, err := filepath.Abs(b); err == nil {
		b = absB
	}
	if evalA, err := filepath.EvalSymlinks(a); err == nil {
		a = evalA
	}
	if evalB, err := filepath.EvalSymlinks(b); err == nil {
		b = evalB
	}
	return a == b
}
