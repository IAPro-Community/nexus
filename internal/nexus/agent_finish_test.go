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
		ProjectID: "p1",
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

func TestThePhoneStillLearnsHoursLaterWhoFinished(t *testing.T) {
	watcher, start := NewAgentFinishWatcher(), time.Unix(1000, 0)
	see := func(sess registry.RuntimeSession, after time.Duration) time.Time {
		at := start.Add(after)
		watcher.Observe([]registry.RuntimeSession{sess}, at)
		return at
	}
	done := agentIn("completed", "TASK_COMPLETED")
	see(agentIn("working", "WORKING"), 0)
	see(done, 40*time.Second)
	see(done, 45*time.Second)
	later := start.Add(3 * time.Hour)
	watcher.Observe(nil, later) // the completed terminal was closed on the computer
	if len(watcher.Pending("", later)) != 0 || len(watcher.Ended(later)) != 1 {
		t.Fatal("hours later the notice is gone but the phone still tells it")
	}
	later = start.Add(25 * time.Hour)
	watcher.Observe(nil, later)
	if len(watcher.Ended(later)) != 0 {
		t.Fatal("an end is not news forever")
	}
	if later := see(agentIn("working", "WORKING"), 26*time.Hour); len(watcher.Ended(later)) != 0 {
		t.Fatal("an agent that works again has not finished")
	}
}

func TestAgentFinishWatcherIgnoresOlderSnapshots(t *testing.T) {
	watcher, start := NewAgentFinishWatcher(), time.Unix(1000, 0)
	working := agentIn("working", "WORKING")
	working.UpdatedAt = start
	done := agentIn("completed", "TASK_COMPLETED")
	done.UpdatedAt = start.Add(40 * time.Second)
	watcher.Observe([]registry.RuntimeSession{working}, start)
	watcher.Observe([]registry.RuntimeSession{done}, start.Add(40*time.Second))
	finished := watcher.Observe([]registry.RuntimeSession{done}, start.Add(45*time.Second))
	if len(finished) != 1 || !finished[0].RuntimeOpen {
		t.Fatalf("expected completion after settle interval, got %+v", finished)
	}
	olderWorking := working
	olderWorking.UpdatedAt = start.Add(30 * time.Second)
	olderWorking.HostGeneration = 1 // a delayed snapshot from a replaced host
	finished = watcher.Observe([]registry.RuntimeSession{olderWorking}, start.Add(46*time.Second))
	ended := watcher.Ended(start.Add(46 * time.Second))
	if len(finished) != 1 || len(ended) != 1 || finished[0].Key != ended[0].Key {
		t.Fatalf("an older working snapshot must not erase or recreate the completion: %+v", finished)
	}
}

func TestAgentFinishWatcherSeparatesClosedRuntimeFromPhoneHistory(t *testing.T) {
	watcher, start := NewAgentFinishWatcher(), time.Unix(1000, 0)
	watcher.Observe([]registry.RuntimeSession{agentIn("working", "WORKING")}, start)
	done := agentIn("completed", "TASK_COMPLETED")
	watcher.Observe([]registry.RuntimeSession{done}, start.Add(40*time.Second))
	watcher.Observe([]registry.RuntimeSession{done}, start.Add(45*time.Second))

	closedAt := start.Add(46 * time.Second)
	if got := watcher.Observe(nil, closedAt); len(got) != 0 {
		t.Fatalf("closing a finished terminal must clear the HUD result: %+v", got)
	}
	if got := watcher.Pending("", closedAt); len(got) != 0 {
		t.Fatalf("a closed terminal must not remain in the HUD queue: %+v", got)
	}
	ended := watcher.Ended(closedAt)
	if len(ended) != 1 || ended[0].RuntimeOpen {
		t.Fatalf("the phone keeps the result but marks its runtime closed: %+v", ended)
	}
}

func typedAgentIn(kind, reason string, startedAt int64) registry.RuntimeSession {
	reg := registry.NewRegistry("")
	sess := agentIn(kind, reason)
	sess.ProviderID = "shell"
	_ = reg.Register(sess)
	if startedAt > 0 {
		_ = reg.SetForegroundAgent("r", &registry.ForegroundAgent{ProviderID: "claude", StartedAt: time.Unix(startedAt, 0), Login: registry.LoginComputer})
	}
	sess, _ = reg.Get("r")
	sess.UpdatedAt = time.Time{}
	return sess
}

func TestTypedAgentsInOneTerminalDoNotShareTheirWork(t *testing.T) {
	watcher, start := NewAgentFinishWatcher(), time.Unix(1000, 0)
	at := func(seconds int, sess registry.RuntimeSession) []FinishedRuntime {
		return watcher.Observe([]registry.RuntimeSession{sess}, start.Add(time.Duration(seconds)*time.Second))
	}
	at(0, typedAgentIn("working", "WORKING", 1000))
	at(40, typedAgentIn("idle", "", 0)) // closed while it worked
	at(41, typedAgentIn("idle", "IDLE", 1041))
	if got := at(50, typedAgentIn("idle", "IDLE", 1041)); len(got) != 0 {
		t.Fatal("a fresh agent was announced as finished")
	}
	at(60, typedAgentIn("working", "WORKING", 1041))
	at(100, typedAgentIn("completed", "TASK_COMPLETED", 1041))
	got := at(105, typedAgentIn("completed", "TASK_COMPLETED", 1041))
	if len(got) != 1 || got[0].Session.AgentProvider() != "claude" {
		t.Fatalf("finished=%+v", got)
	}
	if pending := watcher.Pending("", start.Add(105*time.Second)); len(pending) != 1 || pending[0].Provider != "claude" {
		t.Fatalf("pending=%+v", pending)
	}
}

func TestTypedAgentWaitIsAnnouncedByItsName(t *testing.T) {
	sess := typedAgentIn("needs_user", "APPROVAL", 1000)
	sess.PromptKind, sess.AttentionContext, sess.State = "native_status", "Posso apagar?", registry.StateWaiting
	items := BuildHUDRuntimeAttention([]registry.RuntimeSession{sess}, "")
	if len(items) != 1 || items[0].Provider != "claude" {
		t.Fatalf("items=%+v", items)
	}
}
