// Package guard implements the pre-commit/pre-push identity guard: it
// matches the effective git identity against the remote host a profile
// claims, and manages the hooks that enforce this at commit/push time.
package guard

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
)

// ProfileHosts is the subset of profile data needed for host matching.
type ProfileHosts struct {
	Email string
	Hosts []string
}

// ExtractHost pulls the hostname out of a git remote URL, supporting
// https://, ssh://, and scp-like (git@host:path) syntaxes.
func ExtractHost(remoteURL string) (string, error) {
	remoteURL = strings.TrimSpace(remoteURL)
	if remoteURL == "" {
		return "", fmt.Errorf("empty remote URL")
	}

	if !strings.Contains(remoteURL, "://") {
		// scp-like syntax: [user@]host:path (no scheme, colon before any slash)
		if idx := strings.Index(remoteURL, ":"); idx > 0 && !strings.Contains(remoteURL[:idx], "/") {
			hostPart := remoteURL[:idx]
			if at := strings.LastIndex(hostPart, "@"); at >= 0 {
				hostPart = hostPart[at+1:]
			}
			if hostPart != "" {
				return hostPart, nil
			}
		}
	}

	u, err := url.Parse(remoteURL)
	if err != nil {
		return "", fmt.Errorf("parsing remote url %q: %w", remoteURL, err)
	}
	host := u.Hostname()
	if host == "" {
		return "", fmt.Errorf("could not determine host from %q", remoteURL)
	}
	return host, nil
}

// FindProfilesForHost returns the sorted names of profiles that claim host.
func FindProfilesForHost(profiles map[string]ProfileHosts, host string) []string {
	var names []string
	for name, p := range profiles {
		for _, h := range p.Hosts {
			if strings.EqualFold(strings.TrimSpace(h), host) {
				names = append(names, name)
				break
			}
		}
	}
	sort.Strings(names)
	return names
}

// Result is the outcome of matching an effective identity against a remote.
type Result struct {
	OK               bool
	Host             string
	EffectiveEmail   string
	ExpectedProfiles []string
	Message          string
}

// Check compares effectiveEmail against the profile(s) configured for the
// host in remoteURL. If no profile claims that host, there is nothing to
// enforce and the check passes. If remoteURL's host can't be determined
// (e.g. a local path remote), the check also passes.
func Check(profiles map[string]ProfileHosts, effectiveEmail, remoteURL string) Result {
	host, err := ExtractHost(remoteURL)
	if err != nil {
		return Result{OK: true}
	}
	expected := FindProfilesForHost(profiles, host)
	if len(expected) == 0 {
		return Result{OK: true, Host: host, EffectiveEmail: effectiveEmail}
	}
	for _, name := range expected {
		if strings.EqualFold(profiles[name].Email, effectiveEmail) {
			return Result{OK: true, Host: host, EffectiveEmail: effectiveEmail, ExpectedProfiles: expected}
		}
	}
	suggestion := expected[0]
	msg := fmt.Sprintf(
		"identity mismatch: committing as %q but remote host %q is configured for profile(s) %s.\n  Fix with: gpm use %s",
		effectiveEmail, host, strings.Join(expected, ", "), suggestion,
	)
	return Result{OK: false, Host: host, EffectiveEmail: effectiveEmail, ExpectedProfiles: expected, Message: msg}
}
