package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/conversation"
	providerspec "github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// enterSessionWorkspace moves to the conversation's project. Claude only finds a
// session from the directory it belongs to.
func enterSessionWorkspace(workspace string) {
	if strings.TrimSpace(workspace) == "" {
		return
	}
	if info, err := os.Stat(workspace); err == nil && info.IsDir() {
		if err := os.Chdir(workspace); err == nil {
			return
		}
	}
	fmt.Fprintln(os.Stderr, localization.T("resume.projectUnavailable", map[string]any{"Project": workspace}))
}

// inCurrentProject reports whether a conversation belongs to cwd or below it.
func inCurrentProject(workspace, cwd string) bool {
	if workspace == "" || cwd == "" {
		return false
	}
	return workspace == cwd || strings.HasPrefix(workspace, cwd+string(filepath.Separator))
}

// resumeConversation opens a conversation from the unified history. One kept in
// a store shared by several accounts goes through account selection.
func resumeConversation(c conversation.Conversation) error {
	enterSessionWorkspace(c.Workspace)
	if c.Profile == "" {
		if spec, ok := providerspec.Get(c.Provider); ok && spec.Resume != nil {
			return executeProviderWithSmartSelection(c.Provider, "", spec.Resume(c.ID))
		}
	}
	return executeResume(c.Provider, c.Profile, c.ID, nil)
}

// findOtherConversation looks up a non-Codex conversation by its id.
func findOtherConversation(sessionID string) (conversation.Conversation, bool) {
	items, err := conversation.ListOtherReadOnly(context.Background())
	if err != nil {
		return conversation.Conversation{}, false
	}
	for _, item := range items {
		if item.ID == sessionID {
			return item, true
		}
	}
	return conversation.Conversation{}, false
}
