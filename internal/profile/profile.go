// Package profile implements the gpm profile model and CRUD operations
// against the TOML-backed profile store (~/.config/gpm/profiles.toml).
package profile

import (
	"fmt"
	"regexp"
	"sort"
)

const CurrentVersion = 1

// Profile is a single git identity managed by gpm.
type Profile struct {
	Name        string   `toml:"name"`
	Email       string   `toml:"email"`
	SSHKey      string   `toml:"ssh_key,omitempty"`
	GPGKey      string   `toml:"gpg_key,omitempty"`
	Description string   `toml:"description,omitempty"`
	Hosts       []string `toml:"hosts,omitempty"`
}

// Config is the full contents of profiles.toml.
type Config struct {
	Version  int                `toml:"version"`
	Profiles map[string]Profile `toml:"profiles"`
	Rules    map[string]string  `toml:"rules"`
}

var nameRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

// ValidateName reports whether a profile name is well-formed.
func ValidateName(name string) error {
	if name == "" {
		return fmt.Errorf("profile name cannot be empty")
	}
	if !nameRe.MatchString(name) {
		return fmt.Errorf("invalid profile name %q: use letters, digits, '-' or '_', starting with a letter or digit", name)
	}
	return nil
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// ValidateEmail reports whether an email address looks well-formed.
func ValidateEmail(email string) error {
	if email == "" {
		return fmt.Errorf("email cannot be empty")
	}
	if !emailRe.MatchString(email) {
		return fmt.Errorf("invalid email address %q", email)
	}
	return nil
}

func NewConfig() *Config {
	return &Config{
		Version:  CurrentVersion,
		Profiles: map[string]Profile{},
		Rules:    map[string]string{},
	}
}

// Get returns the profile named name, or ok=false if it doesn't exist.
func (c *Config) Get(name string) (Profile, bool) {
	p, ok := c.Profiles[name]
	return p, ok
}

// Names returns all profile names sorted alphabetically.
func (c *Config) Names() []string {
	names := make([]string, 0, len(c.Profiles))
	for n := range c.Profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// Add inserts a new profile. Returns an error if it already exists or fails validation.
func (c *Config) Add(name string, p Profile) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if err := ValidateEmail(p.Email); err != nil {
		return err
	}
	if p.Name == "" {
		return fmt.Errorf("name cannot be empty")
	}
	if _, exists := c.Profiles[name]; exists {
		return fmt.Errorf("profile %q already exists (use 'gpm edit %s' to change it)", name, name)
	}
	if c.Profiles == nil {
		c.Profiles = map[string]Profile{}
	}
	c.Profiles[name] = p
	return nil
}

// Set overwrites an existing profile (used by edit).
func (c *Config) Set(name string, p Profile) error {
	if err := ValidateEmail(p.Email); err != nil {
		return err
	}
	if _, exists := c.Profiles[name]; !exists {
		return fmt.Errorf("profile %q not found", name)
	}
	c.Profiles[name] = p
	return nil
}

// Remove deletes a profile and any rules pointing at it. Returns the removed
// rule paths so callers can report or undo includeIf cleanup.
func (c *Config) Remove(name string) ([]string, error) {
	if _, exists := c.Profiles[name]; !exists {
		return nil, fmt.Errorf("profile %q not found", name)
	}
	delete(c.Profiles, name)
	var removedRules []string
	for path, prof := range c.Rules {
		if prof == name {
			removedRules = append(removedRules, path)
			delete(c.Rules, path)
		}
	}
	sort.Strings(removedRules)
	return removedRules, nil
}

// Rename renames a profile in place, updating any rules that reference it.
func (c *Config) Rename(oldName, newName string) error {
	if err := ValidateName(newName); err != nil {
		return err
	}
	p, exists := c.Profiles[oldName]
	if !exists {
		return fmt.Errorf("profile %q not found", oldName)
	}
	if _, exists := c.Profiles[newName]; exists {
		return fmt.Errorf("profile %q already exists", newName)
	}
	delete(c.Profiles, oldName)
	c.Profiles[newName] = p
	for path, prof := range c.Rules {
		if prof == oldName {
			c.Rules[path] = newName
		}
	}
	return nil
}

// SetRule adds or overwrites an auto-switch rule.
func (c *Config) SetRule(path, profileName string) error {
	if _, exists := c.Profiles[profileName]; !exists {
		return fmt.Errorf("profile %q not found (create it first with 'gpm add %s')", profileName, profileName)
	}
	if c.Rules == nil {
		c.Rules = map[string]string{}
	}
	c.Rules[path] = profileName
	return nil
}

// RemoveRule deletes an auto-switch rule. Returns false if it didn't exist.
func (c *Config) RemoveRule(path string) bool {
	if _, exists := c.Rules[path]; !exists {
		return false
	}
	delete(c.Rules, path)
	return true
}

// RulePaths returns all rule paths sorted alphabetically.
func (c *Config) RulePaths() []string {
	paths := make([]string, 0, len(c.Rules))
	for p := range c.Rules {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	return paths
}
