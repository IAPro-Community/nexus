package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// This file owns one promise: the chat never says that an agent ended while
// its process is still working. Every way a turn can end early (stop button,
// deleted conversation, server shutdown, server restart) confirms the stop.

// workspaceChatStopWait bounds how long a request waits for an agent to stop.
// The launcher needs up to five seconds to stop a process that does not obey.
const workspaceChatStopWait = 15 * time.Second

const (
	chatNoteCanceled    = "turn canceled by the user"
	chatNoteTimeout     = "turn exceeded the 10 minute budget and was stopped"
	chatNoteInterrupted = "turn interrupted: Nexus was closed or restarted while the agent was working; the agent was stopped"
	chatNoteUnconfirmed = "the agent did not confirm that it stopped"

	chatTeamStepInterrupted = "passo interrompido: o Nexus foi fechado ou reiniciado e o agente foi parado"
	chatTeamStepUnconfirmed = "o agente não confirmou a parada e pode ainda estar trabalhando"
	chatTeamStepNotStarted  = "não iniciado: a equipe foi interrompida"
)

var (
	errChatCanceledByUser  = errors.New("canceled by the user")
	errChatSessionDeleted  = errors.New("conversation deleted")
	errChatServerStopping  = errors.New("server stopping")
	errChatStopUnconfirmed = errors.New(chatNoteUnconfirmed)
)

// workspaceChatLifecycle is what the server needs from the chat when it starts
// and stops.
type workspaceChatLifecycle interface {
	ReconcileWorkspaceChatRuns()
	StopWorkspaceChat()
}

// chatExecution is one turn or team working in this process.
type chatExecution struct {
	sessionID string
	cancel    context.CancelCauseFunc
	done      chan struct{}
}

// wait reports whether the execution ended before the timeout. An execution
// ends only after it confirmed that its agent stopped.
func (e *chatExecution) wait(timeout <-chan time.Time) bool {
	select {
	case <-e.done:
		return true
	case <-timeout:
		return false
	}
}

// beginChatExecution registers a background execution. The caller must run
// finish when it ends.
func (h *NexusHandler) beginChatExecution(key, sessionID string) (ctx context.Context, finish func()) {
	ctx, cancel := context.WithCancelCause(context.Background())
	execution := &chatExecution{sessionID: sessionID, cancel: cancel, done: make(chan struct{})}
	h.workspaceChatCancels.Store(key, execution)
	if h.workspaceChatStopping.Load() {
		cancel(errChatServerStopping)
	}
	return ctx, func() {
		h.workspaceChatCancels.Delete(key)
		cancel(nil)
		close(execution.done)
	}
}

func (h *NexusHandler) chatExecution(key string) *chatExecution {
	if value, ok := h.workspaceChatCancels.Load(key); ok {
		if execution, ok := value.(*chatExecution); ok {
			return execution
		}
	}
	return nil
}

// stopChatExecutions cancels every execution that matches and waits for all of
// them. It reports whether all ended in time.
func (h *NexusHandler) stopChatExecutions(cause error, match func(*chatExecution) bool) bool {
	var stopping []*chatExecution
	h.workspaceChatCancels.Range(func(_, value any) bool {
		if execution, ok := value.(*chatExecution); ok && match(execution) {
			execution.cancel(cause)
			stopping = append(stopping, execution)
		}
		return true
	})
	timeout := time.After(workspaceChatStopWait)
	for _, execution := range stopping {
		if !execution.wait(timeout) {
			return false
		}
	}
	return true
}

// StopWorkspaceChat stops every chat agent before the server goes away. An
// agent that outlives the server has no screen and no stop button.
func (h *NexusHandler) StopWorkspaceChat() {
	h.workspaceChatStopping.Store(true)
	if !h.stopChatExecutions(errChatServerStopping, func(*chatExecution) bool { return true }) {
		slog.Warn("workspace chat: an agent did not confirm its stop before shutdown; the next start stops it")
	}
}

// stopRunRuntime stops the process of one run and returns nil only when none
// is alive.
func (h *NexusHandler) stopRunRuntime(run *store.WorkspaceChatRun) error {
	return h.nexus.StopDelegatedRuntimes(run.RuntimeID, run.AgentID, run.CreatedAt)
}

// closeChatRun writes the terminal state of a run that ended early, together
// with the note the person reads.
func closeChatRun(st *store.Store, run *store.WorkspaceChatRun, status, kind, message string) {
	won, err := st.FinishWorkspaceChatRun(run.ID, status, run.AgentID, run.Provider, run.Profile, run.RuntimeID, message)
	if err != nil || !won {
		return
	}
	_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: run.SessionID, Role: store.WorkspaceChatSystem, Content: message, Kind: kind,
	})
}

// closeUnconfirmedChatRun ends a run whose agent may still be working. It is a
// failure, never a cancellation: nothing proves that the agent stopped.
func closeUnconfirmedChatRun(st *store.Store, run *store.WorkspaceChatRun, stopErr error) {
	slog.Error("workspace chat: agent stop not confirmed", "run_id", run.ID, "runtime_id", run.RuntimeID, "error", stopErr)
	closeChatRun(st, run, store.WorkspaceChatRunFailed, "error", chatNoteUnconfirmed)
}

// endInterruptedChatRun ends a run whose context was canceled. The process is
// stopped before the note says so.
func (h *NexusHandler) endInterruptedChatRun(st *store.Store, run *store.WorkspaceChatRun, cause error) {
	if err := h.stopRunRuntime(run); err != nil {
		closeUnconfirmedChatRun(st, run, err)
		return
	}
	message := chatNoteCanceled
	switch {
	case errors.Is(cause, context.DeadlineExceeded):
		message = chatNoteTimeout
	case errors.Is(cause, errChatServerStopping):
		message = chatNoteInterrupted
	}
	closeChatRun(st, run, store.WorkspaceChatRunCancelled, "cancelled", message) //nolint:misspell // persisted workspace chat event token
}

// stopChatSession stops everything a conversation started. A nil error means
// that no agent of this conversation is working anymore.
func (h *NexusHandler) stopChatSession(st *store.Store, sessionID string) error {
	promotions, err := listChatPromotions(st, sessionID)
	if err != nil {
		return err
	}
	for _, promotion := range promotions {
		if _, _, err := cancelChatPromotion(st, promotion.ID); err != nil {
			return err
		}
	}
	if !h.stopChatExecutions(errChatSessionDeleted, func(e *chatExecution) bool { return e.sessionID == sessionID }) {
		return errChatStopUnconfirmed
	}
	runs, err := st.ListWorkspaceChatRuns(sessionID, workspaceChatMaxTurns)
	if err != nil {
		return err
	}
	for i := range runs {
		run := &runs[i]
		active := run.Status == store.WorkspaceChatRunQueued || run.Status == store.WorkspaceChatRunRunning
		if !active && run.RuntimeID == "" {
			// Its specialist may be serving another conversation by now.
			continue
		}
		if err := h.stopRunRuntime(run); err != nil {
			return errors.Join(errChatStopUnconfirmed, err)
		}
		if active {
			closeChatRun(st, run, store.WorkspaceChatRunCancelled, "cancelled", chatNoteCanceled) //nolint:misspell // persisted workspace chat event token
		}
	}
	if promotions, err = listChatPromotions(st, sessionID); err != nil {
		return err
	}
	for _, promotion := range promotions {
		if err := h.stopPromotionRuntimes(promotion); err != nil {
			return errors.Join(errChatStopUnconfirmed, err)
		}
	}
	return nil
}

// stopPromotionRuntimes stops the processes recorded by the steps of a team.
func (h *NexusHandler) stopPromotionRuntimes(record *WorkspaceChatPromotion) error {
	var failures []error
	for i := range record.Steps {
		step := &record.Steps[i]
		if step.RuntimeID == "" && step.Status != "RUNNING" {
			continue
		}
		failures = append(failures, h.nexus.StopDelegatedRuntimes(step.RuntimeID, step.AgentID, record.CreatedAt))
	}
	return errors.Join(failures...)
}

// interruptChatTeam ends a team that lost its server and writes its summary in
// the conversation. Steps that finished keep their result.
func interruptChatTeam(st *store.Store, promotionID, sessionID, reason string) {
	_, _, err := transitionChatPromotion(st, promotionID, func(current *WorkspaceChatPromotion) (bool, error) {
		if current.Status != "RUNNING" {
			return false, nil
		}
		changed := false
		for i := range current.Steps {
			switch current.Steps[i].Status {
			case "RUNNING":
				current.Steps[i].Status, current.Steps[i].Error = "FAILED", reason
			case "PENDING":
				current.Steps[i].Status, current.Steps[i].Error = "SKIPPED", chatTeamStepNotStarted
			default:
				continue
			}
			changed = true
		}
		return changed, nil
	})
	if err != nil {
		slog.Error("workspace chat: interrupted team not recorded", "promotion_id", promotionID, "error", err)
		return
	}
	finishChatTeam(st, promotionID, sessionID)
}

// listChatPromotions returns the team requests of one conversation, or of all
// of them when sessionID is empty.
func listChatPromotions(st *store.Store, sessionID string) ([]*WorkspaceChatPromotion, error) {
	values, err := st.ListSettingsByPrefix(workspaceChatPromotionKeyPrefix)
	if err != nil {
		return nil, err
	}
	var records []*WorkspaceChatPromotion
	for _, raw := range values {
		record := &WorkspaceChatPromotion{}
		if err := json.Unmarshal([]byte(raw), record); err != nil {
			return nil, fmt.Errorf("decode workspace chat promotion: %w", err)
		}
		if sessionID == "" || record.SessionID == sessionID {
			records = append(records, record)
		}
	}
	return records, nil
}

// ReconcileWorkspaceChatRuns ends the turns and teams left in flight by a
// server that is gone. Their agents are separate processes and survive it, so
// each one is stopped before the conversation says that it was interrupted.
//
// Another live server on the same data owns its own executions: nothing is
// touched while one is running.
func (h *NexusHandler) ReconcileWorkspaceChatRuns() {
	st, err := h.nexus.OpenProject()
	if err != nil || st == nil {
		return
	}
	if anotherNexusServerIsLive() {
		slog.Info("workspace chat: another Nexus server is running; its conversations were left alone")
		return
	}
	sweepChatAttachments(st)
	var pending sync.WaitGroup
	if active, err := st.ListActiveWorkspaceChatRuns(); err != nil {
		slog.Error("workspace chat: active runs not read", "error", err)
	} else {
		for i := range active {
			run := &active[i]
			pending.Go(func() { h.endInterruptedChatRun(st, run, errChatServerStopping) })
		}
	}
	if promotions, err := listChatPromotions(st, ""); err != nil {
		slog.Error("workspace chat: teams not read", "error", err)
	} else {
		for _, record := range promotions {
			if record.Status != "RUNNING" {
				continue
			}
			pending.Go(func() { h.endInterruptedChatTeam(st, record) })
		}
	}
	pending.Wait()
}

func (h *NexusHandler) endInterruptedChatTeam(st *store.Store, record *WorkspaceChatPromotion) {
	reason := chatTeamStepInterrupted
	if err := h.stopPromotionRuntimes(record); err != nil {
		slog.Error("workspace chat: team agent stop not confirmed", "promotion_id", record.ID, "error", err)
		reason = chatTeamStepUnconfirmed
	}
	interruptChatTeam(st, record.ID, record.SessionID, reason)
}

// anotherNexusServerIsLive ignores the Manager LAN service: it never runs
// conversations, and it is usually kept running all the time.
func anotherNexusServerIsLive() bool {
	self := os.Getpid()
	_, err := readListenState(func(state ListenState) bool {
		return state.PID != self && !state.ManagerInternal
	}, listenHealthOK)
	return err == nil
}

// writeChatStopUnconfirmed answers a request that must not claim success while
// an agent may still be working. The person can repeat it.
func writeChatStopUnconfirmed(w http.ResponseWriter) {
	writeJSON(w, http.StatusConflict, map[string]any{"error": chatNoteUnconfirmed, "code": "AGENT_STOP_UNCONFIRMED"})
}
