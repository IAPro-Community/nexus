package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func submitPromptToRuntime(runtimeID, prompt string) error {
	client, err := protocol.NewClient(runtimeID)
	if err != nil {
		return err
	}
	defer client.Close()
	return client.SubmitPrompt(prompt)
}

func submitPromptToLead(ctx context.Context, n *nexus.Nexus, agentID, runtimeID, prompt string) error {
	var ask func() error
	if n != nil && strings.TrimSpace(agentID) != "" {
		ask = func() error {
			_, err := n.AskAgent(ctx, agentID, prompt, false)
			return err
		}
	}
	return submitPromptWithAskFallback(ask, func() error {
		return submitPromptToRuntime(runtimeID, prompt)
	})
}

func submitPromptWithAskFallback(ask func() error, fallback func() error) error {
	if ask != nil {
		if err := ask(); err == nil {
			return nil
		} else if errors.Is(err, nexus.ErrPromptSubmit) {
			// The runtime may have received some or all of the input. Retrying
			// directly over the terminal could execute the same prompt twice.
			return err
		}
	}
	return fallback()
}

func runInteractiveSingleTurnDelegate(n *nexus.Nexus, session registry.RuntimeSession, leadAgentID, prompt, preferProvider string) {
	if n == nil {
		return
	}
	result, err := n.DelegateSingleTurn(context.Background(), nexus.SingleTurnDelegateRequest{
		ProjectID: session.ProjectID, Prompt: prompt, PreferProvider: preferProvider,
		CurrentProvider: session.ProviderID, ExecutionMode: session.Labels["nexus.execution_mode"],
	})
	if err != nil {
		deliveryErr := submitPromptToLead(context.Background(), n, leadAgentID, session.RuntimeID,
			localization.T("delegation.singleTurnFailed", map[string]any{"Error": err, "Prompt": prompt}))
		if deliveryErr != nil {
			fmt.Fprintf(os.Stderr, "[nexus] Lead notification could not be confirmed after single-turn failure: %v\n", deliveryErr)
		}
		return
	}
	message := localization.T("delegation.result", map[string]any{
		"Provider": result.Provider, "Profile": result.Profile,
		"Prompt": prompt, "Output": result.Output,
	})
	if deliveryErr := submitPromptToLead(context.Background(), n, leadAgentID, session.RuntimeID, message); deliveryErr != nil {
		fmt.Fprintf(os.Stderr, "[nexus] single-turn result is ready, but Lead delivery could not be confirmed: %v\n", deliveryErr)
	}
}

func interactiveDelegationMode(session registry.RuntimeSession) nexus.DelegationMode {
	// Do not let a previously saved Agent profile auto-promote prompts to Mission.
	if !nexus.AdvancedFeatureEnabled("MISSIONS") {
		return nexus.DelegationOff
	}
	mode := nexus.DelegationOff
	if session.Labels != nil {
		if configured := strings.TrimSpace(session.Labels["nexus.delegation_mode"]); configured != "" {
			mode = nexus.DelegationMode(configured)
		}
	}
	if override := strings.TrimSpace(os.Getenv("NEXUS_DELEGATION_MODE")); override != "" {
		mode = nexus.DelegationMode(override)
	}
	return nexus.NormalizeInteractiveDelegationMode(mode)
}

// confirmedInteractiveDelegationMode converts ASK to AUTO only after the
// interactive caller has received an explicit "yes". Otherwise a newly built
// WorkPlan would still carry PendingApproval=true and immediately block at
// Mission admission even though the user just approved it.
func confirmedInteractiveDelegationMode(mode nexus.DelegationMode) nexus.DelegationMode {
	if nexus.NormalizeDelegationMode(mode) == nexus.DelegationAsk {
		return nexus.DelegationAuto
	}
	return nexus.NormalizeDelegationMode(mode)
}

// startInteractiveDelegatedMission runs only the synchronous admission prefix.
// The caller keeps the original provider line untouched until this returns
// ACCEPTED. This prevents an unsuccessful heuristic promotion from consuming
// the user's prompt.
func startInteractiveDelegatedMission(n *nexus.Nexus, session registry.RuntimeSession, leadAgentID, prompt string, mode nexus.DelegationMode) (*nexus.DispatchResult, error) {
	if n == nil {
		return nil, fmt.Errorf("nexus is unavailable")
	}
	if !nexus.AdvancedFeatureEnabled("MISSIONS") {
		return nil, fmt.Errorf("%s", localization.T("feature.missionsDisabled"))
	}
	result, err := n.StartDispatch(context.Background(), nexus.DispatchRequest{
		ProjectID:            session.ProjectID,
		Goal:                 prompt,
		SourcePrompt:         prompt,
		LeadAgentID:          leadAgentID,
		DelegationMode:       confirmedInteractiveDelegationMode(mode),
		AutoPromoteToMission: true,
		PromotionSource:      "supervised_cli",
		SourceRuntimeID:      session.RuntimeID,
	})
	if err != nil {
		return nil, fmt.Errorf("prepare Mission: %w", err)
	}
	if result == nil {
		return nil, fmt.Errorf("prepare Mission: empty dispatch result")
	}
	if result.Status != nexus.DispatchAccepted {
		detail := strings.TrimSpace(result.Error)
		if detail == "" {
			detail = "Mission admission was not accepted"
		}
		return result, fmt.Errorf("%s: %s", result.Status, detail)
	}
	if strings.TrimSpace(result.RunID) == "" {
		return nil, fmt.Errorf("mission admission returned no run id")
	}
	return result, nil
}

func waitInteractiveDelegatedMission(n *nexus.Nexus, session registry.RuntimeSession, leadAgentID, prompt string, accepted *nexus.DispatchResult) {
	ctx := context.Background()
	result, err := n.WaitDispatch(ctx, accepted)
	if err != nil {
		interactiveDelegationFailure(n, session, leadAgentID, accepted.RunID, "wait for Mission", err)
		return
	}
	if result == nil {
		interactiveDelegationFailure(n, session, leadAgentID, accepted.RunID, "wait for Mission", fmt.Errorf("empty dispatch result"))
		return
	}
	if result.Status == nexus.DispatchFailed || result.Status == nexus.DispatchRejected || result.Status == nexus.DispatchCanceled {
		detail := strings.TrimSpace(result.Error)
		if detail == "" && result.Run != nil {
			detail = string(result.Run.State)
		}
		interactiveDelegationFailure(n, session, leadAgentID, result.RunID, "complete Mission", fmt.Errorf("%s: %s", result.Status, detail))
		return
	}
	state := "UNKNOWN"
	if result.Run != nil {
		state = string(result.Run.State)
	}
	message := localization.T("delegation.missionSettled", map[string]any{
		"Prompt": prompt, "Run": result.RunID, "State": state, "Status": result.Status,
	})
	if err := submitPromptToLead(ctx, n, leadAgentID, session.RuntimeID, message); err != nil {
		fmt.Fprintf(os.Stderr, "[nexus] delegated Mission %s settled, but Lead synthesis failed: %v\n", result.RunID, err)
	}
}

func interactiveDelegationFailure(n *nexus.Nexus, session registry.RuntimeSession, leadAgentID, runID, action string, err error) {
	if err == nil {
		return
	}
	runLabel := strings.TrimSpace(runID)
	if runLabel == "" {
		runLabel = "unknown"
	}
	fallback := localization.T("delegation.missionFailure", map[string]any{
		"Run": runLabel, "Action": delegationActionLabel(action), "Error": err,
	})
	fmt.Fprintf(os.Stderr, "[nexus] Mission %s could not %s: %v; automatic Direct fallback is disabled after admission\n", runLabel, action, err)
	if deliveryErr := submitPromptToLead(context.Background(), n, leadAgentID, session.RuntimeID, fallback); deliveryErr != nil {
		fmt.Fprintf(os.Stderr, "[nexus] Mission failure notification could not be confirmed: %v\n", deliveryErr)
	}
}

// delegationActionLabel maps the internal action token to a localized verb
// phrase. The raw token stays in the structured stderr line; the prompt sent to
// the model must read naturally in the UI language.
func delegationActionLabel(action string) string {
	switch action {
	case "wait for Mission":
		return localization.T("delegation.actionWait")
	case "complete Mission":
		return localization.T("delegation.actionComplete")
	default:
		return action
	}
}
