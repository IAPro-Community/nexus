package nexus

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/localization"
)

func TestHUDRuntimeAttentionOnlyHonestLiveWaitsAcrossProjects(t *testing.T) {
	now := time.Now()
	wait := func(id, project, prompt string) registry.RuntimeSession {
		return registry.RuntimeSession{
			RuntimeID: id, ProjectID: project, ProviderID: "codex",
			Transport: "mock", State: registry.StateWaiting,
			AttentionKind: "needs_user", AttentionReason: "QUESTION",
			AttentionContext: "private terminal question", PromptKind: prompt,
			AttentionFingerprint: id + ":v1", UpdatedAt: now,
		}
	}
	sessions := []registry.RuntimeSession{
		wait("codex-a", "project-a", "yn"),
		wait("claude-b", "project-b", "choice"),
		{RuntimeID: "shell-idle", ProjectID: "project-b", State: registry.StateWaiting, Transport: "mock"},
		{RuntimeID: "ended", ProjectID: "project-a", State: registry.StateStopped,
			Transport: "mock", AttentionKind: "needs_user", AttentionContext: "old question", PromptKind: "yn"},
		wait("no-kind", "project-c", "none"),
	}
	all := BuildHUDRuntimeAttention(sessions, "")
	if len(all) != 2 {
		t.Fatalf("expected two live explicit waits across projects, got %+v", all)
	}
	if all[0].RuntimeID != "claude-b" && all[0].RuntimeID != "codex-a" {
		t.Fatalf("unexpected source: %+v", all)
	}
	single := BuildHUDRuntimeAttention(sessions, "project-a")
	if len(single) != 1 || single[0].RuntimeID != "codex-a" {
		t.Fatalf("project scoped attention leaked: %+v", single)
	}
	if single[0].Fingerprint != "codex-a:v1" || single[0].PromptKind != "yn" {
		t.Fatalf("canonical wait metadata changed: %+v", single[0])
	}
}

func TestHUDRuntimeAttentionNeverLeaksProviderOutput(t *testing.T) {
	now := time.Now()
	results := BuildHUDRuntimeAttention([]registry.RuntimeSession{{
		RuntimeID: "r1", Transport: "mock", State: registry.StateApproval,
		AttentionReason: "APPROVAL", AttentionContext: "SECRET_API_KEY",
		PromptKind: "yn", ProviderID: "claude", UpdatedAt: now,
	}}, "")
	if len(results) != 1 {
		t.Fatalf("structured approval should be visible: %+v", results)
	}
	item := results[0]
	if item.Fingerprint == "SECRET_API_KEY" || item.Reason == "SECRET_API_KEY" ||
		item.ProjectName == "SECRET_API_KEY" {
		t.Fatal("HUD must exclude sensitive terminal prompt text")
	}
}

func TestHUDRuntimeAttentionIgnoresDeadHost(t *testing.T) {
	got := BuildHUDRuntimeAttention([]registry.RuntimeSession{{
		RuntimeID: "dead", ProviderID: "codex", State: registry.StateWaiting,
		AttentionKind: "needs_user", AttentionContext: "Continue?", PromptKind: "yn",
		HostPID: 0, Transport: "",
	}}, "")
	if len(got) != 0 {
		t.Fatalf("dead runtime must not keep attention active: %+v", got)
	}
}

func TestHUDRuntimeAttentionLeavesOutSessionsOpenedElsewhere(t *testing.T) {
	now := time.Now()
	plumbing := registry.RuntimeSession{
		RuntimeID: "provider-only", ProviderID: "agy", Transport: "mock",
		State: registry.StateWaiting, AttentionKind: "needs_user", AttentionReason: "QUESTION",
		AttentionContext: "private terminal question", PromptKind: "yn",
		AttentionFingerprint: "provider-only:v1", UpdatedAt: now,
		Labels: map[string]string{registry.LabelScope: registry.ScopeProvider},
	}
	if got := BuildHUDRuntimeAttention([]registry.RuntimeSession{plumbing}, ""); len(got) != 0 {
		t.Fatalf("a question from \"nexus agy\" in another terminal must not reach the HUD: %+v", got)
	}
}

// Toasts must name the blocked task so the user decides without opening the
// app — and must never carry AttentionContext (terminal question text).
func TestHUDAttentionPayloadNamesProjectAndAgentWithoutLeaks(t *testing.T) {
	previous := localization.Current()
	localization.Set("pt-BR")
	t.Cleanup(func() { localization.Set(previous) })
	cases := []struct {
		name string
		item HUDRuntimeAttention
		want string
	}{
		{
			name: "project and agent named",
			item: HUDRuntimeAttention{ProjectName: "nexus", AgentID: "review-agent", Reason: "QUESTION"},
			want: "nexus · review-agent aguarda sua resposta. Abra o Nexus Guardian.",
		},
		{
			name: "approval wording",
			item: HUDRuntimeAttention{ProjectName: "nexus", AgentID: "review-agent", Reason: "APPROVAL"},
			want: "nexus · review-agent aguarda sua aprovação. Abra o Nexus Guardian.",
		},
		{
			name: "provider fallback when agent empty",
			item: HUDRuntimeAttention{ProjectName: "nexus", Provider: "codex", Reason: "QUESTION"},
			want: "nexus · codex aguarda sua resposta. Abra o Nexus Guardian.",
		},
		{
			name: "project id fallback",
			item: HUDRuntimeAttention{ProjectID: "proj_1", Provider: "codex", Reason: "QUESTION"},
			want: "proj_1 · codex aguarda sua resposta. Abra o Nexus Guardian.",
		},
		{
			name: "generic fallback keeps working",
			item: HUDRuntimeAttention{},
			want: "Um terminal ou agente aguarda sua resposta. Abra o Nexus Guardian.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HUDAttentionPayload(tc.item); got != tc.want {
				t.Fatalf("payload = %q, want %q", got, tc.want)
			}
		})
	}
}
