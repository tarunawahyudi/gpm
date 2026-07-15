package gitcfg

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	BlockStart = "# >>> gpm managed block - DO NOT EDIT >>>"
	BlockEnd   = "# <<< gpm managed block <<<"
)

// ReadManagedBlock returns the current body of the gpm managed block in the
// given file (without the marker lines), and whether a block was found.
func ReadManagedBlock(path string) (string, bool, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("reading %s: %w", path, err)
	}
	body, found := extractBlock(string(content))
	return body, found, nil
}

func extractBlock(content string) (string, bool) {
	startIdx := strings.Index(content, BlockStart)
	if startIdx < 0 {
		return "", false
	}
	afterStart := startIdx + len(BlockStart)
	endIdx := strings.Index(content[afterStart:], BlockEnd)
	if endIdx < 0 {
		return "", false
	}
	body := content[afterStart : afterStart+endIdx]
	body = strings.TrimPrefix(body, "\n")
	return body, true
}

// WriteManagedBlock replaces the gpm managed block in path with the given
// body (a set of git-config stanzas, no surrounding markers), preserving
// everything else in the file untouched. If no block exists yet, it is
// appended. If body is empty, any existing block is removed entirely.
func WriteManagedBlock(path string, body string) error {
	existing, err := os.ReadFile(path)
	var content string
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("reading %s: %w", path, err)
		}
	} else {
		content = string(existing)
	}

	newContent := replaceBlock(content, body)

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("creating %s: %w", dir, err)
	}
	if err := os.WriteFile(path, []byte(newContent), 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

func replaceBlock(content, body string) string {
	startIdx := strings.Index(content, BlockStart)
	endIdx := -1
	if startIdx >= 0 {
		rel := strings.Index(content[startIdx:], BlockEnd)
		if rel >= 0 {
			endIdx = startIdx + rel + len(BlockEnd)
		}
	}

	var block string
	if strings.TrimSpace(body) != "" {
		if !strings.HasSuffix(body, "\n") {
			body += "\n"
		}
		block = BlockStart + "\n" + body + BlockEnd + "\n"
	}

	if startIdx >= 0 && endIdx >= 0 {
		before := content[:startIdx]
		after := content[endIdx:]
		after = strings.TrimPrefix(after, "\n")
		before = strings.TrimRight(before, "\n")
		if before != "" {
			before += "\n\n"
		}
		return before + block + after
	}

	// No existing block: append at end of file.
	if block == "" {
		return content
	}
	trimmed := strings.TrimRight(content, "\n")
	if trimmed == "" {
		return block
	}
	return trimmed + "\n\n" + block
}
