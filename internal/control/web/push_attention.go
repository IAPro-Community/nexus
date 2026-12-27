package web

import (
	"context"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

const (
	// A question is worth a few seconds. Without subscribed devices a cycle
	// only counts them.
	pushAttentionInterval = 5 * time.Second
	pushAttentionMaxSeen  = 256
	// More than this at once becomes a single notification.
	pushAttentionMaxSingle = 3
	// Attempts to announce one request while no device can be reached.
	pushAttentionMaxAttempts = 5
)

// attentionSnapshot is the minimal projection the watcher needs. Keeping the
// dedupe key separate from the runner types makes the diff logic testable
// without a repository.
type attentionSnapshot struct {
	missionID  string
	state      string
	reasonCode string
	summary    string

	// Agent requests. runtimeID is empty for missions.
	runtimeID   string
	fingerprint string
	revision    uint64
	approval    bool
	agent       string
	project     string
	projectID   string
	finished    string // why the agent stopped; empty while it waits
	answer      *registry.AttentionResponseExpectation
}

func attentionKey(item attentionSnapshot) string {
	if item.finished != "" {
		return "finished|" + item.fingerprint
	}
	if item.runtimeID != "" {
		return "runtime|" + item.runtimeID + "|" + item.fingerprint + "|" + strconv.FormatUint(item.revision, 10)
	}
	return item.missionID + "|" + item.state + "|" + item.reasonCode
}

// attentionTracker remembers which pending items were already announced. A
// brand-new episode notifies; a re-poll of the same episode stays silent, so a
// phone is never woken every 30 seconds for one pending question.
type attentionTracker struct {
	mu     sync.Mutex
	seen   map[string]struct{}
	failed map[string]int
}

// Retry makes requests that reached no device count as new again, a limited
// number of times: a phone network is often back seconds later.
func (t *attentionTracker) Retry(items []attentionSnapshot) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, item := range items {
		key := attentionKey(item)
		t.failed[key]++
		if t.failed[key] < pushAttentionMaxAttempts {
			delete(t.seen, key)
		}
	}
}

func newAttentionTracker() *attentionTracker {
	return &attentionTracker{seen: map[string]struct{}{}, failed: map[string]int{}}
}

// Diff records the current pending set and returns the items that were not
// announced before. Items that left the pending set are forgotten, so the same
// question asked again later notifies again.
func (t *attentionTracker) Diff(items []attentionSnapshot) []attentionSnapshot {
	t.mu.Lock()
	defer t.mu.Unlock()
	current := make(map[string]struct{}, len(items))
	fresh := make([]attentionSnapshot, 0, 1)
	for _, item := range items {
		key := attentionKey(item)
		current[key] = struct{}{}
		if _, announced := t.seen[key]; !announced {
			fresh = append(fresh, item)
		}
	}
	if len(current) > pushAttentionMaxSeen {
		current = map[string]struct{}{}
		for _, item := range items[:pushAttentionMaxSeen] {
			current[attentionKey(item)] = struct{}{}
		}
	}
	t.seen = current
	for key := range t.failed {
		if _, pending := current[key]; !pending {
			delete(t.failed, key)
		}
	}
	sort.Slice(fresh, func(i, j int) bool { return attentionKey(fresh[i]) < attentionKey(fresh[j]) })
	return fresh
}

func snapshotFromAttention(item *runner.AttentionItem) attentionSnapshot {
	if item == nil {
		return attentionSnapshot{}
	}
	return attentionSnapshot{
		missionID:  item.MissionID,
		state:      string(item.State),
		reasonCode: item.ReasonCode,
		summary:    firstNonEmpty(item.Question, item.Summary, item.Impact),
		projectID:  item.ProjectID,
	}
}

// runtimeNeedsUser is the criterion of the web interface (isHonestNeedsUser):
// a notification must never announce something the screen does not show.
func runtimeNeedsUser(sess registry.RuntimeSession) bool {
	if !sess.IsActive() || cleanPushText(sess.AttentionContext, pushQuestionSize) == "" {
		return false
	}
	// Already answered; the agent has not reacted yet.
	if sess.AttentionRevision > 0 && sess.AttentionSubmittedRevision >= sess.AttentionRevision {
		return false
	}
	switch sess.AttentionKind {
	case "needs_user":
		switch sess.PromptKind {
		case "yn", "choice", "free_text", "native_status":
			return true
		}
		return false
	case "":
		return sess.AttentionReason == "QUESTION" || sess.AttentionReason == "APPROVAL"
	default:
		return false
	}
}

// namedPendingAgents keeps the runtimes that wait for the user, titled with
// the agent's own name as in the interface.
func namedPendingAgents(all []registry.RuntimeSession) []registry.RuntimeSession {
	pending := make([]registry.RuntimeSession, 0, 1)
	for _, sess := range all {
		if !runtimeNeedsUser(sess) {
			continue
		}
		pending = append(pending, withAgentName(sess))
	}
	return pending
}

// withAgentName titles a session with the agent's own name. A session without
// one gets its provider: the terminal title may quote what was asked.
func withAgentName(sess registry.RuntimeSession) registry.RuntimeSession {
	sess.Title = providerLabel(sess.ProviderID)
	if sess.ProjectName == "" && sess.Workspace != "" {
		sess.ProjectName = filepath.Base(sess.Workspace)
	}
	if agentID, err := nexus.Default().ResolveAgentByRuntimeID(sess.RuntimeID); err == nil {
		if st, err := nexus.Default().OpenProject(); err == nil {
			if agent, err := st.GetAgent(agentID, ""); err == nil && agent.Name != "" {
				sess.Title = agent.Name
			}
		}
	}
	return sess
}

func providerLabel(provider string) string {
	switch provider {
	case "":
		return "Nexus"
	case "agy", "omp":
		return strings.ToUpper(provider)
	case "opencode":
		return "OpenCode"
	}
	return strings.ToUpper(provider[:1]) + provider[1:]
}

func snapshotFromFinished(item nexus.FinishedRuntime) attentionSnapshot {
	snapshot := snapshotFromRuntime(item.Session)
	snapshot.fingerprint, snapshot.finished = item.Key, item.Reason
	snapshot.approval, snapshot.summary = false, ""
	return snapshot
}

func finishedCategory(reason string) notify.Category {
	if reason == nexus.FinishReasonError {
		return notify.CategoryCriticalFailure
	}
	return notify.CategoryCompletionRecovery
}

// announceFinished shows on this computer which agents ended. The notifier
// applies the user's choices, keeps quiet while the HUD does it, and never
// repeats an episode.
func (s *Server) announceFinished(ctx context.Context) {
	if s.runtimeFinished == nil {
		return
	}
	finished, err := s.runtimeFinished(ctx)
	if err != nil {
		return
	}
	for _, item := range finished {
		what := localization.T("hud.agent_finished")
		if item.Reason == nexus.FinishReasonError {
			what = localization.T("hud.agent_error")
		}
		_ = notify.Default().Notify(notify.Payload{
			Title:    "Nexus · " + item.Session.Title + " " + what,
			Body:     firstNonEmpty(item.Session.ProjectName, localization.T("hud.open_to_review")),
			Category: finishedCategory(item.Reason), EpisodeKey: item.Key,
		})
	}
}

func snapshotFromRuntime(sess registry.RuntimeSession) attentionSnapshot {
	return attentionSnapshot{
		runtimeID:   sess.RuntimeID,
		fingerprint: firstNonEmpty(sess.AttentionFingerprint, sess.PromptKind+"|"+sess.AttentionContext),
		revision:    sess.AttentionRevision,
		approval:    sess.AttentionReason == "APPROVAL",
		agent:       firstNonEmpty(sess.Title, sess.DynamicTitle, sess.ProviderID, "Nexus"),
		project:     sess.ProjectName,
		projectID:   sess.ProjectID,
		summary:     sess.AttentionContext,
		answer:      noticeAnswer(sess),
	}
}

// runAttentionPush polls the attention projection and pushes only new pending
// items. It exits when ctx is canceled (server shutdown).
func (s *Server) runAttentionPush(ctx context.Context) {
	if s.attentionSource == nil && s.runtimeAttention == nil {
		return
	}
	if _, err := s.pushService(); err != nil {
		return
	}
	stream, unsubscribe := events.DefaultBus().Subscribe("*")
	defer unsubscribe()
	tracker := newAttentionTracker()
	quota, quotaAt := newQuotaPushTracker(), time.Time{}
	ticker := time.NewTicker(pushAttentionInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-stream:
			if !ok {
				return
			}
			if event.Type == events.EventQuotaReset && notify.CategoryEnabled(notify.CategoryActionRequired) {
				if svc, err := s.pushService(); err == nil && svc.Count() > 0 {
					s.pruneEndedPushDevices(svc)
					title, _ := event.Data["title"].(string)
					tag, _ := event.Data["tag"].(string)
					svc.NotifyEach(func(sub PushSubscription) []byte {
						if !sub.remote() && notify.ShouldSuppressFallback(notify.CategoryActionRequired) {
							return nil
						}
						return encodePushPayload(title, event.Summary, pushAgentsRoute, tag, "quota")
					})
				}
			}
			continue
		case <-ticker.C:
		}
		// Also without a subscribed phone: the HUD shows the same ends.
		s.announceFinished(ctx)
		s.pollAttention(ctx, tracker)
		if now := time.Now(); now.Sub(quotaAt) >= pushQuotaInterval {
			quotaAt = now
			s.pollQuota(ctx, quota, now)
		}
	}
}

// pollAttention performs one observation cycle and returns how many
// notifications were delivered. It is separate from the loop so the diff and
// delivery can be tested without waiting for a tick.
func (s *Server) pollAttention(ctx context.Context, tracker *attentionTracker) int {
	svc, err := s.pushService()
	if err != nil {
		return 0
	}
	// Nothing to notify: skip the projection query entirely.
	if svc.Count() == 0 {
		return 0
	}
	pending, ok := s.pendingAttention(ctx)
	if !ok {
		return 0
	}
	fresh := tracker.Diff(pending)
	if len(fresh) == 0 {
		return 0
	}
	s.pruneEndedPushDevices(svc)
	// NEX announces on this computer. It cannot reach someone who is away.
	nexActive := notify.ShouldSuppressFallback(notify.CategoryActionRequired)
	reaches := func(sub PushSubscription) bool { return sub.remote() || !nexActive }
	waiting := countWaiting(pending)
	if len(fresh) > pushAttentionMaxSingle {
		result := svc.NotifyEach(func(sub PushSubscription) []byte {
			if !reaches(sub) {
				return nil
			}
			return withWaiting(attentionSummaryPayload(len(fresh), sub), waiting)
		})
		if result.Attempted > result.Pruned && result.Delivered == 0 {
			tracker.Retry(fresh)
		}
		return result.Delivered
	}
	delivered := 0
	for _, item := range fresh {
		result := svc.NotifyEach(func(sub PushSubscription) []byte {
			if !reaches(sub) {
				return nil
			}
			return withWaiting(attentionPushPayload(item, sub), waiting)
		})
		delivered += result.Delivered
		if result.Attempted > result.Pruned && result.Delivered == 0 {
			tracker.Retry([]attentionSnapshot{item})
		}
	}
	return delivered
}

// pendingAttention gathers what waits for the user. A source that fails makes
// the cycle void: treating it as empty would announce everything again later.
func (s *Server) pendingAttention(ctx context.Context) ([]attentionSnapshot, bool) {
	pending, ok := s.waitingForUser(ctx)
	if !ok {
		return nil, false
	}
	if s.runtimeFinished != nil {
		finished, err := s.runtimeFinished(ctx)
		if err != nil {
			return nil, false
		}
		for _, item := range finished {
			if notify.CategoryEnabled(finishedCategory(item.Reason)) {
				pending = append(pending, snapshotFromFinished(item))
			}
		}
	}
	return pending, true
}

// countWaiting is the number on the app icon: finished work is news, not
// something that waits for an answer.
func countWaiting(items []attentionSnapshot) int {
	count := 0
	for _, item := range items {
		if item.finished == "" {
			count++
		}
	}
	return count
}

// waitingForUser lists only what needs an answer.
func (s *Server) waitingForUser(ctx context.Context) ([]attentionSnapshot, bool) {
	var pending []attentionSnapshot
	if s.attentionSource != nil {
		group, err := s.attentionSource(ctx)
		if err != nil || group == nil {
			return nil, false
		}
		for _, item := range group.NeedsYou {
			pending = append(pending, snapshotFromAttention(item))
		}
	}
	if s.runtimeAttention != nil {
		runtimes, err := s.runtimeAttention(ctx)
		if err != nil {
			return nil, false
		}
		for _, sess := range runtimes {
			if runtimeNeedsUser(sess) {
				pending = append(pending, snapshotFromRuntime(sess))
			}
		}
	}
	return pending, true
}

// pruneEndedPushDevices forgets phones whose web session ended. Fixed address
// subscriptions follow the Connect device instead and end with its revocation.
func (s *Server) pruneEndedPushDevices(svc *pushService) {
	if s.auth == nil {
		return
	}
	live := map[string]bool{}
	for _, device := range s.auth.RemoteDevices() {
		live[device.DeviceID] = true
	}
	_ = svc.removeWhere(func(owner PushOwner) bool {
		return owner.DeviceID != "" && !live[owner.DeviceID]
	})
}

func (s *Server) startAttentionPush() {
	if s.attentionSource == nil && s.runtimeAttention == nil {
		return
	}
	s.pushWatchOnce.Do(func() {
		ctx, cancel := context.WithCancel(context.Background())
		s.pushWatchMu.Lock()
		s.pushWatchCancel = cancel
		s.pushWatchMu.Unlock()
		go s.runAttentionPush(ctx)
	})
}
