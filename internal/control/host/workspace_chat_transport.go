package host

import (
	"context"
	"errors"

	"github.com/IAPro-Community/nexus/internal/control/agentwire"
)

// promptWorkspaceChat is the typed transport of a dedicated process that
// proved Maestro hook registration. It is intentionally package-private:
// the host admission handler must verify the prepared turn, project, account
// identity/generation and durable reservation before calling it. Neither
// ordinary terminal input nor an ordinary ACP process can enter this path.
func (b *structuredBackend) promptWorkspaceChat(ctx context.Context, nativeSessionID, turnID, prompt string, observe func(agentwire.ACPConversationEvent)) error {
	b.mu.Lock()
	bridge := b.bridge
	live := b.chatOnly && b.maestroReady && b.started && b.ctx != nil && b.ctx.Err() == nil
	b.mu.Unlock()
	if !live || bridge == nil || nativeSessionID == "" || bridge.SessionID() != nativeSessionID {
		return errors.New("dedicated Maestro workspace runtime unavailable")
	}
	return bridge.PromptACPConversation(ctx, turnID, prompt, observe)
}
