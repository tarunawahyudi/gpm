package gitcfg

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// NormalizeRuleKey turns a user-supplied path (e.g. "~/work", "/abs/work",
// "~/work/**") into the canonical rules-table key used in profiles.toml,
// e.g. "~/work/**". It also returns the expanded absolute path for
// filesystem checks.
func NormalizeRuleKey(inputPath string) (key string, absPath string, err error) {
	trimmed := strings.TrimSuffix(strings.TrimSuffix(inputPath, "/**"), "**")
	trimmed = strings.TrimRight(trimmed, "/")
	if trimmed == "" {
		return "", "", fmt.Errorf("invalid path %q", inputPath)
	}
	expanded, err := ExpandHome(trimmed)
	if err != nil {
		return "", "", err
	}
	abs, err := filepath.Abs(expanded)
	if err != nil {
		return "", "", err
	}
	abs = filepath.Clean(abs)
	key = CollapseHome(abs) + "/**"
	return key, abs, nil
}

// RuleAbsPath resolves a stored rule key back to an absolute filesystem path.
func RuleAbsPath(key string) (string, error) {
	trimmed := strings.TrimSuffix(strings.TrimSuffix(key, "/**"), "**")
	trimmed = strings.TrimRight(trimmed, "/")
	expanded, err := ExpandHome(trimmed)
	if err != nil {
		return "", err
	}
	return filepath.Clean(expanded), nil
}

// gitdirPattern converts a stored rule key into the gitdir pattern value
// used inside an includeIf header, e.g. "~/work/**" -> "~/work/".
// A trailing "/" makes git match the directory and everything below it.
func gitdirPattern(key string) (string, error) {
	p := strings.TrimSuffix(strings.TrimSuffix(key, "**"), "/")
	if p == "" {
		return "", fmt.Errorf("invalid rule path %q", key)
	}
	return p + "/", nil
}

// MatchRule finds the most specific rule matching dir, if any.
func MatchRule(rules map[string]string, dir string) (profileName string, matchedKey string, ok bool) {
	dir = filepath.Clean(dir)
	bestLen := -1
	for key, prof := range rules {
		abs, err := RuleAbsPath(key)
		if err != nil {
			continue
		}
		if dir == abs || strings.HasPrefix(dir, abs+string(filepath.Separator)) {
			if len(abs) > bestLen {
				bestLen = len(abs)
				profileName = prof
				matchedKey = key
				ok = true
			}
		}
	}
	return
}

// BuildIncludeIfBody renders the includeIf stanzas for every rule, ordered
// broadest-first so more specific (nested) rules correctly take precedence
// when git evaluates the file top to bottom.
func BuildIncludeIfBody(rules map[string]string, gitconfigPathFor func(profileName string) (string, error)) (string, error) {
	type entry struct {
		pattern string
		path    string
		key     string
	}
	entries := make([]entry, 0, len(rules))
	for key, prof := range rules {
		pattern, err := gitdirPattern(key)
		if err != nil {
			return "", err
		}
		cfgPath, err := gitconfigPathFor(prof)
		if err != nil {
			return "", fmt.Errorf("rule %q -> profile %q: %w", key, prof, err)
		}
		entries = append(entries, entry{pattern: pattern, path: filepath.ToSlash(cfgPath), key: key})
	}
	sort.Slice(entries, func(i, j int) bool {
		if len(entries[i].pattern) != len(entries[j].pattern) {
			return len(entries[i].pattern) < len(entries[j].pattern)
		}
		return entries[i].key < entries[j].key
	})

	var b strings.Builder
	for _, e := range entries {
		_, _ = fmt.Fprintf(&b, "[includeIf \"gitdir:%s\"]\n\tpath = %s\n", e.pattern, e.path)
	}
	return b.String(), nil
}
