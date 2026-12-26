package nexus

import (
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// HUDRuntimeAttention is a privacy-conscious read projection of the canonical
// runtime registry. It deliberately excludes terminal output, prompts, tokens
// and command text. The user opens the originating terminal to act.
type HUDRuntimeAttention struct {
	RuntimeID   string    `json:"runtime_id"`
	AgentID     string    `json:"agent_id,omitempty"`
	ProjectID   string    `json:"project_id,omitempty"`
	ProjectName string    `json:"project_name,omitempty"`
	Provider    string    `json:"provider"`
	Reason      string    `json:"reason"`
	PromptKind  string    `json:"prompt_kind"`
	Fingerprint string    `json:"fingerprint"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// BuildHUDRuntimeAttention consumes only already-classified attention from
// SessionHost/structured provider adapters. It does not regex terminal data,
// start a provider probe or invent an interaction from the WAITING state alone.
// Sessions opened outside Nexus are left out.
func BuildHUDRuntimeAttention(sessions []registry.RuntimeSession, projectID string) []HUDRuntimeAttention {
	items := make([]HUDRuntimeAttention, 0)
	projectID = strings.TrimSpace(projectID)
	for _, session := range OpenedInNexus(sessions) {
		if projectID != "" && session.ProjectID != projectID {
			continue
		}
		if session.State != registry.StateWaiting && session.State != registry.StateApproval {
			continue
		}
		if strings.TrimSpace(session.AttentionContext) == "" {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(session.PromptKind))
		// native_status: the agent itself said that it waits, without telling how
		// to answer from outside the terminal.
		if kind != "yn" && kind != "choice" && kind != "free_text" && kind != "native_status" {
			continue
		}
		reason := strings.ToUpper(strings.TrimSpace(session.AttentionReason))
		if session.AttentionKind != "needs_user" && reason != "QUESTION" && reason != "APPROVAL" {
			continue
		}
		if session.AttentionRevision > 0 && session.AttentionSubmittedRevision >= session.AttentionRevision {
			continue // answered; the agent has not reacted yet
		}
		if session.RuntimeID == "" || !session.HostLive() {
			continue
		}
		fp := strings.TrimSpace(session.AttentionFingerprint)
		if fp == "" {
			// Legacy records still need a per-runtime stable identity, but no
			// plaintext terminal question must leak into the HUD projection.
			fp = session.RuntimeID + ":" + kind + ":" + reason
		}
		items = append(items, HUDRuntimeAttention{
			RuntimeID: session.RuntimeID, AgentID: session.AgentID,
			ProjectID: session.ProjectID, ProjectName: runtimeProjectName(session),
			Provider: session.ProviderID, Reason: reason, PromptKind: kind,
			Fingerprint: fp, UpdatedAt: session.UpdatedAt,
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if !items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return items[i].UpdatedAt.After(items[j].UpdatedAt)
		}
		return items[i].RuntimeID < items[j].RuntimeID
	})
	if len(items) > 50 {
		items = items[:50]
	}
	return items
}

// runtimeProjectName falls back to the folder name of sessions opened outside
// a project. The full path stays on this computer.
func runtimeProjectName(session registry.RuntimeSession) string {
	if name := strings.TrimSpace(session.ProjectName); name != "" {
		return name
	}
	name := filepath.Base(strings.TrimSpace(session.Workspace))
	if name == "." || name == string(filepath.Separator) {
		return ""
	}
	return name
}

// HUDAttentionPayload names the blocked task — project and agent/provider —
// so the user decides from the toast itself. AttentionContext (which can carry
// the terminal question) must never reach the notification: names only, no
// terminal output, no secrets.
func HUDAttentionPayload(item HUDRuntimeAttention) string {
	subject := item.AgentID
	if subject == "" {
		subject = item.Provider
	}
	project := item.ProjectName
	if project == "" {
		project = item.ProjectID
	}
	what := localization.T("hud.awaiting_response")
	if item.Reason == "APPROVAL" {
		what = localization.T("hud.awaiting_approval")
	}
	if subject != "" && project != "" {
		return localization.T("hud.attention.project_agent", map[string]any{"Project": project, "Subject": subject, "What": what})
	}
	if subject != "" {
		return localization.T("hud.attention.agent", map[string]any{"Subject": subject, "What": what})
	}
	if project != "" {
		return localization.T("hud.attention.project_terminal", map[string]any{"Project": project, "What": what})
	}
	return localization.T("hud.attention.terminal")
}
