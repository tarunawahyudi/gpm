package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// stdin is shared across prompt helpers so a single buffered reader keeps
// state (partially read lines) correct across multiple prompts in the same
// command.
var stdin = bufio.NewReader(os.Stdin)

// readLine prints prompt with no trailing newline and reads one line of
// input, trimming the newline (and any trailing \r from CRLF terminals).
// A line typed just before EOF (no trailing newline) is still returned; an
// error is only surfaced when nothing at all was read (e.g. Ctrl+D/Ctrl+Z
// on an empty line), so callers can treat that as "prompt cancelled".
func readLine(prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := stdin.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

// Ask prompts for one line of free-form input.
func Ask(label string) (string, error) {
	return readLine(label + ": ")
}

// AskDefault prompts for one line of input, showing def in brackets; an
// empty answer (just pressing Enter) keeps def.
func AskDefault(label, def string) (string, error) {
	prompt := label
	if def != "" {
		prompt = fmt.Sprintf("%s [%s]", label, def)
	}
	v, err := readLine(prompt + ": ")
	if err != nil {
		return "", err
	}
	if v == "" {
		return def, nil
	}
	return v, nil
}

// AskRequired repeats the prompt until a non-empty value is entered.
func AskRequired(label string) (string, error) {
	for {
		v, err := Ask(label)
		if err != nil {
			return "", err
		}
		if v != "" {
			return v, nil
		}
		fmt.Println("  This field is required.")
	}
}

// AskRequiredDefault is like AskRequired but pre-fills/accepts def when the
// user just presses Enter, so a value is always returned once def is set.
func AskRequiredDefault(label, def string) (string, error) {
	for {
		v, err := AskDefault(label, def)
		if err != nil {
			return "", err
		}
		if v != "" {
			return v, nil
		}
		fmt.Println("  This field is required.")
	}
}

// Confirm asks a yes/no question (default answer: no).
func Confirm(label string) (bool, error) {
	v, err := readLine(label + " [y/N]: ")
	if err != nil {
		return false, err
	}
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "y" || v == "yes", nil
}

// ProfileForm holds the fields collected by the add/edit wizard.
type ProfileForm struct {
	Name        string
	Email       string
	SSHKey      string
	GPGKey      string
	Description string
	Hosts       string // comma-separated
}

// RunProfileForm walks the user through a profile's fields one at a time,
// via plain sequential stdin prompts rather than a raw-mode TUI. This keeps
// behavior identical across terminals and operating systems (no ANSI
// cursor control, no special terminal modes to get wrong on Windows).
// Existing values in f are offered as defaults — press Enter to keep them.
func RunProfileForm(profileKey string, f *ProfileForm) error {
	fmt.Printf("Configuring profile %q — press Enter to keep a default shown in [brackets]; optional fields can be left blank.\n\n", profileKey)

	var err error
	if f.Name, err = AskRequiredDefault("Name (git user.name)", f.Name); err != nil {
		return err
	}
	if f.Email, err = AskRequiredDefault("Email (git user.email)", f.Email); err != nil {
		return err
	}
	if f.SSHKey, err = AskDefault("SSH key path (optional, e.g. ~/.ssh/id_ed25519)", f.SSHKey); err != nil {
		return err
	}
	if f.GPGKey, err = AskDefault("GPG key ID (optional)", f.GPGKey); err != nil {
		return err
	}
	if f.Description, err = AskDefault("Description (optional)", f.Description); err != nil {
		return err
	}
	if f.Hosts, err = AskDefault("Hosts (optional, comma-separated, e.g. github.com,gitlab.company.com)", f.Hosts); err != nil {
		return err
	}
	fmt.Println()
	return nil
}

// RunKeyPrompt asks for a single required line of text, e.g. a new
// profile's short identifier.
func RunKeyPrompt(label string) (string, error) {
	return AskRequired(label)
}
