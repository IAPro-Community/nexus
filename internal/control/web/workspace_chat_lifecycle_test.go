package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// agentProcess is a real process standing for the agent of one chat turn.
type agentProcess struct{ exited chan struct{} }

func (p agentProcess) stopped() bool {
	select {
	case <-p.exited:
		return true
	case <-time.After(time.Second):
		return false
	}
}

func startAgentProcess(t *testing.T, runtimeID, agentID string) agentProcess {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX process")
	}
	cmd := exec.Command("sleep", "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	process := agentProcess{exited: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(process.exited) }()
	now := time.Now()
	if err := registry.DefaultRegistry().Register(registry.RuntimeSession{
		RuntimeID: runtimeID, AgentID: agentID, ProviderID: "codex", ProfileID: "demo", Workspace: t.TempDir(),
		PID: cmd.Process.Pid, ProviderGeneration: now.UnixNano(), State: registry.StateRunning, StartedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-process.exited
		_ = registry.DefaultRegistry().Delete(runtimeID)
	})
	return process
}

func chatLifecycleFixture(t *testing.T) (*NexusHandler, *store.Store, *store.WorkspaceChatSession) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "chat.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	project, err := st.CreateProject(store.Project{Name: "Chat", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	session, err := st.CreateWorkspaceChatSession(store.WorkspaceChatSession{ProjectID: project.ID})
	if err != nil {
		t.Fatal(err)
	}
	return &NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}, st, session
}

func runningChatRun(t *testing.T, st *store.Store, sessionID, agentID, runtimeID string) *store.WorkspaceChatRun {
	t.Helper()
	run, _, err := st.AdmitWorkspaceChatRun(sessionID, "key", "corrija")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.MarkWorkspaceChatRun(run.ID, store.WorkspaceChatRunRunning, agentID, "codex", "demo", ""); err != nil {
		t.Fatal(err)
	}
	if runtimeID != "" {
		if err := st.SetWorkspaceChatRunRuntime(run.ID, runtimeID); err != nil {
			t.Fatal(err)
		}
	}
	return run
}

func TestRestartStopsTheAgentBeforeSayingItWasInterrupted(t *testing.T) {
	t.Parallel()
	for name, recorded := range map[string]bool{"runtime recorded": true, "lost during the launch": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			h, st, session := chatLifecycleFixture(t)
			runtimeID, agentID := "restart-"+session.ID, "agent-"+session.ID
			run := runningChatRun(t, st, session.ID, agentID, map[bool]string{true: runtimeID}[recorded])
			agent := startAgentProcess(t, runtimeID, agentID)

			h.ReconcileWorkspaceChatRuns()

			if !agent.stopped() {
				t.Fatal("the agent is still working after the conversation says it was interrupted")
			}
			got, err := st.GetWorkspaceChatRun(run.ID)
			if err != nil || got.Status != store.WorkspaceChatRunCancelled || got.Error != chatNoteInterrupted {
				t.Fatalf("run = %+v, err = %v", got, err)
			}
			turns, _ := st.ListWorkspaceChatTurns(session.ID, 10)
			if last := turns[len(turns)-1]; last.Content != chatNoteInterrupted {
				t.Fatalf("last turn = %+v", last)
			}
		})
	}
}

func TestRestartEndsATeamAndKeepsItsFinishedSteps(t *testing.T) {
	t.Parallel()
	h, st, session := chatLifecycleFixture(t)
	runtimeID := "team-" + session.ID
	record := &WorkspaceChatPromotion{
		ID: "wprom_" + session.ID, SessionID: session.ID, ProjectID: session.ProjectID, Goal: "g", Status: "RUNNING", CreatedAt: time.Now(),
		Steps: []WorkspaceChatPromotionStep{
			{ID: "a", Title: "Análise", Status: "DONE", Output: "resultado pronto"},
			{ID: "b", Title: "Implementação", Status: "RUNNING", RuntimeID: runtimeID},
			{ID: "c", Title: "Revisão", Status: "PENDING"},
		},
	}
	if err := writeChatPromotion(st, record); err != nil {
		t.Fatal(err)
	}
	agent := startAgentProcess(t, runtimeID, "")

	h.ReconcileWorkspaceChatRuns()

	if !agent.stopped() {
		t.Fatal("the team agent is still working")
	}
	got, err := readChatPromotion(st, record.ID)
	if err != nil {
		t.Fatal(err)
	}
	states := fmt.Sprint(got.Status, got.Steps[0].Status, got.Steps[1].Status, got.Steps[2].Status)
	if states != "PARTIALDONEFAILEDSKIPPED" || got.Steps[1].Error != chatTeamStepInterrupted {
		t.Fatalf("team = %+v", got)
	}
	turns, _ := st.ListWorkspaceChatTurns(session.ID, 10)
	if len(turns) != 1 || !strings.Contains(turns[0].Content, "resultado pronto") {
		t.Fatalf("the conversation must keep the finished step: %+v", turns)
	}
}

func deleteChatSession(h *NexusHandler, session *store.WorkspaceChatSession) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.handleWorkspaceChatSession(w, httptest.NewRequest(http.MethodDelete,
		"/api/v1/projects/"+session.ProjectID+"/workspace-chat/sessions/"+session.ID, nil))
	return w
}

func TestDeletingAConversationStopsItsAgentFirst(t *testing.T) {
	t.Parallel()
	h, st, session := chatLifecycleFixture(t)
	runtimeID := "delete-" + session.ID
	runningChatRun(t, st, session.ID, "", runtimeID)
	agent := startAgentProcess(t, runtimeID, "")

	if w := deleteChatSession(h, session); w.Code != http.StatusOK {
		t.Fatalf("delete = %d %s", w.Code, w.Body)
	}
	if !agent.stopped() {
		t.Fatal("the conversation is gone but its agent is still working")
	}
	if got, _ := st.GetWorkspaceChatSession(session.ID); got != nil {
		t.Fatal("conversation was not deleted")
	}
}

func TestDeletingAConversationWaitsForItsExecution(t *testing.T) {
	t.Parallel()
	h, st, session := chatLifecycleFixture(t)
	run := runningChatRun(t, st, session.ID, "", "")
	ctx, finish := h.beginChatExecution(run.ID, session.ID)
	ended := false
	go func() {
		<-ctx.Done()
		time.Sleep(100 * time.Millisecond)
		h.endInterruptedChatRun(st, run, ctx.Err())
		ended = true
		finish()
	}()
	if w := deleteChatSession(h, session); w.Code != http.StatusOK || !ended {
		t.Fatalf("delete = %d, execution ended = %v", w.Code, ended)
	}
}

func TestConversationSurvivesWhenItsAgentCannotBeStopped(t *testing.T) {
	t.Parallel()
	h, st, session := chatLifecycleFixture(t)
	runtimeID := "stuck-" + session.ID
	runningChatRun(t, st, session.ID, "", runtimeID)
	agent := startAgentProcess(t, runtimeID, "")
	// Without a generation the process cannot be proven to be the agent, so
	// the launcher refuses to kill it.
	sess, _ := registry.DefaultRegistry().Get(runtimeID)
	sess.ProviderGeneration = 0
	if err := registry.DefaultRegistry().Register(sess); err != nil {
		t.Fatal(err)
	}
	w := deleteChatSession(h, session)
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "AGENT_STOP_UNCONFIRMED") {
		t.Fatalf("delete = %d %s", w.Code, w.Body)
	}
	if got, _ := st.GetWorkspaceChatSession(session.ID); got == nil || agent.stopped() {
		t.Fatal("the conversation of a working agent must stay")
	}
}

func TestShutdownRefusesNewChatTurns(t *testing.T) {
	t.Parallel()
	h, st, session := chatLifecycleFixture(t)
	h.StopWorkspaceChat()
	w := httptest.NewRecorder()
	h.handleWorkspaceChatRun(w, httptest.NewRequest(http.MethodPost,
		workspaceChatRunURL("", session.ProjectID, session.ID), strings.NewReader(`{"content":"oi"}`)))
	turns, _ := st.ListWorkspaceChatTurns(session.ID, 10)
	if w.Code != http.StatusServiceUnavailable || len(turns) != 0 {
		t.Fatalf("status = %d, turns = %d", w.Code, len(turns))
	}
}

func TestNexHistoryIsShortenedInsteadOfRefused(t *testing.T) {
	t.Parallel()
	var turns []nexAssistantTurn
	for i := range 30 {
		turns = append(turns, nexAssistantTurn{Role: []string{"user", "assistant"}[i%2], Content: strings.Repeat("ã", 900) + fmt.Sprint(i)})
	}
	got, ok := boundNexHistory(turns)
	if !ok || len(got) != nexHistoryTurns || got[0].Role != turns[22].Role {
		t.Fatalf("ok = %v, turns = %d", ok, len(got))
	}
	for _, turn := range got {
		if raw, _ := json.Marshal(turn.Content); len(turn.Content) > nexHistoryBytes || strings.Contains(string(raw), "\\ufffd") {
			t.Fatalf("turn has %d bytes", len(turn.Content))
		}
	}
	if _, ok := boundNexHistory([]nexAssistantTurn{{Role: "system", Content: "x"}}); ok {
		t.Fatal("an unknown author must be refused")
	}
}

// Not parallel: the servers are announced in the data directory of HOME.
func TestRestartLeavesConversationsAloneOnlyForAnotherWorkspaceServer(t *testing.T) {
	for name, manager := range map[string]bool{"workspace server": false, "manager service": true} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv("NEXUS_REAL_HOME", "")
			live := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"access_mode":"internal-network"}`))
			}))
			t.Cleanup(live.Close)
			dir := loopbackAuthStoreDir()
			if err := os.MkdirAll(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			pid := os.Getppid()
			data, _ := json.Marshal(ListenState{URL: live.URL, PID: pid, ManagerInternal: manager})
			file := filepath.Join(dir, fmt.Sprintf("%s%d%s", listenFilePrefix, pid, listenFileSuffix))
			if err := os.WriteFile(file, data, 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := readListenState(nil, listenHealthOK); err != nil {
				t.Fatalf("the other server is not visible: %v", err)
			}
			h, st, session := chatLifecycleFixture(t)
			run := runningChatRun(t, st, session.ID, "agent-"+session.ID, "")

			h.ReconcileWorkspaceChatRuns()

			want := store.WorkspaceChatRunRunning
			if manager {
				want = store.WorkspaceChatRunCancelled
			}
			if got, err := st.GetWorkspaceChatRun(run.ID); err != nil || got.Status != want {
				t.Fatalf("run = %+v, err = %v, want %s", got, err, want)
			}
		})
	}
}
