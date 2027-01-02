package driver

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

var (
	// ErrUnsafeOption refuses an option that cannot be typed as it was.
	ErrUnsafeOption = errors.New("an option of the original command cannot be repeated safely")

	conversationID = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
	optionValue    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:/@\[\]-]{0,127}$`)
	plainWord      = regexp.MustCompile(`^[A-Za-z0-9._:/@-]+$`)

	// The model and the permission mode follow the conversation.
	keptValues = map[string]map[string]bool{
		"claude": wordSet("--model --permission-mode"),
		"codex":  wordSet("--model -m --sandbox -s --ask-for-approval -a"),
	}
	keptFlags = map[string]map[string]bool{
		"claude": wordSet("--dangerously-skip-permissions --allow-dangerously-skip-permissions"),
		"codex":  wordSet("--full-auto --dangerously-bypass-approvals-and-sandbox --yolo --no-daemon"),
	}
	// These only say which conversation to open.
	replacedOptions = map[string]map[string]bool{
		"claude": wordSet("--resume -r --continue -c --session-id --fork-session"),
		"codex":  wordSet("--last --all"),
	}
)

// ResumeOptions separates the options that follow the conversation from the
// names of those that do not. What the person asked in the command is in
// neither list.
func (a TypedAgent) ResumeOptions() (kept, dropped []string, err error) {
	values := claudeValues
	if a.ProviderID == "codex" {
		values = codexValues
	}
	for i := 0; i < len(a.args); i++ {
		arg := a.args[i]
		if arg == "--" {
			break
		}
		if !strings.HasPrefix(arg, "-") {
			continue
		}
		name, value, joined := strings.Cut(arg, "=")
		if !joined && values[name] && i+1 < len(a.args) {
			i++
			value = a.args[i]
		}
		switch {
		case replacedOptions[a.ProviderID][name]:
		case keptFlags[a.ProviderID][name]:
			kept = append(kept, name)
		case keptValues[a.ProviderID][name]:
			if !optionValue.MatchString(value) {
				return nil, nil, ErrUnsafeOption
			}
			kept = append(kept, name, value)
		default:
			if !strings.HasPrefix(name, "--") {
				name = name[:min(2, len(name))] // -mvalue
			}
			dropped = append(dropped, name)
		}
	}
	return kept, dropped, nil
}

// UsesComputerFolder reports whether the conversation is kept where Nexus
// accounts can read it, which a folder chosen by the person is not.
func (a TypedAgent) UsesComputerFolder() bool {
	home := security.FindHostHome()
	return a.folder != "" && home != "" &&
		config.FilesystemPathsEquivalent(string(a.folder), string(agentFolder(a.ProviderID, home, "", "")))
}

// ResumeCommand is the line that continues a conversation with a Nexus account
// or, without one, with the login of this computer.
func ResumeCommand(provider, profile, sessionID string, options []string) (string, error) {
	if !conversationID.MatchString(sessionID) {
		return "", fmt.Errorf("invalid conversation id")
	}
	words := []string{provider}
	if profile != "" {
		if err := config.ValidateProfileName(profile); err != nil {
			return "", err
		}
		words = []string{"nexus", provider + ":" + profile}
	}
	switch provider {
	case "claude":
		words = append(words, "--resume", sessionID)
	case "codex":
		words = append(words, "resume", sessionID)
	default:
		return "", fmt.Errorf("unknown agent")
	}
	for _, option := range options {
		if !optionValue.MatchString(strings.TrimLeft(option, "-")) {
			return "", ErrUnsafeOption
		}
		if !plainWord.MatchString(option) {
			// The accepted characters include no quote.
			option = "'" + option + "'"
		}
		words = append(words, option)
	}
	return strings.Join(words, " "), nil
}
