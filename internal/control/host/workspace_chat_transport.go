package host

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/agentwire"
)

// Attach the bounded, validated route to the actual native request, rather
// than merely displaying selected skills. This is advisory model guidance,
// not a claim that skills were loaded or that approvals were granted.
func governedWorkspacePrompt(request maestro.TurnRequest, prepared maestro.PreparedTurn) (string, error) {
	if request.Provider != "opencode" || prepared.ValidateFor(request) != nil || prepared.EstimatedContextOverBudget {
		return "", errors.New("invalid Maestro preparation")
	}
	skills := strings.Join(prepared.Skills, ",")
	if skills == "" {
		skills = "none"
	}
	return fmt.Sprintf("Maestro route (advisory): complexity=%s; context budget=%d tokens; selected skills=%s. Load only needed selected skills using the existing catalog, verify proportionally, and retain the native session. No new permissions or subagent authorization.\n\nUser request:\n%s", prepared.Complexity, prepared.ContextBudget, skills, request.Prompt), nil
}

// Only the dedicated, typed path may dispatch, after exact durable preparation
// verification by SessionHost. ACP readiness is transport readiness only.
func (b *structuredBackend) promptWorkspaceChat(ctx context.Context, nativeSessionID string, request maestro.TurnRequest, prepared maestro.PreparedTurn, observe func(agentwire.ACPConversationEvent)) error {
	b.mu.Lock()
	bridge := b.bridge
	live := b.chatOnly && b.chatReady && b.started && b.ctx != nil && b.ctx.Err() == nil
	b.mu.Unlock()
	if !live || bridge == nil || nativeSessionID == "" || bridge.SessionID() != nativeSessionID {
		return errors.New("dedicated workspace chat transport unavailable")
	}
	prompt, err := governedWorkspacePrompt(request, prepared)
	if err != nil {
		return err
	}
	return bridge.PromptACPConversation(ctx, request.TurnID, prompt, observe)
}
