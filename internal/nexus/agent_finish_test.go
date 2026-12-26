package nexus

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func agentIn(kind, reason string) registry.RuntimeSession {
	return registry.RuntimeSession{
		RuntimeID: "r", ProviderID: "codex", Workspace: "/home/someone/loja", Transport: "mock",
		State: registry.StateRunning, AttentionKind: kind, AttentionReason: reason, AttentionSource: "SIGNALLED", //nolint:misspell // persisted protocol enum
		Labels: map[string]string{registry.LabelScope: registry.ScopeProvider},
	}
}

func TestAgentFinishWatcher(t *testing.T) {
	type step struct {
		at   int
		sess registry.RuntimeSession
		want int
	}
	working, done, idle := agentIn("working", "WORKING"), agentIn("completed", "TASK_COMPLETED"), agentIn("idle", "IDLE")
	guessed := done
	guessed.AttentionSource = "INFERRED"
	for name, steps := range map[string][]step{
		"already finished at start":   {{0, done, 0}, {60, done, 0}},
		"done after real work":        {{0, working, 0}, {40, done, 0}, {45, done, 1}, {300, done, 1}, {700, done, 0}},
		"idle also ends work":         {{0, working, 0}, {40, idle, 0}, {45, idle, 1}},
		"short work stays quiet":      {{0, working, 0}, {5, done, 0}, {10, done, 0}, {60, done, 0}},
		"pause between steps":         {{0, working, 0}, {40, done, 0}, {41, working, 0}, {45, working, 0}},
		"working again clears it":     {{0, working, 0}, {40, done, 0}, {45, done, 1}, {50, working, 0}},
		"canceled":                    {{0, working, 0}, {40, agentIn("idle", "CANCELLED"), 0}, {45, idle, 0}, {50, idle, 0}}, //nolint:misspell // persisted protocol enum
		"question then done":          {{0, agentIn("needs_user", "QUESTION"), 0}, {40, done, 0}, {45, done, 1}},
		"error needs no minimum time": {{0, working, 0}, {5, agentIn("error", "ERROR"), 0}, {10, agentIn("error", "ERROR"), 1}},
		"guess is not evidence":       {{0, working, 0}, {40, guessed, 0}, {45, guessed, 0}},
	} {
		t.Run(name, func(t *testing.T) {
			watcher, start := NewAgentFinishWatcher(), time.Unix(1000, 0)
			for _, step := range steps {
				now := start.Add(time.Duration(step.at) * time.Second)
				if got := watcher.Observe([]registry.RuntimeSession{step.sess}, now); len(got) != step.want {
					t.Fatalf("at %ds: %d finished, want %d", step.at, len(got), step.want)
				}
			}
		})
	}
}

func TestEachEndIsItsOwnEpisodeAndNamesOnlyTheFolder(t *testing.T) {
	watcher, start := NewAgentFinishWatcher(), time.Unix(1000, 0)
	keys := map[string]bool{}
	for turn := range 2 {
		at := start.Add(time.Duration(turn*100) * time.Second)
		watcher.Observe([]registry.RuntimeSession{agentIn("working", "WORKING")}, at)
		watcher.Observe([]registry.RuntimeSession{agentIn("completed", "TASK_COMPLETED")}, at.Add(40*time.Second))
		for _, end := range watcher.Observe([]registry.RuntimeSession{agentIn("completed", "TASK_COMPLETED")}, at.Add(45*time.Second)) {
			keys[end.Key] = true
		}
	}
	if len(keys) != 2 {
		t.Fatalf("two turns must be two notices: %v", keys)
	}
	items := watcher.Pending("", start.Add(150*time.Second))
	if len(items) != 1 || items[0].ProjectName != "loja" || items[0].Reason != FinishReasonDone {
		t.Fatalf("unexpected HUD item: %+v", items)
	}
}
