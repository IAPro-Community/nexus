package nexus

import (
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const (
	// Shorter work ends while the user is still looking at it.
	finishMinWork = 30 * time.Second
	// Agents report the end between two steps. Only an end that lasts counts.
	finishSettle = 2 * time.Second
	// How long the HUD keeps showing an end that nobody picked up.
	finishVisible = 10 * time.Minute
	// How long the phone still tells about an end that nobody opened there.
	finishKept = 24 * time.Hour

	FinishReasonDone  = "TASK_COMPLETED"
	FinishReasonError = "ERROR"
)

// FinishedRuntime is one agent that stopped working and was left alone since.
// It says that the turn ended, never that the result is right.
type FinishedRuntime struct {
	Session     registry.RuntimeSession
	Reason      string
	Key         string
	FinishedAt  time.Time
	RuntimeOpen bool
}

type finishTrack struct {
	generation     string
	lastObservedAt time.Time
	runtimeOpen    bool
	busy           bool
	busySince      time.Time
	reason         string
	endedAt        time.Time
	episode        int
	finished       *FinishedRuntime
}

// AgentFinishWatcher turns the states agents report into "finished" episodes.
// It compares observations, so sessions started by an older Nexus also count.
type AgentFinishWatcher struct {
	mu     sync.Mutex
	tracks map[string]*finishTrack
}

func NewAgentFinishWatcher() *AgentFinishWatcher {
	return &AgentFinishWatcher{tracks: map[string]*finishTrack{}}
}

var defaultFinishWatcher = NewAgentFinishWatcher()

// DefaultAgentFinishWatcher is the one the server feeds and the HUD reads.
func DefaultAgentFinishWatcher() *AgentFinishWatcher { return defaultFinishWatcher }

func reportedByAgent(sess registry.RuntimeSession) bool {
	return sess.AttentionSource == "SIGNALLED" || sess.AttentionSource == "AUTHORITATIVE" //nolint:misspell // persisted protocol enum
}

// Observe records the current sessions and returns every end still pending,
// newest first. Only sessions opened in Nexus count. Sessions seen for the first time only set the starting point.
func (w *AgentFinishWatcher) Observe(sessions []registry.RuntimeSession, now time.Time) []FinishedRuntime {
	w.mu.Lock()
	defer w.mu.Unlock()
	present := make(map[string]bool, len(sessions))
	for _, sess := range OpenedInNexus(sessions) {
		if sess.RuntimeID == "" || !sess.IsActive() || !sess.HostLive() {
			continue
		}
		present[sess.RuntimeID] = true
		generation := strconv.FormatInt(sess.HostGeneration, 10) + ":" + strconv.FormatInt(sess.ProviderGeneration, 10)
		if agent, ok := sess.Foreground(); ok {
			// Each agent typed into the same terminal is its own story.
			generation += ":" + strconv.FormatInt(agent.StartedAt.UnixNano(), 10)
		}
		track := w.tracks[sess.RuntimeID]
		// Fence out-of-order snapshots before considering a generation change;
		// an older host snapshot must not replace a newer generation's episode.
		if track != nil && !track.lastObservedAt.IsZero() && sess.UpdatedAt.Before(track.lastObservedAt) {
			continue
		}
		if track == nil || track.generation != generation {
			track = &finishTrack{generation: generation}
			w.tracks[sess.RuntimeID] = track
		}
		track.runtimeOpen = true
		track.observe(sess, now)
		if sess.UpdatedAt.After(track.lastObservedAt) {
			track.lastObservedAt = sess.UpdatedAt
		}
	}
	finished := make([]FinishedRuntime, 0)
	for id, track := range w.tracks {
		if !present[id] {
			track.runtimeOpen = false
		}
		if !track.runtimeOpen {
			if track.finished == nil || now.Sub(track.finished.FinishedAt) >= finishKept {
				delete(w.tracks, id)
				continue
			}
			continue
		}
		if track.finished != nil && now.Sub(track.finished.FinishedAt) < finishVisible {
			end := *track.finished
			end.RuntimeOpen = true
			finished = append(finished, end)
		}
	}
	sort.Slice(finished, func(i, j int) bool {
		if !finished[i].FinishedAt.Equal(finished[j].FinishedAt) {
			return finished[i].FinishedAt.After(finished[j].FinishedAt)
		}
		return finished[i].Key < finished[j].Key
	})
	return finished
}

func (t *finishTrack) observe(sess registry.RuntimeSession, now time.Time) {
	if !reportedByAgent(sess) {
		return // a guess from printed text neither starts nor ends work
	}
	reason := ""
	switch {
	case sess.AttentionKind == "working", sess.AttentionKind == "needs_user":
		if !t.busy {
			t.busy, t.busySince = true, now
		}
		t.endedAt, t.finished = time.Time{}, nil
		return
	case sess.AttentionKind == "completed", sess.AttentionReason == "IDLE":
		// Some agents never report "done", they go back to idle.
		reason = FinishReasonDone
	case sess.AttentionKind == "error":
		reason = FinishReasonError
	}
	if !t.busy {
		return
	}
	if reason == "" { // canceled by the user
		t.busy = false
		return
	}
	if t.endedAt.IsZero() || t.reason != reason {
		t.endedAt, t.reason = now, reason
		return
	}
	if now.Sub(t.endedAt) < finishSettle {
		return
	}
	t.busy = false
	if reason == FinishReasonDone && t.endedAt.Sub(t.busySince) < finishMinWork {
		return
	}
	t.episode++
	t.finished = &FinishedRuntime{
		Session: sess, Reason: reason, FinishedAt: t.endedAt,
		Key: sess.RuntimeID + ":" + t.generation + ":" + strconv.FormatInt(t.busySince.Unix(), 10) + ":" + strconv.Itoa(t.episode),
	}
}

// Ended returns the last end of every agent that has not worked since, newest
// first. It reaches further back than notices: whoever opens the phone hours
// later still learns who finished.
func (w *AgentFinishWatcher) Ended(now time.Time) []FinishedRuntime {
	w.mu.Lock()
	defer w.mu.Unlock()
	ended := make([]FinishedRuntime, 0)
	for _, track := range w.tracks {
		if track.finished != nil && now.Sub(track.finished.FinishedAt) < finishKept {
			end := *track.finished
			end.RuntimeOpen = track.runtimeOpen
			ended = append(ended, end)
		}
	}
	sort.Slice(ended, func(i, j int) bool {
		if !ended[i].FinishedAt.Equal(ended[j].FinishedAt) {
			return ended[i].FinishedAt.After(ended[j].FinishedAt)
		}
		return ended[i].Key < ended[j].Key
	})
	return ended
}

// Pending returns the ends found by the last Observe, for one project or all.
func (w *AgentFinishWatcher) Pending(projectID string, now time.Time) []HUDRuntimeAttention {
	w.mu.Lock()
	defer w.mu.Unlock()
	items := make([]HUDRuntimeAttention, 0)
	for _, track := range w.tracks {
		end := track.finished
		if end == nil || !track.runtimeOpen || now.Sub(end.FinishedAt) >= finishVisible ||
			(projectID != "" && end.Session.ProjectID != projectID) {
			continue
		}
		items = append(items, HUDRuntimeAttention{
			RuntimeID: end.Session.RuntimeID, AgentID: end.Session.AgentID,
			ProjectID: end.Session.ProjectID, ProjectName: runtimeProjectName(end.Session),
			Provider: end.Session.AgentProvider(), Reason: end.Reason, PromptKind: "none",
			Fingerprint: end.Key, UpdatedAt: end.FinishedAt,
		})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Fingerprint < items[j].Fingerprint })
	sort.SliceStable(items, func(i, j int) bool { return items[i].UpdatedAt.After(items[j].UpdatedAt) })
	return items
}
