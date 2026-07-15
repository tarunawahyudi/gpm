// Package gitcfg wraps git-config interactions: reading/writing local and
// global config, the gpm managed block in ~/.gitconfig, and includeIf
// generation for auto-switching.
package gitcfg

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrNotFound is returned when a requested git config key has no value.
var ErrNotFound = errors.New("git config key not found")

// Scope selects which git config file a read/write operates on.
type Scope string

const (
	ScopeLocal  Scope = "--local"
	ScopeGlobal Scope = "--global"
)

func run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return strings.TrimRight(string(out), "\n"), fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimRight(string(out), "\n"), nil
}

// GitAvailable reports whether a usable git binary is on PATH.
func GitAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// GitVersion returns the output of `git --version`.
func GitVersion() (string, error) {
	return run("--version")
}

// InRepo reports whether the current directory is inside a git work tree.
func InRepo() bool {
	out, err := run("rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(out) == "true"
}

// GitDir returns the absolute path to the current repo's .git directory.
func GitDir() (string, error) {
	out, err := run("rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", fmt.Errorf("not inside a git repository")
	}
	return out, nil
}

// RepoRoot returns the working tree root of the current repo.
func RepoRoot() (string, error) {
	out, err := run("rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("not inside a git repository")
	}
	return out, nil
}

// Get reads a single config value at the given scope. Returns ErrNotFound
// if unset.
func Get(scope Scope, key string) (string, error) {
	out, err := run("config", string(scope), "--get", key)
	if err != nil {
		return "", ErrNotFound
	}
	return out, nil
}

// GetEffective reads the effective value of a key across all scopes
// (local overrides global overrides system).
func GetEffective(key string) (string, error) {
	out, err := run("config", "--get", key)
	if err != nil {
		return "", ErrNotFound
	}
	return out, nil
}

// Origin describes where an effective config value was actually set.
type Origin struct {
	Kind string // "local", "global", "include", "system", "unknown"
	File string
}

// GetEffectiveWithOrigin resolves the effective value of key and identifies
// which file provided it, distinguishing local repo config, the global
// gitconfig itself, and files pulled in via includeIf (e.g. a gpm
// per-profile gitconfig).
func GetEffectiveWithOrigin(key string) (string, Origin, error) {
	out, err := run("config", "--show-origin", "--get", key)
	if err != nil {
		return "", Origin{}, ErrNotFound
	}
	parts := strings.SplitN(out, "\t", 2)
	if len(parts) != 2 {
		return "", Origin{}, fmt.Errorf("unexpected git config --show-origin output: %q", out)
	}
	originRaw, value := parts[0], parts[1]
	file := strings.TrimPrefix(originRaw, "file:")

	var kind string
	switch {
	case originRaw == "command line", strings.HasPrefix(originRaw, "command line:"):
		kind = "command-line"
	case originRaw == "standard input", originRaw == "blob":
		kind = "unknown"
	default:
		gitDir, gdErr := GitDir()
		globalPath, gErr := GlobalConfigPath()
		absFile := file
		switch {
		case gdErr == nil && samePath(absFile, gitDir+"/config"):
			kind = "local"
		case gErr == nil && samePath(absFile, globalPath):
			kind = "global"
		default:
			kind = "include"
		}
	}
	return value, Origin{Kind: kind, File: file}, nil
}

// Set writes a config value at the given scope.
func Set(scope Scope, key, value string) error {
	_, err := run("config", string(scope), "--", key, value)
	if err != nil {
		return fmt.Errorf("setting %s at %s scope: %w", key, strings.TrimPrefix(string(scope), "--"), err)
	}
	return nil
}

// Unset removes a config key at the given scope. It is not an error if the
// key was already unset.
func Unset(scope Scope, key string) error {
	_, err := run("config", string(scope), "--unset-all", key)
	if err != nil {
		// git returns exit code 5 when the key doesn't exist; treat as success.
		if _, getErr := Get(scope, key); errors.Is(getErr, ErrNotFound) {
			return nil
		}
		return fmt.Errorf("unsetting %s at %s scope: %w", key, strings.TrimPrefix(string(scope), "--"), err)
	}
	return nil
}

// PruneEmptySectionIfEmpty removes a git config section entirely if it has
// no keys left (git leaves a dangling "[section]" header after the last key
// in it is unset). Used to keep ~/.gitconfig clean after uninstalling
// gpm-managed settings such as core.hooksPath.
func PruneEmptySectionIfEmpty(scope Scope, section string) error {
	_, err := run("config", string(scope), "--get-regexp", "^"+section+"\\.")
	if err == nil {
		// section still has keys; leave it alone
		return nil
	}
	_, err = run("config", string(scope), "--remove-section", section)
	if err != nil {
		// nothing to remove (section didn't exist at all) is not an error
		return nil
	}
	return nil
}

// RemoteURL returns the URL configured for the given remote name in the
// current repo (empty string if not set).
func RemoteURL(remote string) (string, error) {
	out, err := run("config", "--get", "remote."+remote+".url")
	if err != nil {
		return "", ErrNotFound
	}
	return out, nil
}

// Remotes lists all remote names configured in the current repo.
func Remotes() ([]string, error) {
	out, err := run("remote")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(out) == "" {
		return nil, nil
	}
	return strings.Split(out, "\n"), nil
}
